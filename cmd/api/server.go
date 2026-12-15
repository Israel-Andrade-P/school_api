package main

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	mw "schoolapi/internal/api/middlewares"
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
		_, err := w.Write([]byte("Hello from GET teachers route"))
		if err != nil {
			log.Fatalln("Error writing to response", err)
		}

	case http.MethodPost:
		_, err := w.Write([]byte("Hello from POST teachers route"))
		if err != nil {
			log.Fatalln("Error writing to response", err)
		}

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

	cert := "cert.pem"
	key := "key.pem"

	mux := http.NewServeMux()

	mux.HandleFunc("/", rootHandler)

	mux.HandleFunc("/teachers/", teachersHandler)

	mux.HandleFunc("/students/", studentsHandler)

	mux.HandleFunc("/execs/", execsHandler)

	tlsConfig := &tls.Config{
		MinVersion: tls.VersionTLS12,
	}

	rl := mw.NewRateLimiter(5, time.Minute)

	server := &http.Server{
		Addr:      port,
		Handler:   rl.Middleware(mw.Compression(mw.ResponseTime(mw.SecurityHeaders(mw.Cors(mux))))),
		TLSConfig: tlsConfig,
	}

	fmt.Println("Server is running on port", port)
	err := server.ListenAndServeTLS(cert, key)
	if err != nil {
		log.Fatalln("Error starting server", err)
	}
}
