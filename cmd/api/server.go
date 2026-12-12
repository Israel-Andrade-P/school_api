package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	port := ":3000"

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		_, err := w.Write([]byte("Hello from root route"))
		if err != nil {
			log.Fatalln("Error writing to response", err)
		}
	})

	http.HandleFunc("/teachers", func(w http.ResponseWriter, r *http.Request) {
		method := r.Method
		switch method {
		case http.MethodGet:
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
		}

		_, err := w.Write([]byte("Hello from teachers route"))
		if err != nil {
			log.Fatalln("Error writing to response", err)
		}
	})

	http.HandleFunc("/students", func(w http.ResponseWriter, r *http.Request) {
		_, err := w.Write([]byte("Hello from students route"))
		if err != nil {
			log.Fatalln("Error writing to response", err)
		}
	})

	http.HandleFunc("/execs", func(w http.ResponseWriter, r *http.Request) {
		_, err := w.Write([]byte("Hello from execs route"))
		if err != nil {
			log.Fatalln("Error writing to response", err)
		}
	})

	fmt.Println("Server is running on port", port)
	err := http.ListenAndServe(port, nil)
	if err != nil {
		log.Fatalln("Error starting server", err)
	}
}
