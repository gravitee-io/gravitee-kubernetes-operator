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

const TERMINAL_WORKFLOW_STATUSES = new Set([
  "success",
  "failed",
  "error",
  "canceled",
  "not_run",
  "unauthorized",
]);

/**
 * Waits until every workflow of a pipeline has ended, and returns the workflows
 * with their final status.
 */
export async function waitForPipeline(
  id,
  { timeoutMinutes = 60, intervalSeconds = 20 } = {},
) {
  const deadline = Date.now() + timeoutMinutes * 60 * 1000;
  const lastStatuses = new Map();
  let failedReads = 0;

  while (Date.now() < deadline) {
    let workflows = [];
    let pipelineError;
    try {
      workflows = await getPipelineWorkflows(id);
      if (workflows.length === 0) {
        pipelineError = await getPipelineError(id);
      }
      failedReads = 0;
    } catch (error) {
      // A release chain waits for an hour or more: one failed read must not stop it.
      failedReads++;
      LOG.yellow(
        `${error.message} (attempt ${failedReads} of ${MAX_FAILED_READS})`,
      );
      if (failedReads >= MAX_FAILED_READS) {
        throw error;
      }
    }

    if (pipelineError) {
      throw new Error(`Pipeline ${id} errored: ${pipelineError}`);
    }

    for (const { name, status } of workflows) {
      if (lastStatuses.get(name) !== status) {
        LOG.log(`Workflow ${name}: ${status}`);
        lastStatuses.set(name, status);
      }
    }

    const ended = workflows.every(({ status }) =>
      TERMINAL_WORKFLOW_STATUSES.has(status),
    );
    if (workflows.length > 0 && ended) {
      return workflows;
    }

    await new Promise((resolve) => setTimeout(resolve, intervalSeconds * 1000));
  }

  throw new Error(
    `Pipeline ${id} still running after ${timeoutMinutes} minutes`,
  );
}

/**
 * Returns the URL of a pipeline of the branch, started in the last hours, whose workflow of
 * that name has not ended yet.
 */
export async function findRunningWorkflow(
  branch,
  name,
  { sinceHours = 6 } = {},
) {
  const response = await fetch(
    `${API_BASE}/project/${SCM}/${ORG}/${PROJECT}/pipeline?branch=${encodeURIComponent(branch)}`,
    { headers: HEADERS },
  );

  if (response.status !== 200) {
    throw new Error(
      `Unable to list the pipelines of ${branch} (HTTP status ${response.status})`,
    );
  }

  const since = Date.now() - sinceHours * 60 * 60 * 1000;
  const { items } = await response.json();
  for (const pipeline of items) {
    if (Date.parse(pipeline.created_at) < since) {
      continue;
    }
    const workflows = await getPipelineWorkflows(pipeline.id);
    const running = workflows.some(
      (workflow) =>
        workflow.name === name &&
        !TERMINAL_WORKFLOW_STATUSES.has(workflow.status),
    );
    if (running) {
      return pipelineUrl(pipeline.number);
    }
  }
  return undefined;
}

function pipelineUrl(number) {
  return `${APP_BASE}/pipelines/${SCM}/${ORG}/${PROJECT}/${number}`;
}

// A pipeline whose config does not compile ends in the errored state with no workflow.
// Returns its errors, or nothing while it is not errored.
async function getPipelineError(id) {
  const response = await fetch(`${API_BASE}/pipeline/${id}`, {
    headers: HEADERS,
  });

  if (response.status !== 200) {
    return undefined;
  }

  const { state, errors = [] } = await response.json();
  if (state === "errored") {
    return errors.map(({ message }) => message).join("; ");
  }
  return undefined;
}

async function getPipelineWorkflows(id) {
  const response = await fetch(`${API_BASE}/pipeline/${id}/workflow`, {
    headers: HEADERS,
  });

  if (response.status !== 200) {
    throw new Error(
      `Unable to read the workflows of pipeline ${id} (HTTP status ${response.status})`,
    );
  }

  const { items } = await response.json();
  return items;
}
