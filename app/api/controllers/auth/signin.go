package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jonasaraldi/go-auth/app/api/models"
	user_service "github.com/jonasaraldi/go-auth/domain/users"
)

func SignIn(ctx *gin.Context) {
	var loginDto models.LoginDto
	err := ctx.BindJSON(&loginDto)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := user_service.Auth(loginDto)
	if err != nil {
		ctx.JSON(401, gin.H{
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(200, result)
}
