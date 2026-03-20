package main

import (
	"database/sql"
	"flag"
	"fmt"
	"net/http"
	"time"

	"github.com/douglaswangome/fem_project/internal/app"
	"github.com/douglaswangome/fem_project/internal/routes"
)

func main() {
	var port int
	flag.IntVar(&port, "port", 8080, "Backend server port")
	flag.Parse()

	a, err := app.NewApplication()
	if err != nil {
		panic(err)
	}
	defer func(Database *sql.DB) {
		err := Database.Close()
		if err != nil {

		}
	}(a.Database)

	a.Logger.Println("Running the application")

	r := routes.SetupRoutes(a)
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", port),
		Handler:      r,
		IdleTimeout:  time.Minute,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	a.Logger.Println("Starting server")
	err = server.ListenAndServe()
	if err != nil {
		a.Logger.Fatalln(err)
	}
}
