package main

import (
	"fmt"
	"net/http"

	"github.com/Elmar006/todo-list/database"
	"github.com/Elmar006/todo-list/handlers"
	"github.com/go-chi/chi/v5"
)

func main() {
	database.ConnectDB()
	r := chi.NewRouter()

	r.Get("/tasks", handlers.GetTasks)
	r.Get("/task/{id}", handlers.GetTaskByID)
	r.Post("/tasks", handlers.PostTask)
	r.Delete("/task/{id}", handlers.DeleteTask)

	if err := http.ListenAndServe(":3000", r); err != nil {
		fmt.Printf("Error start serve: %v", err)
		return
	}
}
