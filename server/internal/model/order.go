package model

import "time"

type Orders struct {
	ID                    int64      `json:"id" gorm:"primaryKey;autoIncrement"`
	Number                string     `json:"number" gorm:"type:varchar(50)"`
	Status                int        `json:"status" gorm:"default:1"`
	UserID                int64      `json:"userId" gorm:"column:user_id;not null"`
	AddressBookID         int64      `json:"addressBookId" gorm:"column:address_book_id;not null"`
	OrderTime             time.Time  `json:"orderTime" gorm:"column:order_time;not null"`
	CheckoutTime          *time.Time `json:"checkoutTime" gorm:"column:checkout_time"`
	PayMethod             int        `json:"payMethod" gorm:"column:pay_method;default:1"`
	PayStatus             int        `json:"payStatus" gorm:"column:pay_status;default:0"`
	Amount                float64    `json:"amount" gorm:"type:decimal(10,2);not null"`
	Remark                string     `json:"remark" gorm:"type:varchar(100)"`
	Phone                 string     `json:"phone" gorm:"type:varchar(11)"`
	Address               string     `json:"address" gorm:"type:varchar(255)"`
	UserName              string     `json:"userName" gorm:"column:user_name;type:varchar(32)"`
	Consignee             string     `json:"consignee" gorm:"type:varchar(32)"`
	CancelReason          string     `json:"cancelReason" gorm:"column:cancel_reason;type:varchar(255)"`
	RejectionReason       string     `json:"rejectionReason" gorm:"column:rejection_reason;type:varchar(255)"`
	CancelTime            *time.Time `json:"cancelTime" gorm:"column:cancel_time"`
	EstimatedDeliveryTime *time.Time `json:"estimatedDeliveryTime" gorm:"column:estimated_delivery_time"`
	DeliveryStatus        int        `json:"deliveryStatus" gorm:"column:delivery_status;default:1"`
	DeliveryTime          *time.Time `json:"deliveryTime" gorm:"column:delivery_time"`
	PackAmount            int        `json:"packAmount" gorm:"column:pack_amount"`
	TablewareNumber       int        `json:"tablewareNumber" gorm:"column:tableware_number"`
	TablewareStatus       int        `json:"tablewareStatus" gorm:"column:tableware_status;default:1"`
}

func (Orders) TableName() string { return "orders" }

type OrderDetail struct {
	ID         int64   `json:"id" gorm:"primaryKey;autoIncrement"`
	Name       string  `json:"name" gorm:"type:varchar(32)"`
	Image      string  `json:"image" gorm:"type:varchar(255)"`
	OrderID    int64   `json:"orderId" gorm:"column:order_id;not null"`
	DishID     *int64  `json:"dishId" gorm:"column:dish_id"`
	SetmealID  *int64  `json:"setmealId" gorm:"column:setmeal_id"`
	DishFlavor string  `json:"dishFlavor" gorm:"column:dish_flavor;type:varchar(50)"`
	Number     int     `json:"number" gorm:"default:1"`
	Amount     float64 `json:"amount" gorm:"type:decimal(10,2);not null"`
}

func (OrderDetail) TableName() string { return "order_detail" }

type OrderSubmitDTO struct {
	AddressBookID         int    `json:"addressBookId" binding:"required"`
	PayMethod             int    `json:"payMethod"`
	Remark                string `json:"remark"`
	EstimatedDeliveryTime string `json:"estimatedDeliveryTime"`
	DeliveryStatus        int    `json:"deliveryStatus"`
	TablewareNumber       int    `json:"tablewareNumber"`
	TablewareStatus       int    `json:"tablewareStatus"`
	PackAmount            int    `json:"packAmount"`
}

type OrderSubmitVO struct {
	ID          int64   `json:"id"`
	OrderNumber string  `json:"orderNumber"`
	OrderAmount float64 `json:"orderAmount"`
	OrderTime   string  `json:"orderTime"`
}

type OrderPageQueryDTO struct {
	Number    string `form:"number"`
	Phone     string `form:"phone"`
	BeginTime string `form:"beginTime"`
	EndTime   string `form:"endTime"`
	Status    *int   `form:"status"`
	Page      int    `form:"page" binding:"required"`
	PageSize  int    `form:"pageSize" binding:"required"`
}

type OrderVO struct {
	Orders
	OrderDetailList []OrderDetail `json:"orderDetailList"`
}

type OrdersConfirmDTO struct {
	ID int64 `json:"id" form:"id" binding:"required"`
}

type OrdersRejectionDTO struct {
	ID              int64  `json:"id" form:"id" binding:"required"`
	RejectionReason string `json:"rejectionReason" form:"rejectionReason" binding:"required"`
}

type OrdersCancelDTO struct {
	ID           int64  `json:"id" form:"id" binding:"required"`
	CancelReason string `json:"cancelReason" form:"cancelReason"`
}

type OrdersPaymentDTO struct {
	OrderNumber string `json:"orderNumber" binding:"required"`
	PayMethod   int    `json:"payMethod"`
}
