package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
)

type User struct {
	Name string `json:"name"`
	Age  string `json:"age"`
	City string `json:"city"`
}

func rootHandler(w http.ResponseWriter, r *http.Request) {
	_, err := w.Write([]byte("Hello from root route"))
	if err != nil {
		log.Fatalln("Error writing to response", err)
	}
}

func teachersHandler(w http.ResponseWriter, r *http.Request) {
	method := r.Method
	switch method {
	case http.MethodGet:
		path := r.URL.Path
		pathVar := strings.TrimPrefix(path, "/teachers/")
		userId := strings.TrimSuffix(pathVar, "/")
		fmt.Println("ID:", userId)

		_, err := w.Write([]byte("Hello from GET teachers route"))
		if err != nil {
			log.Fatalln("Error writing to response", err)
		}

	case http.MethodPost:
		err := r.ParseForm()
		if err != nil {
			http.Error(w, "Error parsing form", http.StatusBadRequest)
		}
		fmt.Println("Form:", r.Form)

		response := make(map[string]interface{})
		for k, v := range r.Form {
			response[k] = v[0]
		}

		fmt.Println("Processed response:", response)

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

	_, err := w.Write([]byte("Hello from teachers route"))
	if err != nil {
		log.Fatalln("Error writing to response", err)
	}
}

func studentsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			log.Fatalln("Error reading body", err)
		}

		defer r.Body.Close()

		fmt.Println("Raw body:", string(body))

		var user User
		err = json.Unmarshal(body, &user)
		if err != nil {
			log.Fatalln("Error unmarshalling data", err)
		}

		fmt.Println("Raw body", user)

		return
	}

	_, err := w.Write([]byte("Hello from students route"))
	if err != nil {
		log.Fatalln("Error writing to response", err)
	}
}

func execsHandler(w http.ResponseWriter, r *http.Request) {
	_, err := w.Write([]byte("Hello from execs route"))
	if err != nil {
		log.Fatalln("Error writing to response", err)
	}
}

func main() {
	port := ":3000"

	http.HandleFunc("/", rootHandler)

	http.HandleFunc("/teachers/", teachersHandler)

	http.HandleFunc("/students/", studentsHandler)

	http.HandleFunc("/execs/", execsHandler)

	fmt.Println("Server is running on port", port)
	err := http.ListenAndServe(port, nil)
	if err != nil {
		log.Fatalln("Error starting server", err)
	}
}
