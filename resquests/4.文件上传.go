package main

import (
	"fmt"
	"log"
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

/*
Gin 使处理 multipart 文件上传变得简单直接。框架在 gin.Context 上提供了内置方法来接收上传的文件：

c.FormFile(name) – 通过表单字段名从请求中获取单个文件。
c.MultipartForm() – 解析整个 multipart 表单，可以访问所有上传的文件和字段值。
c.SaveUploadedFile(file, dst) – 一个便捷方法，将接收到的文件保存到磁盘上的目标路径。
*/

func main() {

	router := gin.Default()
	router.MaxMultipartMemory = 8 << 20 // 8MiB

	// 单文件上传
	router.POST("/upload", func(c *gin.Context) {
		// 获取单个文件
		file, err := c.FormFile("file")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		log.Println(file.Filename)

		// 上传文件到指定路径
		dst := filepath.Join("./files", filepath.Base(file.Filename))
		c.SaveUploadedFile(file, dst)

		c.String(http.StatusOK, fmt.Sprintf("'%s' uploaded!", file.Filename))
	})

	// 多文件上传
	router.POST("/Mupload", func(c *gin.Context) {

		// 获取多个文件
		form, err := c.MultipartForm()
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		files := form.File["files"]

		// 上传文件到指定路径
		for _, file := range files {
			log.Println(file.Filename)

			dst := filepath.Join("./files", filepath.Base(file.Filename))
			c.SaveUploadedFile(file, dst)
		}
		c.String(http.StatusOK, fmt.Sprintf("%d files uploaded!", len(files)))
	})

	router.Run(":8089")

}
