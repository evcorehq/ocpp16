# Changelog

All notable changes to this project are listed in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
with the section names of Conventional Changelog. The project follows
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Features

- The package layout of the OCPP 1.6 engine. Domain: `chargepoint` (the
  Charge Point aggregate, with `Boot` for BootNotification, section 4.2),
  `transaction` (the transaction aggregate, with `Start` and `Stop`,
  sections 4.8 and 4.10) and `events`. Ports: `store` and `decider`.
  Adapters: `memstore` (in memory, safe for concurrent use) and `postgres`
  (sqlc config, the first migration, `Migrations` and `Schema`). Empty gRPC
  packages under `grpc/`. The aggregates and the port shapes are proposals.

### Build System

- Add the shared tooling of the evcore Go repositories: CI (lint, tests with
  the race detector, API diff), Makefile, release script, docs layout,
  AGENTS.md and the license files.
- Restore the Dependency Review workflow: it checks the dependencies a pull
  request adds or changes, now that the dependency graph is on.
- Rename the PostgreSQL test setting `DATABASE_URL` to
  `OCPP_DATABASE_URL` in the Makefile and CI, the name the other evcore
  repositories use.
