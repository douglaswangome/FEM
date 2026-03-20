package routes

import (
	"github.com/douglaswangome/fem_project/internal/app"
	"github.com/go-chi/chi/v5"
)

func SetupRoutes(app *app.Application) *chi.Mux {
	router := chi.NewRouter()

	router.Group(func(r chi.Router) {
		r.Use(app.MiddleWare.Authenticate)

		r.Post("/workouts", app.MiddleWare.RequireAuthenticatedUser(app.WorkoutHandler.HandleCreateWorkout))
		r.Get("/workouts/{id}", app.MiddleWare.RequireAuthenticatedUser(app.WorkoutHandler.HandleGetWorkoutByID))
		r.Put("/workouts/{id}", app.MiddleWare.RequireAuthenticatedUser(app.WorkoutHandler.HandleUpdateWorkout))
		r.Delete("/workouts/{id}", app.MiddleWare.RequireAuthenticatedUser(app.WorkoutHandler.HandleDeleteWorkout))
		r.Get("/workouts", app.MiddleWare.RequireAuthenticatedUser(app.WorkoutHandler.HandleListWorkouts))
	})

	router.Get("/health", app.HealthCheck)

	// CRUD and List with params (date, filters, page, and size)

	router.Post("/users", app.UserHandler.HandleRegisterUser)
	router.Post("/tokens/authentication", app.TokenHandler.HandleCreateToken)

	return router
}
