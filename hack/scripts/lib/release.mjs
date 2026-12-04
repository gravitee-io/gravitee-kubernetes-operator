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

import { Version } from "./version.mjs";

// The most patch versions one release brings along. A larger gap is more likely
// a typo in the version (4.14.30 for 4.14.3) than versions APIM went through.
export const MAX_CATCH_UP = 5;

/**
 * Returns the patch versions of the target's minor that were skipped since its
 * last release, in ascending order. They are released before the target, without
 * notification, so that GKO keeps a version for every APIM version.
 *
 * @param {string} target the version being released, e.g. 4.14.3
 * @param {string[]} releasedTags tag names of the repository, e.g. ["4.14.0", "4.13.11"]
 * @returns {Version[]} the skipped versions, e.g. [4.14.1, 4.14.2]
 * @throws {Error} when the target cannot be released after the last release of its minor
 */
export function catchUpVersions(target, releasedTags) {
  const version = new Version(target);
  if (version.isPreRelease()) {
    return [];
  }

  const minor = version.minor();
  const releasedPatches = releasedTags
    .filter((tag) => isReleaseOf(minor, tag))
    .map((tag) => new Version(tag).patchDigit);
  const last = Math.max(-1, ...releasedPatches);

  if (version.patchDigit <= last) {
    throw new Error(
      `version must be newer than ${minor}.${last}, the last ${minor} release, got ${target}`,
    );
  }

  if (version.isNotPatch()) {
    return [];
  }

  if (last < 0) {
    throw new Error(`${target} cannot be released before ${minor}.0`);
  }

  const skipped = [];
  for (let patch = last + 1; patch < version.patchDigit; patch++) {
    skipped.push(new Version(`${minor}.${patch}`));
  }

  if (skipped.length > MAX_CATCH_UP) {
    throw new Error(
      `${target} skips ${skipped.length} versions since ${minor}.${last} ` +
        `(${skipped[0]} to ${skipped.at(-1)}), more than ${MAX_CATCH_UP}`,
    );
  }

  return skipped;
}

function isReleaseOf(minor, tag) {
  const escapedMinor = minor.replaceAll(".", "\\.");
  return new RegExp(`^${escapedMinor}\\.\\d+$`).test(tag);
}
