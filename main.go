package main

import (
	"github.com/gin-gonic/gin"
	"github.com/murilloc/event-api/db"
	"github.com/murilloc/event-api/routes"
)

func main() {

	db.InitDB()
	server := gin.Default()
	routes.RegisterRoutes(server)

	server.Run(":8080") //localhost:8080

}
