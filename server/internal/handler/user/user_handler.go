package user

import (
	"gofood-takeout/internal/model"
	"gofood-takeout/internal/service"
	"gofood-takeout/pkg/response"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	svc *service.UserService
}

func NewUserHandler(svc *service.UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

// SendCode godoc
// @Summary      发送邮箱验证码
// @Description  发送点餐端邮箱登录验证码
// @Tags         C端用户
// @Accept       json
// @Produce      json
// @Param        body  body  model.UserSendCodeDTO  true  "邮箱信息"
// @Success      200  {object}  response.Result
// @Router       /user/user/sendCode [post]
func (h *UserHandler) SendCode(c *gin.Context) {
	var dto model.UserSendCodeDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		response.Error(c, 0, "参数错误")
		return
	}
	if err := h.svc.SendLoginCode(dto.Email); err != nil {
		response.Error(c, 0, err.Error())
		return
	}
	response.Success(c, "验证码已发送")
}

// Login godoc
// @Summary      用户登录
// @Description  邮箱验证码登录
// @Tags         C端用户
// @Accept       json
// @Produce      json
// @Param        body  body  model.UserLoginDTO  true  "登录信息"
// @Success      200  {object}  response.Result
// @Router       /user/user/login [post]
func (h *UserHandler) Login(c *gin.Context) {
	var dto model.UserLoginDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		response.Error(c, 0, "参数错误")
		return
	}
	vo, err := h.svc.Login(dto)
	if err != nil {
		response.Error(c, 0, err.Error())
		return
	}
	response.Success(c, vo)
}
