package route

import (
	"github.com/Khanhasan26/employee-management/handler"
	"github.com/gin-gonic/gin"
)

func SetupRoutes() *gin.Engine {
	// Create a new Gin router
	route := gin.Default()
	route.LoadHTMLGlob("views/html/*.html")
	route.Static("/static", "./views")

	// Define routes
	route.GET("/employeeform", func(c *gin.Context) {
		c.HTML(200, "employeeform.html", nil)
	})

	route.POST("/employee", handler.CreateEmployee)

	route.GET("/employeeview", handler.GetEmployees)

	route.DELETE("/delete/:id", handler.DeleteEmployee)

	route.GET("/edit/:id", handler.GetEmployeeByID)

	route.POST("/update", handler.UpdateEmployee)

	return route

}
