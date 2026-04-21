package main

import (
	"crud-app/config"
	"crud-app/routes"
	"log"
	"net/http"
)

func main() {
	// Initialize database
	config.InitDB()
	defer config.DB.Close()

	// Setup routes
	router := routes.SetupRoutes()

	// Start server
	port := ":8080"
	log.Printf("Server starting on port %s", port)
	log.Fatal(http.ListenAndServe(port, router))
}
