package user

import (
	"strconv"

	"gofood-takeout/internal/model"
	"gofood-takeout/internal/service"
	"gofood-takeout/pkg/response"

	"github.com/gin-gonic/gin"
)

type OrderHandler struct {
	svc *service.OrderService
}

func NewOrderHandler(svc *service.OrderService) *OrderHandler {
	return &OrderHandler{svc: svc}
}

// Submit godoc
// @Summary      提交订单
// @Description  用户提交订单
// @Tags         C端订单
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        body  body  model.OrderSubmitDTO  true  "订单信息"
// @Success      200  {object}  response.Result
// @Router       /user/order/submit [post]
func (h *OrderHandler) Submit(c *gin.Context) {
	var dto model.OrderSubmitDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		response.Error(c, 0, "参数错误")
		return
	}
	userID, _ := c.Get("currentUserId")
	vo, err := h.svc.Submit(userID.(int64), dto)
	if err != nil {
		response.Error(c, 0, err.Error())
		return
	}
	response.Success(c, vo)
}

// Payment godoc
// @Summary      订单支付
// @Description  模拟订单支付
// @Tags         C端订单
// @Produce      json
// @Security     ApiKeyAuth
// @Success      200  {object}  response.Result
// @Router       /user/order/payment [put]
func (h *OrderHandler) Payment(c *gin.Context) {
	response.Success(c, nil)
}

// HistoryOrders godoc
// @Summary      历史订单
// @Description  查询当前用户历史订单
// @Tags         C端订单
// @Produce      json
// @Security     ApiKeyAuth
// @Param        page      query  int  false  "页码"
// @Param        pageSize  query  int  false  "每页数量"
// @Success      200  {object}  response.Result
// @Router       /user/order/historyOrders [get]
func (h *OrderHandler) HistoryOrders(c *gin.Context) {
	page, pageSize := 1, 10
	if p, _ := strconv.Atoi(c.Query("page")); p > 0 {
		page = p
	}
	if ps, _ := strconv.Atoi(c.Query("pageSize")); ps > 0 {
		pageSize = ps
	}
	userID, _ := c.Get("currentUserId")
	result, err := h.svc.UserPageQuery(userID.(int64), nil, page, pageSize)
	if err != nil {
		response.Error(c, 0, err.Error())
		return
	}
	response.Success(c, result)
}

// OrderDetail godoc
// @Summary      订单详情
// @Description  根据订单ID查询订单详情
// @Tags         C端订单
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id  path  int  true  "订单ID"
// @Success      200  {object}  response.Result
// @Router       /user/order/orderDetail/{id} [get]
func (h *OrderHandler) OrderDetail(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	vo, err := h.svc.FindByID(id)
	if err != nil {
		response.Error(c, 0, "订单不存在")
		return
	}
	response.Success(c, vo)
}

// Cancel godoc
// @Summary      取消订单
// @Description  用户取消订单
// @Tags         C端订单
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id  path  int  true  "订单ID"
// @Success      200  {object}  response.Result
// @Router       /user/order/cancel/{id} [put]
func (h *OrderHandler) Cancel(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	userID, _ := c.Get("currentUserId")
	if err := h.svc.UserCancel(userID.(int64), id); err != nil {
		response.Error(c, 0, err.Error())
		return
	}
	response.Success(c, nil)
}

// Repetition godoc
// @Summary      再来一单
// @Description  将订单中的菜品重新加入购物车
// @Tags         C端订单
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id  path  int  true  "订单ID"
// @Success      200  {object}  response.Result
// @Router       /user/order/repetition/{id} [post]
func (h *OrderHandler) Repetition(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	userID, _ := c.Get("currentUserId")
	if err := h.svc.Repetition(userID.(int64), id); err != nil {
		response.Error(c, 0, err.Error())
		return
	}
	response.Success(c, nil)
}

// Reminder godoc
// @Summary      催单
// @Description  用户催单提醒
// @Tags         C端订单
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id  path  int  true  "订单ID"
// @Success      200  {object}  response.Result
// @Router       /user/order/reminder/{id} [get]
func (h *OrderHandler) Reminder(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	h.svc.Reminder(id)
	response.Success(c, nil)
}
