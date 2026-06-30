package user

import (
	"strconv"

	"gofood-takeout/internal/model"
	"gofood-takeout/internal/service"
	"gofood-takeout/pkg/response"

	"github.com/gin-gonic/gin"
)

type AddressBookHandler struct {
	svc *service.AddressBookService
}

func NewAddressBookHandler(svc *service.AddressBookService) *AddressBookHandler {
	return &AddressBookHandler{svc: svc}
}

// List godoc
// @Summary      查询地址列表
// @Description  查询当前用户的所有地址
// @Tags         C端地址
// @Produce      json
// @Security     ApiKeyAuth
// @Success      200  {object}  response.Result
// @Router       /user/addressBook/list [get]
func (h *AddressBookHandler) List(c *gin.Context) {
	userID, _ := c.Get("currentUserId")
	list, err := h.svc.ListByUserID(userID.(int64))
	if err != nil {
		response.Error(c, 0, err.Error())
		return
	}
	response.Success(c, list)
}

// Create godoc
// @Summary      新增地址
// @Description  新增收货地址
// @Tags         C端地址
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        body  body  model.AddressBookDTO  true  "地址信息"
// @Success      200  {object}  response.Result
// @Router       /user/addressBook [post]
func (h *AddressBookHandler) Create(c *gin.Context) {
	var dto model.AddressBookDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		response.Error(c, 0, "参数错误")
		return
	}
	userID, _ := c.Get("currentUserId")
	if err := h.svc.Create(userID.(int64), dto); err != nil {
		response.Error(c, 0, err.Error())
		return
	}
	response.Success(c, nil)
}

// FindByID godoc
// @Summary      根据ID查询地址
// @Description  根据地址ID查询地址详情
// @Tags         C端地址
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id  path  int  true  "地址ID"
// @Success      200  {object}  response.Result
// @Router       /user/addressBook/{id} [get]
func (h *AddressBookHandler) FindByID(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	a, err := h.svc.FindByID(id)
	if err != nil {
		response.Error(c, 0, "地址不存在")
		return
	}
	response.Success(c, a)
}

// Update godoc
// @Summary      修改地址
// @Description  修改收货地址
// @Tags         C端地址
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id    query int                  true  "地址ID"
// @Param        body  body  model.AddressBookDTO  true  "地址信息"
// @Success      200  {object}  response.Result
// @Router       /user/addressBook [put]
func (h *AddressBookHandler) Update(c *gin.Context) {
	var dto model.AddressBookDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		response.Error(c, 0, "参数错误")
		return
	}
	id, _ := strconv.ParseInt(c.Query("id"), 10, 64)
	if err := h.svc.Update(id, dto); err != nil {
		response.Error(c, 0, err.Error())
		return
	}
	response.Success(c, nil)
}

// SetDefault godoc
// @Summary      设置默认地址
// @Description  设置默认收货地址
// @Tags         C端地址
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        body  body  object  true  "地址ID"
// @Success      200  {object}  response.Result
// @Router       /user/addressBook/default [put]
func (h *AddressBookHandler) SetDefault(c *gin.Context) {
	var body struct {
		ID int64 `json:"id"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Error(c, 0, "参数错误")
		return
	}
	userID, _ := c.Get("currentUserId")
	if err := h.svc.SetDefault(userID.(int64), body.ID); err != nil {
		response.Error(c, 0, err.Error())
		return
	}
	response.Success(c, nil)
}

// Delete godoc
// @Summary      删除地址
// @Description  根据ID删除收货地址
// @Tags         C端地址
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id  query  int  true  "地址ID"
// @Success      200  {object}  response.Result
// @Router       /user/addressBook [delete]
func (h *AddressBookHandler) Delete(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Query("id"), 10, 64)
	if err := h.svc.Delete(id); err != nil {
		response.Error(c, 0, err.Error())
		return
	}
	response.Success(c, nil)
}

// Default godoc
// @Summary      查询默认地址
// @Description  查询当前用户的默认收货地址
// @Tags         C端地址
// @Produce      json
// @Security     ApiKeyAuth
// @Success      200  {object}  response.Result
// @Router       /user/addressBook/default [get]
func (h *AddressBookHandler) Default(c *gin.Context) {
	userID, _ := c.Get("currentUserId")
	a, err := h.svc.FindDefaultByUserID(userID.(int64))
	if err != nil {
		response.Error(c, 0, "未设置默认地址")
		return
	}
	response.Success(c, a)
}
