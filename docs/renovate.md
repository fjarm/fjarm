# Renovate

This document describes how self-hosted [Renovate](https://docs.renovatebot.com/) is configured to manage automated
dependency updates across Fjarm.

## Architecture Overview

Renovate runs weekly every Thursday at `09:00 UTC` via [renovate.yaml](../.github/workflows/renovate.yaml) using two
pure JSON configuration files:

* [renovate-config.json](../.github/renovate-config.json) (`renovate-global-schema.json`): Self-hosted runner admin
  configuration controlling execution boundaries (`allowedUnsafeExecutions` for `bazelModDeps` and `gradleWrapper`,
  anchored `allowedCommands` for `bazel mod (deps|tidy)` and `bazel run //:gazelle`) and isolated cache directories.
* [renovate.json](../.github/renovate.json) (`renovate-schema.json`): Repository dependency rules covering GitHub
  Actions (`ci(deps)`), Go (`go.mod` / `go.sum` synced with `MODULE.bazel`, `MODULE.bazel.lock`, and Gazelle), Gradle
  wrapper (`./gradlew`), Kotlin/Android ([libs.versions.toml](../gradle/libs.versions.toml) groups), Bazel version
  ([.bazelversion](../.bazelversion)), and [MODULE.bazel](../MODULE.bazel) (`bazel_dep` and `oci.pull` image digests).

Both JSON files declare official `"$schema"` URLs so VS Code validates them automatically in the **Problems** panel.

### JDK 21 LTS Pinning

Automated `java-jdk` updates in `.github/workflows/*.yaml` (`actions/setup-java`) are intentionally disabled in
[renovate.json](../.github/renovate.json) so CI stays pinned to **JDK 21 LTS**. This keeps CI in sync with
[SdkConfig.kt](../build-logic/convention/src/main/kotlin/SdkConfig.kt) (`jDKVersion = 21`,
`JavaVersion.VERSION_21`) and [KotlinConfig.kt](../build-logic/convention/src/main/kotlin/KotlinConfig.kt)
(`jvmToolchain(21)` without a toolchain auto-download resolver in [settings.gradle.kts](../settings.gradle.kts)),
Android's D8/R8/ART Java 21 bytecode target limit, and Android Studio's stable bundled JetBrains Runtime (JBR). See
[android.md](./android.md#jdk-version-pinning) for additional details. Revisit this rule when Android Studio's stable
bundled JBR and AGP move to a newer LTS JDK.

## GitHub App Setup & Secrets

Because GitHub's default `GITHUB_TOKEN` cannot hold `workflows: write` permissions and suppresses `on: pull_request` CI
checks on automated PRs, [renovate.yaml](../.github/workflows/renovate.yaml) mints short-lived (1-hour, auto-revoked)
installation tokens via `actions/create-github-app-token`.

1. Register a private GitHub App owned by the organization/account with **no webhook** required and the following
   minimum **Repository permissions**:
   * **Contents**: Read and write
   * **Pull requests**: Read and write
   * **Issues**: Read and write (for Renovate's Dependency Dashboard)
   * **Workflows**: Read and write (for `.github/workflows/*.yaml` updates)
   * **Dependabot alerts**: Read-only (for `vulnerabilityAlerts` CVE patching)
   * **Checks**: Read-only
   * **Commit statuses**: Read-only
   * **Metadata**: Read-only
2. Install the GitHub App exclusively on `fjarm/fjarm`.
3. Configure two repository Actions secrets under **Settings → Secrets and variables → Actions**:
   * `RENOVATE_APP_CLIENT_ID`: The GitHub App Client ID.
   * `RENOVATE_PRIVATE_KEY`: The generated `.pem` private key contents.

## Security & Credential-Free Caching

* **Schedule-only trigger**: [renovate.yaml](../.github/workflows/renovate.yaml) triggers strictly on `schedule` from
  `refs/heads/main` (`workflow_dispatch` and PR triggers are intentionally omitted).
* **Least-privilege workspace**: `GITHUB_TOKEN` is restricted to `contents: read`, `actions/checkout` sets
  `persist-credentials: false`, and Renovate runs unprivileged as UID `12021`.
* **Cache isolation**: Repository clones live in `/tmp/renovate/repos` and are **never** cached. `actions/cache` only
  persists `/tmp/renovate/cache/{renovate,containerbase,bazelisk,bazel-repo,bazel-disk}` after deleting any stray
  credential-like files and asserting that neither the installation token nor `x-access-token` headers exist in the
  cache directory.

## GitHub Dependency Graph & 2-Week Side-by-Side Verification (`2026-12-02` – `2026-12-16`)

### 2-Week Burn-In Window

[dependabot.yaml](../.github/dependabot.yaml) remains active alongside Renovate until `2026-12-16` (covering two
Thursday runs) so `dependabot/*` and `renovate/*` PRs can be compared side-by-side to verify Renovate's grouping,
lockfile updates, and CI behavior.

### Post-Verification Cleanup (After `2026-12-16`)

Once Renovate is verified:

1. Delete [dependabot.yaml](../.github/dependabot.yaml).
2. Under **Settings → Advanced Security** (or **Code security**):
   * **Disable** *Dependabot security updates* (so Dependabot stops opening competing CVE PRs).
   * **Keep Enabled** *Dependency graph*, *Automatic dependency submission* (`dependabot/update-graph`), and
     *Dependabot alerts* so GitHub continues mapping transitive dependencies and feeding CVE advisories into Renovate's
     `vulnerabilityAlerts`.

## References and Links

* [Renovate documentation](https://docs.renovatebot.com/)
* [Renovate configuration options](https://docs.renovatebot.com/configuration-options/)
* [Renovate self-hosted configuration](https://docs.renovatebot.com/self-hosted-configuration/)
