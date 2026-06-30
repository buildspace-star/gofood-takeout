package service

import (
	"errors"
	"fmt"
	"log"
	"time"

	"gofood-takeout/internal/model"
	"gofood-takeout/internal/repository"
	"gofood-takeout/internal/websocket"
)

type OrderService struct {
	orderRepo       *repository.OrderRepo
	orderDetailRepo *repository.OrderDetailRepo
	cartRepo        *repository.ShoppingCartRepo
	addressRepo     *repository.AddressBookRepo
	userRepo        *repository.UserRepo
}

func NewOrderService(orderRepo *repository.OrderRepo, orderDetailRepo *repository.OrderDetailRepo, cartRepo *repository.ShoppingCartRepo, addressRepo *repository.AddressBookRepo, userRepo *repository.UserRepo) *OrderService {
	return &OrderService{orderRepo: orderRepo, orderDetailRepo: orderDetailRepo, cartRepo: cartRepo, addressRepo: addressRepo, userRepo: userRepo}
}

func (s *OrderService) Submit(userID int64, dto model.OrderSubmitDTO) (*model.OrderSubmitVO, error) {
	addr, err := s.addressRepo.FindByID(int64(dto.AddressBookID))
	if err != nil {
		return nil, errors.New("地址信息不存在")
	}
	cartItems, err := s.cartRepo.ListByUserID(userID)
	if err != nil || len(cartItems) == 0 {
		return nil, errors.New("购物车为空")
	}
	orderNumber := fmt.Sprintf("%d", time.Now().UnixNano())
	var totalAmount float64
	var details []model.OrderDetail
	for _, item := range cartItems {
		totalAmount += item.Amount * float64(item.Number)
		d := model.OrderDetail{
			Name:       item.Name,
			Image:      item.Image,
			OrderID:    0,
			DishID:     item.DishID,
			SetmealID:  item.SetmealID,
			DishFlavor: item.DishFlavor,
			Number:     item.Number,
			Amount:     item.Amount,
		}
		details = append(details, d)
	}
	now := time.Now()
	order := &model.Orders{
		Number:        orderNumber,
		Status:        1,
		UserID:        userID,
		AddressBookID: addr.ID,
		OrderTime:     now,
		PayMethod:     dto.PayMethod,
		PayStatus:     0,
		Amount:        totalAmount,
		Remark:        dto.Remark,
		Phone:         addr.Phone,
		Address:       fmt.Sprintf("%s%s%s%s", addr.ProvinceName, addr.CityName, addr.DistrictName, addr.Detail),
		UserName:      "",
		Consignee:     addr.Consignee,
	}
	if err := s.orderRepo.Create(order); err != nil {
		return nil, err
	}
	for i := range details {
		details[i].OrderID = order.ID
	}
	if err := s.orderDetailRepo.BatchCreate(details); err != nil {
		return nil, err
	}
	s.cartRepo.CleanByUserID(userID)
	websocket.DefaultHub.SendJSON(map[string]interface{}{
		"type":        1,
		"orderId":     order.ID,
		"orderNumber": orderNumber,
		"amount":      totalAmount,
	})
	return &model.OrderSubmitVO{
		ID:          order.ID,
		OrderNumber: orderNumber,
		OrderAmount: totalAmount,
		OrderTime:   now.Format("2006-01-02 15:04:05"),
	}, nil
}

func (s *OrderService) AdminPageQuery(dto model.OrderPageQueryDTO) (*model.PageResult, error) {
	list, total, err := s.orderRepo.PageQuery(dto.Number, dto.Phone, dto.BeginTime, dto.EndTime, dto.Status, dto.Page, dto.PageSize)
	if err != nil {
		return nil, err
	}
	var vos []model.OrderVO
	for _, o := range list {
		details, _ := s.orderDetailRepo.FindByOrderID(o.ID)
		vos = append(vos, model.OrderVO{Orders: o, OrderDetailList: details})
	}
	return &model.PageResult{Total: total, Records: vos}, nil
}

func (s *OrderService) Statistics() (*model.OrderStatisticsVO, error) {
	toBeConfirmed, _ := s.orderRepo.CountByStatus(2)
	confirmed, _ := s.orderRepo.CountByStatus(3)
	delivery, _ := s.orderRepo.CountByStatus(4)
	return &model.OrderStatisticsVO{
		ToBeConfirmed:      int(toBeConfirmed),
		Confirmed:          int(confirmed),
		DeliveryInProgress: int(delivery),
	}, nil
}

