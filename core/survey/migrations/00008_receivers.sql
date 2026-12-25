-- 00008_receivers.sql — which adapter took a reading.
--
-- Two radios read the same signal differently, and until now nothing said which
-- one a point was measured with: surveys.interface names what a throughput test
-- is bound to, not what scanned. Points from before this, and imported ones,
-- keep a NULL: not recorded.
--
-- A row belongs to one survey, so that deleting the survey takes the hardware
-- address with it.

-- +goose Up
CREATE TABLE receivers (
	id             INTEGER PRIMARY KEY AUTOINCREMENT,
	survey_id      TEXT NOT NULL REFERENCES surveys(id) ON DELETE CASCADE,
	name           TEXT NOT NULL,
	model          TEXT NOT NULL,
	mode           TEXT NOT NULL,
	driver         TEXT NOT NULL,
	driver_version TEXT NOT NULL,
	firmware       TEXT NOT NULL,
	hardware_addr  TEXT NOT NULL,
	UNIQUE (survey_id, name, model, mode, driver, driver_version, firmware, hardware_addr)
) STRICT;

ALTER TABLE survey_points ADD COLUMN receiver_id INTEGER REFERENCES receivers(id);

CREATE INDEX idx_points_receiver ON survey_points(receiver_id);

-- +goose Down
DROP INDEX idx_points_receiver;
ALTER TABLE survey_points DROP COLUMN receiver_id;
DROP TABLE receivers;
