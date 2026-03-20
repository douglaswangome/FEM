-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS workout_entries (
	id BIGSERIAL PRIMARY KEY,
	workout_id BIGINT NOT NULL REFERENCES workouts(id) ON DELETE CASCADE,
	exercise_name VARCHAR(255) NOT NULL,
	sets INT NOT NULL,
	reps INT,
	duration_seconds INT,
	weight DECIMAL(5,2),
	notes TEXT,
	order_index INT NOT NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	CONSTRAINT validate_workout_entry CHECK (
		(reps IS NOT NULL OR duration_seconds IS NOT NULL) AND
		(reps is NULL OR duration_seconds IS NULL)
	)
)
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS workout_entries;
-- +goose StatementEnd