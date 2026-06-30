package admin

import (
	"strconv"

	"gofood-takeout/internal/model"
	"gofood-takeout/internal/service"
	"gofood-takeout/pkg/response"

	"github.com/gin-gonic/gin"
)

type EmployeeHandler struct {
	svc *service.EmployeeService
}

func NewEmployeeHandler(svc *service.EmployeeService) *EmployeeHandler {
	return &EmployeeHandler{svc: svc}
}

// Login godoc
// @Summary      员工登录
// @Description  员工账号密码登录
// @Tags         员工管理
// @Accept       json
// @Produce      json
// @Param        body  body  model.EmployeeLoginDTO  true  "登录信息"
// @Success      200  {object}  response.Result
// @Router       /admin/employee/login [post]
func (h *EmployeeHandler) Login(c *gin.Context) {
	var dto model.EmployeeLoginDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		response.Error(c, 0, "参数错误")
		return
	}
	vo, err := h.svc.Login(dto)
	if err != nil {
		response.Error(c, 0, err.Error())
		return
	}
	response.Success(c, vo)
}

// Logout godoc
// @Summary      员工退出
// @Description  员工退出登录
// @Tags         员工管理
// @Produce      json
// @Security     ApiKeyAuth
// @Success      200  {object}  response.Result
// @Router       /admin/employee/logout [post]
func (h *EmployeeHandler) Logout(c *gin.Context) {
	response.Success(c, nil)
}

// Create godoc
// @Summary      新增员工
// @Description  管理员新增员工账号
// @Tags         员工管理
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        body  body  model.EmployeeDTO  true  "员工信息"
// @Success      200  {object}  response.Result
// @Router       /admin/employee [post]
func (h *EmployeeHandler) Create(c *gin.Context) {
	var dto model.EmployeeDTO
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
// @Summary      员工分页查询
// @Description  分页查询员工列表
// @Tags         员工管理
// @Produce      json
// @Security     ApiKeyAuth
// @Param        name       query  string  false  "员工姓名"
// @Param        page       query  int     true   "页码"
// @Param        pageSize   query  int     true   "每页数量"
// @Success      200  {object}  response.Result
// @Router       /admin/employee/page [get]
func (h *EmployeeHandler) PageQuery(c *gin.Context) {
	var dto model.EmployeePageQueryDTO
	if err := c.ShouldBindQuery(&dto); err != nil {
		response.Error(c, 0, "参数错误")
		return
	}
	result, err := h.svc.PageQuery(dto.Name, dto.Page, dto.PageSize)
	if err != nil {
		response.Error(c, 0, err.Error())
		return
	}
	response.Success(c, result)
}

// FindByID godoc
// @Summary      根据ID查询员工
// @Description  根据员工ID查询员工详情
// @Tags         员工管理
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id  path  int  true  "员工ID"
// @Success      200  {object}  response.Result
// @Router       /admin/employee/{id} [get]
func (h *EmployeeHandler) FindByID(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	emp, err := h.svc.FindByID(id)
	if err != nil {
		response.Error(c, 0, "员工不存在")
		return
	}
	response.Success(c, emp)
}

// Update godoc
// @Summary      编辑员工
// @Description  编辑员工信息
// @Tags         员工管理
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id    path  int                true  "员工ID"
// @Param        body  body  model.EmployeeDTO  true  "员工信息"
// @Success      200  {object}  response.Result
// @Router       /admin/employee [put]
func (h *EmployeeHandler) Update(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var dto model.EmployeeDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		response.Error(c, 0, "参数错误")
		return
	}
	userID, _ := c.Get("currentId")
	if err := h.svc.Update(id, dto, userID.(int64)); err != nil {
		response.Error(c, 0, err.Error())
		return
	}
	response.Success(c, nil)
}

// UpdateStatus godoc
// @Summary      启用禁用员工
// @Description  启用或禁用员工账号
// @Tags         员工管理
// @Produce      json
// @Security     ApiKeyAuth
// @Param        status  path  int   true  "状态 1启用 0禁用"
// @Param        id      query int   true  "员工ID"
// @Success      200  {object}  response.Result
// @Router       /admin/employee/status/{status} [post]
func (h *EmployeeHandler) UpdateStatus(c *gin.Context) {
	status, _ := strconv.Atoi(c.Param("status"))
	id, _ := strconv.ParseInt(c.Query("id"), 10, 64)
	userID, _ := c.Get("currentId")
	if err := h.svc.UpdateStatus(id, status, userID.(int64)); err != nil {
		response.Error(c, 0, err.Error())
		return
	}
	response.Success(c, nil)
}

// UpdatePassword godoc
// @Summary      修改密码
// @Description  修改员工密码
// @Tags         员工管理
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        body  body  model.PasswordEditDTO  true  "密码信息"
// @Success      200  {object}  response.Result
// @Router       /admin/employee/editPassword [put]
func (h *EmployeeHandler) UpdatePassword(c *gin.Context) {
	var dto model.PasswordEditDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		response.Error(c, 0, "参数错误")
		return
	}
	userID, _ := c.Get("currentId")
	if err := h.svc.UpdatePassword(userID.(int64), dto, userID.(int64)); err != nil {
		response.Error(c, 0, err.Error())
		return
	}
	response.Success(c, nil)
}
