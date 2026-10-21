package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func listUsers(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"action": "listUsers"})
}

func getUser(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"action": "getUser"})
}

func listPosts(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"action": "listPosts"})
}

func getPost(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"action": "getPost"})
}

func main() {
	router := gin.Default()

	api := router.Group("/api")
	{
		// /api/v1/users
		v1 := api.Group("/v1")
		{
			users := v1.Group("/users")
			users.GET("/", listUsers)
			users.GET("/:id", getUser)
		}

		// /api/v1/posts
		posts := v1.Group("/posts")
		posts.GET("/", listPosts)
		posts.GET("/:id", getPost)
	}
}
