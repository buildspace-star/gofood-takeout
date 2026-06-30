package model

import "time"

type User struct {
	ID         int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	Email      string    `json:"email" gorm:"type:varchar(128);uniqueIndex"`
	Name       string    `json:"name" gorm:"type:varchar(32)"`
	Phone      string    `json:"phone" gorm:"type:varchar(11)"`
	Sex        string    `json:"sex" gorm:"type:varchar(2)"`
	IDNumber   string    `json:"idNumber" gorm:"column:id_number;type:varchar(18)"`
	Avatar     string    `json:"avatar" gorm:"type:varchar(500)"`
	CreateTime time.Time `json:"createTime" gorm:"column:create_time;autoCreateTime"`
}

func (User) TableName() string { return "user" }

type UserLoginDTO struct {
	Email string `json:"email" binding:"required,email"`
	Code  string `json:"code" binding:"required,len=6"`
}

type UserSendCodeDTO struct {
	Email string `json:"email" binding:"required,email"`
}

type UserLoginVO struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
	Token string `json:"token"`
}
