-- 00009_combined_maps.sql — several walks of one floor as one map.
--
-- A combined map keeps only which walks it uses, so no reading is copied and
-- deleting the map leaves them alone.
--
-- floor_id refers to floors(id) without a foreign key. Every edit of a survey
-- deletes and reinserts its floors, so a cascade would take the walk out of the
-- map each time a floor is renamed. persistSurvey removes the rows of a floor
-- that is really gone; a survey's own rows go with it.

-- +goose Up
CREATE TABLE combined_maps (
	id         TEXT PRIMARY KEY,
	name       TEXT NOT NULL,
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL
) STRICT;

CREATE TABLE combined_map_walks (
	map_id    TEXT NOT NULL REFERENCES combined_maps(id) ON DELETE CASCADE,
	floor_id  TEXT NOT NULL,
	survey_id TEXT NOT NULL REFERENCES surveys(id) ON DELETE CASCADE,
	position  INTEGER NOT NULL,
	is_main   INTEGER NOT NULL CHECK (is_main IN (0, 1)),
	PRIMARY KEY (map_id, floor_id)
) STRICT;

CREATE INDEX idx_combined_map_walks_survey ON combined_map_walks(survey_id);

-- +goose Down
DROP TABLE combined_map_walks;
DROP TABLE combined_maps;
