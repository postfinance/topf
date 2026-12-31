# Contributing to TOPF

## Philosophy

TOPF automates what you'd otherwise do manually with `talosctl` — with health
checks, diffs, safety prompts, and a declarative config model on top.
TOPF aims to remain minimal. We don't re-implement features for which TOPF
brings no value over `talosctl` (e.g. `talosctl upgrade-k8s`); discuss any new
feature in an issue before starting to implement it. Flags mirror their
`talosctl` counterparts (name, meaning, defaults) as closely as possible.

## Development

```sh
task lint    # go vet + golangci-lint (strict)
task test    # go test -v -race ./...
task docs    # serve the documentation locally (first: task docs:install)
```

Requires the Go version from `go.mod`, [Task](https://taskfile.dev/), and `sops`/`age`/`vals` for secrets tests.

### Integration tests

`internal/integration` runs against a live Talos cluster, behind the
`integration` build tag (set in `.vscode/settings.json`; in GoLand under
Settings → Go → Build Tags; elsewhere `export GOFLAGS=-tags=integration`).

```sh
task e2e:cluster                  # local QEMU cluster (talosctl, QEMU, /dev/kvm on Linux)
task e2e                          # all tests
task e2e -- -run '^TestUpgrade$'  # single test
task e2e:destroy                  # uses sudo
```

For another cluster, boot three nodes from the ISO in `test/e2e/cluster.yaml`
and put what differs from `test/e2e/topf.yaml` (IPs, `clusterEndpoint`,
`platform`, …) in the gitignored `test/e2e/topf.local.yaml`. Top-level keys
replace the base ones; nodes are merged by `host`.

All tests share the cluster and two Talos versions: the current one (go.mod)
and the previous minor, which the nodes boot from the ISO. Each test declares
the state it needs (e.g. running on the previous minor) and first brings the
cluster there through topf itself (install, upgrade, or wipe), reverting
config left over by earlier tests. So any test can run alone, and the cluster
can be reused across runs. Tests run in source order to keep a full run cheap:
read-only tests first, then config changes, then lifecycle steps.

CI creates the cluster with the same `task e2e:cluster`
(`.github/workflows/e2e.yml`) and caches the ISO.

## Dependencies

Dependabot updates the Go modules, the GitHub Actions and the docs packages.
Other pinned versions are marked with `bump manually`. Check them before a release:

```sh
git grep 'bump manually' .github docs
```

To add or remove a docs package, edit `docs/requirements.in` and run
`pip-compile --strip-extras docs/requirements.in` (from
[pip-tools](https://pip-tools.readthedocs.io/)).

## Pull requests

Pull requests against this repo must allow maintainers to push to your branch.
On GitHub this is the "Allow edits by maintainers" option, which is only
available when your PR is based on a branch other than your fork's main (e.g.
feat/my-feature).

## Conventions

- Conventional commits (`feat:`, `fix:`, `docs:`, …); changelog is generated from them.
- Every `.go` file starts with:

  ```go
  // Copyright 2026 PostFinance AG
  // SPDX-License-Identifier: MIT
  ```
