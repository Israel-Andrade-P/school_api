package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"schoolapi/internal/models"
	"strconv"
	"strings"
	"sync"
)

var (
	teachers = make(map[int]models.Teacher)
	mutex    = &sync.Mutex{}
	nextID   = 1
)

func init() {
	teachers[nextID] = models.Teacher{
		ID:        nextID,
		FirstName: "Stan",
		LastName:  "Gray",
		Class:     "9A",
		Subject:   "Math",
	}

	nextID++

	teachers[nextID] = models.Teacher{
		ID:        nextID,
		FirstName: "Karol",
		LastName:  "Monroe",
		Class:     "7B",
		Subject:   "History",
	}

	nextID++

	teachers[nextID] = models.Teacher{
		ID:        nextID,
		FirstName: "Stan",
		LastName:  "Monroe",
		Class:     "5D",
		Subject:   "Grammar",
	}

	nextID++
}

func TeachersHandler(w http.ResponseWriter, r *http.Request) {
	method := r.Method
	switch method {
	case http.MethodGet:
		getTeachersHandler(w, r)

	case http.MethodPost:
		addTeacherHandler(w, r)

	case http.MethodPut:
		_, err := w.Write([]byte("Hello from PUT teachers route"))
		if err != nil {
			log.Fatalln("Error writing to response", err)
		}

	case http.MethodDelete:
		_, err := w.Write([]byte("Hello from DELETE teachers route"))
		if err != nil {
			log.Fatalln("Error writing to response", err)
		}
	}
}

func getTeachersHandler(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/teachers/")
	idStr := strings.TrimSuffix(path, "/")

	if idStr == "" {
		firstName := r.URL.Query().Get("first_name")
		lasttName := r.URL.Query().Get("last_name")

		teacherList := make([]models.Teacher, 0, len(teachers))
		for _, teacher := range teachers {
			if (firstName == "" || teacher.FirstName == firstName) && (lasttName == "" || teacher.LastName == lasttName) {
				teacherList = append(teacherList, teacher)
			}
		}

		response := struct {
			Status string    `json:"status"`
			Count  int       `json:"count"`
			Data   []models.Teacher `json:"data"`
		}{
			Status: "success",
			Count:  len(teacherList),
			Data:   teacherList,
		}

		w.Header().Set("Content-Type", "application/json")
		err := json.NewEncoder(w).Encode(response)
		if err != nil {
			log.Fatalln("Error encoding data:", err)
		}
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		fmt.Println("Error converting id to int", err)
		return
	}

	teacher, exists := teachers[id]
	if !exists {
		http.Error(w, fmt.Sprintf("Teacher with id %d not found", id), http.StatusNotFound)
		return
	}

	err = json.NewEncoder(w).Encode(teacher)
	if err != nil {
		log.Fatalln("Error encoding data:", err)
	}
}

func addTeacherHandler(w http.ResponseWriter, r *http.Request) {
	mutex.Lock()
	defer mutex.Unlock()

	var newTeachers []models.Teacher
	err := json.NewDecoder(r.Body).Decode(&newTeachers)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	addedTeachers := make([]models.Teacher, len(newTeachers))
	for i, newTeacher := range newTeachers {
		newTeacher.ID = nextID
		teachers[nextID] = newTeacher
		addedTeachers[i] = newTeacher
		nextID++
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	response := struct {
		Status string    `json:"status"`
		Count  int       `json:"count"`
		Data   []models.Teacher `json:"data"`
	}{
		Status: "success",
		Count:  len(addedTeachers),
		Data:   addedTeachers,
	}

	err = json.NewEncoder(w).Encode(response)
	if err != nil {
		log.Fatalln("Error encoding data:", err)
	}
}
