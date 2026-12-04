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

// Creates the integration cluster with gck (make start-cluster), then makes the AM of the cluster the
// Dynamic Client Registration provider of APIM. Nothing the suite calls lives outside the cluster.
//
//   DBLESS=true   DB-less gateway and test backends only (withoutContext suite)
//   APIM_UI=true  keep the APIM and AM consoles
//   LICENSE_FILE  Gravitee licence; without it APIM refuses the DCR provider and the OAuth tests fail
//   APIM_IMAGE_REGISTRY, APIM_IMAGE_TAG, APIM_CHART_REGISTRY, APIM_CHART_VERSION  override hack/apim.yaml
//   AM_IMAGE_REGISTRY, AM_IMAGE_TAG, AM_CHART_REGISTRY, AM_CHART_VERSION          override hack/am.yaml

import { AM } from "./lib/am.mjs";
import { APIM } from "./lib/apim.mjs";
import { LOG, PROJECT_DIR, time, toggleVerbosity } from "./lib/index.mjs";

toggleVerbosity(argv.verbose);

const GCK_MODULE = "github.com/gravitee-io-labs/gck";
const GCK_VERSION = $.env.GCK_VERSION;
if (!GCK_VERSION) {
  throw new Error("GCK_VERSION must not be blank: run make start-cluster");
}
const GCK = ($.env.GCK || `go run ${GCK_MODULE}@${GCK_VERSION}`).split(" ");

const DBLESS = $.env.DBLESS === "true";
const APIM_UI = $.env.APIM_UI === "true";
const GCK_CONFIG = path.join(
  PROJECT_DIR,
  "hack",
  "gck",
  DBLESS ? "gck-dbless.yaml" : "gck.yaml",
);
const LICENSE_FILE =
  $.env.LICENSE_FILE ||
  path.join(os.homedir(), "opt", "gravitee", "license.key");

const APIM_BUILD = {
  imagePrefix: $.env.APIM_IMAGE_REGISTRY || (await APIM.getImageRegistry()),
  imageTag: $.env.APIM_IMAGE_TAG || (await APIM.getImageTag()),
  helmChartLocator:
    $.env.APIM_CHART_REGISTRY || (await APIM.getChartRegistry()),
  helmVersion: $.env.APIM_CHART_VERSION || (await APIM.getChartVersion()),
};

const AM_BUILD = {
  imagePrefix: $.env.AM_IMAGE_REGISTRY || (await AM.getImageRegistry()),
  imageTag: $.env.AM_IMAGE_TAG || (await AM.getImageTag()),
  helmChartLocator: $.env.AM_CHART_REGISTRY || (await AM.getChartRegistry()),
  helmVersion: $.env.AM_CHART_VERSION || (await AM.getChartVersion()),
};

const APIM_MAPI = "http://localhost:30083/management/organizations/DEFAULT";
const AM_MAPI = "http://localhost:30093/management";
const AM_GATEWAY = "http://localhost:30092";

// The DCR provider: a domain whose service client may register clients (scope dcr_admin).
// APIM reaches it on the in-cluster service; AM builds every discovery URL from the request host.
const DCR_DOMAIN = "apim-dcr";
const DCR_CLIENT_ID = "apim-dcr-client";
const DCR_CLIENT_SECRET = "apim-dcr-client-secret";
const DCR_DISCOVERY_ENDPOINT = `http://am-gateway.gravitee.svc.cluster.local:82/${DCR_DOMAIN}/oidc/.well-known/openid-configuration`;

function basic(user, password) {
  return "Basic " + Buffer.from(`${user}:${password}`).toString("base64");
}

async function fetchWithRetry(
  url,
  options,
  { retries = 10, baseDelay = 1000, maxDelay = 30000 } = {},
) {
  for (let attempt = 1; attempt <= retries; attempt++) {
    try {
      return await fetch(url, options);
    } catch (err) {
      if (attempt === retries) {
        throw err;
      }
      const delay = Math.min(baseDelay * 2 ** (attempt - 1), maxDelay);
      LOG.blue(
        `  fetch ${url} failed (${err.cause?.code || err.message}), retrying in ${delay / 1000}s (${attempt}/${retries})`,
      );
      await sleep(delay);
    }
  }
}

