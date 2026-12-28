package routes

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/murilloc/event-api/models"
	"github.com/murilloc/event-api/utils"
)

func getEvent(context *gin.Context) {

	eventId, err := strconv.ParseInt(context.Param("id"), 10, 64)

	if err != nil {
		respondMessage(context, http.StatusBadRequest, msgInvalidEventID)
		return
	}

	event, err := models.GetEventByID(eventId)

	if errors.Is(err, sql.ErrNoRows) {
		respondMessage(context, http.StatusNotFound, msgEventNotFound)
		return
	}

	if err != nil {
		respondMessage(context, http.StatusInternalServerError, msgFetchEventFailed)
		return
	}

	context.JSON(http.StatusOK, event)

}

func deleteEvent(context *gin.Context) {

	eventId, err := strconv.ParseInt(context.Param("id"), 10, 64)

	if err != nil {
		respondMessage(context, http.StatusBadRequest, msgInvalidEventID)
		return
	}

	event, err := models.GetEventByID(eventId)

	if errors.Is(err, sql.ErrNoRows) {
		respondMessage(context, http.StatusNotFound, msgEventNotFound)
		return
	}

	if err != nil {
		respondMessage(context, http.StatusInternalServerError, msgFetchEventFailed)
		return
	}

	err = event.DeleteEventById()

	if err != nil {
		respondMessage(context, http.StatusInternalServerError, msgDeleteEventFailed)
		return
	}

	respondMessage(context, http.StatusOK, msgEventDeleted)

}

func updateEvent(context *gin.Context) {

	eventId, err := strconv.ParseInt(context.Param("id"), 10, 64)

	if err != nil {
		respondMessage(context, http.StatusBadRequest, msgInvalidEventID)
		return
	}

	event, err := models.GetEventByID(eventId)

	if errors.Is(err, sql.ErrNoRows) {
		respondMessage(context, http.StatusNotFound, msgEventNotFound)
		return
	}

	if err != nil {
		respondMessage(context, http.StatusInternalServerError, msgFetchEventFailed)
		return
	}

	var updatedEvent models.Event
	err = context.ShouldBindJSON(&updatedEvent)

	if err != nil {
		respondMessage(context, http.StatusBadRequest, msgInvalidRequestData)
		return
	}

	updatedEvent.ID = eventId
	updatedEvent.UserID = event.UserID
	err = updatedEvent.UpdateEvent()

	if err != nil {
		respondMessage(context, http.StatusInternalServerError, msgUpdateEventFailed)
		return
	}

	respondMessage(context, http.StatusOK, msgEventUpdated)

}

func getEvents(context *gin.Context) {

	events, err := models.GetAllEvents()
	if err != nil {
		respondMessage(context, http.StatusInternalServerError, msgFetchEventsFailed)
		return
	}
	context.JSON(http.StatusOK, events)
}

func createEvent(context *gin.Context) {

	token := context.Request.Header.Get("Authorization")
	if token == "" {
		respondMessage(context, http.StatusUnauthorized, msgTokenRequired)
		return
	}

	userId,err := utils.VerifiToken(token)
	if err != nil {
		respondMessage(context, http.StatusUnauthorized, msgInvalidToken)
		return
	}

	var event models.Event
	err = context.ShouldBindJSON(&event)

	if err != nil {
		respondMessage(context, http.StatusBadRequest, msgInvalidRequestData)
		return
	}

	event.UserID = userId

	err = event.Save()

	if err != nil {
		respondMessage(context, http.StatusInternalServerError, msgCreateEventFailed)
		return
	}
	context.JSON(http.StatusCreated, gin.H{"message": msgEventCreated, "event": event})

}
