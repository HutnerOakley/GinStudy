package main

/*
Path 参数绑定（URL 路径中的变量）
RESTful 风格开发中，经常把 ID 放在路径里，比如 /user/123。

请求 URL：/user/123
*/

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserPath struct {
	ID int `uri:"id" binding:"required,gt=0"` // gt=0 表示必须大于 0
}

func GetUserHandler(c *gin.Context) {
	var path UserPath

	// ShouldBindUri 专门用于绑定路径参数
	if err := c.ShouldBindUri(&path); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "获取用户成功", "id": path.ID})
}

func main() {
	router := gin.Default()
	router.GET("/user/:id", GetUserHandler)
	router.Run(":8089")
}
