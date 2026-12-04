package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/alexcoulson07/OSU-Course-Searcher-By-Subject/functions"

	"github.com/gorilla/handlers"
	"github.com/gorilla/mux"
)

func subjects(w http.ResponseWriter, r *http.Request) {
	data, err := functions.GetSubjects()
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	response := struct {
		Subjects []string `json:"subjects"`
	}{
		Subjects: data,
	}
	json.NewEncoder(w).Encode(response)
}

func courses(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	subject := q.Get("subject")
	if subject == "" {
		http.Error(w, "Error: missing paramater subject", http.StatusBadRequest)
		return
	}
	data, err := functions.GetCourses(subject)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	response := struct {
		Courses functions.Courses `json:"school_courses"`
	}{
		Courses: data,
	}
	json.NewEncoder(w).Encode(response)
}

func handleRequest() {
	router := mux.NewRouter()
	router.HandleFunc("/api/schoolSubjects", subjects)
	router.HandleFunc("/api/subjectCourses", courses)
	log.Fatal(http.ListenAndServe(":4003", handlers.CORS(
		handlers.AllowedOrigins([]string{"http://localhost:4321"}),
		handlers.AllowedMethods([]string{"GET"}),
	)(router)))
}

func main() {
	fmt.Println(functions.InitDb())
	handleRequest()

}
