-- The schema of the OCPP 1.6 engine (ADR 0027 in evcorehq/ocpp, a proposal).
-- The core's migration runner also creates it before it applies these files,
-- so this statement only marks the start of the sequence. It lets the
-- migrations run on their own, without the core.
CREATE SCHEMA IF NOT EXISTS ocpp16;
