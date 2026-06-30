package service

import (
	"errors"
	"fmt"

	"gofood-takeout/internal/config"
	"gofood-takeout/internal/model"
	"gofood-takeout/internal/repository"
	"gofood-takeout/pkg/auth"
	"gofood-takeout/pkg/jwt"
)

type EmployeeService struct {
	repo *repository.EmployeeRepo
}

func NewEmployeeService(repo *repository.EmployeeRepo) *EmployeeService {
	return &EmployeeService{repo: repo}
}

func (s *EmployeeService) Login(dto model.EmployeeLoginDTO) (*model.EmployeeLoginVO, error) {
	emp, err := s.repo.FindByUsername(dto.Username)
	if err != nil {
		return nil, errors.New("登录失败：用户名不存在")
	}
	if emp.Status == 0 {
		return nil, errors.New("登录失败：账号已被禁用")
	}
	matched, legacyMD5 := auth.VerifyPassword(emp.Password, dto.Password)
	if !matched {
		return nil, errors.New("登录失败：密码错误")
	}
	if legacyMD5 {
		if hashed, hashErr := auth.HashPassword(dto.Password); hashErr == nil {
			emp.Password = hashed
			_ = s.repo.Update(emp)
		}
	}
	token, err := jwt.GenerateToken(config.C.JWT.AdminSecretKey, config.C.JWT.AdminTTL, map[string]interface{}{
		"empId": fmt.Sprintf("%d", emp.ID),
	})
	if err != nil {
		return nil, err
	}
	return &model.EmployeeLoginVO{
		ID:       emp.ID,
		UserName: emp.Username,
		Name:     emp.Name,
		Token:    token,
	}, nil
}

func (s *EmployeeService) Create(dto model.EmployeeDTO, createUserID int64) error {
	_, err := s.repo.FindByUsername(dto.Username)
	if err == nil {
		return errors.New("用户名已存在")
	}
	defaultPassword, err := auth.HashPassword("123456")
	if err != nil {
		return err
	}
	emp := &model.Employee{
		Name:       dto.Name,
		Username:   dto.Username,
		Password:   defaultPassword,
		Phone:      dto.Phone,
		Sex:        dto.Sex,
		IDNumber:   dto.IDNumber,
		Status:     1,
		CreateUser: createUserID,
		UpdateUser: createUserID,
	}
	return s.repo.Create(emp)
}

func (s *EmployeeService) PageQuery(name string, page, pageSize int) (*model.PageResult, error) {
	list, total, err := s.repo.PageQuery(name, page, pageSize)
	if err != nil {
		return nil, err
	}
	return &model.PageResult{Total: total, Records: list}, nil
}

func (s *EmployeeService) FindByID(id int64) (*model.Employee, error) {
	return s.repo.FindByID(id)
}

func (s *EmployeeService) Update(id int64, dto model.EmployeeDTO, updateUserID int64) error {
	emp, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	emp.Name = dto.Name
	emp.Username = dto.Username
	emp.Phone = dto.Phone
	emp.Sex = dto.Sex
	emp.IDNumber = dto.IDNumber
	emp.UpdateUser = updateUserID
	return s.repo.Update(emp)
}

func (s *EmployeeService) UpdateStatus(id int64, status int, updateUserID int64) error {
	emp, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	emp.Status = status
	emp.UpdateUser = updateUserID
	return s.repo.Update(emp)
}

func (s *EmployeeService) UpdatePassword(id int64, dto model.PasswordEditDTO, updateUserID int64) error {
	emp, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	matched, _ := auth.VerifyPassword(emp.Password, dto.OldPassword)
	if !matched {
		return errors.New("原密码错误")
	}
	hashed, err := auth.HashPassword(dto.NewPassword)
	if err != nil {
		return err
	}
	emp.Password = hashed
	emp.UpdateUser = updateUserID
	return s.repo.Update(emp)
}
