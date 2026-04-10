package handler

import (
	"fmt"
	"log"
	"net/http"

	"github.com/Khanhasan26/employee-management/config"
	"github.com/gin-gonic/gin"
)

func CreateEmployee(c *gin.Context) {
	log.Println("CreateEmployee API called")

	query := "INSERT INTO employees ( name,email,phone,gender,dob,department,role,salary,address,joining_date) VALUES (?,?,?,?,?,?,?,?,?,?)	"
	_, err := config.DB.Exec(query,
		c.PostForm("name"),
		c.PostForm("email"),
		c.PostForm("phone"),
		c.PostForm("gender"),
		c.PostForm("dob"),
		c.PostForm("department"),
		c.PostForm("role"),
		c.PostForm("salary"),
		c.PostForm("address"),
		c.PostForm("joining_date"),
	)
	if err != nil {
		log.Println("DB ERROR:", err)
		fmt.Println("DB ERROR:", err)
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	if c.PostForm("name") == "" || c.PostForm("email") == "" {
		c.JSON(400, gin.H{"error": "Name and Email are required"})
		return
	}
	log.Println("Employee created successfully")
	c.Redirect(http.StatusSeeOther, "/employeeview")

}

func GetEmployees(c *gin.Context) {
	log.Println("GetEmployees API called")

	rows, err := config.DB.Query("SELECT * FROM employees")
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var employees []map[string]interface{}

	for rows.Next() {
		var id int
		var name, email, phone, gender, dob, dept, role, salary, address, joining string

		err := rows.Scan(&id, &name, &email, &phone, &gender, &dob, &dept, &role, &salary, &address, &joining)
		if err != nil {
			continue
		}

		emp := map[string]interface{}{
			"id":           id,
			"name":         name,
			"email":        email,
			"phone":        phone,
			"gender":       gender,
			"dob":          dob,
			"department":   dept,
			"role":         role,
			"salary":       salary,
			"address":      address,
			"joining_date": joining,
		}

		employees = append(employees, emp)
	}

	c.HTML(200, "employeeview.html", gin.H{
		"employees": employees,
	})

}

func DeleteEmployee(c *gin.Context) {
	id := c.Param("id")

	_, err := config.DB.Exec("DELETE FROM employees WHERE id = ?", id)
	if err != nil {
		c.String(500, "Error deleting")
		return
	}

	c.Redirect(302, "/employeeview")
}

func GetEmployeeByID(c *gin.Context) {
	id := c.Param("id")

	row := config.DB.QueryRow("SELECT * FROM employees WHERE id = ?", id)

	var emp struct {
		ID          int
		Name        string
		Email       string
		Phone       string
		Gender      string
		Dob         string
		Department  string
		Role        string
		Salary      string
		Address     string
		JoiningDate string
	}

	err := row.Scan(
		&emp.ID,
		&emp.Name,
		&emp.Email,
		&emp.Phone,
		&emp.Gender,
		&emp.Dob,
		&emp.Department,
		&emp.Role,
		&emp.Salary,
		&emp.Address,
		&emp.JoiningDate,
	)

	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.HTML(200, "edit.html", emp)
}

func UpdateEmployee(c *gin.Context) {
	id := c.PostForm("id")

	query := `UPDATE employees SET 
	name=?, email=?, phone=?, gender=?, dob=?, department=?, role=?, salary=?, address=?, joining_date=? 
	WHERE id=?`

	_, err := config.DB.Exec(query,
		c.PostForm("name"),
		c.PostForm("email"),
		c.PostForm("phone"),
		c.PostForm("gender"),
		c.PostForm("dob"),
		c.PostForm("department"),
		c.PostForm("role"),
		c.PostForm("salary"),
		c.PostForm("address"),
		c.PostForm("joining_date"),
		id,
	)

	if err != nil {
		c.String(500, "Error updating")
		return
	}

	c.Redirect(302, "/employeeview")
}
