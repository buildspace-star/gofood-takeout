package admin

import (
	"strconv"

	"gofood-takeout/internal/model"
	"gofood-takeout/internal/service"
	"gofood-takeout/pkg/response"

	"github.com/gin-gonic/gin"
)

type DishHandler struct {
	svc *service.DishService
}

func NewDishHandler(svc *service.DishService) *DishHandler {
	return &DishHandler{svc: svc}
}

// Create godoc
// @Summary      新增菜品
// @Description  新增菜品及口味
// @Tags         菜品管理
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        body  body  model.DishDTO  true  "菜品信息"
// @Success      200  {object}  response.Result
// @Router       /admin/dish [post]
func (h *DishHandler) Create(c *gin.Context) {
	var dto model.DishDTO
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
// @Summary      菜品分页查询
// @Description  分页查询菜品列表
// @Tags         菜品管理
// @Produce      json
// @Security     ApiKeyAuth
// @Param        categoryId  query  int     false  "分类ID"
// @Param        name        query  string  false  "菜品名称"
// @Param        status      query  int     false  "菜品状态"
// @Param        page        query  int     true   "页码"
// @Param        pageSize    query  int     true   "每页数量"
// @Success      200  {object}  response.Result
// @Router       /admin/dish/page [get]
func (h *DishHandler) PageQuery(c *gin.Context) {
	var dto model.DishPageQueryDTO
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
// @Summary      删除菜品
// @Description  根据ID删除菜品
// @Tags         菜品管理
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id  query  int  true  "菜品ID"
// @Success      200  {object}  response.Result
// @Router       /admin/dish [delete]
func (h *DishHandler) Delete(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Query("id"), 10, 64)
	if err := h.svc.Delete(id); err != nil {
		response.Error(c, 0, err.Error())
		return
	}
	response.Success(c, nil)
}

// FindByID godoc
// @Summary      根据ID查询菜品
// @Description  根据菜品ID查询菜品详情及口味
// @Tags         菜品管理
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id  path  int  true  "菜品ID"
// @Success      200  {object}  response.Result
// @Router       /admin/dish/{id} [get]
func (h *DishHandler) FindByID(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	vo, err := h.svc.FindByID(id)
	if err != nil {
		response.Error(c, 0, "菜品不存在")
		return
	}
	response.Success(c, vo)
}

// Update godoc
// @Summary      修改菜品
// @Description  修改菜品及口味信息
// @Tags         菜品管理
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id    query int             true  "菜品ID"
// @Param        body  body  model.DishDTO   true  "菜品信息"
// @Success      200  {object}  response.Result
// @Router       /admin/dish [put]
func (h *DishHandler) Update(c *gin.Context) {
	var dto model.DishDTO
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
// @Summary      启用禁用菜品
// @Description  启用或禁用菜品
// @Tags         菜品管理
// @Produce      json
// @Security     ApiKeyAuth
// @Param        status  path  int   true  "状态 1启用 0禁用"
// @Param        id      query int   true  "菜品ID"
// @Success      200  {object}  response.Result
// @Router       /admin/dish/status/{status} [post]
func (h *DishHandler) UpdateStatus(c *gin.Context) {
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
// @Summary      根据分类ID查询菜品列表
// @Description  根据分类ID查询菜品列表及口味
// @Tags         菜品管理
// @Produce      json
// @Security     ApiKeyAuth
// @Param        categoryId  query  int  true  "分类ID"
// @Success      200  {object}  response.Result
// @Router       /admin/dish/list [get]
func (h *DishHandler) List(c *gin.Context) {
	categoryID, _ := strconv.ParseInt(c.Query("categoryId"), 10, 64)
	list, err := h.svc.ListByCategoryID(categoryID)
	if err != nil {
		response.Error(c, 0, err.Error())
		return
	}
	response.Success(c, list)
}
