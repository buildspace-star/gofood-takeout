package model

import "time"

type ShoppingCart struct {
	ID         int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	Name       string    `json:"name" gorm:"type:varchar(32)"`
	Image      string    `json:"image" gorm:"type:varchar(255)"`
	UserID     int64     `json:"userId" gorm:"column:user_id;not null"`
	DishID     *int64    `json:"dishId" gorm:"column:dish_id"`
	SetmealID  *int64    `json:"setmealId" gorm:"column:setmeal_id"`
	DishFlavor string    `json:"dishFlavor" gorm:"column:dish_flavor;type:varchar(50)"`
	Number     int       `json:"number" gorm:"default:1"`
	Amount     float64   `json:"amount" gorm:"type:decimal(10,2);not null"`
	CreateTime time.Time `json:"createTime" gorm:"column:create_time;autoCreateTime"`
}

func (ShoppingCart) TableName() string { return "shopping_cart" }

type ShoppingCartDTO struct {
	DishID     *int64 `json:"dishId"`
	SetmealID  *int64 `json:"setmealId"`
	DishFlavor string `json:"dishFlavor"`
}
