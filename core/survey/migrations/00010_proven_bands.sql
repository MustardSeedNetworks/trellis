-- 00010_proven_bands.sql — where a scan proves that it heard nothing.
--
-- A place without networks can be a dead spot or a scan that did not work. Only
-- a scan that the radio is known to have finished tells them apart, and only for
-- the bands that it listened on.
--
--   NULL                 not recorded: points from before this, and imported ones
--   ''                   recorded, and no band is proven
--   '2.4 GHz,5 GHz'      a finished scan listened on these bands
--
-- A point with a failure beside its bands is the operator's word and not a
-- proof: a dead spot has bands and an empty failure.

-- +goose Up
ALTER TABLE survey_points ADD COLUMN proven_bands TEXT;

-- +goose Down
ALTER TABLE survey_points DROP COLUMN proven_bands;
