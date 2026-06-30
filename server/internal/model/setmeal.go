package model

import "time"

type Setmeal struct {
	ID          int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	CategoryID  int64     `json:"categoryId" gorm:"column:category_id;not null"`
	Name        string    `json:"name" gorm:"type:varchar(32);uniqueIndex;not null"`
	Price       float64   `json:"price" gorm:"type:decimal(10,2);not null"`
	Status      int       `json:"status" gorm:"default:1"`
	Description string    `json:"description" gorm:"type:varchar(255)"`
	Image       string    `json:"image" gorm:"type:varchar(255)"`
	CreateTime  time.Time `json:"createTime" gorm:"column:create_time;autoCreateTime"`
	UpdateTime  time.Time `json:"updateTime" gorm:"column:update_time;autoUpdateTime"`
	CreateUser  int64     `json:"createUser" gorm:"column:create_user"`
	UpdateUser  int64     `json:"updateUser" gorm:"column:update_user"`
}

func (Setmeal) TableName() string { return "setmeal" }

type SetmealDish struct {
	ID        int64   `json:"id" gorm:"primaryKey;autoIncrement"`
	SetmealID int64   `json:"setmealId" gorm:"column:setmeal_id"`
	DishID    int64   `json:"dishId" gorm:"column:dish_id"`
	Name      string  `json:"name" gorm:"type:varchar(32)"`
	Price     float64 `json:"price" gorm:"type:decimal(10,2)"`
	Copies    int     `json:"copies"`
}

func (SetmealDish) TableName() string { return "setmeal_dish" }

type SetmealDTO struct {
	CategoryID    int64            `json:"categoryId" binding:"required"`
	Name          string           `json:"name" binding:"required"`
	Price         float64          `json:"price" binding:"required"`
	Image         string           `json:"image"`
	Description   string           `json:"description"`
	SetmealDishes []SetmealDishDTO `json:"setmealDishes"`
}

type SetmealDishDTO struct {
	DishID int64   `json:"dishId"`
	Name   string  `json:"name"`
	Price  float64 `json:"price"`
	Copies int     `json:"copies"`
}

type SetmealPageQueryDTO struct {
	CategoryID int    `form:"categoryId"`
	Name       string `form:"name"`
	Page       int    `form:"page" binding:"required"`
	PageSize   int    `form:"pageSize" binding:"required"`
	Status     *int   `form:"status"`
}

type SetmealVO struct {
	Setmeal
	SetmealDishes []SetmealDish `json:"setmealDishes"`
	CategoryName  string        `json:"categoryName"`
}
