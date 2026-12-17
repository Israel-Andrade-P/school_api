package handlers

import (
	"fmt"
	"log"
	"net/http"
)

func ExecsHandler(w http.ResponseWriter, r *http.Request) {
	method := r.Method
	switch method {
	case http.MethodGet:
		_, err := w.Write([]byte("Hello from GET execs route"))
		if err != nil {
			log.Fatalln("Error writing to response", err)
		}

	case http.MethodPost:
		fmt.Println("Query:", r.URL.Query())
		_, err := w.Write([]byte("Hello from POST execs route"))
		if err != nil {
			log.Fatalln("Error writing to response", err)
		}

	case http.MethodPut:
		_, err := w.Write([]byte("Hello from PUT execs route"))
		if err != nil {
			log.Fatalln("Error writing to response", err)
		}

	case http.MethodDelete:
		_, err := w.Write([]byte("Hello from DELETE execs route"))
		if err != nil {
			log.Fatalln("Error writing to response", err)
		}
	}
}
