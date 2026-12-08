# Contributing to go-sdk

Thank you for your interest in contributing. This repository holds
`github.com/runpod/go-sdk/v2`, the Go client for the
[Runpod REST v2 API](https://api.runpod.io/v2/docs).

## Reporting bugs and suggesting enhancements

Check the [open issues](https://github.com/runpod/go-sdk/issues) first, and open a new one if nothing
matches. The issue forms ask for the module version and your Go version, which is what makes a report
reproducible. Security vulnerabilities go to security@runpod.io instead, see [SECURITY.md](SECURITY.md).

## Development setup

Go 1.25 or newer, Python 3.12 with PyYAML for the spec patch layer, and
[Task](https://taskfile.dev) as the command runner.

```bash
git clone https://github.com/<your-username>/go-sdk.git
cd go-sdk
task build
```

The v2 SDK is two modules: the SDK at the root and the code generator in `generator/`, kept
separate so `oapi-codegen` stays out of what consumers compile. Most tasks run over both. The tree
carries further modules of its own (`pkg/sdk`, the Pulumi provider under `pkg/pulumi-runpod-native/`
and `example/sdk`); they are not part of the v2 SDK and nothing below applies to them.

## Making changes

1. Fork the repository and create a branch from `main`.
2. Make your changes, with tests covering them.
3. Run the gate:

   ```bash
   task all   # spec patch layer, regenerate, build, vet, offline tests, lint
   ```

   Individual tasks are `task build`, `task vet`, `task lint`, `task test-offline` and
   `task spec-test`; `task --list` shows them all.

4. Open a pull request against `main`, describing what changed and what breaks. CI runs golangci-lint
   on both modules, the unit tests with `-race` on Go 1.25.0 and current stable, a tidy check, the
   spec tests, the codegen reproducibility check, and govulncheck.

[CHANGELOG.md](CHANGELOG.md) is written by hand at release time, section per release, so a pull
request does not add one. The maintainers cut the release; see the Releasing section of
[README.md](README.md) for what that involves.

## Generated code

`lib/` is generated from `spec/openapi.yaml`, one package per spec tag. Never hand-edit it: CI
regenerates and fails on any diff.

```bash
task spec-pull   # fetch the production spec and run the patch layer over it
task generate    # regenerate lib/ from the vendored spec
```

Spec corrections belong in the reviewed patch layer, `scripts/fix_spec.py`, which `task spec-test`
checks offline. Hand-written code lives in the root package, `transport/` and `legacy/`, plus
`generator/` and `scripts/`; the README's Repo layout names each one.

## Testing

Unit tests are offline: they drive the generated clients against an `httptest` server and need no
credentials. The live smoke test in `runpod_live_test.go` runs only when `RUNPOD_API_KEY` is set (put
it in `.env`, see `.env.example`); it issues one read-only `GET /v2/catalog/gpus` and creates nothing.
`task test-offline` skips it even when a key is configured. CI runs `go test -race ./...`, where the
live test skips itself because no key is set.

The `libtest/` tables pin what each generated operation sends and returns; the README's "Behaviour
tests of the generated client" subsection explains the rows and how to add one. A regeneration pull
request must update the matching rows and explain in its description anything that changes for
callers.

## Code style

`gofmt`, plus the linter set in `.golangci.yaml` that the Runpod Go repositories share. `task lint`
runs the pinned version, so local findings and CI findings match.

## Getting help

Ask in the [issue tracker](https://github.com/runpod/go-sdk/issues) or on the
[Runpod Discord](https://discord.gg/pJ3P2DbUUq). Thank you for contributing.
