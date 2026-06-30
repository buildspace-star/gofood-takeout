package repository

import (
	"time"

	"gofood-takeout/internal/model"

	"gorm.io/gorm"
)

type OrderRepo struct {
	db *gorm.DB
}

func NewOrderRepo(db *gorm.DB) *OrderRepo {
	return &OrderRepo{db: db}
}

func (r *OrderRepo) Create(o *model.Orders) error {
	return r.db.Create(o).Error
}

func (r *OrderRepo) FindByID(id int64) (*model.Orders, error) {
	var o model.Orders
	if err := r.db.First(&o, id).Error; err != nil {
		return nil, err
	}
	return &o, nil
}

func (r *OrderRepo) Update(o *model.Orders) error {
	return r.db.Save(o).Error
}

func (r *OrderRepo) FindByNumber(number string, o *model.Orders) error {
	return r.db.Where("number = ?", number).First(o).Error
}

func (r *OrderRepo) PageQuery(number, phone, beginTime, endTime string, status *int, page, pageSize int) ([]model.Orders, int64, error) {
	var list []model.Orders
	var total int64
	q := r.db.Model(&model.Orders{})
	if number != "" {
		q = q.Where("number LIKE ?", "%"+number+"%")
	}
	if phone != "" {
		q = q.Where("phone LIKE ?", "%"+phone+"%")
	}
	if beginTime != "" {
		q = q.Where("order_time >= ?", beginTime)
	}
	if endTime != "" {
		q = q.Where("order_time <= ?", endTime)
	}
	if status != nil {
		q = q.Where("status = ?", *status)
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (page - 1) * pageSize
	if err := q.Offset(offset).Limit(pageSize).Order("order_time desc").Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *OrderRepo) UserPageQuery(userID int64, status *int, page, pageSize int) ([]model.Orders, int64, error) {
	var list []model.Orders
	var total int64
	q := r.db.Model(&model.Orders{}).Where("user_id = ?", userID)
	if status != nil {
		q = q.Where("status = ?", *status)
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (page - 1) * pageSize
	if err := q.Offset(offset).Limit(pageSize).Order("order_time desc").Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *OrderRepo) CountByStatus(status int) (int64, error) {
	var count int64
	err := r.db.Model(&model.Orders{}).Where("status = ?", status).Count(&count).Error
	return count, err
}

func (r *OrderRepo) SumTurnover(beginTime, endTime string) (float64, error) {
	var total float64
	q := r.db.Model(&model.Orders{}).Where("status IN ?", []int{4, 5})
	if beginTime != "" {
		q = q.Where("order_time >= ?", beginTime)
	}
	if endTime != "" {
		q = q.Where("order_time <= ?", endTime)
	}
	if err := q.Select("COALESCE(SUM(amount), 0)").Scan(&total).Error; err != nil {
		return 0, err
	}
	return total, nil
}

func (r *OrderRepo) CountOrders(beginTime, endTime string, statuses []int) (int64, error) {
	var count int64
	q := r.db.Model(&model.Orders{}).Where("status IN ?", statuses)
	if beginTime != "" {
		q = q.Where("order_time >= ?", beginTime)
	}
	if endTime != "" {
		q = q.Where("order_time <= ?", endTime)
	}
	if err := q.Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

func (r *OrderRepo) Top10Sales(beginTime, endTime string) ([]model.GoodsSalesDTO, error) {
	var list []model.GoodsSalesDTO
	r.db.Model(&model.OrderDetail{}).
		Select("name, SUM(number) as number").
		Joins("JOIN orders ON orders.id = order_detail.order_id").
		Where("orders.status IN ?", []int{4, 5}).
		Where("orders.order_time >= ? AND orders.order_time <= ?", beginTime, endTime).
		Group("name").
		Order("number desc").
		Limit(10).
		Find(&list)
	return list, nil
}

func (r *OrderRepo) CancelTimeoutOrders(threshold time.Time) int64 {
	result := r.db.Model(&model.Orders{}).
		Where("status = 1 AND order_time < ?", threshold).
		Updates(map[string]interface{}{
			"status":        6,
			"cancel_reason": "订单超时，自动取消",
			"cancel_time":   time.Now(),
		})
	return result.RowsAffected
}

type OrderDetailRepo struct {
	db *gorm.DB
}

func NewOrderDetailRepo(db *gorm.DB) *OrderDetailRepo {
	return &OrderDetailRepo{db: db}
}

func (r *OrderDetailRepo) BatchCreate(details []model.OrderDetail) error {
	return r.db.Create(&details).Error
}

func (r *OrderDetailRepo) FindByOrderID(orderID int64) ([]model.OrderDetail, error) {
	var list []model.OrderDetail
	if err := r.db.Where("order_id = ?", orderID).Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}
