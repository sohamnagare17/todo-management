-- Baseline: starts goose versioning. Tables arrive in later migrations (DBD-6 onwards).
-- Migration numbers are assigned by the Supervisor when an issue is assigned (DLV-17).

-- +goose Up
SELECT 1;

-- +goose Down
SELECT 1;
