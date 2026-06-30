package model

import "time"

type Category struct {
	ID         int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	Type       int       `json:"type"`
	Name       string    `json:"name" gorm:"type:varchar(32);uniqueIndex;not null"`
	Sort       int       `json:"sort" gorm:"default:0"`
	Status     int       `json:"status"`
	CreateTime time.Time `json:"createTime" gorm:"column:create_time;autoCreateTime"`
	UpdateTime time.Time `json:"updateTime" gorm:"column:update_time;autoUpdateTime"`
	CreateUser int64     `json:"createUser" gorm:"column:create_user"`
	UpdateUser int64     `json:"updateUser" gorm:"column:update_user"`
}

func (Category) TableName() string { return "category" }

type CategoryDTO struct {
	Name string `json:"name" binding:"required"`
	Type int    `json:"type" binding:"required"`
	Sort int    `json:"sort"`
}

type CategoryPageQueryDTO struct {
	Name     string `form:"name"`
	Type     int    `form:"type"`
	Page     int    `form:"page" binding:"required"`
	PageSize int    `form:"pageSize" binding:"required"`
}
