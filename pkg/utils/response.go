package utils

import (
	"github.com/gin-gonic/gin"
)

type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

func SuccessResponse(c *gin.Context, data interface{}) {
	c.JSON(200, Response{
		Code:    1,
		Message: "success",
		Data:    data,
	})
}

func ErrorResponse(c *gin.Context, code int, message string) {
	c.JSON(code, Response{
		Code:    2,
		Message: message,
		Data:    nil,
	})
}

func NoAuth(c *gin.Context, message string) {
	ErrorResponse(c, 401, message)
}

func ParamErrorResponse(c *gin.Context, message string) {
	ErrorResponse(c, 422, message)
}

func ServerErrorResponse(c *gin.Context) {
	ErrorResponse(c, 500, "服务器内部错误")
}
