package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

/*
Gin 支持两种类型的路径参数，让你可以直接从 URL 中捕获值：
:name —— 匹配单个路径段。例如，/user/:name 匹配 /user/john，但不匹配 /user/ 或 /user。
*action —— 匹配前缀之后的所有内容，包括斜杠。例如，/user/:name/*action 匹配 /user/john/send 和 /user/john/。捕获的值包含前导 /。
在处理函数内使用 c.Param("name") 来获取路径参数的值。
*/

func main() {

	router := gin.Default()

	router.GET("/users/:name", func(c *gin.Context) {
		name := c.Param("name")
		c.String(http.StatusOK, "Hello %s", name)
	})

	router.GET("/users/:name/*action", func(c *gin.Context) {
		name := c.Param("name")
		action := c.Param("action")
		message := name + " is " + action
		c.String(http.StatusOK, message)
	})

	router.Run(":8089")
}
