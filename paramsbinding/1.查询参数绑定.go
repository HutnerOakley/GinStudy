package main

/*
Query 参数绑定（GET 请求，URL ? 后面的参数）
这是最常见的 GET 请求参数，比如分页、搜索。

请求 URL：/search?keyword=gin&page=1
*/

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type searchQuery struct {
	Keyword string `form:"keyword" binding:"required"` // 必须传keyword
	Page    int    `form:"page,default=1"`             // 不传默认是1
}

func SearchHandler(c *gin.Context) {

	var query searchQuery

	// ShouldBindQuery 专门用于绑定 URL 上的 Query 参数
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误: " + err.Error()})
		return
	}

	c.JSON(200, gin.H{
		"message": "搜索成功",
		"keyword": query.Keyword,
		"page":    query.Page,
	})
}

func main() {

	router := gin.Default()
	router.GET("/search", SearchHandler)
	router.Run(":8089")
}
