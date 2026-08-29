package main

import (
	"fmt"
	"log"

	"task-manager/db"
	"task-manager/http"
	"task-manager/repository"
)

func main() {
	database, err := db.NewPostgres()
	if err != nil {
		log.Fatal(err)
	}
	defer database.Close()

	fmt.Println("database connected")

	taskRepository := repository.NewTaskRepository(database)
	httpHandlers := http.NewHTTPHandlers(taskRepository)
	httpServer := http.NewHTTPServer(httpHandlers)

	if err := httpServer.StartServer(); err != nil {
		fmt.Println("failed to start http server:", err)
	}
}
