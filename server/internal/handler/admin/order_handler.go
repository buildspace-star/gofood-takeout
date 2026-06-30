package admin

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

// ConditionSearch godoc
// @Summary      订单条件搜索
// @Description  管理端订单条件搜索分页
// @Tags         订单管理
// @Produce      json
// @Security     ApiKeyAuth
// @Param        number     query  string  false  "订单号"
// @Param        phone      query  string  false  "手机号"
// @Param        beginTime  query  string  false  "开始时间"
// @Param        endTime    query  string  false  "结束时间"
// @Param        status     query  int     false  "订单状态"
// @Param        page       query  int     true   "页码"
// @Param        pageSize   query  int     true   "每页数量"
// @Success      200  {object}  response.Result
// @Router       /admin/order/conditionSearch [get]
func (h *OrderHandler) ConditionSearch(c *gin.Context) {
	var dto model.OrderPageQueryDTO
	if err := c.ShouldBindQuery(&dto); err != nil {
		response.Error(c, 0, "参数错误")
		return
	}
	result, err := h.svc.AdminPageQuery(dto)
	if err != nil {
		response.Error(c, 0, err.Error())
		return
	}
	response.Success(c, result)
}

// Statistics godoc
// @Summary      各状态订单数量统计
// @Description  查询待接单、待派送、派送中订单数量
// @Tags         订单管理
// @Produce      json
// @Security     ApiKeyAuth
// @Success      200  {object}  response.Result
// @Router       /admin/order/statistics [get]
func (h *OrderHandler) Statistics(c *gin.Context) {
	vo, err := h.svc.Statistics()
	if err != nil {
		response.Error(c, 0, err.Error())
		return
	}
	response.Success(c, vo)
}

// Details godoc
// @Summary      查询订单详情
// @Description  根据订单ID查询订单详情
// @Tags         订单管理
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id  path  int  true  "订单ID"
// @Success      200  {object}  response.Result
// @Router       /admin/order/details/{id} [get]
func (h *OrderHandler) Details(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	vo, err := h.svc.FindByID(id)
	if err != nil {
		response.Error(c, 0, "订单不存在")
		return
	}
	response.Success(c, vo)
}

// Confirm godoc
// @Summary      接单
// @Description  商家接单
// @Tags         订单管理
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        body  body  model.OrdersConfirmDTO  true  "接单信息"
// @Success      200  {object}  response.Result
// @Router       /admin/order/confirm [put]
func (h *OrderHandler) Confirm(c *gin.Context) {
	var dto model.OrdersConfirmDTO
	if err := c.ShouldBind(&dto); err != nil {
		response.Error(c, 0, "参数错误")
		return
	}
	if err := h.svc.Confirm(dto.ID); err != nil {
		response.Error(c, 0, err.Error())
		return
	}
	response.Success(c, nil)
}

// Rejection godoc
// @Summary      拒单
// @Description  商家拒单
// @Tags         订单管理
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        body  body  model.OrdersRejectionDTO  true  "拒单信息"
// @Success      200  {object}  response.Result
// @Router       /admin/order/rejection [put]
func (h *OrderHandler) Rejection(c *gin.Context) {
	var dto model.OrdersRejectionDTO
	if err := c.ShouldBind(&dto); err != nil {
		response.Error(c, 0, "参数错误")
		return
	}
	if err := h.svc.Rejection(dto.ID, dto.RejectionReason); err != nil {
		response.Error(c, 0, err.Error())
		return
	}
	response.Success(c, nil)
}

// Cancel godoc
// @Summary      取消订单
// @Description  管理端取消订单
// @Tags         订单管理
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        body  body  model.OrdersCancelDTO  true  "取消信息"
// @Success      200  {object}  response.Result
// @Router       /admin/order/cancel [put]
func (h *OrderHandler) Cancel(c *gin.Context) {
	var dto model.OrdersCancelDTO
	if err := c.ShouldBind(&dto); err != nil {
		response.Error(c, 0, "参数错误")
		return
	}
	if err := h.svc.Cancel(dto.ID, dto.CancelReason); err != nil {
		response.Error(c, 0, err.Error())
		return
	}
	response.Success(c, nil)
}

// Delivery godoc
// @Summary      派送订单
// @Description  商家派送订单
// @Tags         订单管理
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id  path  int  true  "订单ID"
// @Success      200  {object}  response.Result
// @Router       /admin/order/delivery/{id} [put]
func (h *OrderHandler) Delivery(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := h.svc.Delivery(id); err != nil {
		response.Error(c, 0, err.Error())
		return
	}
	response.Success(c, nil)
}

// Complete godoc
// @Summary      完成订单
// @Description  商家完成订单
// @Tags         订单管理
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id  path  int  true  "订单ID"
// @Success      200  {object}  response.Result
// @Router       /admin/order/complete/{id} [put]
func (h *OrderHandler) Complete(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := h.svc.Complete(id); err != nil {
		response.Error(c, 0, err.Error())
		return
	}
	response.Success(c, nil)
}
