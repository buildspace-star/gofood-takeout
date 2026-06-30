package admin

import (
	"fmt"
	"strings"
	"time"

	"gofood-takeout/internal/model"
	"gofood-takeout/internal/service"
	"gofood-takeout/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
)

type ReportHandler struct {
	svc *service.ReportService
}

func NewReportHandler(svc *service.ReportService) *ReportHandler {
	return &ReportHandler{svc: svc}
}

// TurnoverStatistics godoc
// @Summary      营业额统计
// @Description  按日期范围统计营业额
// @Tags         数据报表
// @Produce      json
// @Security     ApiKeyAuth
// @Param        begin  query  string  true  "开始日期"
// @Param        end    query  string  true  "结束日期"
// @Success      200  {object}  response.Result
// @Router       /admin/report/turnoverStatistics [get]
func (h *ReportHandler) TurnoverStatistics(c *gin.Context) {
	var dto model.DataOverViewQueryDTO
	if err := c.ShouldBindQuery(&dto); err != nil {
		response.Error(c, 0, "参数错误")
		return
	}
	vo, err := h.svc.TurnoverStatistics(dto.Begin, dto.End)
	if err != nil {
		response.Error(c, 0, err.Error())
		return
	}
	response.Success(c, vo)
}

// UserStatistics godoc
// @Summary      用户统计
// @Description  按日期范围统计用户数据
// @Tags         数据报表
// @Produce      json
// @Security     ApiKeyAuth
// @Param        begin  query  string  true  "开始日期"
// @Param        end    query  string  true  "结束日期"
// @Success      200  {object}  response.Result
// @Router       /admin/report/userStatistics [get]
func (h *ReportHandler) UserStatistics(c *gin.Context) {
	var dto model.DataOverViewQueryDTO
	if err := c.ShouldBindQuery(&dto); err != nil {
		response.Error(c, 0, "参数错误")
		return
	}
	vo, err := h.svc.UserStatistics(dto.Begin, dto.End)
	if err != nil {
		response.Error(c, 0, err.Error())
		return
	}
	response.Success(c, vo)
}

// OrdersStatistics godoc
// @Summary      订单统计
// @Description  按日期范围统计订单数据
// @Tags         数据报表
// @Produce      json
// @Security     ApiKeyAuth
// @Param        begin  query  string  true  "开始日期"
// @Param        end    query  string  true  "结束日期"
// @Success      200  {object}  response.Result
// @Router       /admin/report/ordersStatistics [get]
func (h *ReportHandler) OrdersStatistics(c *gin.Context) {
	var dto model.DataOverViewQueryDTO
	if err := c.ShouldBindQuery(&dto); err != nil {
		response.Error(c, 0, "参数错误")
		return
	}
	vo, err := h.svc.OrdersStatistics(dto.Begin, dto.End)
	if err != nil {
		response.Error(c, 0, err.Error())
		return
	}
	response.Success(c, vo)
}

// Top10 godoc
// @Summary      销量排名Top10
// @Description  按日期范围统计销量排名Top10
// @Tags         数据报表
// @Produce      json
// @Security     ApiKeyAuth
// @Param        begin  query  string  true  "开始日期"
// @Param        end    query  string  true  "结束日期"
// @Success      200  {object}  response.Result
// @Router       /admin/report/top10 [get]
func (h *ReportHandler) Top10(c *gin.Context) {
	var dto model.DataOverViewQueryDTO
	if err := c.ShouldBindQuery(&dto); err != nil {
		response.Error(c, 0, "参数错误")
		return
	}
	vo, err := h.svc.Top10(dto.Begin, dto.End)
	if err != nil {
		response.Error(c, 0, err.Error())
		return
	}
	response.Success(c, vo)
}

// Export godoc
// @Summary      导出运营数据报表
// @Description  导出Excel格式的运营数据报表
// @Tags         数据报表
// @Produce      octet-stream
// @Security     ApiKeyAuth
// @Param        begin  query  string  false  "开始日期"
// @Param        end    query  string  false  "结束日期"
// @Success      200  {file}  file
// @Router       /admin/report/export [get]
func (h *ReportHandler) Export(c *gin.Context) {
	begin := c.Query("begin")
	end := c.Query("end")
	if begin == "" || end == "" {
		today := time.Now().Format("2006-01-02")
		begin = today
		end = today
	}

	f := excelize.NewFile()
	sheet := "运营数据报表"
	f.SetSheetName("Sheet1", sheet)

	turnoverVO, _ := h.svc.TurnoverStatistics(begin, end)
	userVO, _ := h.svc.UserStatistics(begin, end)
	orderVO, _ := h.svc.OrdersStatistics(begin, end)
	top10VO, _ := h.svc.Top10(begin, end)

	headers := []string{"日期", "营业额", "用户数", "新增用户", "订单数", "有效订单", "订单完成率", "销量Top10"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, h)
	}

	dates := strings.Split(turnoverVO.DateList, ",")
	turnovers := strings.Split(turnoverVO.TurnoverList, ",")
	totalUsers := strings.Split(userVO.TotalUserList, ",")
	newUsers := strings.Split(userVO.NewUserList, ",")
	orderCounts := strings.Split(orderVO.OrderCountList, ",")
	names := strings.Split(top10VO.NameList, ",")
	numbers := strings.Split(top10VO.NumberList, ",")

	for i, d := range dates {
		row := i + 2
		f.SetCellValue(sheet, fmt.Sprintf("A%d", row), d)
		if i < len(turnovers) {
			f.SetCellValue(sheet, fmt.Sprintf("B%d", row), turnovers[i])
		}
		if i < len(totalUsers) {
			f.SetCellValue(sheet, fmt.Sprintf("C%d", row), totalUsers[i])
		}
		if i < len(newUsers) {
			f.SetCellValue(sheet, fmt.Sprintf("D%d", row), newUsers[i])
		}
		if i < len(orderCounts) {
			f.SetCellValue(sheet, fmt.Sprintf("E%d", row), orderCounts[i])
		}
		if i < len(names) {
			f.SetCellValue(sheet, fmt.Sprintf("H%d", row), fmt.Sprintf("%s(%s)", safeSlice(names, i), safeSlice(numbers, i)))
		}
	}

	f.SetCellValue(sheet, fmt.Sprintf("F%d", len(dates)+2), orderVO.ValidOrderCount)
	f.SetCellValue(sheet, fmt.Sprintf("G%d", len(dates)+2), fmt.Sprintf("%.2f", orderVO.OrderCompletionRate))

	buf, err := f.WriteToBuffer()
	if err != nil {
		response.Error(c, 0, "生成报表失败")
		return
	}

	filename := fmt.Sprintf("运营数据报表_%s_%s.xlsx", begin, end)
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	c.Data(200, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", buf.Bytes())
}

func safeSlice(arr []string, i int) string {
	if i < len(arr) {
		return arr[i]
	}
	return ""
}
