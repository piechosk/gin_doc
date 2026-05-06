package handler

import (
	"example.com/m/dto"
	"github.com/gin-gonic/gin"
)

// @Tag 用户模块
type User struct {
}

// @Summary 修改用户
// @Description 修改用户的描述
func (this *User) PostUser(c *gin.Context, req *dto.PostUserReq) (*dto.Result[dto.UserResp], error) {
	return &dto.Result[dto.UserResp]{
		Code:    200,
		Message: "OK",
		Data:    dto.UserResp{ID: req.ID, Name: "张三"},
	}, nil
}

// @Summary 查看用户
// @Description 查看用户的描述
func (this *User) GetUser(c *gin.Context, req *dto.GetUserReq) (*dto.Result[dto.UserResp], error) {
	return &dto.Result[dto.UserResp]{
		Code:    200,
		Message: "OK",
		Data:    dto.UserResp{ID: req.ID, Name: "张三"},
	}, nil
}

// @Summary 搜索用户
// @Description 搜索用户的描述
func (this *User) SearchUserList(c *gin.Context, req *dto.GetUserPageListReq) (*dto.Result[dto.UserResp], error) {
	return &dto.Result[dto.UserResp]{
		Code:    200,
		Message: "OK",
		Data:    dto.UserResp{ID: req.ID, Name: "张三"},
	}, nil
}
