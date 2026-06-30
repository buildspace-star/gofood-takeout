package admin

import (
	"gofood-takeout/internal/repository"
	"gofood-takeout/pkg/response"

	"github.com/gin-gonic/gin"
)

type ShopHandler struct {
	redisRepo *repository.RedisRepo
}

func NewShopHandler(redisRepo *repository.RedisRepo) *ShopHandler {
	return &ShopHandler{redisRepo: redisRepo}
}

// UpdateStatus godoc
// @Summary      设置店铺营业状态
// @Description  设置店铺营业状态 1营业 0打烊
// @Tags         店铺管理
// @Produce      json
// @Security     ApiKeyAuth
// @Param        status  path  int  true  "状态 1营业 0打烊"
// @Success      200  {object}  response.Result
// @Router       /admin/shop/{status} [put]
func (h *ShopHandler) UpdateStatus(c *gin.Context) {
	status := c.Param("status")
	h.redisRepo.Set("SHOP_STATUS", status)
	response.Success(c, nil)
}

// GetStatus godoc
// @Summary      获取店铺营业状态
// @Description  获取店铺营业状态
// @Tags         店铺管理
// @Produce      json
// @Security     ApiKeyAuth
// @Success      200  {object}  response.Result
// @Router       /admin/shop/status [get]
func (h *ShopHandler) GetStatus(c *gin.Context) {
	status, _ := h.redisRepo.Get("SHOP_STATUS")
	if status == "" {
		status = "1"
	}
	response.Success(c, status)
}
