package main

import (
	"fmt"
	"log"
	"net/http"
)

const serverAddr = "127.0.0.1:8080"

func main() {
	server := &http.Server{
		Addr:    serverAddr,
		Handler: http.NewServeMux(),
	}

	fmt.Printf("server is starting on http://%s\n", serverAddr)

	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
