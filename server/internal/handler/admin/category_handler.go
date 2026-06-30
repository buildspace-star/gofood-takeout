package admin

import (
	"strconv"

	"gofood-takeout/internal/model"
	"gofood-takeout/internal/service"
	"gofood-takeout/pkg/response"

	"github.com/gin-gonic/gin"
)

type CategoryHandler struct {
	svc *service.CategoryService
}

func NewCategoryHandler(svc *service.CategoryService) *CategoryHandler {
	return &CategoryHandler{svc: svc}
}

// Create godoc
// @Summary      新增分类
// @Description  新增菜品或套餐分类
// @Tags         分类管理
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        body  body  model.CategoryDTO  true  "分类信息"
// @Success      200  {object}  response.Result
// @Router       /admin/category [post]
func (h *CategoryHandler) Create(c *gin.Context) {
	var dto model.CategoryDTO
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
// @Summary      分类分页查询
// @Description  分页查询分类列表
// @Tags         分类管理
// @Produce      json
// @Security     ApiKeyAuth
// @Param        name       query  string  false  "分类名称"
// @Param        type       query  int     false  "分类类型 1菜品 2套餐"
// @Param        page       query  int     true   "页码"
// @Param        pageSize   query  int     true   "每页数量"
// @Success      200  {object}  response.Result
// @Router       /admin/category/page [get]
func (h *CategoryHandler) PageQuery(c *gin.Context) {
	var dto model.CategoryPageQueryDTO
	if err := c.ShouldBindQuery(&dto); err != nil {
		response.Error(c, 0, "参数错误")
		return
	}
	result, err := h.svc.PageQuery(dto.Name, dto.Type, dto.Page, dto.PageSize)
	if err != nil {
		response.Error(c, 0, err.Error())
		return
	}
	response.Success(c, result)
}

// Delete godoc
// @Summary      删除分类
// @Description  根据ID删除分类
// @Tags         分类管理
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id  query  int  true  "分类ID"
// @Success      200  {object}  response.Result
// @Router       /admin/category [delete]
func (h *CategoryHandler) Delete(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Query("id"), 10, 64)
	if err := h.svc.Delete(id); err != nil {
		response.Error(c, 0, err.Error())
		return
	}
	response.Success(c, nil)
}

// Update godoc
// @Summary      修改分类
// @Description  修改分类信息
// @Tags         分类管理
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id     query int                true  "分类ID"
// @Param        body   body  model.CategoryDTO  true  "分类信息"
// @Success      200  {object}  response.Result
// @Router       /admin/category [put]
func (h *CategoryHandler) Update(c *gin.Context) {
	var dto model.CategoryDTO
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
// @Summary      启用禁用分类
// @Description  启用或禁用分类
// @Tags         分类管理
// @Produce      json
// @Security     ApiKeyAuth
// @Param        status  path  int   true  "状态 1启用 0禁用"
// @Param        id      query int   true  "分类ID"
// @Success      200  {object}  response.Result
// @Router       /admin/category/status/{status} [post]
func (h *CategoryHandler) UpdateStatus(c *gin.Context) {
	status, _ := strconv.Atoi(c.Param("status"))
	id, _ := strconv.ParseInt(c.Query("id"), 10, 64)
	userID, _ := c.Get("currentId")
	if err := h.svc.UpdateStatus(id, status, userID.(int64)); err != nil {
		response.Error(c, 0, err.Error())
		return
	}
	response.Success(c, nil)
}

// List godoc
// @Summary      根据类型查询分类
// @Description  根据类型查询分类列表
// @Tags         分类管理
// @Produce      json
// @Security     ApiKeyAuth
// @Param        type  query  int  true  "分类类型 1菜品 2套餐"
// @Success      200  {object}  response.Result
// @Router       /admin/category/list [get]
func (h *CategoryHandler) List(c *gin.Context) {
	catType, _ := strconv.Atoi(c.Query("type"))
	list, err := h.svc.ListByType(catType)
	if err != nil {
		response.Error(c, 0, err.Error())
		return
	}
	response.Success(c, list)
}
