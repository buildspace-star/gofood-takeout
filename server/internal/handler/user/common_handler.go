package user

import (
	"strconv"

	"gofood-takeout/internal/repository"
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

// List godoc
// @Summary      查询分类列表
// @Description  C端根据类型查询分类列表
// @Tags         C端分类
// @Produce      json
// @Security     ApiKeyAuth
// @Param        type  query  int  true  "分类类型 1菜品 2套餐"
// @Success      200  {object}  response.Result
// @Router       /user/category/list [get]
func (h *CategoryHandler) List(c *gin.Context) {
	catType, _ := strconv.Atoi(c.Query("type"))
	list, err := h.svc.ListByType(catType)
	if err != nil {
		response.Error(c, 0, err.Error())
		return
	}
	response.Success(c, list)
}

type DishHandler struct {
	svc *service.DishService
}

func NewDishHandler(svc *service.DishService) *DishHandler {
	return &DishHandler{svc: svc}
}

// List godoc
// @Summary      根据分类ID查询菜品列表
// @Description  C端根据分类ID查询菜品列表
// @Tags         C端菜品
// @Produce      json
// @Security     ApiKeyAuth
// @Param        categoryId  query  int  true  "分类ID"
// @Success      200  {object}  response.Result
// @Router       /user/dish/list [get]
func (h *DishHandler) List(c *gin.Context) {
	categoryID, _ := strconv.ParseInt(c.Query("categoryId"), 10, 64)
	list, err := h.svc.ListByCategoryID(categoryID)
	if err != nil {
		response.Error(c, 0, err.Error())
		return
	}
	response.Success(c, list)
}

type SetmealHandler struct {
	svc *service.SetmealService
}

func NewSetmealHandler(svc *service.SetmealService) *SetmealHandler {
	return &SetmealHandler{svc: svc}
}

// List godoc
// @Summary      根据分类ID查询套餐列表
// @Description  C端根据分类ID查询套餐列表
// @Tags         C端套餐
// @Produce      json
// @Security     ApiKeyAuth
// @Param        categoryId  query  int  true  "分类ID"
// @Success      200  {object}  response.Result
// @Router       /user/setmeal/list [get]
func (h *SetmealHandler) List(c *gin.Context) {
	categoryID, _ := strconv.ParseInt(c.Query("categoryId"), 10, 64)
	list, err := h.svc.ListByCategoryID(categoryID)
	if err != nil {
		response.Error(c, 0, err.Error())
		return
	}
	response.Success(c, list)
}

// Dish godoc
// @Summary      根据套餐ID查询包含菜品
// @Description  C端根据套餐ID查询套餐包含的菜品列表
// @Tags         C端套餐
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id  path  int  true  "套餐ID"
// @Success      200  {object}  response.Result
// @Router       /user/setmeal/dish/{id} [get]
func (h *SetmealHandler) Dish(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	vo, err := h.svc.FindByID(id)
	if err != nil {
		response.Error(c, 0, "套餐不存在")
		return
	}
	response.Success(c, vo)
}

type ShopHandler struct {
	redisRepo *repository.RedisRepo
}

func NewShopHandler(redisRepo *repository.RedisRepo) *ShopHandler {
	return &ShopHandler{redisRepo: redisRepo}
}

// GetStatus godoc
// @Summary      获取店铺营业状态
// @Description  C端获取店铺营业状态
// @Tags         C端店铺
// @Produce      json
// @Success      200  {object}  response.Result
// @Router       /user/shop/status [get]
func (h *ShopHandler) GetStatus(c *gin.Context) {
	status, _ := h.redisRepo.Get("SHOP_STATUS")
	if status == "" {
		status = "1"
	}
	response.Success(c, status)
}
