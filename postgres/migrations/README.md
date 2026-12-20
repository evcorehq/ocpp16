# Migrations

The SQL migrations of the OCPP 1.6 engine, written by hand. The core of
evcorehq/ocpp runs them on start, after its own.

- Each file is named `NNNN_<name>.up.sql`, numbered from `0001` without a gap.
- The name of every table, index, type and sequence starts with `ocpp16_`
  (ADR 0027 in evcorehq/ocpp), for example `ocpp16_charge_point`. No migration
  creates a schema.
- A released migration never changes. A change is a new migration.

The first migration comes with the first table in M1.
