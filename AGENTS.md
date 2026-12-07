# AGENTS.md — Lair binaries

This repo produces GitHub Release assets (PHP, FrankenPHP, services) and signed channel manifests
that Lair downloads and verifies. It is shell scripts plus one Go CLI, not a service with a local
dev server. README.md documents packages and workflows; keep this file to what is easy to miss.

## Layout and sources of truth

- `versions.json` — pins: release lines, per-platform `how`/`build`, upstream `env`, channel timers,
  manifest expiry. Adding a line = another entry; rebuilding a published version = bump that
  platform's `build` (published assets are never replaced).
- `channels.json` — committed human decisions (`baseline`, `approved`, `hold`, `yank`) keyed by
  `<package>-<version>-build<N>-<platform>`; audit history, not generated output.
- `tools/lairrel/` — Go CLI `plan`, `manifest`, `decide`, `check`, `verify`, `keygen`; command help
  and release-asset naming are in the header comment of `main.go`.
- `packages/<name>/{mirror.sh,source.sh,<platform>/build.sh}` — mirror/build scripts.
  `scripts/lib.sh` holds `fetch`, `check_sha256`/`check_md5`, `pack`, upstream lookups;
  `scripts/smoke-*` validate artifacts, `verify-{linux,macos}.sh` check linkage/deployment targets,
  `publish.sh` uploads. Workflows are documented in README.md but absent from this checkout —
  don't waste time looking for `.github/`.

## Commands

`go -C tools/lairrel` runs with cwd `tools/lairrel`, so config/script paths need `../../`.
Commands that list releases need `-repo <owner>/<repo>` or `$GITHUB_REPOSITORY` apuntando al
repositorio real; set `GITHUB_TOKEN` to avoid API rate limits.

- `go -C tools/lairrel test ./...` — unit tests, offline and fast (verified).
- `go -C tools/lairrel run . plan -versions ../../versions.json -repo "$GITHUB_REPOSITORY" -php "$PHP" -packages "$PACKAGES"` — `-php`/`-packages` are comma-separated; empty means all.
- `go -C tools/lairrel run . manifest -versions ../../versions.json -channels ../../channels.json -repo "$GITHUB_REPOSITORY" -dry-run` — prints each build's channel and why; still queries GitHub, but needs no signing key.
- `go -C tools/lairrel run . verify -pub ../../manifest.pub -channel stable ../../manifest.json ../../manifest.json.sig` — checks signature, channel and expiry. It prints the serial but does not check it; that check is Lair-side, despite README.
- `go -C tools/lairrel run . check -versions ../../versions.json -php-build ../../packages/php/macos/build.sh -out /tmp/findings.json` — weekly upstream findings; report-only.
- `bash -n <script>` and `jq empty versions.json channels.json` — quick sanity checks.
- `bash scripts/smoke-php.sh <dir> <static-exts> <shared-exts>`; `REQUIRE_SHARED=1` also fails on shared extensions. Other `scripts/smoke-*` take their own args — read each header comment.
- To test a build without publishing, run a build workflow by hand (`publish: false` default); see README.md for the workflow list.

## Rules that are easy to get wrong

- Pin every upstream artifact to a version and a vendor-published checksum/signature; never switch
  to unverified "latest". Keep those checks and the smoke tests when editing package scripts.
- Archive format is fixed: `.tar.gz` on macOS/Linux, `.zip` on Windows (`scripts/lib.sh` `pack`).
  Built packages carry `lair-package.json` and `LICENSES/`; copyleft packages publish source on
  the release (`publish_source` in `versions.json`).
- Channel outcomes are computed from releases, the clock and `channels.json` — don't hand-edit
  manifests, assets or `channels.json` to force one. Patches: beta immediately, stable after
  48 h. New lines/rebuilds: experimental, beta on approval, stable 48 h later (beta after 7 days
  unapproved, stable only on approval). Pre-releases: beta, never stable. `hold`/`yank` need a
  reason; use `lairrel decide` or Promote so audit history stays valid.
- Never commit build output; build workspaces are gitignored upstream (`.builder/`, `spc-work/`,
  `valkey-work/`, `out/`).
- PRs target `main` and must reference an issue approved by a maintainer (`help wanted` or
  assigned to you) in this repo or `lair-php/lair`; `pr-gate.yml` closes others automatically.
  See CONTRIBUTING.md.

## Safety and handoff

- Never run publish or promotion locally to "test" them: Release/Promote use `release`-environment
  secrets (`MANIFEST_SIGNING_KEY`, `PROMOTE_DEPLOY_KEY`), Promote commits to `main` as the runner,
  and manual Release/build/mirror are role-gated.
- `manifest.pub` ships inside Lair. Replacing the signing key means `keygen`, committing the new
  public key and shipping it in Lair — not just rotating a CI secret.
- Before handoff run the relevant command above: `go -C tools/lairrel test ./...` for Go changes, `bash -n` plus a
  smoke/verify script for scripts that change artifacts, `jq empty` + `manifest -dry-run` + `plan`
  for config. Then read the full diff — every pin, checksum source and channel decision must be
  intentional.
