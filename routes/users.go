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
		respondMessage(context, http.StatusBadRequest, msgInvalidRequestData)
		return
	}
	err = user.Save()
	if err != nil {
		respondMessage(context, http.StatusInternalServerError, msgCreateUserFailed)
		return
	}
	respondMessage(context, http.StatusCreated, msgUserCreated)
}

func login(context *gin.Context) {
	var user models.User

	err := context.ShouldBindJSON(&user)
	if err != nil {
		respondMessage(context, http.StatusBadRequest, msgInvalidRequestData)
		return
	}

	err = user.ValidateCredentials()
	if err != nil {
		respondMessage(context, http.StatusUnauthorized, msgInvalidCredentials)
		return
	}

	token, err := utils.GenerateToken(user.Email, user.ID)
	if err != nil {
		respondMessage(context, http.StatusInternalServerError, msgLoginFailed)
		return
	}
	context.JSON(http.StatusOK, gin.H{"message": msgLoginSuccess, "token": token})

}
