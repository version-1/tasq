# Deployment Flow

Japanese counterpart: [deployment.ja.md](deployment.ja.md).

Tasq deploys release artifacts by pushing version tags. The local operator creates a tag with `make prerelease` or `make release`, GitHub Actions runs the Release workflow for `v*` tags, and GoReleaser publishes the GitHub Release artifacts.

## Flow Overview

1. The operator runs a release Make target from a clean working tree.
2. `Makefile` delegates tag validation and creation to `scripts/release.sh`.
3. The script creates a local Git tag and pushes it to `origin`.
4. `.github/workflows/release.yml` runs on pushed tags matching `v*`.
5. The workflow builds the Web frontend, runs Go tests, and then runs GoReleaser.
6. GoReleaser builds `tq` plus the managed service executables, packages them into archives, checksums them, and creates or updates the GitHub Release.

Release artifacts use an empty `TQ_BUILD_PROFILE`. The workflow defines the
variable explicitly because GoReleaser requires every environment variable
referenced by its templates to exist, even when the intended value is empty.

## Prerelease

Use prereleases for validation builds that should not be treated as formal stable releases.

```sh
make prerelease
make prerelease version=v0.3.0
```

The prerelease target:

- requires a clean working tree;
- accepts an optional `version` value in `vX.Y.Z` format to use as the prerelease base;
- rejects suffixed or invalid `version` values;
- when `version` is omitted, finds the latest reachable formal SemVer tag such as `v0.1.0`;
- when `version` is omitted and no formal tag exists, falls back to `v0.0.0`;
- creates a tag in the form `v0.3.0-dev.YYYYMMDDTHHmm.<short-sha>`;
- pushes the tag to `origin`.

GoReleaser has `release.prerelease: auto`, so tags with a SemVer prerelease segment such as `-dev...` become GitHub prereleases.

## Formal Release

Use formal releases for stable versions that should be presented as normal GitHub Releases.

```sh
make release version=v0.1.1
```

The release target:

- requires `version` to be set;
- accepts only `vX.Y.Z` tags with no prerelease suffix;
- requires the current branch to be `main`;
- fetches the tip of `main` from `origin` and requires `HEAD` to match it;
- requires a clean working tree;
- rejects an already existing tag;
- creates and pushes the tag to `origin`.

The Release workflow verifies that a formal tag points to a commit in the history of `main`. This allows the workflow to run if `main` advances after the tag is pushed.

`make deploy-tq-dev` uses the local `develop` worktree to deploy `tqdev` and checks the branch before stopping services. `make build-tq-dev` also supports local testing on topic branches.

## Configuration

The Makefile exposes these release variables:

| Variable | Default | Purpose |
|---|---|---|
| `RELEASE_BRANCH` | `main` | Branch required for formal releases. |
| `RELEASE_REMOTE` | `origin` | Remote that receives release tags. |

Override them only when validating release behavior outside the normal repository flow.

## Release Artifacts

Each platform archive contains `tq`, `issue-tracker`, `orchestrator`, `agent`, and `web`. The `web`
binary embeds `cmd/web/frontend/apps/issue-tracker/dist`, so the Release workflow must run the frontend production
build before GoReleaser.

`make install-tq` and `make install-tq-prerelease` both delegate to `scripts/install.sh`. They install `tq` using
`TQ_INSTALL_NAME` into the public install directory, and install the fixed-name service executables under
`$TQ_HOME/system/bin`. The Make targets use `gh` to preserve authenticated downloads, while the standalone installer
uses curl by default. `tq service start` only starts the four service executables from that managed directory; it does
not search sibling binaries, `PATH`, or the source tree.

After installation, the running updater still contains the previous release's migrations. It invokes the installed `~/.local/bin/tq` directly for `migrate`, `migrate orchestrator`, `migrate agent` and finally `service start`. Each command inherits the same `TQ_HOME`. The updater forwards `-y` to service startup when requested. A failed migration stops the sequence and leaves services stopped.

`tq update` selects the latest formal release by default. Use `--tag` to select a compatible release or prerelease containing all four services.

## Failure Handling

If validation fails before the tag is created, fix the reported issue and rerun the same command.

If the local tag is created but the push fails, inspect the tag first:

```sh
git show <tag>
git push origin <tag>
```

If the wrong tag was created locally and was not pushed, delete only that local tag:

```sh
git tag -d <tag>
```

If the wrong tag was already pushed, do not delete or rewrite it without coordinating with repository maintainers. A pushed tag may already have triggered GitHub Actions and created release artifacts.

## Verification Before Handoff

For release-flow changes, verify the non-destructive paths first:

```sh
sh -n scripts/release.sh
make help
make release
make release version=0.1.1
make release version=v0.1.1-beta
make prerelease version=0.3.0
make prerelease version=v0.3.0-dev.20260608T0000.abc1234
make -n prerelease
make -n prerelease version=v0.3.0
make -n release version=v0.1.1
```

Run real `make prerelease` or `make release version=...` only when intentionally creating and pushing a release tag.
