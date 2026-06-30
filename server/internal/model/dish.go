package model

import "time"

type Dish struct {
	ID          int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	Name        string    `json:"name" gorm:"type:varchar(32);uniqueIndex;not null"`
	CategoryID  int64     `json:"categoryId" gorm:"column:category_id;not null"`
	Price       float64   `json:"price" gorm:"type:decimal(10,2)"`
	Image       string    `json:"image" gorm:"type:varchar(255)"`
	Description string    `json:"description" gorm:"type:varchar(255)"`
	Status      int       `json:"status" gorm:"default:1"`
	CreateTime  time.Time `json:"createTime" gorm:"column:create_time;autoCreateTime"`
	UpdateTime  time.Time `json:"updateTime" gorm:"column:update_time;autoUpdateTime"`
	CreateUser  int64     `json:"createUser" gorm:"column:create_user"`
	UpdateUser  int64     `json:"updateUser" gorm:"column:update_user"`
}

func (Dish) TableName() string { return "dish" }

type DishFlavor struct {
	ID     int64  `json:"id" gorm:"primaryKey;autoIncrement"`
	DishID int64  `json:"dishId" gorm:"column:dish_id;not null"`
	Name   string `json:"name" gorm:"type:varchar(32)"`
	Value  string `json:"value" gorm:"type:varchar(255)"`
}

func (DishFlavor) TableName() string { return "dish_flavor" }

type DishDTO struct {
	Name        string          `json:"name" binding:"required"`
	CategoryID  int64           `json:"categoryId" binding:"required"`
	Price       float64         `json:"price" binding:"required"`
	Image       string          `json:"image"`
	Description string          `json:"description"`
	Flavors     []DishFlavorDTO `json:"flavors"`
}

type DishFlavorDTO struct {
	Name  string   `json:"name"`
	Value []string `json:"value"`
}

type DishPageQueryDTO struct {
	CategoryID int    `form:"categoryId"`
	Name       string `form:"name"`
	Page       int    `form:"page" binding:"required"`
	PageSize   int    `form:"pageSize" binding:"required"`
	Status     *int   `form:"status"`
}

type DishVO struct {
	Dish
	Flavors      []DishFlavorVO `json:"flavors"`
	CategoryName string         `json:"categoryName"`
}

type DishFlavorVO struct {
	ID     int64  `json:"id"`
	DishID int64  `json:"dishId"`
	Name   string `json:"name"`
	Value  string `json:"value"`
}
