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
		utils.RespondMessage(context, http.StatusBadRequest, utils.MsgInvalidEventID)
		return
	}

	event, err := models.GetEventByID(eventId)

	if errors.Is(err, sql.ErrNoRows) {
		utils.RespondMessage(context, http.StatusNotFound, utils.MsgEventNotFound)
		return
	}

	if err != nil {
		utils.RespondMessage(context, http.StatusInternalServerError, utils.MsgFetchEventFailed)
		return
	}

	context.JSON(http.StatusOK, event)

}

func deleteEvent(context *gin.Context) {

	eventId, err := strconv.ParseInt(context.Param("id"), 10, 64)

	if err != nil {
		utils.RespondMessage(context, http.StatusBadRequest, utils.MsgInvalidEventID)
		return
	}

	userId := context.GetInt64("userId")
	event, err := models.GetEventByID(eventId)

	if errors.Is(err, sql.ErrNoRows) {
		utils.RespondMessage(context, http.StatusNotFound, utils.MsgEventNotFound)
		return
	}

	if err != nil {
		utils.RespondMessage(context, http.StatusInternalServerError, utils.MsgFetchEventFailed)
		return
	}

	if event.UserID != userId {
		utils.RespondMessage(context, http.StatusUnauthorized, utils.MsgUnauthorizedDelete)
		return
	}

	err = event.DeleteEventById()

	if err != nil {
		utils.RespondMessage(context, http.StatusInternalServerError, utils.MsgDeleteEventFailed)
		return
	}

	utils.RespondMessage(context, http.StatusOK, utils.MsgEventDeleted)

}

func updateEvent(context *gin.Context) {

	eventId, err := strconv.ParseInt(context.Param("id"), 10, 64)

	if err != nil {
		utils.RespondMessage(context, http.StatusBadRequest, utils.MsgInvalidEventID)
		return
	}

	userId := context.GetInt64("userId")
	event, err := models.GetEventByID(eventId)

	if errors.Is(err, sql.ErrNoRows) {
		utils.RespondMessage(context, http.StatusNotFound, utils.MsgEventNotFound)
		return
	}

	if event.UserID != userId {
		utils.RespondMessage(context, http.StatusUnauthorized, utils.MsgUnauthorizedUpdate)
		return
	}

	if err != nil {
		utils.RespondMessage(context, http.StatusInternalServerError, utils.MsgFetchEventFailed)
		return
	}

	var updatedEvent models.Event
	err = context.ShouldBindJSON(&updatedEvent)

	if err != nil {
		utils.RespondMessage(context, http.StatusBadRequest, utils.MsgInvalidRequestData)
		return
	}

	updatedEvent.ID = eventId
	updatedEvent.UserID = event.UserID
	err = updatedEvent.UpdateEvent()

	if err != nil {
		utils.RespondMessage(context, http.StatusInternalServerError, utils.MsgUpdateEventFailed)
		return
	}

	utils.RespondMessage(context, http.StatusOK, utils.MsgEventUpdated)

}

func getEvents(context *gin.Context) {

	events, err := models.GetAllEvents()
	if err != nil {
		utils.RespondMessage(context, http.StatusInternalServerError, utils.MsgFetchEventsFailed)
		return
	}
	context.JSON(http.StatusOK, events)
}

func createEvent(context *gin.Context) {

	var event models.Event
	err := context.ShouldBindJSON(&event)

	if err != nil {
		utils.RespondMessage(context, http.StatusBadRequest, utils.MsgInvalidRequestData)
		return
	}

	userId := context.GetInt64("userId")

	event.UserID = userId

	err = event.Save()

	if err != nil {
		utils.RespondMessage(context, http.StatusInternalServerError, utils.MsgCreateEventFailed)
		return
	}
	context.JSON(http.StatusCreated, gin.H{"message": utils.MsgEventCreated, "event": event})

}
