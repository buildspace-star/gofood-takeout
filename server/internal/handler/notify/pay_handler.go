package notify

import (
	"gofood-takeout/internal/service"

	"github.com/gin-gonic/gin"
)

type PayNotifyHandler struct {
	svc *service.OrderService
}

func NewPayNotifyHandler(svc *service.OrderService) *PayNotifyHandler {
	return &PayNotifyHandler{svc: svc}
}

// PaySuccess godoc
// @Summary      支付成功回调
// @Description  支付成功回调通知
// @Tags         支付通知
// @Accept       json
// @Success      200  {string}  string
// @Router       /notify/paySuccess [post]
func (h *PayNotifyHandler) PaySuccess(c *gin.Context) {
	var body struct {
		OrderNumber string `json:"orderNumber"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.String(200, "FAIL")
		return
	}
	if err := h.svc.PaySuccess(body.OrderNumber); err != nil {
		c.String(200, "FAIL")
		return
	}
	c.String(200, "SUCCESS")
}
