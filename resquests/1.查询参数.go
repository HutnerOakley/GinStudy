package main

/*
查询字符串参数是出现在 URL 中 ? 后面的键值对（例如 /search?q=gin&page=2）。Gin 提供了两种方法来读取它们：
c.Query("key") 返回查询参数的值，如果键不存在则返回空字符串。
c.DefaultQuery("key", "default") 返回值，如果键不存在则返回指定的默认值。
*/

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {

	router := gin.Default()

	// http://127.0.0.1:8089/welcome?lastname=123&keys=1234
	router.GET("/welcome", func(c *gin.Context) {
		firstname := c.DefaultQuery("firstname", "test")
		lastname := c.Query("lastname")
		keyList := c.QueryArray("keys")
		c.String(http.StatusOK, "Hello %s %s %s!", firstname, lastname, keyList)
	})

	router.GET("/welcome", func(c *gin.Context) {})

	router.Run(":8089")
}
