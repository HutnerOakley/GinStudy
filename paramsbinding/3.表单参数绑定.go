package main

/*
Form 表单绑定（POST 提交，application/x-www-form-urlencoded）
传统的网页表单提交，或者你之前遇到的 multipart 表单。

请求 Body：username=admin&password=123456
*/

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type LoginForm struct {
	Username string `form:"username" binding:"required"`
	Password string `form:"password" binding:"required,min=6"`
}

func LoginHandler(c *gin.Context) {
	var form LoginForm

	// ShouldBind 能够根据请求的 Content-Type 自动判断是解析表单还是 JSON
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "登录失败: " + err.Error()})
		return
	}
	c.JSON(200, gin.H{"message": "登录成功", "user": form.Username})
}

func main() {
	router := gin.Default()
	router.POST("/login", LoginHandler)
	router.Run("8089")
}
