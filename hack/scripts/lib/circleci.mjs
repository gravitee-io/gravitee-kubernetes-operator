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
      headers: {
        "Circle-Token": CIRCLECI_TOKEN,
        "Content-Type": "application/json",
        Accept: "application/json",
      },
      body: JSON.stringify({ parameters, branch }),
    },
  );

  if (response.status === 201) {
    const { id, number } = await response.json();
    const url = `${APP_BASE}/pipelines/${SCM}/${ORG}/${PROJECT}/${number}`;
    return { id, number, url };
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
    try {
      workflows = await getPipelineWorkflows(id);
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

    if (workflows.length === 0) {
      await failOnPipelineError(id);
    }

    await new Promise((resolve) => setTimeout(resolve, intervalSeconds * 1000));
  }

  throw new Error(
    `Pipeline ${id} still running after ${timeoutMinutes} minutes`,
  );
}

// A pipeline whose config does not compile ends in the errored state with no workflow.
async function failOnPipelineError(id) {
  const response = await fetch(`${API_BASE}/pipeline/${id}`, {
    headers: { "Circle-Token": CIRCLECI_TOKEN, Accept: "application/json" },
  });

  if (response.status !== 200) {
    return;
  }

  const { state, errors = [] } = await response.json();
  if (state === "errored") {
    const messages = errors.map(({ message }) => message).join("; ");
    throw new Error(`Pipeline ${id} errored: ${messages}`);
  }
}

async function getPipelineWorkflows(id) {
  const response = await fetch(`${API_BASE}/pipeline/${id}/workflow`, {
    headers: { "Circle-Token": CIRCLECI_TOKEN, Accept: "application/json" },
  });

  if (response.status !== 200) {
    throw new Error(
      `Unable to read the workflows of pipeline ${id} (HTTP status ${response.status})`,
    );
  }

  const { items } = await response.json();
  return items;
}
