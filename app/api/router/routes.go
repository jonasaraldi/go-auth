package router

import (
	"github.com/gin-gonic/gin"
	"github.com/jonasaraldi/go-auth/app/api/controllers/auth"
)

func InitializeRoutes(router *gin.Engine) {
	basePath := "/api/v1"
	v1 := router.Group(basePath)
	{
		v1.POST("/auth/signin", auth.SignIn)
	}
}