func (s *OrderService) FindByID(id int64) (*model.OrderVO, error) {
	o, err := s.orderRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	details, _ := s.orderDetailRepo.FindByOrderID(o.ID)
	return &model.OrderVO{Orders: *o, OrderDetailList: details}, nil
}

func (s *OrderService) Confirm(id int64) error {
	o, err := s.orderRepo.FindByID(id)
	if err != nil {
		return err
	}
	if o.Status != 2 {
		return errors.New("订单状态不正确")
	}
	o.Status = 3
	return s.orderRepo.Update(o)
}

func (s *OrderService) Rejection(id int64, reason string) error {
	o, err := s.orderRepo.FindByID(id)
	if err != nil {
		return err
	}
	if o.Status != 2 {
		return errors.New("订单状态不正确")
	}
	o.Status = 6
	o.RejectionReason = reason
	return s.orderRepo.Update(o)
}

func (s *OrderService) Cancel(id int64, reason string) error {
	o, err := s.orderRepo.FindByID(id)
	if err != nil {
		return err
	}
	o.Status = 6
	o.CancelReason = reason
	now := time.Now()
	o.CancelTime = &now
	return s.orderRepo.Update(o)
}

func (s *OrderService) Delivery(id int64) error {
	o, err := s.orderRepo.FindByID(id)
	if err != nil {
		return err
	}
	if o.Status != 3 {
		return errors.New("订单状态不正确")
	}
	o.Status = 4
	now := time.Now()
	o.DeliveryTime = &now
	return s.orderRepo.Update(o)
}

func (s *OrderService) Complete(id int64) error {
	o, err := s.orderRepo.FindByID(id)
	if err != nil {
		return err
	}
	if o.Status != 4 {
		return errors.New("订单状态不正确")
	}
	o.Status = 5
	now := time.Now()
	o.CheckoutTime = &now
	return s.orderRepo.Update(o)
}

func (s *OrderService) UserPageQuery(userID int64, status *int, page, pageSize int) (*model.PageResult, error) {
	list, total, err := s.orderRepo.UserPageQuery(userID, status, page, pageSize)
	if err != nil {
		return nil, err
	}
	var vos []model.OrderVO
	for _, o := range list {
		details, _ := s.orderDetailRepo.FindByOrderID(o.ID)
		vos = append(vos, model.OrderVO{Orders: o, OrderDetailList: details})
	}
	return &model.PageResult{Total: total, Records: vos}, nil
}

func (s *OrderService) PaySuccess(orderNumber string) error {
	var o model.Orders
	if err := s.orderRepo.FindByNumber(orderNumber, &o); err != nil {
		return err
	}
	o.PayStatus = 1
	o.Status = 2
	now := time.Now()
	o.CheckoutTime = &now
	return s.orderRepo.Update(&o)
}

func (s *OrderService) UserCancel(userID, orderID int64) error {
	o, err := s.orderRepo.FindByID(orderID)
	if err != nil {
		return err
	}
	if o.UserID != userID {
		return errors.New("无权操作此订单")
	}
	o.Status = 6
	now := time.Now()
	o.CancelTime = &now
	return s.orderRepo.Update(o)
}

func (s *OrderService) Repetition(userID, orderID int64) error {
	details, err := s.orderDetailRepo.FindByOrderID(orderID)
	if err != nil {
		return err
	}
	for _, d := range details {
		item := model.ShoppingCart{
			Name:       d.Name,
			Image:      d.Image,
			UserID:     userID,
			DishID:     d.DishID,
			SetmealID:  d.SetmealID,
			DishFlavor: d.DishFlavor,
			Number:     d.Number,
			Amount:     d.Amount,
		}
		s.cartRepo.Create(&item)
	}
	return nil
}

func (s *OrderService) Reminder(orderID int64) error {
	o, err := s.orderRepo.FindByID(orderID)
	if err != nil {
		return err
	}
	websocket.DefaultHub.SendJSON(map[string]interface{}{
		"type":        2,
		"orderId":     o.ID,
		"orderNumber": o.Number,
		"amount":      o.Amount,
	})
	log.Printf("[Reminder] order %d reminder sent", orderID)
	return nil
}
