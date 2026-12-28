package routes

import "github.com/gin-gonic/gin"

// Messages returned to the API client.
const (
	msgInvalidRequestData = "Could not parse request data."
	msgInvalidEventID     = "Could not parse event ID."

	msgTokenRequired      = "Authentication token is required."
	msgInvalidToken       = "Invalid or expired authentication token."
	msgInvalidCredentials = "Invalid email or password."

	msgEventNotFound     = "Event not found."
	msgFetchEventFailed  = "Could not fetch event. Try again later."
	msgFetchEventsFailed = "Could not fetch events. Try again later."
	msgCreateEventFailed = "Could not create event. Try again later."
	msgUpdateEventFailed = "Could not update event. Try again later."
	msgDeleteEventFailed = "Could not delete event. Try again later."
	msgCreateUserFailed  = "Could not create user. Try again later."
	msgLoginFailed       = "Could not log in. Try again later."

	msgEventCreated = "Event created successfully."
	msgEventUpdated = "Event updated successfully."
	msgEventDeleted = "Event deleted successfully."
	msgUserCreated  = "User created successfully."
	msgLoginSuccess = "Login successful."
)

// respondMessage sends a response whose body is {"message": "..."}.
func respondMessage(context *gin.Context, status int, message string) {
	context.JSON(status, gin.H{"message": message})
}
