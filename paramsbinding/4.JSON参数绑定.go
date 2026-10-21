package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

/*
JSON 参数绑定（最常用的前后端分离场景）
POST 请求，Content-Type 为 application/json。
*/

type CreateUserReq struct {
	Name  string `json:"name" binding:"required"`
	Age   int    `json:"age" binding:"required,gte=0,lte=150"` // gte 大于等于，lte 小于等于
	Email string `json:"email" binding:"omitempty,email"`      // omitempty 表示可传可不传，传了就必须是合法邮箱
}

func CreateUserHandler(c *gin.Context) {
	var req CreateUserReq

	//  ShouldBindJSON 专门用于绑定 JSON，或者直接用 ShouldBind 也可以
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "数据校验失败: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "创建成功", "data": req})
}

func main() {
	router := gin.Default()
	router.POST("/register", CreateUserHandler)
	router.Run(":8089")
}
