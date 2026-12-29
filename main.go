package main

import (
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"

	"EmployeeManagement/database"
	"EmployeeManagement/handlers"
)


func main (){

	// Load local .env file
	// Render will provide environment variables directly
	_ = godotenv.Load()

	
	// Conect MySQL
	if err := database.Connect(); err != nil {
		log.Fatal(err)
	}
	defer database.DB.Close()

	mux := http.NewServeMux()


	mux.HandleFunc("POST /employees", handlers.CreateEmployee)
	mux.HandleFunc("GET /employees", handlers.GetEmployees)
	mux.HandleFunc("GET /employees/{id}", handlers.GetEmployee)
	mux.HandleFunc("PUT /employees/{id}", handlers.UpdateEmployee)
	mux.HandleFunc("DELETE /employees/{id}", handlers.DeleteEmployee)

	// Serve frontend
	mux.Handle("/", http.FileServer(http.Dir("./static")))


	 // Render dynamic port.
	port := os.Getenv("PORT")

	if port == ""{
		port = "8080"
	}

	log.Println("Go Employee Management server running on on port: ", port)

	err := http.ListenAndServe("0.0.0.0:"+port, mux)

	if err != nil {
		log.Fatal("Server failed", err)
	}

}