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

import { createPipeline, waitForPipeline } from "./lib/circleci.mjs";

import { toggleVerbosity, isEmptyString, LOG } from "./lib/index.mjs";
import { catchUpVersions } from "./lib/release.mjs";
import { Version } from "./lib/version.mjs";

const VERSION = argv.version;
const VERBOSE = argv.verbose;
const DRY_RUN = argv["dry-run"] === "true" || argv["dry-run"] === true;
const LATEST = argv["latest"] === "true" || argv["latest"] === true;
const TRIGGER = "release";
let PIPELINE_BRANCH = argv["pipeline-branch"];

if (isEmptyString(PIPELINE_BRANCH)) {
  const pipelineBranch = new Version(VERSION).branch();
  if (await isGitBranch(pipelineBranch)) {
    PIPELINE_BRANCH = pipelineBranch;
  } else {
    PIPELINE_BRANCH = "master";
  }
}

toggleVerbosity(VERBOSE);

if (isEmptyString(VERSION)) {
  LOG.red("You must specify a version using the --version flag");
  process.exit(1);
}

LOG.blue(
  `Triggering release for version ${VERSION} using ${PIPELINE_BRANCH} branch pipeline`,
);

// Patch versions of this minor skipped since its last release are released first,
// in order, without notification. VERSION carries their release notes.
const catchUps = await getCatchUpVersions();

if (catchUps.length > 0) {
  if (!(await supportsCatchUp(PIPELINE_BRANCH))) {
    LOG.red(
      `${PIPELINE_BRANCH} cannot release skipped versions (${catchUps.join(", ")}): ` +
        `release them one at a time, or backport the catch-up release change to ${PIPELINE_BRANCH}`,
    );
    process.exit(1);
  }
  LOG.blue(
    `Releasing ${catchUps.join(", ")} (catch-up, not notified), then ${VERSION}`,
  );
}

if (DRY_RUN) {
  // A catch-up version runs the same job as the target: one dry run covers them,
  // and prints the target's release notes with theirs folded in.
  const { url, workflows } = await release(VERSION, { latest: LATEST });
  const failed = workflows.filter(({ status }) => status !== "success");
  if (failed.length > 0) {
    const statuses = failed.map(({ name, status }) => `${name} ${status}`);
    LOG.red(`Dry run of ${VERSION} ended ${statuses.join(", ")}: ${url}`);
    process.exit(1);
  }
  process.exit(0);
}

for (const version of catchUps) {
  const { url } = await release(version.toString(), {
    latest: false,
    catchUpTarget: VERSION,
  });
  await checkReleased(version.toString(), url);
  await checkNothingLanded(version.toString());
}

const { url } = await release(VERSION, { latest: LATEST });
await checkReleased(VERSION, url);

async function release(version, { latest, catchUpTarget }) {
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
  } else if (catchUps.length > 0) {
    parameters["catch-up-versions"] = catchUps.join(",");
  }

  LOG.blue(`Parameters: ${JSON.stringify(parameters)}`);

  const { id, url } = await createPipeline(parameters, PIPELINE_BRANCH);

  LOG.blue(`Pipeline is running at ${url}`);

  const workflows = await waitForPipeline(id);
  return { url, workflows };
}

async function getCatchUpVersions() {
  const minor = new Version(VERSION).minor();
  const tags = await getRemoteRefs(`refs/tags/${minor}.*`);
  const tagNames = [...tags.keys()]
    .filter((ref) => !ref.endsWith("^{}"))
    .map((ref) => ref.replace("refs/tags/", ""));
  try {
    return catchUpVersions(VERSION, tagNames);
  } catch (error) {
    LOG.red(error.message);
    process.exit(1);
  }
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

// The next pipeline starts from the branch head: it must be the release commit of
// the version just released, or the next version would ship a commit it does not list.
async function checkNothingLanded(version) {
  const refs = await getRemoteRefs(
    `refs/heads/${PIPELINE_BRANCH}`,
    `refs/tags/${version}`,
  );
  const head = refs.get(`refs/heads/${PIPELINE_BRANCH}`);
  const tagged =
    refs.get(`refs/tags/${version}^{}`) ?? refs.get(`refs/tags/${version}`);
  if (head !== tagged) {
    LOG.red(
      `A commit landed on ${PIPELINE_BRANCH} after ${version}: check it, then dispatch ${VERSION} again`,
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
