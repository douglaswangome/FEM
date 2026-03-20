package api

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/douglaswangome/fem_project/internal/middleware"
	"github.com/douglaswangome/fem_project/internal/store"
	"github.com/douglaswangome/fem_project/internal/utils"
)

type WorkoutHandler struct {
	workoutStore store.WorkoutStore
	logger       *log.Logger
}

func NewWorkoutHandler(workoutStore store.WorkoutStore, logger *log.Logger) *WorkoutHandler {
	return &WorkoutHandler{
		workoutStore: workoutStore,
		logger:       logger,
	}
}

func (wh *WorkoutHandler) HandleCreateWorkout(w http.ResponseWriter, r *http.Request) {
	var workout store.Workout
	err := json.NewDecoder(r.Body).Decode(&workout)
	if err != nil {
		wh.logger.Println("Error decoding workout json", err)
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	currentUser := middleware.GetUser(r)
	if currentUser == nil || currentUser == store.AnonymousUser {
		err := utils.WriteJson(w, http.StatusUnauthorized, utils.Envelope{"error": "You must be authenticated to create a workout"})
		if err != nil {
			wh.logger.Println("Error encoding unauthorized response json", err)
			return
		}
		return
	}

	workout.UserID = currentUser.ID

	createdWorkout, err := wh.workoutStore.CreateWorkout(&workout)
	if err != nil {
		wh.logger.Println("Error creating workout", err)
		http.Error(w, "Failed to create workout", http.StatusInternalServerError)
		return
	}

	err = utils.WriteJson(w, http.StatusCreated, utils.Envelope{"workout": createdWorkout})
	if err != nil {
		wh.logger.Println("Error encoding workout json", err)
		http.Error(w, "Failed to create workout", http.StatusInternalServerError)
		return
	}
}

func (wh *WorkoutHandler) HandleGetWorkoutByID(w http.ResponseWriter, r *http.Request) {
	workout, err := wh.getWorkoutByIDParam(w, r)
	if err != nil {
		return // Error response already handled in getWorkoutByIDParam
	}

	err = utils.WriteJson(w, http.StatusOK, utils.Envelope{"workout": workout})
	if err != nil {
		wh.logger.Println("Error encoding workout json", err)
		err := utils.WriteJson(w, http.StatusInternalServerError, utils.Envelope{"error": "Failed to retrieve workout by ID"})
		if err != nil {
			return
		}
		return
	}
}

func (wh *WorkoutHandler) HandleUpdateWorkout(w http.ResponseWriter, r *http.Request) {
	existingWorkout, err := wh.getWorkoutByIDParam(w, r)
	if err != nil {
		return // Error response already handled in getWorkoutByIDParam
	}

	if existingWorkout == nil {
		wh.logger.Println("Error getting workout", err)
		err := utils.WriteJson(w, http.StatusNotFound, utils.Envelope{"error": "Workout not found"})
		if err != nil {
			return
		}
		return
	}

	// Define a struct to hold the fields that can be updated.
	// Using pointers allows us to distinguish between fields that are not provided (nil) and fields that are provided with zero values (e.g., empty string or 0). This way, we can update only the fields that are included in the request payload without overwriting existing values with zero values when a field is omitted.
	var updateWorkRequest struct {
		Title           *string `json:"title"`
		Description     *string `json:"description"`
		DurationMinutes *int    `json:"duration_minutes"`
		CaloriesBurned  *int    `json:"calories_burned"`
		// Entries do not use pointers because we want to allow clients to explicitly set the entries to an empty array if they want to clear the existing entries. If Entries is nil, it means the client did not provide any value for entries, and we should leave the existing entries unchanged. If Entries is an empty array, it means the client wants to clear all existing entries.
		Entries []store.WorkoutEntry `json:"entries"`
	}

	err = json.NewDecoder(r.Body).Decode(&updateWorkRequest)
	if err != nil {
		wh.logger.Println("Error decoding workout json", err)
		err := utils.WriteJson(w, http.StatusBadRequest, utils.Envelope{"error": "Invalid request payload"})
		if err != nil {
			return
		}
		return
	}

	if updateWorkRequest.Title != nil {
		existingWorkout.Title = *updateWorkRequest.Title
	}
	if updateWorkRequest.Description != nil {
		existingWorkout.Description = *updateWorkRequest.Description
	}
	if updateWorkRequest.DurationMinutes != nil {
		existingWorkout.DurationMinutes = *updateWorkRequest.DurationMinutes
	}
	if updateWorkRequest.CaloriesBurned != nil {
		existingWorkout.CaloriesBurned = *updateWorkRequest.CaloriesBurned
	}
	if updateWorkRequest.Entries != nil {
		existingWorkout.Entries = updateWorkRequest.Entries
	}

	err = wh.workoutStore.UpdateWorkout(existingWorkout)
	if err != nil {
		wh.logger.Println("Error updating workout", err)
		err := utils.WriteJson(w, http.StatusInternalServerError, utils.Envelope{"error": "Failed to update workout"})
		if err != nil {
			return
		}
		return
	}

	err = utils.WriteJson(w, http.StatusOK, utils.Envelope{"workout": existingWorkout})
	if err != nil {
		wh.logger.Println("Error encoding workout json", err)
		err := utils.WriteJson(w, http.StatusInternalServerError, utils.Envelope{"error": "Failed to update workout"})
		if err != nil {
			return
		}
		return
	}
}

func (wh *WorkoutHandler) HandleDeleteWorkout(w http.ResponseWriter, r *http.Request) {
	workoutID, err := utils.ReadIDParam(r)
	if err != nil {
		wh.logger.Println("Error reading workout id", err)
		err := utils.WriteJson(w, http.StatusBadRequest, utils.Envelope{"error": "Invalid workout ID"})
		if err != nil {
			return
		}
		return
	}

	err = wh.workoutStore.DeleteWorkout(workoutID)
	if err != nil {
		wh.logger.Println("Error deleting workout", err)
		err := utils.WriteJson(w, http.StatusInternalServerError, utils.Envelope{"error": "Failed to delete workout"})
		if err != nil {
			return
		}
		return
	}

	err = utils.WriteJson(w, http.StatusOK, utils.Envelope{"message": "Workout deleted successfully"})
	if err != nil {
		wh.logger.Println("Error encoding delete workout response json", err)
		err := utils.WriteJson(w, http.StatusInternalServerError, utils.Envelope{"error": "Failed to delete workout"})
		if err != nil {
			return
		}
		return
	}
}

func (wh *WorkoutHandler) HandleListWorkouts(w http.ResponseWriter, _ *http.Request) {
	workouts, err := wh.workoutStore.ListWorkouts()
	if err != nil {
		wh.logger.Println("Error listing workouts", err)
		err := utils.WriteJson(w, http.StatusInternalServerError, utils.Envelope{"error": "Failed to list workouts"})
		if err != nil {
			return
		}
		return
	}

	err = utils.WriteJson(w, http.StatusOK, utils.Envelope{"workouts": workouts})
	if err != nil {
		wh.logger.Println("Error encoding workouts json", err)
		err := utils.WriteJson(w, http.StatusInternalServerError, utils.Envelope{"error": "Failed to list workouts"})
		if err != nil {
			return
		}
		return
	}
}

func (wh *WorkoutHandler) getWorkoutByIDParam(w http.ResponseWriter, r *http.Request) (*store.Workout, error) {
	workoutID, err := utils.ReadIDParam(r)
	if err != nil {
		wh.logger.Println("Error reading workout id", err)
		err := utils.WriteJson(w, http.StatusBadRequest, utils.Envelope{"error": "Invalid workout ID"})
		if err != nil {
			return nil, err
		}
		return nil, err
	}

	existingWorkout, err := wh.workoutStore.GetWorkoutByID(workoutID)
	if err != nil {
		wh.logger.Println("Error getting workout", err)
		err := utils.WriteJson(w, http.StatusInternalServerError, utils.Envelope{"error": "Failed to retrieve workout by ID"})
		if err != nil {
			return nil, err
		}
		return nil, err
	}

	return existingWorkout, nil
}
