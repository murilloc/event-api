package routes

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/murilloc/event-api/models"
	"github.com/murilloc/event-api/utils"
)

func registerForEvent(context *gin.Context) {

	userID := context.GetInt64("userId")
	eventId, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		utils.RespondMessage(context, http.StatusBadRequest, utils.MsgInvalidRequestData)
	}

	event, err := models.GetEventByID(eventId)
	if err != nil {
		utils.RespondMessage(context, http.StatusInternalServerError, utils.MsgFetchEventFailed)
		return
	}

	err = event.Register(userID)
	if err != nil {
		utils.RespondMessage(context, http.StatusInternalServerError, utils.MsgEventUserRegisterFaliled)
		return

	}

	utils.RespondMessage(context, http.StatusCreated, utils.MsgEventUserRegistered)

}

func cancelRegistration(context *gin.Context) {

	userID := context.GetInt64("userId")
	eventId, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		utils.RespondMessage(context, http.StatusBadRequest, utils.MsgInvalidRequestData)
	}

	var event models.Event
	event.ID = eventId

	err = event.CancelRegistration(userID)
	if err != nil {
		utils.RespondMessage(context, http.StatusInternalServerError, utils.MsgEventUserCancelFailed)
		return
	}

	utils.RespondMessage(context, http.StatusOK, utils.MsgEventUserCanceled)

}
