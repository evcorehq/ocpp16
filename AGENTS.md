# AGENTS.md

This file is for people and coding agents who change `ocpp16`. It lists
the tools you need, the commands to run and the rules of the project.
[CONTRIBUTING.md](CONTRIBUTING.md) explains the pull request process.

## What this repository is

`ocpp16` is the Central System side of OCPP 1.6 (Edition 2) as an
embeddable Go library. It is the OCPP 1.6 engine of the evcore OCPP engine,
and any other project can use it on its own. It holds:

- The domain of OCPP 1.6 on the Central System side: what the Central System
  does for each operation of chapters 4 and 5, and the protocol state that a
  Charge Point reports.
- Its ports: the store, the Decider (business answers from the CSMS) and
  the events.
- An in-memory store.

It holds nothing else:

- The types of chapter 7 and their rules belong to
  [`ocpp16types`](https://github.com/evcorehq/ocpp16types).
- The messages of chapter 6 and the rules of their fields belong to
  [`ocpp16messages`](https://github.com/evcorehq/ocpp16messages).
- The JSON encoding (OCPP-J 1.6) belongs to
  [`ocpp16j`](https://github.com/evcorehq/ocpp16j).
- The rules of OCPP-J for a CALL (the pending CALL of each direction, its
  timeout, the order of messages) belong to
  [`ocppcore`](https://github.com/evcorehq/ocppcore).
- WebSocket connections belong to
  [`ocppj-ws`](https://github.com/evcorehq/ocppj-ws) and the gateway.
- Business answers, idTags, users, tariffs and billing belong to the CSMS.
- SQL, migrations and the PostgreSQL adapter of the store port belong to
  the core, [`evcorehq/ocpp`](https://github.com/evcorehq/ocpp), which owns
  the data model that every OCPP version shares (its ADR 0027).

Do not check a rule of chapter 6 or 7, or of OCPP-J, again here. Call the
library that owns it.

## Terminology

The code uses the words of OCPP 1.6. Reading the code should feel like
reading the spec.

| Spec term | Meaning |
| --- | --- |
| Charge Point | The station. "Charging Station" is the 2.x word: do not use it here |
| Central System | The CSMS side of the protocol, which this module implements |
| Connector | An outlet of a Charge Point; `connectorId` 0 is the Charge Point itself (section 3.8) |
| idTag | The identifier of a user or a card (section 3.9) |
| Transaction | The part of the charging process between StartTransaction and StopTransaction (section 3.6) |
| Operation | A message pair (Request and Response) of chapter 4 or 5 |
| Feature Profile | A group of operations (section 3.3): Core, Firmware Management, Local Auth List Management, Reservation, Smart Charging, Remote Trigger |

## Prerequisites

- Go 1.26 or later (the minimum in `go.mod`).
- `make` and `git`.
- For `make lint`: [golangci-lint](https://golangci-lint.run/) v2.15.0, the
  version CI pins. It runs staticcheck, so staticcheck needs no install of
  its own.
- For `make lint-md`: [Node.js](https://nodejs.org/), for `npx`. The target
  runs markdownlint-cli at the version that CI pins.
- For `make format`: [gci](https://github.com/daixiang0/gci),
  [gofumpt](https://github.com/mvdan/gofumpt),
  [golines](https://github.com/segmentio/golines) and
  [ripgrep](https://github.com/BurntSushi/ripgrep) (`rg`).
- For `make test-integration`, `make test-coverage` and `make check`:
  Docker. The integration tests start PostgreSQL 16 in a container with
  Testcontainers ([docs/testing.md](docs/testing.md) section 5). Without
  Docker, a plain `go test ./...` skips them. This repository has no
  integration test.

`make api-diff` and `make release-check` download their tools with `go run`.

## Commands

The `Makefile` is the same in every Go repository of the engine.

| Command | What it does |
| --- | --- |
| `make build` | Compile every package, and every command under `./cmd` into `bin/` |
| `make test` | Coverage run of every level, then the fuzzers |
| `make check` | Lint, unit, functional and integration tests, and build: what CI checks |
| `make test-unit` | Unit tests only (`*_test.go`, `-tags=unit`) |
| `make test-functional` | Functional tests only (`*_functional_test.go`, `-tags=functional`) |
| `make test-integration` | Integration tests only (`*_integration_test.go`, `-tags=integration`), on PostgreSQL 16 in Docker |
| `make test-race` | Every level with the race detector |
| `make test-coverage` | Every level under `-race`, each package held to its floor (70%, `cmd/*` 50%) |
| `make test-coverage-html` | The coverage report, in `reports/coverage.html` |
| `make test-example` | The `Example` functions |
| `make test-fuzz` | Each fuzz target for `FUZZ_TIME` (default `100000x`, inputs), if any |
| `make test-bench` | Benchmarks, saved to `reports/bench.txt`, if any |
| `make test-scripts` | The bats tests of the shell scripts (`scripts/*.bats`). Needs bats 1.13.0 |
| `make lint` | golangci-lint, go vet (also with `GOARCH=386`) and the test-levels check. It fails on any finding |
| `make lint-levels` | The test-levels check alone (docs/testing.md section 4) |
| `make lint-md` | markdownlint on every Markdown file. It fails on any finding |
| `make readmes` | Write the README of each package inside the module from its Go comments and examples |
| `make lint-readmes` | Check that those READMEs are up to date |
| `make format` | Format the code |
| `make api-diff` | Exported API changes compared with `origin/main` |
| `make release-check` | Exported API changes since the latest release, and the suggested next version |

## Rules

- **Stable rules are locked.** The check "Engine / Strictness" runs the rules of
  the OCPP spec in `strict/` of `ocpp-conformance` against the engine with this
  change. When a rule fails, correct the code. Never edit, skip or delete a
  stable rule, never change `strict/stable.lock`, and never run
  `scripts/strict.sh sign` or `remove`. If the rule looks wrong, stop and show
  the maintainer the text of the spec
  ([strict.md](https://github.com/evcorehq/ocpp-conformance/blob/main/docs/strict.md)).
- **Spec first.** Every OCPP rule cites its section, table, requirement id
  or errata item. When the code and the spec differ, the spec wins. The spec
  source is the repository `aasanchez/ocpp.md` (`OCPP16.md`, `OCPP201.md`,
  `OCPP21.md`).
- **Tie-breaker.** When the spec is not conclusive, follow EVerest
  (libocpp) and cite it. Where the spec leaves a choice to the Central
  System, do what CitrineOS does.
- **Bounded context.** Share no model with OCPP 2.0.1 or 2.1.
- **Pure OCPP.** Store only what OCPP needs: Charge Points, their
  credentials and the protocol state they report. Never store an
  authorization list: whether an idTag may charge is a business answer of
  the CSMS, given through the Decider port.
- **Standard library first.** An outside module comes in only when the plan
  lists it. Add it to `depguard` in `golangci.yml` and to the "Dependencies"
  table of the README, with its reason. Logging is `log/slog`. Tests use
  `testing` only, plus `testdb` for integration tests: no testify.
- **One way imports.** Pieces import from the low pieces up to the two
  programs. No piece imports `ocpp-gateway` or `evcorehq/ocpp`.
- **Domain code is pure.** Domain packages import only the OCPP primitive
  libraries. They know no SQL, no gRPC, no queue and no websocket. Stores,
  queues and APIs are ports, with adapters in their own sub-packages.
- **Report, do not decide.** A library returns errors. It never panics, logs
  or exits. Only a `main` package under `./cmd` logs and exits.
- **Minimal API.** Export only what a caller needs. Weigh every new exported
  name.
- **Tests follow [docs/testing.md](docs/testing.md).** Each test file has
  one level (unit, functional, integration), set by its name and build
  constraint; a change adds the tests its section 3 asks for.
- **Definition of done.** A change updates the tests, examples, godoc,
  `doc.go`, README and a line under `Unreleased` in `CHANGELOG.md`, in the
  same pull request.
- **Package READMEs.** `make readmes` writes the README of every package
  below the module root. Change the package comment or the example, not the
  README.
- **Open points.** When the plan leaves a point open that changes an API,
  stored data or a certification result, write your reading as "Proposal"
  in the ADR or pull request. Do not settle it alone.
- **Generated code.** Files from buf are generated: change the `.proto`
  source and generate them again. Do not edit them by hand. golangci-lint
  skips them. This module holds no SQL (see above).
- **Branches** follow [Conventional Branch](https://conventionalbranch.org/):
  `feature/`, `bugfix/`, `hotfix/`, `release/` or `chore/`, then a short
  description in lower case with hyphens.
- **Commits** follow [Conventional Commits](https://www.conventionalcommits.org/).
  Mark a breaking change with `type!:` or a `BREAKING CHANGE:` footer.
- **No AI attribution** in commits, pull requests, issues, reviews or code
  comments.
- **Plain language** (ISO 24495-1) in docs, godoc and error text: lead with
  the point, short sentences, active voice.
