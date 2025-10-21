package v1

import (
	"tcloud_server/pkg/response"
	"tcloud_server/pkg/utils"
	"tcloud_server/pkg/validator"

	"github.com/gin-gonic/gin"
)

type UserController struct {
}

func (uc UserController) UserList(c *gin.Context) {
	userRequest, err := validator.UserValidator{}.UserList(c)
	if err != nil {
		utils.ParamErrorResponse(c, err.Error())
		return
	}
	utils.SuccessResponse(c, &response.PageResponse{
		PageNo:   userRequest.PageNo,
		PageSize: userRequest.PageSize,
		Item:     []response.UserResponse{},
		Total:    0,
	})
}
