package handlers

import (
	"log"
	"net/http"
)


func StudentsHandler(w http.ResponseWriter, r *http.Request) {
	method := r.Method
	switch method {
	case http.MethodGet:
		_, err := w.Write([]byte("Hello from GET students route"))
		if err != nil {
			log.Fatalln("Error writing to response", err)
		}

	case http.MethodPost:
		_, err := w.Write([]byte("Hello from POST students route"))
		if err != nil {
			log.Fatalln("Error writing to response", err)
		}

	case http.MethodPut:
		_, err := w.Write([]byte("Hello from PUT students route"))
		if err != nil {
			log.Fatalln("Error writing to response", err)
		}

	case http.MethodDelete:
		_, err := w.Write([]byte("Hello from DELETE students route"))
		if err != nil {
			log.Fatalln("Error writing to response", err)
		}
	}
}
