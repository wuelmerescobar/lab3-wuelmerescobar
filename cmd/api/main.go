package main

import (
	"log"
	"net/http"

	"github.com/wuelmerescobar/lab3-wuelmerescobar/internal/routes"
)

func main() {
	mux := http.NewServeMux()
	routes.SetupRoutes(mux)

	log.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
