package store

import (
	"database/sql"
	"errors"
	"fmt"

	_ "github.com/jackc/pgx/v5/pgtype"
)

type Workout struct {
	ID              int            `json:"id"`
	UserID          int            `json:"user_id"`
	Title           string         `json:"title"`
	Description     string         `json:"description"`
	DurationMinutes int            `json:"duration_minutes"`
	CaloriesBurned  int            `json:"calories_burned"`
	Entries         []WorkoutEntry `json:"entries"`
}

// A pointer in the struct explicitly allows for null values in the database,
// which is important for fields that may not always have a value (e.g., reps for time-based exercises or weight for bodyweight exercises).
// This design choice provides flexibility in handling different types of workout entries without forcing all fields to be populated.

type WorkoutEntry struct {
	ID              int      `json:"id"`
	ExerciseName    string   `json:"exercise_name"`
	Sets            int      `json:"sets"`
	Reps            *int     `json:"reps"`             // Reps can be null for exercises that are time-based
	DurationSeconds *int     `json:"duration_seconds"` // Duration can be null for exercises that are rep-based
	Weight          *float64 `json:"weight"`           // Weight can be null for bodyweight exercises
	Notes           *string  `json:"notes"`            // Notes can be null for entries without additional information
	OrderIndex      int      `json:"order_index"`
}

type PostgresWorkoutStore struct {
	db *sql.DB
}

func NewPostgresWorkoutStore(db *sql.DB) *PostgresWorkoutStore {
	return &PostgresWorkoutStore{db: db}
}

type WorkoutStore interface {
	CreateWorkout(workout *Workout) (*Workout, error)
	GetWorkoutByID(id int64) (*Workout, error)
	UpdateWorkout(workout *Workout) error
	DeleteWorkout(id int64) error
	ListWorkouts() ([]*Workout, error)
	GetWorkoutsByUserID(workoutID int64) (int, error)
}

func (p *PostgresWorkoutStore) CreateWorkout(workout *Workout) (*Workout, error) {
	tx, err := p.db.Begin()
	if err != nil {
		return nil, err
	}
	defer func(tx *sql.Tx) {
		err := tx.Rollback()
		if err != nil {

		}
	}(tx)

	query := `
		INSERT INTO workouts (user_id, title, description, duration_minutes, calories_burned)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id
	`
	err = tx.QueryRow(query, workout.UserID, workout.Title, workout.Description, workout.DurationMinutes, workout.CaloriesBurned).Scan(&workout.ID)
	if err != nil {
		return nil, err
	}

	for _, entry := range workout.Entries {
		query := `
			INSERT INTO workout_entries (workout_id, exercise_name, sets, reps, duration_seconds, weight, notes, order_index)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			RETURNING id
		`
		err = tx.QueryRow(query, workout.ID, entry.ExerciseName, entry.Sets, entry.Reps, entry.DurationSeconds, entry.Weight, entry.Notes, entry.OrderIndex).Scan(&entry.ID)
		if err != nil {
			return nil, err
		}
	}

	err = tx.Commit()
	if err != nil {
		return nil, err
	}

	return workout, nil
}

func (p *PostgresWorkoutStore) GetWorkoutByID(id int64) (*Workout, error) {
	workout := &Workout{}

	query := `
		SELECT id, title, description, duration_minutes, calories_burned
		FROM workouts
		WHERE id = $1
	`
	err := p.db.QueryRow(query, id).Scan(&workout.ID, &workout.Title, &workout.Description, &workout.DurationMinutes, &workout.CaloriesBurned)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil // No workout found with the given ID
	}
	if err != nil {
		return nil, err
	}

	entryQuery := `
		SELECT id, exercise_name, sets, reps, duration_seconds, weight, notes, order_index
		FROM workout_entries 
		WHERE workout_id = $1
		ORDER BY order_index
	`
	rows, err := p.db.Query(entryQuery, id)
	if err != nil {
		return nil, err
	}
	defer func(rows *sql.Rows) {
		err := rows.Close()
		if err != nil {
			fmt.Println(err)
		}
	}(rows)

	for rows.Next() {
		var entry WorkoutEntry
		err := rows.Scan(&entry.ID, &entry.ExerciseName, &entry.Sets, &entry.Reps, &entry.DurationSeconds, &entry.Weight, &entry.Notes, &entry.OrderIndex)
		if err != nil {
			return nil, err
		}
		workout.Entries = append(workout.Entries, entry)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return workout, nil
}

