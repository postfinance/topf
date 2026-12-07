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
```

Requires Go 1.26+, [Task](https://taskfile.dev/), and `sops`/`age`/`vals` for secrets tests.

### Integration tests

The integration tests in `internal/integration` are gated behind the
`integration` build tag and run against a live Talos cluster. When developing
them, export:

```sh
export GOFLAGS="-tags=integration"
```

so your editor and plain `go build`/`go test` invocations include the
tagged files without having to remember `-tags integration` on every command.
VS Code picks the tag up from `.vscode/settings.json`.

Against a local QEMU cluster (requires `/dev/kvm`, `talosctl` and
`qemu-system-x86_64`; the cluster boots in maintenance mode):

```sh
task e2e:cluster                  # create the cluster
task e2e                          # run all tests
task e2e -- -run '^TestUpgrade$'  # run a single test
task e2e:destroy                  # tear the cluster down
```

The tests need no flags: they read `test/e2e/topf.yaml` (fixed node IPs) and
`test/e2e/cluster.yaml`, so plain `go test -tags integration
./internal/integration -run '^TestUpgrade$'` or your editor's test runner work
too.

All tests share the one cluster and two Talos versions: the current one
(go.mod) and the latest patch of the previous minor, which the nodes boot from
the ISO (`test/e2e/cluster.yaml`). The minor upgrade between them is tested;
everything else runs on the current version. Each test declares the state it
needs (stage and version, e.g. running on the previous minor) and first drives
the cluster there through topf itself (install, upgrade, or a wipe back to the
ISO boot), reverting config left over by earlier tests. So any test can run
alone, and the cluster can be reused across runs. The test order keeps a full
run cheap: read-only tests first, then config changes, then lifecycle steps.
Put new read-only tests with the others: they cost only their own runtime.

CI runs the same suite against an equivalent cluster provisioned by
[talosctl-cluster-action](https://github.com/home-operations/talosctl-cluster-action)
(see `.github/workflows/e2e.yml`); `task e2e:cluster` issues the same
`talosctl cluster create dev` invocation the action does.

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
