package main

import (
	"crypto/tls"
	"fmt"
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
}

func studentsHandler(w http.ResponseWriter, r *http.Request) {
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

func execsHandler(w http.ResponseWriter, r *http.Request) {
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

	hppOptions := mw.HPPOptions{
		CheckQuery:                  true,
		CheckBody:                   true,
		CheckBodyOnlyForContentType: "application/x-www-form-urlencoded",
		Whitelist:                   []string{"name", "age", "class", "sortBy", "sortOrder"},
	}

	secureMux := mw.Cors(rl.Middleware(mw.ResponseTime(mw.SecurityHeaders(mw.Compression(mw.Hpp(hppOptions)(mux))))))

	server := &http.Server{
		Addr:      port,
		Handler:   secureMux,
		TLSConfig: tlsConfig,
	}

	fmt.Println("Server is running on port", port)
	err := server.ListenAndServeTLS(cert, key)
	if err != nil {
		log.Fatalln("Error starting server", err)
	}
}
