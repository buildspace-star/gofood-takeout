package admin

import (
	"time"

	"gofood-takeout/internal/model"
	"gofood-takeout/pkg/response"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type WorkSpaceHandler struct {
	db *gorm.DB
}

func NewWorkSpaceHandler(db *gorm.DB) *WorkSpaceHandler {
	return &WorkSpaceHandler{db: db}
}

// BusinessData godoc
// @Summary      今日运营数据
// @Description  查询今日营业额、有效订单、订单完成率、平均客单价、新增用户
// @Tags         工作台
// @Produce      json
// @Security     ApiKeyAuth
// @Success      200  {object}  response.Result
// @Router       /admin/workspace/businessData [get]
func (h *WorkSpaceHandler) BusinessData(c *gin.Context) {
	today := time.Now().Format("2006-01-02")
	var turnover float64
	h.db.Model(&model.Orders{}).Where("status IN ? AND order_time >= ? AND order_time <= ?", []int{4, 5}, today+" 00:00:00", today+" 23:59:59").Select("COALESCE(SUM(amount),0)").Scan(&turnover)
	var validOrder, totalOrder int64
	h.db.Model(&model.Orders{}).Where("status IN ? AND order_time >= ? AND order_time <= ?", []int{4, 5}, today+" 00:00:00", today+" 23:59:59").Count(&validOrder)
	h.db.Model(&model.Orders{}).Where("order_time >= ? AND order_time <= ?", today+" 00:00:00", today+" 23:59:59").Count(&totalOrder)
	var rate float64
	if totalOrder > 0 {
		rate = float64(validOrder) / float64(totalOrder)
	}
	var unitPrice float64
	if validOrder > 0 {
		unitPrice = turnover / float64(validOrder)
	}
	var newUsers int64
	h.db.Model(&model.User{}).Where("create_time >= ? AND create_time <= ?", today+" 00:00:00", today+" 23:59:59").Count(&newUsers)
	response.Success(c, model.BusinessDataVO{
		Turnover:            turnover,
		ValidOrderCount:     int(validOrder),
		OrderCompletionRate: rate,
		UnitPrice:           unitPrice,
		NewUsers:            int(newUsers),
	})
}

// OverviewOrders godoc
// @Summary      订单概览
// @Description  查询今日各状态订单数量
// @Tags         工作台
// @Produce      json
// @Security     ApiKeyAuth
// @Success      200  {object}  response.Result
// @Router       /admin/workspace/overviewOrders [get]
func (h *WorkSpaceHandler) OverviewOrders(c *gin.Context) {
	today := time.Now().Format("2006-01-02")
	countByStatus := func(statuses []int) int64 {
		var count int64
		h.db.Model(&model.Orders{}).Where("status IN ? AND order_time >= ? AND order_time <= ?", statuses, today+" 00:00:00", today+" 23:59:59").Count(&count)
		return count
	}
	response.Success(c, model.OrderOverViewVO{
		WaitingOrders:   int(countByStatus([]int{2})),
		DeliveredOrders: int(countByStatus([]int{3})),
		CompletedOrders: int(countByStatus([]int{5})),
		CancelledOrders: int(countByStatus([]int{6})),
		AllOrders:       int(countByStatus([]int{1, 2, 3, 4, 5, 6})),
	})
}

// OverviewDishes godoc
// @Summary      菜品概览
// @Description  查询已起售和已停售菜品数量
// @Tags         工作台
// @Produce      json
// @Security     ApiKeyAuth
// @Success      200  {object}  response.Result
// @Router       /admin/workspace/overviewDishes [get]
func (h *WorkSpaceHandler) OverviewDishes(c *gin.Context) {
	var sold, discontinued int64
	h.db.Model(&model.Dish{}).Where("status = 1").Count(&sold)
	h.db.Model(&model.Dish{}).Where("status = 0").Count(&discontinued)
	response.Success(c, model.DishOverViewVO{Sold: int(sold), Discontinued: int(discontinued)})
}

// OverviewSetmeals godoc
// @Summary      套餐概览
// @Description  查询已起售和已停售套餐数量
// @Tags         工作台
// @Produce      json
// @Security     ApiKeyAuth
// @Success      200  {object}  response.Result
// @Router       /admin/workspace/overviewSetmeals [get]
func (h *WorkSpaceHandler) OverviewSetmeals(c *gin.Context) {
	var sold, discontinued int64
	h.db.Model(&model.Setmeal{}).Where("status = 1").Count(&sold)
	h.db.Model(&model.Setmeal{}).Where("status = 0").Count(&discontinued)
	response.Success(c, model.SetmealOverViewVO{Sold: int(sold), Discontinued: int(discontinued)})
}
