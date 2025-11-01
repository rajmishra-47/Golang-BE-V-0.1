package utils

import (
  "net/http"
  "github.com/gin-gonic/gin"
  "go-two/models"
)

func ShowHello(c *gin.Context){
	c.String(http.StatusOK,"Hello From Go")
  }

func SendPayload(c *gin.Context){
	var payLoad models.User

	if err := c.BindJSON(&payLoad); err != nil {
		return
	}

	c.String(http.StatusCreated,"Created")
  }