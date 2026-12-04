---
name: release
description: Release exactly one GKO version end-to-end, with the patch versions of its minor skipped since the last release (released first by the same run, not notified) - Jira Done/no-open-PR gate over all of them, GitHub Trigger Release (dry-run off, latest only if asked), wait until the GitHub tag and gravitee-platform-docs changelog PR exist (patch versions only, a new minor x.y.0 gets none; CircleCI canceled after those steps is still success), mark each of those Jira versions released, and create the next patch with no dates. On success tell the user only that it worked plus the docs PR URL. Use when asked to release one GKO version, trigger a GKO release, run Trigger Release, or close a GKO Jira version after CI. Never dispatch the skipped versions yourself.
user-invocable: true
---

# release

The steps for this skill live in `.agent/skills/release.md`, relative to the repository
root. Read that file now and follow it; this wrapper carries no instructions of its own.

@.agent/skills/release.md
