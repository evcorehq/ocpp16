# AGENTS.md

This file is for people and coding agents who change `ocpp16`. It lists the
tools you need, the commands to run and the rules of the project.
[CONTRIBUTING.md](CONTRIBUTING.md) explains the pull request process.

## What this module is

`ocpp16` is the Central System side of OCPP 1.6 (Edition 2) as an embeddable
Go library. It is the OCPP 1.6 engine of the evcore OCPP engine, and any
other project can use it on its own. It holds:

- The domain of OCPP 1.6 on the Central System side: what the Central System
  does for each operation of chapters 4 and 5, and the protocol state that a
  Charge Point reports.
- Its ports: the store, the Decider (business answers from the CSMS) and
  the events.
- An in-memory store.
- Sub-packages that an embedder imports only when it needs them: the gRPC
  servers of the OCPP 1.6 APIs and the PostgreSQL adapter.

It holds nothing else:

- The types of chapter 7 and their rules belong to
  [`ocpp16types`](https://github.com/evcorehq/ocpp16types).
- The messages of chapter 6 and the rules of their fields belong to
  [`ocpp16messages`](https://github.com/evcorehq/ocpp16messages).
- The JSON encoding (OCPP-J 1.6) belongs to
  [`ocpp16j`](https://github.com/evcorehq/ocpp16j).
- The session mechanics of OCPP-J (the pending CALL of each direction, its
  timeout, the order of messages) belong to
  [`ocppcore`](https://github.com/evcorehq/ocppcore).
- WebSocket connections belong to
  [`ocppj-ws`](https://github.com/evcorehq/ocppj-ws) and the gateway.
- Business answers, idTags, users, tariffs and billing belong to the CSMS.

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
  version CI pins.
- For `make lint-md`: [Node.js](https://nodejs.org/), for `npx`.
- For `make format`: [gci](https://github.com/daixiang0/gci),
  [gofumpt](https://github.com/mvdan/gofumpt),
  [golines](https://github.com/segmentio/golines) and
  [ripgrep](https://github.com/BurntSushi/ripgrep) (`rg`).

## Commands

| Command | What it does |
| --- | --- |
| `make test` | Unit tests with coverage (target: 100% of real code) |
| `make test-example` | The `Example` functions |
| `make test-race` | All tests with the race detector (build tag `race`) |
| `make test-all` | Lint and every test suite, as before a release |
| `make lint` | golangci-lint and go vet, with the race build tag; go vet also with `GOARCH=386`. It fails on any finding |
| `make lint-md` | markdownlint on every Markdown file. It fails on any finding |
| `make format` | Format the code |
| `make api-diff` | Exported API changes compared with `origin/main` |
| `make release-check` | Exported API changes since the latest release, and the suggested next version |

## Rules

- **Spec first.** Every behaviour cites its OCPP 1.6 section. When the code
  and the spec differ, the spec wins. The spec source is `OCPP16.md` in
  [aasanchez/ocpp.md](https://github.com/aasanchez/ocpp.md).
- **Tie-breaker.** When the spec is not conclusive, follow EVerest (libocpp)
  and cite it. Where the spec leaves a choice to the Central System, do
  what CitrineOS does.
- **Bounded context.** Share no model with OCPP 2.0.1 or 2.1.
- **Domain purity.** Domain packages import only the standard library and
  the primitive libraries. SQL, gRPC and queues live in adapter
  sub-packages.
- **Pure OCPP.** Store only what OCPP needs: Charge Points, their
  credentials and the protocol state they report. Never store idTags.
- **Standard library first.** A new dependency needs a reason, listed in
  the README.
- **Report, do not decide.** Functions return errors. The module never
  panics, logs or exits. Business answers come from the Decider.
- **Minimal API.** Export only what the spec needs.
- **Tests.** Use the `testing` package only. Public API tests use
  `package <name>_test`.
- **Definition of done.** A change updates the tests, examples, godoc,
  doc.go, README and a line under `Unreleased` in CHANGELOG.md, in the
  same pull request.
- **Branches** follow [Conventional Branch](https://conventionalbranch.org/):
  `feature/`, `bugfix/`, `hotfix/`, `release/` or `chore/`, then a short
  description in lower case with hyphens.
- **No AI attribution** in commits, pull requests, issues, reviews or code
  comments.
- **Plain language** (ISO 24495-1) in docs, godoc and error text.
