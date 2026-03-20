package app

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/douglaswangome/fem_project/internal/api"
	"github.com/douglaswangome/fem_project/internal/middleware"
	"github.com/douglaswangome/fem_project/internal/store"
	"github.com/douglaswangome/fem_project/migrations"
)

type Application struct {
	Logger         *log.Logger
	WorkoutHandler *api.WorkoutHandler
	UserHandler    *api.UserHandler
	TokenHandler   *api.TokenHandler
	MiddleWare     middleware.UserMiddleware
	Database       *sql.DB
}

func NewApplication() (*Application, error) {
	logger := log.New(os.Stdout, "", log.Ldate|log.Ltime|log.Lshortfile)

	database, err := store.Open(logger)
	if err != nil {
		return nil, err
	}

	err = store.MigrateFS(database, migrations.FS, ".")
	if err != nil {
		panic(err)
	}

	workoutStore := store.NewPostgresWorkoutStore(database)
	userStore := store.NewPostgresUserStore(database)
	tokenStore := store.NewPostgresTokenStore(database)

	workoutHandler := api.NewWorkoutHandler(workoutStore, logger)
	userHandler := api.NewUserHandler(userStore, logger)
	tokenHandler := api.NewTokenHandler(tokenStore, userStore, logger)

	middlewareHandler := middleware.UserMiddleware{UserStore: userStore}

	app := &Application{
		Logger:         logger,
		WorkoutHandler: workoutHandler,
		UserHandler:    userHandler,
		TokenHandler:   tokenHandler,
		MiddleWare:     middlewareHandler,
		Database:       database,
	}

	return app, nil
}

func (a *Application) HealthCheck(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Status is OK!\n")
}
