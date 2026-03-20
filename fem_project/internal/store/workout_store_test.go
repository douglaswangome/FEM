package store

import (
	"database/sql"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestDB(t *testing.T) *sql.DB {
	db, err := sql.Open(
		"pgx",
		"host=localhost user=postgres password=postgres dbname=postgres port=5433 sslmode=disable",
	)
	if err != nil {
		t.Fatalf("Failed to connect to test database: %v", err)
	}

	err = Migrate(db, "../../migrations")
	if err != nil {
		t.Fatalf("Failed to apply migrations: %v", err)
	}

	_, err = db.Exec("TRUNCATE workouts, workout_entries CASCADE")
	if err != nil {
		t.Fatalf("Failed to truncate tables: %v", err)
	}

	return db
}

func TestCreateWorkout(t *testing.T) {
	db := setupTestDB(t)
	defer func(db *sql.DB) {
		err := db.Close()
		if err != nil {
			t.Fatalf("Failed to close database connection: %v", err)
		}
	}(db)

	store := NewPostgresWorkoutStore(db)

	tests := []struct {
		name    string
		workout *Workout
		wantErr bool
	}{
		{
			name: "Valid workout",
			workout: &Workout{
				Title:           "Morning Run",
				Description:     "A quick run around the park",
				DurationMinutes: 30,
				CaloriesBurned:  300,
				Entries: []WorkoutEntry{
					{
						ExerciseName: "Morning Run",
						Sets:         1,
						Reps:         IntPtr(19),
						Weight:       FloatPtr(0),
						Notes:        StringPtr("Felt great!"),
						OrderIndex:   1,
					},
				},
			},
			wantErr: false,
		},
		{
			name: "Workout with invalid entries",
			workout: &Workout{
				Title:           "Morning Run",
				Description:     "A quick run around the park",
				DurationMinutes: 30,
				CaloriesBurned:  300,
				Entries: []WorkoutEntry{
					{
						ExerciseName: "Morning Run",
						Sets:         1,
						Reps:         IntPtr(19),
						Notes:        StringPtr("Felt great!"),
						OrderIndex:   1,
					},
					{
						ExerciseName:    "Squats",
						Sets:            3,
						Reps:            IntPtr(12),
						Weight:          FloatPtr(100),
						DurationSeconds: IntPtr(60),
						Notes:           StringPtr("Felt great!"),
						OrderIndex:      2,
					},
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			createdWorkout, err := store.CreateWorkout(tt.workout)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, createdWorkout.Title, tt.workout.Title)
			assert.Equal(t, createdWorkout.Description, tt.workout.Description)
			assert.Equal(t, createdWorkout.DurationMinutes, tt.workout.DurationMinutes)
			assert.Equal(t, createdWorkout.CaloriesBurned, tt.workout.CaloriesBurned)
			assert.Len(t, createdWorkout.Entries, len(tt.workout.Entries))

			retrieved, err := store.GetWorkoutByID(int64(createdWorkout.ID))
			require.NoError(t, err)
			assert.Equal(t, retrieved.Title, tt.workout.Title)
			assert.Equal(t, retrieved.Description, tt.workout.Description)
			assert.Equal(t, retrieved.DurationMinutes, tt.workout.DurationMinutes)
			assert.Equal(t, retrieved.CaloriesBurned, tt.workout.CaloriesBurned)
			assert.Len(t, retrieved.Entries, len(tt.workout.Entries))

			for i := range retrieved.Entries {
				assert.Equal(t, tt.workout.Entries[i].ExerciseName, retrieved.Entries[i].ExerciseName)
				assert.Equal(t, tt.workout.Entries[i].Sets, retrieved.Entries[i].Sets)
				assert.Equal(t, tt.workout.Entries[i].Reps, retrieved.Entries[i].Reps)
				assert.Equal(t, tt.workout.Entries[i].Weight, retrieved.Entries[i].Weight)
				assert.Equal(t, tt.workout.Entries[i].Notes, retrieved.Entries[i].Notes)
				assert.Equal(t, tt.workout.Entries[i].OrderIndex, retrieved.Entries[i].OrderIndex)
			}
		})
	}
}

func IntPtr(i int) *int {
	return &i
}

func FloatPtr(f float64) *float64 {
	return &f
}

func StringPtr(s string) *string {
	return &s
}
