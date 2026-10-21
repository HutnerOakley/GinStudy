package main

/*
使用 c.PostForm() 和 c.DefaultPostForm() 来读取表单提交的值。这些方法适用于 application/x-www-form-urlencoded 和 multipart/form-data 内容类型——这是浏览器提交表单数据的两种标准方式。

c.PostForm("field") 返回值，如果字段不存在则返回空字符串。
c.DefaultPostForm("field", "fallback") 返回值，如果字段不存在则返回指定的默认值。
*/

import "github.com/gin-gonic/gin"

func main() {
	router := gin.Default()

	router.POST("/form_post", func(c *gin.Context) {
		message := c.PostForm("message")
		nick := c.DefaultPostForm("nick", "anonymous")

		c.JSON(200, gin.H{
			"status":  "posted",
			"message": message,
			"nick":    nick,
		})
	})

	router.Run(":8089")
}
