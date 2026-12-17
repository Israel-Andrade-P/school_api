package handlers

import (
	"log"
	"net/http"
)


func RootHandler(w http.ResponseWriter, r *http.Request) {
	method := r.Method
	switch method {
	case http.MethodGet:
		_, err := w.Write([]byte("Hello from GET root route"))
		if err != nil {
			log.Fatalln("Error writing to response", err)
		}

	case http.MethodPost:
		_, err := w.Write([]byte("Hello from POST root route"))
		if err != nil {
			log.Fatalln("Error writing to response", err)
		}

	case http.MethodPut:
		_, err := w.Write([]byte("Hello from PUT root route"))
		if err != nil {
			log.Fatalln("Error writing to response", err)
		}

	case http.MethodDelete:
		_, err := w.Write([]byte("Hello from DELETE root route"))
		if err != nil {
			log.Fatalln("Error writing to response", err)
		}
	}
}

