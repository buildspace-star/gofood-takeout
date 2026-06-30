package repository

import (
	"gofood-takeout/internal/model"

	"gorm.io/gorm"
)

type ShoppingCartRepo struct {
	db *gorm.DB
}

func NewShoppingCartRepo(db *gorm.DB) *ShoppingCartRepo {
	return &ShoppingCartRepo{db: db}
}

func (r *ShoppingCartRepo) FindByUserAndDish(userID int64, dishID *int64, setmealID *int64, dishFlavor string) (*model.ShoppingCart, error) {
	var item model.ShoppingCart
	q := r.db.Where("user_id = ?", userID)
	if dishID != nil {
		q = q.Where("dish_id = ?", *dishID)
	}
	if setmealID != nil {
		q = q.Where("setmeal_id = ?", *setmealID)
	}
	if dishFlavor != "" {
		q = q.Where("dish_flavor = ?", dishFlavor)
	}
	if err := q.First(&item).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *ShoppingCartRepo) Create(item *model.ShoppingCart) error {
	return r.db.Create(item).Error
}

func (r *ShoppingCartRepo) Update(item *model.ShoppingCart) error {
	return r.db.Save(item).Error
}

func (r *ShoppingCartRepo) ListByUserID(userID int64) ([]model.ShoppingCart, error) {
	var list []model.ShoppingCart
	if err := r.db.Where("user_id = ?", userID).Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *ShoppingCartRepo) CleanByUserID(userID int64) error {
	return r.db.Where("user_id = ?", userID).Delete(&model.ShoppingCart{}).Error
}

func (r *ShoppingCartRepo) DeleteByID(id int64) error {
	return r.db.Delete(&model.ShoppingCart{}, id).Error
}
