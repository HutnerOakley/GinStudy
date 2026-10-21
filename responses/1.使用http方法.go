package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func getting(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"METHOD": "GET"})
}

func posting(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"METHOD": "POST"})
}

func putting(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"METHOD": "PUT"})
}

func deleting(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"METHOD": "DELETE"})
}

func patching(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"METHOD": "PATCH"})
}

func heading(c *gin.Context) {
	c.Status(http.StatusOK)
}

func options(c *gin.Context) {
	c.Status(http.StatusOK)
}

func main() {

	router := gin.Default()

	router.GET("/someGet", getting)
	router.POST("/somePost", posting)
	router.PUT("/somePut", putting)
	router.DELETE("/someDelete", deleting)
	router.PATCH("/somePatch", patching)
	router.HEAD("/someHead", heading)
	router.OPTIONS("/someOptions", options)

	router.Run(":8089")

}