func (p *PostgresWorkoutStore) UpdateWorkout(workout *Workout) error {
	tx, err := p.db.Begin()
	if err != nil {
		return err
	}
	defer func(tx *sql.Tx) {
		err := tx.Rollback()
		if err != nil {

		}
	}(tx)

	updateWorkoutQuery := `
		UPDATE workouts
		SET title = $1, description = $2, duration_minutes = $3, calories_burned = $4
		WHERE id = $5
	`
	result, err := tx.Exec(updateWorkoutQuery, workout.Title, workout.Description, workout.DurationMinutes, workout.CaloriesBurned, workout.ID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	// Option 1: Delete existing entries and re-insert them.
	//deleteEntriesQuery := `
	//	DELETE FROM workout_entries
	//	WHERE workout_id = $1
	//`
	//_, err = tx.Exec(deleteEntriesQuery, workout.ID)
	//if err != nil {
	//	return err
	//}
	//
	//for _, entry := range workout.Entries {
	//	query := `
	//		INSERT INTO workout_entries (workout_id, exercise_name, sets, reps, duration_seconds, weight, notes, order_index)
	//		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	//		RETURNING id
	//	`
	//	_, err := tx.Exec(query, workout.ID, entry.ExerciseName, entry.Sets, entry.Reps, entry.DurationSeconds, entry.Weight, entry.Notes, entry.OrderIndex)
	//	if err != nil {
	//		return err
	//	}
	//}

	// Option 2: More complex logic to update existing entries, insert new ones, and delete removed ones. This would require additional queries to determine which entries have been modified, added, or removed.
	keptIDs := make([]int, 0, len(workout.Entries))

	for _, entry := range workout.Entries {
		if entry.ID == 0 {
			// New entry, insert it
			insertQuery := `
				INSERT INTO workout_entries (workout_id, exercise_name, sets, reps, duration_seconds, weight, notes, order_index)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
				RETURNING id
			`

			var newID int
			err := tx.QueryRow(insertQuery, workout.ID, entry.ExerciseName, entry.Sets, entry.Reps, entry.DurationSeconds, entry.Weight, entry.Notes, entry.OrderIndex).Scan(&newID)
			if err != nil {
				return err
			}

			keptIDs = append(keptIDs, newID)
		} else {
			// Existing entry, update it
			updateEntryQuery := `
				UPDATE workout_entries
				SET exercise_name = $1, sets = $2, reps = $3, duration_seconds = $4, weight = $5, notes = $6, order_index = $7
				WHERE id = $8 AND workout_id = $9
			`
			result, err := tx.Exec(updateEntryQuery, entry.ExerciseName, entry.Sets, entry.Reps, entry.DurationSeconds, entry.Weight, entry.Notes, entry.OrderIndex, entry.ID, workout.ID)
			if err != nil {
				return err
			}

			rowsAffected, err := result.RowsAffected()
			if err != nil {
				return err
			}
			if rowsAffected == 0 {
				return sql.ErrNoRows
			}

			keptIDs = append(keptIDs, entry.ID)
		}
	}

	// Delete entries that are no longer present in the workout. This requires knowing which entries currently exist in the database for this workout.
	if len(keptIDs) > 0 {
		deleteQuery := `
			DELETE FROM workout_entries 
			WHERE workout_id = $1
			AND id != ALL($2)
		`
		_, err = tx.Exec(deleteQuery, workout.ID, keptIDs)
		if err != nil {
			return err
		}
	} else {
		// No entries were kept, so delete all entries for this workout
		deleteQuery := `
			DELETE FROM workout_entries 
			WHERE workout_id = $1
		`
		_, err = tx.Exec(deleteQuery, workout.ID)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (p *PostgresWorkoutStore) DeleteWorkout(id int64) error {
	tx, err := p.db.Begin()
	if err != nil {
		return err
	}
	defer func(tx *sql.Tx) {
		err := tx.Rollback()
		if err != nil {

		}
	}(tx)

	deleteEntriesQuery := `
		DELETE FROM workout_entries
		WHERE workout_id = $1
	`
	_, err = tx.Exec(deleteEntriesQuery, id)
	if err != nil {
		return err
	}

	deleteWorkoutQuery := `
		DELETE FROM workouts
		WHERE id = $1
	`
	result, err := tx.Exec(deleteWorkoutQuery, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return tx.Commit()
}

func (p *PostgresWorkoutStore) ListWorkouts() ([]*Workout, error) {
	query := `
		SELECT id, title, description, duration_minutes, calories_burned
		FROM workouts
		ORDER BY id DESC
	`
	rows, err := p.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer func(rows *sql.Rows) {
		err := rows.Close()
		if err != nil {
			fmt.Println(err)
		}
	}(rows)

	workouts := make([]*Workout, 0)
	for rows.Next() {
		workout := &Workout{}
		err := rows.Scan(&workout.ID, &workout.Title, &workout.Description, &workout.DurationMinutes, &workout.CaloriesBurned)
		if err != nil {
			return nil, err
		}

		entries, err := p.getEntriesByWorkoutID(workout.ID)
		if err != nil {
			return nil, err
		}

		workout.Entries = entries
		workouts = append(workouts, workout)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return workouts, nil
}

func (p *PostgresWorkoutStore) getEntriesByWorkoutID(workoutID int) ([]WorkoutEntry, error) {
	query := `
		SELECT id, exercise_name, sets, reps, duration_seconds, weight, notes, order_index
		FROM workout_entries 
		WHERE workout_id = $1
		ORDER BY order_index
	`
	rows, err := p.db.Query(query, workoutID)
	if err != nil {
		return nil, err
	}
	defer func(rows *sql.Rows) {
		err := rows.Close()
		if err != nil {
			fmt.Println(err)
		}
	}(rows)

	entries := make([]WorkoutEntry, 0)
	for rows.Next() {
		var entry WorkoutEntry
		err := rows.Scan(&entry.ID, &entry.ExerciseName, &entry.Sets, &entry.Reps, &entry.DurationSeconds, &entry.Weight, &entry.Notes, &entry.OrderIndex)
		if err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return entries, nil
}

func (p *PostgresWorkoutStore) GetWorkoutsByUserID(workoutID int64) (int, error) {
	var userID int

	query := `
		SELECT user_id FROM workouts
		WHERE id = $1
	`
	err := p.db.QueryRow(query, workoutID).Scan(&userID)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil // No workouts found for the given user ID
	}
	if err != nil {
		return 0, err
	}

	return userID, nil
}
