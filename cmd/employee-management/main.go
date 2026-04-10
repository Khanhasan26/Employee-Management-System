package main

import (
	"log"

	"github.com/Khanhasan26/employee-management/config"
	route "github.com/Khanhasan26/employee-management/routes"
)

func main() {
	config.ConnectDB()

	web := route.SetupRoutes()
	err := web.Run(":8080")
	if err != nil {
		log.Fatal(err)
	}

}