// Sends a JSON request and returns the parsed response body, or throws with the status and body.
async function call(what, method, url, authorization, body) {
  const headers = { Authorization: authorization };
  if (body !== undefined) {
    headers["Content-Type"] = "application/json";
  }
  const resp = await fetchWithRetry(url, {
    method,
    headers,
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  const text = await resp.text();
  if (resp.status >= 400) {
    throw new Error(`${what} failed (${resp.status}): ${text}`);
  }
  return text ? JSON.parse(text) : undefined;
}

async function waitFor(
  what,
  probe,
  { timeoutMs = 120000, intervalMs = 2000 } = {},
) {
  const deadline = Date.now() + timeoutMs;
  let last = "";
  while (Date.now() < deadline) {
    try {
      last = await probe();
      if (last === true) {
        return;
      }
    } catch (err) {
      last = err.cause?.code || err.message;
    }
    await sleep(intervalMs);
  }
  throw new Error(
    `Timed out after ${timeoutMs / 1000}s waiting for ${what}: ${last}`,
  );
}

function scopedSets(scope, build) {
  return Object.entries(build).flatMap(([key, value]) => [
    "--set",
    `${scope}.${key}=${value}`,
  ]);
}

async function createCluster() {
  const download = await $`go mod download -json ${GCK_MODULE}@${GCK_VERSION}`;
  const registry = `file://${JSON.parse(download.stdout).Dir}/registry`;
  const args = [
    "create",
    "--config",
    GCK_CONFIG,
    "--registry",
    registry,
    "--disable-analytics",
    APIM_UI ? "--disable-portal" : "--disable-ui",
    ...scopedSets("gravitee-io.apim.base", APIM_BUILD),
    ...(DBLESS ? [] : scopedSets("gravitee-io.am.base", AM_BUILD)),
    "--set",
    `licenseFile=${LICENSE_FILE}`,
  ];
  const existing =
    await $`docker ps -a --filter name=^gravitee-control-plane$ --format {{.Names}}`;
  if (existing.stdout.trim()) {
    throw new Error("cluster gravitee already exists: run make delete-cluster");
  }
  await $({ stdio: "inherit" })`${GCK} ${args}`;
}

async function checkUsers() {
  for (const user of ["api1", "application1"]) {
    await call(
      `GET environments as ${user}`,
      "GET",
      `${APIM_MAPI}/environments`,
      basic(user, user),
    );
  }
}

async function seedAM() {
  // On an empty database AM is ready before its sync service, every 5s, loads the inline provider
  // that holds admin: the login answers 401 until then.
  let token;
  await waitFor("the AM admin login", async () => {
    ({ access_token: token } = await call(
      "POST AM token",
      "POST",
      `${AM_MAPI}/auth/token`,
      basic("admin", "adminadmin"),
    ));
    return true;
  });
  const bearer = `Bearer ${token}`;
  const domains = `${AM_MAPI}/organizations/DEFAULT/environments/DEFAULT/domains`;

  const domain = await call("POST AM domain", "POST", domains, bearer, {
    name: DCR_DOMAIN,
    description: "DCR provider of the GKO integration tests",
    dataPlaneId: "default",
  });

  await call("PATCH AM domain", "PATCH", `${domains}/${domain.id}`, bearer, {
    enabled: true,
    oidc: {
      clientRegistrationSettings: {
        isDynamicClientRegistrationEnabled: true,
        isOpenDynamicClientRegistrationEnabled: false,
      },
    },
  });

  const app = await call(
    "POST AM application",
    "POST",
    `${domains}/${domain.id}/applications`,
    bearer,
    {
      name: DCR_CLIENT_ID,
      type: "SERVICE",
      clientId: DCR_CLIENT_ID,
      clientSecret: DCR_CLIENT_SECRET,
    },
  );

  // dcr_admin is a system scope of every domain. As a default scope it lands in the token although
  // APIM requests none, and /oidc/register requires it while open registration is off.
  await call(
    "PATCH AM application",
    "PATCH",
    `${domains}/${domain.id}/applications/${app.id}`,
    bearer,
    {
      settings: {
        oauth: { scopeSettings: [{ scope: "dcr_admin", defaultScope: true }] },
      },
    },
  );
}

// The AM gateway polls for changes every 5 seconds: wait for it to serve the domain and the client.
async function waitForAMGateway() {
  await waitFor(`the ${DCR_DOMAIN} domain on the AM gateway`, async () => {
    const resp = await fetch(
      `${AM_GATEWAY}/${DCR_DOMAIN}/oidc/.well-known/openid-configuration`,
    );
    return resp.status === 200 || `HTTP ${resp.status}`;
  });
  await waitFor(`a dcr_admin token for ${DCR_CLIENT_ID}`, async () => {
    const resp = await fetch(`${AM_GATEWAY}/${DCR_DOMAIN}/oauth/token`, {
      method: "POST",
      headers: {
        Authorization: basic(DCR_CLIENT_ID, DCR_CLIENT_SECRET),
        "Content-Type": "application/x-www-form-urlencoded",
      },
      body: "grant_type=client_credentials",
    });
    const text = await resp.text();
    if (resp.status !== 200) {
      return `HTTP ${resp.status}: ${text}`;
    }
    const scopes = (JSON.parse(text).scope || "").split(" ");
    return scopes.includes("dcr_admin") || `scope is "${scopes.join(" ")}"`;
  });
}

async function configureAPIM() {
  const admin = basic("admin", "admin");
  const env = `${APIM_MAPI}/environments/DEFAULT`;
  const settings = await fs.readJson(
    path.join(PROJECT_DIR, "hack", "gck", "apim-settings.json"),
  );

  await call("POST APIM settings", "POST", `${env}/settings`, admin, settings);
  await call(
    "POST APIM DCR provider",
    "POST",
    `${env}/configuration/applications/registration/providers`,
    admin,
    {
      name: "DCR",
      description: `AM of the integration cluster, domain ${DCR_DOMAIN}`,
      discovery_endpoint: DCR_DISCOVERY_ENDPOINT,
      initial_access_token_type: "CLIENT_CREDENTIALS",
      client_id: DCR_CLIENT_ID,
      client_secret: DCR_CLIENT_SECRET,
      renew_client_secret_support: false,
      trust_store: { type: "NONE" },
      key_store: { type: "NONE" },
    },
  );
}

function printEndpoints() {
  const lines = [
    `Gateway             http://localhost:30082`,
    `Gateway with mTLS   https://localhost:30084`,
  ];
  if (!DBLESS) {
    lines.push(
      `APIM Management API http://localhost:30083/management/organizations/DEFAULT`,
    );
    lines.push(`AM Management API   http://localhost:30093/management`);
    lines.push(`AM Gateway          http://localhost:30092`);
  }
  if (!DBLESS && APIM_UI) {
    lines.push(`APIM Console        http://localhost:30080`);
    lines.push(`AM Console          http://localhost:30090`);
  }
  LOG.magenta(`
    APIM ${APIM_BUILD.imageTag}${DBLESS ? " (DB-less)" : `, AM ${AM_BUILD.imageTag}`}

    ${lines.join("\n    ")}
`);
}

LOG.blue(`
  ☸ Creating the gravitee cluster with gck ${GCK_VERSION} (${path.relative(PROJECT_DIR, GCK_CONFIG)})
`);
// A missing licence only fails the OAuth application tests locally; in CI it fails the job before the cluster exists.
const licensed =
  (await fs.pathExists(LICENSE_FILE)) && (await fs.stat(LICENSE_FILE)).size > 0;
if (!DBLESS && !licensed && $.env.CI === "true") {
  throw new Error(
    `LICENSE_FILE ${LICENSE_FILE} is missing or empty: CI needs it to create the DCR provider of APIM`,
  );
}

await time(createCluster);

if (!DBLESS) {
  LOG.blue(`
  👤 Checking the APIM test users
`);
  await time(checkUsers);

  if (licensed) {
    LOG.blue(`
  🔑 Making AM the DCR provider of APIM
`);
    await time(seedAM);
    await time(waitForAMGateway);
    await time(configureAPIM);
  } else {
    LOG.yellow(`
  LICENSE_FILE ${LICENSE_FILE} is missing or empty: APIM has no DCR provider, the OAuth application tests will fail.
`);
  }
}

printEndpoints();
