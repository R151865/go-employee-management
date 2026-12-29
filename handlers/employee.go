package handlers

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"EmployeeManagement/database"
	"EmployeeManagement/models"
)



func CreateEmployee(w http.ResponseWriter, r *http.Request){
	var employee models.Employee 

	err := json.NewDecoder(r.Body).Decode(&employee)

	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return 
	}


	if employee.Name == "" || employee.Email == "" || employee.Department == "" ||
	employee.Salary <=0 {
		http.Error(w, "All fields are required", http.StatusBadRequest)
		return 
	}

	query := `
		INSERT INTO employees 
		(name, email, department, salary)
		VALUES (?, ?, ?, ?)
	`

	result, err := database.DB.Exec(
		query,
		employee.Name,
		employee.Email,
		employee.Department,
		employee.Salary,
	)

	if err != nil {
		http.Error(w, "Unable to create employee", http.StatusConflict)
		return 
	}

	id, _ := result.LastInsertId()

	employee.ID = int(id)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(employee)

}


func GetEmployees(w http.ResponseWriter, r *http.Request){
	query := `
	SELECT id, name, email, department, salary
	FROM employees
	`

	rows, err := database.DB.Query(query)

	if err != nil {
		log.Println("DATABASE ERROR: ,", err)

		http.Error(w, "Database error", http.StatusInternalServerError)
		return 
	}

	defer rows.Close()

	employees := []models.Employee{}

	for rows.Next(){
		var employee models.Employee 
		
		err := rows.Scan(
			&employee.ID,
			&employee.Name,
			&employee.Email,
			&employee.Department,
			&employee.Salary,
		)

		if err != nil {
			http.Error(w, "Error reading employee", http.StatusInternalServerError)
			return 
		}

		employees =  append(employees, employee)
	}


	if err := rows.Err(); err != nil {
		http.Error(w, "Error reading employee", http.StatusInternalServerError)
		return 
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(employees)

}



func GetEmployee(w http.ResponseWriter, r *http.Request){

	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil {
		http.Error(w, "Invalid employee ID", http.StatusBadRequest)
		return 
	}

	var employee models.Employee 

	query := `
	SELECT id, name, email, department, salary
	FROM employees
	WHERE id = ?
	`

	err = database.DB.QueryRow(query, id).Scan(
		&employee.ID,
		&employee.Name,
		&employee.Email, 
		&employee.Department,
		&employee.Salary,
	)


	if err == sql.ErrNoRows {
		http.Error(w, "Employee not found", http.StatusNotFound)
		return 
	}

	if err != nil {
		http.Error(w, "Database Error", http.StatusInternalServerError)
		return 
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(employee)
}


func UpdateEmployee(w http.ResponseWriter, r *http.Request){

	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil || id<=0 {
			http.Error(w, "Invalid employee ID", http.StatusBadRequest)
			return
	}

	var employee models.Employee 

	err = json.NewDecoder(r.Body).Decode(&employee)

	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return 
	}

	if employee.Name == "" || employee.Email == "" || employee.Department == "" ||
	  employee.Salary <= 0 {
		http.Error(w, "All fields are required", http.StatusBadRequest)
		return 
	  }


	query := `
	 UPDATE employees
	 SET name = ?, email = ?, department = ?, salary = ?
	 WHERE id = ?
	`

	result, err := database.DB.Exec(
		query, 
		employee.Name,
		employee.Email,
		employee.Department,
		employee.Salary,
		id,
	)


	if err != nil {
		http.Error(w, "Could not update employee", http.StatusConflict)
		return 
	}

	affected, err := result.RowsAffected()

	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return 
	}

	if affected == 0 {
		http.Error(w, "Employee not found", http.StatusNotFound)
		return 
	}

	employee.ID = id 

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(employee)


}


func DeleteEmployee(w http.ResponseWriter, r *http.Request){
	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil || id <= 0 {
		 http.Error(w, "Invalid employee ID", http.StatusBadRequest)
		 return 
	}


	query := `DELETE FROM employees WHERE id = ?`

	result, err := database.DB.Exec(query, id)

	if err != nil {
		http.Error(w, "Failed to delete employee", http.StatusInternalServerError)
		return 
	}

	rows, err := result.RowsAffected()

	if err != nil {
		http.Error(w, "Failed to check delete employee", http.StatusInternalServerError)
		return 
	}

	if rows == 0 {
		http.Error(w, "Employee not found", http.StatusInternalServerError)
		return 
	}

	json.NewEncoder(w).Encode(map[string]string{
		"message":"Employee deleted successfully",
	})


}