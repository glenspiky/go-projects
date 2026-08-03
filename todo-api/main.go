package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

type Todo struct {
	name      string    `json:"name"`
	CreatedAt time.Time `json:"CreatedAt"`
}

var todos = []Todo{
	{name: "Eat lunch", CreatedAt: time.Now()},
	{name: "Eat dinner", CreatedAt: time.Now()},
}
var todo Todo

func main() {

	http.HandleFunc("/", handleIndex)
	http.HandleFunc("/get", getTodos)
	http.HandleFunc("/add", addTodo)
	http.HandleFunc("/update", updateTodo)

	if err := http.ListenAndServe(":5000", nil); err != nil {
		log.Fatal(err.Error())
	}

}
func handleIndex(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(http.StatusOK)

	w.Write([]byte("Ok!"))
}

func getTodos(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(todos)
}

func addTodo(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	err := json.NewDecoder(r.Body).Decode(&todo)
	if err != nil {
		http.Error(w, "Invalid Json", http.StatusBadRequest)
		return
	}
	todo.CreatedAt = time.Now()

	todos = append(todos, todo)

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(todo)

	fmt.Println(todo.name)
	fmt.Println(todos)
}

func updateTodo(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
}
