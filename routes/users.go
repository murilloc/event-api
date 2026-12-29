package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/murilloc/event-api/models"
	"github.com/murilloc/event-api/utils"
)

func signup(context *gin.Context) {
	var user models.User
	err := context.ShouldBindJSON(&user)
	if err != nil {
		utils.RespondMessage(context, http.StatusBadRequest, utils.MsgInvalidRequestData)
		return
	}
	err = user.Save()
	if err != nil {
		utils.RespondMessage(context, http.StatusInternalServerError, utils.MsgCreateUserFailed)
		return
	}
	utils.RespondMessage(context, http.StatusCreated, utils.MsgUserCreated)
}

func login(context *gin.Context) {
	var user models.User

	err := context.ShouldBindJSON(&user)
	if err != nil {
		utils.RespondMessage(context, http.StatusBadRequest, utils.MsgInvalidRequestData)
		return
	}

	err = user.ValidateCredentials()
	if err != nil {
		utils.RespondMessage(context, http.StatusUnauthorized, utils.MsgInvalidCredentials)
		return
	}

	token, err := utils.GenerateToken(user.Email, user.ID)
	if err != nil {
		utils.RespondMessage(context, http.StatusInternalServerError, utils.MsgLoginFailed)
		return
	}
	context.JSON(http.StatusOK, gin.H{"message": utils.MsgLoginSuccess, "token": token})

}
