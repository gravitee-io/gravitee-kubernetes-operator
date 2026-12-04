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

import { isEmptyString, LOG } from "./index.mjs";

const API_BASE = "https://circleci.com/api/v2";
const API_V1_BASE = "https://circleci.com/api/v1.1";
const APP_BASE = "https://app.circleci.com";
const ORG = "gravitee-io";
const SCM = "github";
const PROJECT = "gravitee-kubernetes-operator";
const CIRCLECI_TOKEN = process.env.CIRCLECI_TOKEN;
const HEADERS = { "Circle-Token": CIRCLECI_TOKEN, Accept: "application/json" };

if (isEmptyString(CIRCLECI_TOKEN)) {
  LOG.red("CIRCLECI_TOKEN cannot be found");
  process.exit(1);
}

export async function triggerPipeline(parameters, branch = "master") {
  const { url } = await createPipeline(parameters, branch);
  return url;
}

/**
 * Starts a pipeline and returns its id, its number and its URL in the CircleCI app.
 */
export async function createPipeline(parameters, branch = "master") {
  const response = await fetch(
    `${API_BASE}/project/${SCM}/${ORG}/${PROJECT}/pipeline`,
    {
      method: "POST",
      headers: { ...HEADERS, "Content-Type": "application/json" },
      body: JSON.stringify({ parameters, branch }),
    },
  );

  if (response.status === 201) {
    const { id, number } = await response.json();
    return { id, number, url: pipelineUrl(number) };
  }

  throw new Error(`Unable to run pipeline (HTTP status ${response.status})`);
}

const MAX_FAILED_READS = 5;

// Lifecycles of a v1.1 job that will not change any more.
const ENDED_LIFECYCLES = new Set(["finished", "not_run"]);

/**
 * Waits until a job of a pipeline has ended, and returns it as the v1.1 API describes it
 * (`status`, `build_url`, …).
 *
 * Job states come from the v1.1 API, which kept answering through CircleCI's incident of
 * 2026-12-04 ("Issues with loading pipeline data") while the v2 workflow endpoints
 * answered HTTP 500, then 404. A v1.1 job carries no pipeline id, so the job is the
 * first of that workflow and name queued on the pipeline's branch and revision after
 * the pipeline was created.
 */
export async function waitForJob(
  pipelineId,
  branch,
  { workflow, job: jobName },
  { timeoutMinutes = 60, intervalSeconds = 20 } = {},
) {
  const deadline = Date.now() + timeoutMinutes * 60 * 1000;
  let failedReads = 0;
  let lastState;

  while (Date.now() < deadline) {
    let read = {};
    try {
      read = await readJob(pipelineId, branch, workflow, jobName);
      failedReads = 0;
    } catch (error) {
      failedReads = countFailedRead(error, failedReads);
    }

    if (read.error !== undefined) {
      throw new Error(`Pipeline ${pipelineId} errored: ${read.error}`);
    }

    const { job } = read;
    if (job) {
      const state = `${job.lifecycle} ${job.status}`;
      if (state !== lastState) {
        LOG.log(`Job ${jobName} (${job.build_url}): ${state}`);
        lastState = state;
      }
      if (ENDED_LIFECYCLES.has(job.lifecycle)) {
        return job;
      }
    }

    await new Promise((resolve) => setTimeout(resolve, intervalSeconds * 1000));
  }

  throw new Error(
    `Job ${jobName} of pipeline ${pipelineId} still running after ${timeoutMinutes} minutes`,
  );
}

/**
 * Returns the URL of a job of that workflow and name that has not ended yet among the
 * last 100 jobs of the branch.
 */
export async function findRunningJob(branch, { workflow, job: jobName }) {
  const jobs = await getBranchJobs(branch);
  const running = jobs.find(
    (job) =>
      isJob(job, workflow, jobName) && !ENDED_LIFECYCLES.has(job.lifecycle),
  );
  return running?.build_url;
}

// A release chain waits for an hour or more: one failed read must not stop it.
function countFailedRead(error, failedReads) {
  const count = failedReads + 1;
  LOG.yellow(`${error.message} (attempt ${count} of ${MAX_FAILED_READS})`);
  if (count >= MAX_FAILED_READS) {
    throw error;
  }
  return count;
}

async function readJob(pipelineId, branch, workflow, jobName) {
  const pipeline = await getPipeline(pipelineId);
  // A pipeline whose config does not compile ends in the errored state with no job.
  if (pipeline.state === "errored") {
    const messages = (pipeline.errors ?? [])
      .map(({ message }) => message)
      .join("; ");
    return { error: messages || "no error message reported" };
  }

  const created = Date.parse(pipeline.created_at);
  const jobs = await getBranchJobs(branch);
  const job = jobs
    .filter(
      (candidate) =>
        isJob(candidate, workflow, jobName) &&
        candidate.vcs_revision === pipeline.vcs.revision &&
        Date.parse(candidate.queued_at) >= created,
    )
    .sort((a, b) => a.build_num - b.build_num)[0];
  return { job };
}

function isJob(job, workflow, jobName) {
  return (
    job.workflows?.workflow_name === workflow &&
    job.workflows?.job_name === jobName
  );
}

function pipelineUrl(number) {
  return `${APP_BASE}/pipelines/${SCM}/${ORG}/${PROJECT}/${number}`;
}

async function getPipeline(id) {
  const response = await fetch(`${API_BASE}/pipeline/${id}`, {
    headers: HEADERS,
  });

  if (response.status !== 200) {
    throw new Error(
      `Unable to read pipeline ${id} (HTTP status ${response.status})`,
    );
  }

  return response.json();
}

// The last 100 jobs of the branch, newest first.
async function getBranchJobs(branch) {
  const response = await fetch(
    `${API_V1_BASE}/project/${SCM}/${ORG}/${PROJECT}/tree/${encodeURIComponent(branch)}?limit=100&shallow=true`,
    { headers: HEADERS },
  );

  if (response.status !== 200) {
    throw new Error(
      `Unable to list the jobs of ${branch} (HTTP status ${response.status})`,
    );
  }

  return response.json();
}
