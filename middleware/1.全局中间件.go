package main

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

func Home(c *gin.Context) {
	fmt.Println("Home")
	c.String(http.StatusOK, "Home")
}

func M1(c *gin.Context) {
	fmt.Println("M1 请求部分")
	c.Abort()
	fmt.Println("M1 响应部分")
}

func M2(c *gin.Context) {
	fmt.Println("M2 请求部分")
	c.Next()
	fmt.Println("M2 响应部分")
}

func GM1(c *gin.Context) {
	fmt.Println("GM1 请求部分")
	c.Next()
	fmt.Println("GM1 响应部分")
}

func GM2(c *gin.Context) {
	fmt.Println("GM2 请求部分")
	c.Next()
	fmt.Println("GM2 响应部分")
}

func AuthMiddleware(c *gin.Context) {

}

func main() {
	router := gin.Default()
	group := router.Group("api")
	group.Use(GM1, GM2)
	group.GET("users", Home)

	router.Run(":8089")
}
