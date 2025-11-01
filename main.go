package main

import (
  "net/http"
  "github.com/gin-gonic/gin"
  "go-two/utils"
  
)

func main() {

  r := gin.Default()

  r.GET("/ping", func(c *gin.Context) {
    c.JSON(http.StatusOK, gin.H{
      "message": "pong",
    })
  })

  

  r.GET("/",utils.ShowHello)


  
  r.GET("/getAllData",utils.GetData)
  r.POST("/sendData", utils.SetData)

  r.Run()

// utils.GetData()

}