/**
 * Copyright (C) 2015 The Gravitee team (http://gravitee.io)
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *         http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

import { createPipeline, findRunningJob, waitForJob } from "./lib/circleci.mjs";

import { toggleVerbosity, isEmptyString, LOG } from "./lib/index.mjs";
import { catchUpVersions } from "./lib/release.mjs";
import { Version } from "./lib/version.mjs";

const VERSION = argv.version;
const VERBOSE = argv.verbose;
const DRY_RUN = argv["dry-run"] === "true" || argv["dry-run"] === true;
const LATEST = argv["latest"] === "true" || argv["latest"] === true;
const TRIGGER = "release";
// The job of the release workflow that commits, tags and publishes the version. The
// trigger waits for it alone: the jobs after it (Slack, image scan) touch no branch.
const RELEASE_JOB = { workflow: "release", job: "Release" };
const REPOSITORY = "gravitee-io/gravitee-kubernetes-operator";
// Six pipelines at most (5 catch-up versions and the target) must fit in the
// 300 minutes of the Trigger Release job.
const RELEASE_JOB_TIMEOUT_MINUTES = 45;
let PIPELINE_BRANCH = argv["pipeline-branch"];

if (isEmptyString(VERSION)) {
  LOG.red("You must specify a version using the --version flag");
  process.exit(1);
}

// The release job commits and tags on this branch, whatever branch its pipeline runs on.
const RELEASE_BRANCH = new Version(VERSION).branch();

if (isEmptyString(PIPELINE_BRANCH)) {
  if (await isGitBranch(RELEASE_BRANCH)) {
    PIPELINE_BRANCH = RELEASE_BRANCH;
  } else {
    PIPELINE_BRANCH = "master";
  }
}

toggleVerbosity(VERBOSE);

LOG.blue(
  `Triggering release for version ${VERSION} using ${PIPELINE_BRANCH} branch pipeline`,
);

// A GitHub job cancelled or timed out leaves its CircleCI pipeline running: a second
// run would release the same version again.
const running = await findRunningJob(PIPELINE_BRANCH, RELEASE_JOB);
if (running) {
  LOG.red(
    `A Release job is still running on ${PIPELINE_BRANCH}: wait for it to end, then dispatch ${VERSION} again: ${running}`,
  );
  process.exit(1);
}

const releasedTags = await getReleasedTags();

// Patch versions of this minor skipped since its last release are released first,
// in order, without notification. VERSION carries their release notes.
const catchUps = getCatchUpVersions(releasedTags).map(String);

// Catch-up versions an earlier run released before it stopped: their releases point
// to VERSION for their changes, so its notes keep listing them.
const releasedCatchUps = await getReleasedCatchUps(releasedTags);

const foldedVersions = [...releasedCatchUps, ...catchUps];

if (foldedVersions.length > 0 && !(await supportsCatchUp(PIPELINE_BRANCH))) {
  LOG.red(
    `${PIPELINE_BRANCH} cannot release skipped versions (${foldedVersions.join(", ")}): ` +
      `release them one at a time, or backport the catch-up release change to ${PIPELINE_BRANCH}`,
  );
  process.exit(1);
}

if (releasedCatchUps.length > 0) {
  LOG.blue(
    `${releasedCatchUps.join(", ")} already released by an earlier run for ${VERSION}`,
  );
}

if (catchUps.length > 0) {
  LOG.blue(
    `Releasing ${catchUps.join(", ")} (catch-up, not notified), then ${VERSION}`,
  );
}

if (DRY_RUN) {
  // A catch-up version runs the same job as the target: one dry run covers them,
  // and prints the target's release notes with theirs folded in.
  const { job } = await release(VERSION, {
    latest: LATEST,
    catchUpVersions: foldedVersions,
  });
  // "fixed" is a success that follows a failed run of the same job.
  if (job.status !== "success" && job.status !== "fixed") {
    LOG.red(`Dry run of ${VERSION} ended ${job.status}: ${job.build_url}`);
    process.exit(1);
  }
  process.exit(0);
}

for (const version of catchUps) {
  const { url } = await release(version, {
    latest: false,
    catchUpTarget: VERSION,
  });
  await checkReleased(version, url);
  await checkNothingLanded(version);
}

const { url } = await release(VERSION, {
  latest: LATEST,
  catchUpVersions: foldedVersions,
});
await checkReleased(VERSION, url);

async function release(
  version,
  { latest, catchUpTarget, catchUpVersions = [] },
) {
  // Without catch-up, send only the parameters every release branch declares:
  // CircleCI rejects a pipeline parameter the branch config does not declare.
  const parameters = {
    trigger: TRIGGER,
    "release-version": version,
    "dry-run": DRY_RUN,
    latest,
  };
  if (!isEmptyString(catchUpTarget)) {
    parameters["catch-up-target"] = catchUpTarget;
  } else if (catchUpVersions.length > 0) {
    parameters["catch-up-versions"] = catchUpVersions.join(",");
  }

  LOG.blue(`Parameters: ${JSON.stringify(parameters)}`);

  const { id, url } = await createPipeline(parameters, PIPELINE_BRANCH);

  LOG.blue(`Pipeline is running at ${url}`);

  const job = await waitForJob(id, PIPELINE_BRANCH, RELEASE_JOB, {
    timeoutMinutes: RELEASE_JOB_TIMEOUT_MINUTES,
  });
  return { url, job };
}

// Tag names of the minor of VERSION, e.g. ["4.14.0", "4.14.1"].
async function getReleasedTags() {
  const minor = new Version(VERSION).minor();
  const tags = await getRemoteRefs(`refs/tags/${minor}.*`);
  return [...tags.keys()]
    .filter((ref) => !ref.endsWith("^{}"))
    .map((ref) => ref.replace("refs/tags/", ""));
}

function getCatchUpVersions(tags) {
  try {
    return catchUpVersions(VERSION, tags);
  } catch (error) {
    LOG.red(error.message);
    process.exit(1);
  }
}

// Walks back from the last release of the minor while each one is a catch-up release
// of VERSION, which generate-changelog.mjs writes as "ships the same changes as [VERSION]".
async function getReleasedCatchUps(tags) {
  const releaseTags = tags
    .filter((tag) => /^\d+\.\d+\.\d+$/.test(tag))
    .map((tag) => new Version(tag))
    .sort((a, b) => b.patchDigit - a.patchDigit)
    .map(String);

  const released = [];
  for (const tag of releaseTags) {
    const body = await getReleaseBody(tag);
    if (!body.includes(`ships the same changes as [${VERSION}](`)) {
      break;
    }
    released.unshift(tag);
  }
  return released;
}

async function getReleaseBody(tag) {
  const output =
    await $`gh release view ${tag} -R ${REPOSITORY} --json body --jq .body`
      .nothrow()
      .quiet();
  if (output.exitCode === 0) {
    return output.stdout;
  }
  if (output.stderr.includes("release not found")) {
    return "";
  }
  LOG.red(`Unable to read the GitHub release ${tag}: ${output.stderr.trim()}`);
  process.exit(1);
}

async function supportsCatchUp(branch) {
  await $`git fetch -q origin ${branch}`;
  const config = await $`git show FETCH_HEAD:.circleci/config.yml`;
  return config.stdout.includes("catch-up-target:");
}

// The tag is what the release job creates last on the repository: a workflow that
// ended failed or canceled after it still released the version.
async function checkReleased(version, url) {
  const tags = await getRemoteRefs(`refs/tags/${version}`);
  if (!tags.has(`refs/tags/${version}`)) {
    LOG.red(`Tag ${version} does not exist after its release pipeline: ${url}`);
    process.exit(1);
  }
}

// The next pipeline starts from the release branch head: it must be the release commit
// of the version just released, or the next version would ship a commit it does not list.
async function checkNothingLanded(version) {
  const refs = await getRemoteRefs(
    `refs/heads/${RELEASE_BRANCH}`,
    `refs/tags/${version}`,
  );
  const head = refs.get(`refs/heads/${RELEASE_BRANCH}`);
  const tagged =
    refs.get(`refs/tags/${version}^{}`) ?? refs.get(`refs/tags/${version}`);
  if (head !== tagged) {
    LOG.red(
      `A commit landed on ${RELEASE_BRANCH} after ${version}: check it, then dispatch ${VERSION} again`,
    );
    process.exit(1);
  }
}

async function getRemoteRefs(...patterns) {
  const output = await $`git ls-remote origin ${patterns}`;
  return new Map(
    output.stdout
      .split("\n")
      .filter((line) => line.trim() !== "")
      .map((line) => line.split("\t"))
      .map(([sha, ref]) => [ref, sha]),
  );
}

async function isGitBranch(pipelineBranch) {
  return (
    (await $`git ls-remote --heads -q  | awk -F '/' '{print $3}' | grep '${pipelineBranch}$'`
      .exitCode) === 0
  );
}
