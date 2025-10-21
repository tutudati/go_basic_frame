package v1

import (
	"tcloud_server/internal/controller/api/v1"

	"github.com/gin-gonic/gin"
)

// RegisterUserRoutes 注册用户相关路由
func RegisterUserRoutes(router *gin.RouterGroup) {
	users := router.Group("/users")
	{
		userController := v1.UserController{}
		users.GET("/list", userController.UserList)
	}
}
