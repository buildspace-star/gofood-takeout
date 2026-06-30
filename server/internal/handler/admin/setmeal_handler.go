package admin

import (
	"strconv"

	"gofood-takeout/internal/model"
	"gofood-takeout/internal/service"
	"gofood-takeout/pkg/response"

	"github.com/gin-gonic/gin"
)

type SetmealHandler struct {
	svc *service.SetmealService
}

func NewSetmealHandler(svc *service.SetmealService) *SetmealHandler {
	return &SetmealHandler{svc: svc}
}

// Create godoc
// @Summary      新增套餐
// @Description  新增套餐及关联菜品
// @Tags         套餐管理
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        body  body  model.SetmealDTO  true  "套餐信息"
// @Success      200  {object}  response.Result
// @Router       /admin/setmeal [post]
func (h *SetmealHandler) Create(c *gin.Context) {
	var dto model.SetmealDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		response.Error(c, 0, "参数错误")
		return
	}
	userID, _ := c.Get("currentId")
	if err := h.svc.Create(dto, userID.(int64)); err != nil {
		response.Error(c, 0, err.Error())
		return
	}
	response.Success(c, nil)
}

// PageQuery godoc
// @Summary      套餐分页查询
// @Description  分页查询套餐列表
// @Tags         套餐管理
// @Produce      json
// @Security     ApiKeyAuth
// @Param        categoryId  query  int     false  "分类ID"
// @Param        name        query  string  false  "套餐名称"
// @Param        status      query  int     false  "套餐状态"
// @Param        page        query  int     true   "页码"
// @Param        pageSize    query  int     true   "每页数量"
// @Success      200  {object}  response.Result
// @Router       /admin/setmeal/page [get]
func (h *SetmealHandler) PageQuery(c *gin.Context) {
	var dto model.SetmealPageQueryDTO
	if err := c.ShouldBindQuery(&dto); err != nil {
		response.Error(c, 0, "参数错误")
		return
	}
	result, err := h.svc.PageQuery(dto.CategoryID, dto.Name, dto.Status, dto.Page, dto.PageSize)
	if err != nil {
		response.Error(c, 0, err.Error())
		return
	}
	response.Success(c, result)
}

// Delete godoc
// @Summary      删除套餐
// @Description  根据ID删除套餐
// @Tags         套餐管理
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id  query  int  true  "套餐ID"
// @Success      200  {object}  response.Result
// @Router       /admin/setmeal [delete]
func (h *SetmealHandler) Delete(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Query("id"), 10, 64)
	if err := h.svc.Delete(id); err != nil {
		response.Error(c, 0, err.Error())
		return
	}
	response.Success(c, nil)
}

// FindByID godoc
// @Summary      根据ID查询套餐
// @Description  根据套餐ID查询套餐详情及关联菜品
// @Tags         套餐管理
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id  path  int  true  "套餐ID"
// @Success      200  {object}  response.Result
// @Router       /admin/setmeal/{id} [get]
func (h *SetmealHandler) FindByID(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	vo, err := h.svc.FindByID(id)
	if err != nil {
		response.Error(c, 0, "套餐不存在")
		return
	}
	response.Success(c, vo)
}

// Update godoc
// @Summary      修改套餐
// @Description  修改套餐及关联菜品信息
// @Tags         套餐管理
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id    query int               true  "套餐ID"
// @Param        body  body  model.SetmealDTO   true  "套餐信息"
// @Success      200  {object}  response.Result
// @Router       /admin/setmeal [put]
func (h *SetmealHandler) Update(c *gin.Context) {
	var dto model.SetmealDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		response.Error(c, 0, "参数错误")
		return
	}
	id, _ := strconv.ParseInt(c.Query("id"), 10, 64)
	userID, _ := c.Get("currentId")
	if err := h.svc.Update(id, dto, userID.(int64)); err != nil {
		response.Error(c, 0, err.Error())
		return
	}
	response.Success(c, nil)
}

// UpdateStatus godoc
// @Summary      启用禁用套餐
// @Description  启用或禁用套餐
// @Tags         套餐管理
// @Produce      json
// @Security     ApiKeyAuth
// @Param        status  path  int   true  "状态 1启用 0禁用"
// @Param        id      query int   true  "套餐ID"
// @Success      200  {object}  response.Result
// @Router       /admin/setmeal/status/{status} [post]
func (h *SetmealHandler) UpdateStatus(c *gin.Context) {
	status, _ := strconv.Atoi(c.Param("status"))
	id, _ := strconv.ParseInt(c.Query("id"), 10, 64)
	userID, _ := c.Get("currentId")
	if err := h.svc.UpdateStatus(id, status, userID.(int64)); err != nil {
		response.Error(c, 0, err.Error())
		return
	}
	response.Success(c, nil)
}
