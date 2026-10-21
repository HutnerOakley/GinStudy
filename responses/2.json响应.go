package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// 自定义响应类型
type Response struct {
	Code int    `json:"code"`
	Data any    `json:"data"`
	Msg  string `json:"msg"`
}

type Code int

const (
	RoleErrCode    Code = 1001
	NetworkErrCode Code = 1002
)

var codeMsg = map[Code]string{
	RoleErrCode:    "权限错误",
	NetworkErrCode: "网络错误",
}

// 响应方法
func response(c *gin.Context, r Response) {
	c.JSON(http.StatusOK, r)
}

func Ok(c *gin.Context, data any, msg string) {
	response(c, Response{
		Code: 0,
		Data: data,
		Msg:  msg,
	})
}

func OkWithData(c *gin.Context, data any) {
	Ok(c, data, "success")
}

func OkWithMsg(c *gin.Context, msg string) {
	Ok(c, map[string]any{}, msg)
}

func Fail(c *gin.Context, code int, data any, msg string) {
	response(c, Response{
		Code: code,
		Data: data,
		Msg:  msg,
	})
}

func FailWithMsg(c *gin.Context, msg string) {
	response(c, Response{
		Code: 7,
		Data: nil,
		Msg:  msg,
	})
}

func FailWithCode(c *gin.Context, code Code) {

	// 根据code找对应的msg
	msg, ok := codeMsg[code]
	if !ok {
		msg = "未知错误"
	}
	response(c, Response{
		Code: int(code),
		Data: nil,
		Msg:  msg,
	})
}

func main() {

	router := gin.Default()

	router.GET("/login", func(c *gin.Context) {
		OkWithMsg(c, "登录成功")
	})

	router.POST("/users", func(c *gin.Context) {
		OkWithData(c, map[string]any{
			"name": "amin",
			"age":  18,
		})
	})

	router.GET("/users/", func(c *gin.Context) {
		FailWithMsg(c, "参数错误")
	})

	router.GET("/users/:name", func(c *gin.Context) {
		FailWithCode(c, 1002)
	})

	router.Run(":8089")

}
