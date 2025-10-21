package validator

import (
	"github.com/gin-gonic/gin"
	"tcloud_server/pkg/request"
)

type UserValidator struct {
}

func (receiver UserValidator) UserList(ctx *gin.Context) (req *request.UserPageRequest, err error) {
	req = &request.UserPageRequest{}
	err = ctx.ShouldBindQuery(req)
	return req, err
}
