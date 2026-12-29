package middlewares

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/murilloc/event-api/utils"
)

// Authenticate rejects requests without a valid token and stores the
// authenticated user's ID in the context under "userId".
func Authenticate(context *gin.Context) {
	token := context.Request.Header.Get("Authorization")
	if token == "" {
		context.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": utils.MsgTokenRequired})
		return
	}

	userId, err := utils.VerifiToken(token)
	if err != nil {
		context.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": utils.MsgInvalidToken})
		return
	}

	context.Set("userId", userId)
	context.Next()
}
