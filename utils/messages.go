package utils

import "github.com/gin-gonic/gin"

// Messages returned to the API client.
const (
	MsgInvalidRequestData = "Could not parse request data."
	MsgInvalidEventID     = "Could not parse event ID."

	MsgTokenRequired      = "Authentication token is required."
	MsgInvalidToken       = "Invalid or expired authentication token."
	MsgInvalidCredentials = "Invalid email or password."
	MsgUnauthorizedUpdate = "Update Unauthorized."
	MsgUnauthorizedDelete = "Delete Unauthorized."

	MsgEventNotFound            = "Event not found."
	MsgFetchEventFailed         = "Could not fetch event. Try again later."
	MsgFetchEventsFailed        = "Could not fetch events. Try again later."
	MsgCreateEventFailed        = "Could not create event. Try again later."
	MsgUpdateEventFailed        = "Could not update event. Try again later."
	MsgDeleteEventFailed        = "Could not delete event. Try again later."
	MsgCreateUserFailed         = "Could not create user. Try again later."
	MsgLoginFailed              = "Could not log in. Try again later."
	MsgEventUserRegisterFaliled = "Coult not register user for event"
	MsgEventUserCancelFailed    = "Could not cancel registration for user"

	MsgEventCreated        = "Event created successfully."
	MsgEventUpdated        = "Event updated successfully."
	MsgEventDeleted        = "Event deleted successfully."
	MsgUserCreated         = "User created successfully."
	MsgLoginSuccess        = "Login successful."
	MsgEventUserRegistered = "User registered sucessefully"
	MsgEventUserCanceled   = "Event cenceled succsessfuly"
)

// RespondMessage sends a response whose body is {"message": "..."}.
func RespondMessage(context *gin.Context, status int, message string) {
	context.JSON(status, gin.H{"message": message})
}
