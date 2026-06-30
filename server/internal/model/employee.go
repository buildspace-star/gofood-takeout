package model

import "time"

type Employee struct {
	ID         int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	Name       string    `json:"name" gorm:"type:varchar(32);not null"`
	Username   string    `json:"username" gorm:"type:varchar(32);uniqueIndex;not null"`
	Password   string    `json:"-" gorm:"type:varchar(64);not null"`
	Phone      string    `json:"phone" gorm:"type:varchar(11);not null"`
	Sex        string    `json:"sex" gorm:"type:varchar(2);not null"`
	IDNumber   string    `json:"idNumber" gorm:"column:id_number;type:varchar(18);not null"`
	Status     int       `json:"status" gorm:"default:1"`
	CreateTime time.Time `json:"createTime" gorm:"column:create_time;autoCreateTime"`
	UpdateTime time.Time `json:"updateTime" gorm:"column:update_time;autoUpdateTime"`
	CreateUser int64     `json:"createUser" gorm:"column:create_user"`
	UpdateUser int64     `json:"updateUser" gorm:"column:update_user"`
}

func (Employee) TableName() string { return "employee" }

type EmployeeLoginDTO struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type EmployeeLoginVO struct {
	ID       int64  `json:"id"`
	UserName string `json:"userName"`
	Name     string `json:"name"`
	Token    string `json:"token"`
}

type EmployeePageQueryDTO struct {
	Name     string `form:"name"`
	Page     int    `form:"page" binding:"required"`
	PageSize int    `form:"pageSize" binding:"required"`
}

type EmployeeDTO struct {
	Name     string `json:"name" binding:"required"`
	Username string `json:"username" binding:"required"`
	Phone    string `json:"phone" binding:"required"`
	Sex      string `json:"sex" binding:"required"`
	IDNumber string `json:"idNumber" binding:"required"`
}

type PasswordEditDTO struct {
	OldPassword string `json:"oldPassword" binding:"required"`
	NewPassword string `json:"newPassword" binding:"required"`
}
