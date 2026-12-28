package routes

import "github.com/gin-gonic/gin"

func RegisterRoutes(server *gin.Engine) {

	server.GET("/events", getEvents)
	server.GET("/events/:id", getEvent)
	server.POST("/events", createEvent)       // protected
	server.PUT("/events/:id", updateEvent)    // protected
	server.DELETE("/events/:id", deleteEvent) // protected
	server.POST("/signup", signup)
	server.POST("/login", login)

}
