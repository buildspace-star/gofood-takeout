package model

type TurnoverReportVO struct {
	DateList     string `json:"dateList"`
	TurnoverList string `json:"turnoverList"`
}

type UserReportVO struct {
	DateList      string `json:"dateList"`
	NewUserList   string `json:"newUserList"`
	TotalUserList string `json:"totalUserList"`
}

type OrderReportVO struct {
	DateList            string  `json:"dateList"`
	OrderCountList      string  `json:"orderCountList"`
	TurnoverList        string  `json:"turnoverList"`
	ValidOrderCount     int     `json:"validOrderCount"`
	OrderCompletionRate float64 `json:"orderCompletionRate"`
	TotalOrderCount     int     `json:"totalOrderCount"`
}

type SalesTop10ReportVO struct {
	NameList   string `json:"nameList"`
	NumberList string `json:"numberList"`
}

type OrderStatisticsVO struct {
	ToBeConfirmed      int `json:"toBeConfirmed"`
	Confirmed          int `json:"confirmed"`
	DeliveryInProgress int `json:"deliveryInProgress"`
}

type BusinessDataVO struct {
	Turnover            float64 `json:"turnover"`
	ValidOrderCount     int     `json:"validOrderCount"`
	OrderCompletionRate float64 `json:"orderCompletionRate"`
	UnitPrice           float64 `json:"unitPrice"`
	NewUsers            int     `json:"newUsers"`
}

type DishOverViewVO struct {
	Sold         int `json:"sold"`
	Discontinued int `json:"discontinued"`
}

type SetmealOverViewVO struct {
	Sold         int `json:"sold"`
	Discontinued int `json:"discontinued"`
}

type OrderOverViewVO struct {
	WaitingOrders   int `json:"waitingOrders"`
	DeliveredOrders int `json:"deliveredOrders"`
	CompletedOrders int `json:"completedOrders"`
	CancelledOrders int `json:"cancelledOrders"`
	AllOrders       int `json:"allOrders"`
}

type DataOverViewQueryDTO struct {
	Begin string `form:"begin" binding:"required"`
	End   string `form:"end" binding:"required"`
}

type GoodsSalesDTO struct {
	Name   string `json:"name"`
	Number int    `json:"number"`
}
