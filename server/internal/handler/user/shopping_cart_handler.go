package user

import (
	"gofood-takeout/internal/model"
	"gofood-takeout/internal/service"
	"gofood-takeout/pkg/response"

	"github.com/gin-gonic/gin"
)

type ShoppingCartHandler struct {
	svc *service.ShoppingCartService
}

func NewShoppingCartHandler(svc *service.ShoppingCartService) *ShoppingCartHandler {
	return &ShoppingCartHandler{svc: svc}
}

// Add godoc
// @Summary      添加购物车
// @Description  添加菜品或套餐到购物车
// @Tags         C端购物车
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        body  body  model.ShoppingCartDTO  true  "购物车信息"
// @Success      200  {object}  response.Result
// @Router       /user/shoppingCart/add [post]
func (h *ShoppingCartHandler) Add(c *gin.Context) {
	var dto model.ShoppingCartDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		response.Error(c, 0, "参数错误")
		return
	}
	userID, _ := c.Get("currentUserId")
	if err := h.svc.Add(userID.(int64), dto); err != nil {
		response.Error(c, 0, err.Error())
		return
	}
	response.Success(c, nil)
}

// List godoc
// @Summary      查看购物车
// @Description  查询当前用户购物车列表
// @Tags         C端购物车
// @Produce      json
// @Security     ApiKeyAuth
// @Success      200  {object}  response.Result
// @Router       /user/shoppingCart/list [get]
func (h *ShoppingCartHandler) List(c *gin.Context) {
	userID, _ := c.Get("currentUserId")
	list, err := h.svc.List(userID.(int64))
	if err != nil {
		response.Error(c, 0, err.Error())
		return
	}
	response.Success(c, list)
}

// Clean godoc
// @Summary      清空购物车
// @Description  清空当前用户购物车
// @Tags         C端购物车
// @Produce      json
// @Security     ApiKeyAuth
// @Success      200  {object}  response.Result
// @Router       /user/shoppingCart/clean [delete]
func (h *ShoppingCartHandler) Clean(c *gin.Context) {
	userID, _ := c.Get("currentUserId")
	if err := h.svc.Clean(userID.(int64)); err != nil {
		response.Error(c, 0, err.Error())
		return
	}
	response.Success(c, nil)
}

// Sub godoc
// @Summary      减少购物车商品
// @Description  减少购物车中菜品或套餐数量
// @Tags         C端购物车
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        body  body  model.ShoppingCartDTO  true  "购物车信息"
// @Success      200  {object}  response.Result
// @Router       /user/shoppingCart/sub [post]
func (h *ShoppingCartHandler) Sub(c *gin.Context) {
	var dto model.ShoppingCartDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		response.Error(c, 0, "参数错误")
		return
	}
	userID, _ := c.Get("currentUserId")
	if err := h.svc.Sub(userID.(int64), dto); err != nil {
		response.Error(c, 0, err.Error())
		return
	}
	response.Success(c, nil)
}
