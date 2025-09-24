package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	user_service "github.com/jonasaraldi/go-auth/domain/users"
	"github.com/jonasaraldi/go-auth/dtos"
)

func main() {
	r := gin.Default()

	r.POST("/auth", func(c *gin.Context) {

		var loginDto dtos.LoginDto
		err := c.ShouldBindJSON(&loginDto)

		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		result, err := user_service.Auth(loginDto)
		if err != nil {
			c.JSON(401, gin.H{
				"message": err.Error(),
			})
			return
		}

		c.JSON(200, result)
	})

	r.Run()
}
