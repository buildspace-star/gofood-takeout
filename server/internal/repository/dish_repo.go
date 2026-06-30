package repository

import (
	"gofood-takeout/internal/model"

	"gorm.io/gorm"
)

type DishRepo struct {
	db *gorm.DB
}

func NewDishRepo(db *gorm.DB) *DishRepo {
	return &DishRepo{db: db}
}

func (r *DishRepo) Create(d *model.Dish) error {
	return r.db.Create(d).Error
}

func (r *DishRepo) FindByID(id int64) (*model.Dish, error) {
	var d model.Dish
	if err := r.db.First(&d, id).Error; err != nil {
		return nil, err
	}
	return &d, nil
}

func (r *DishRepo) Update(d *model.Dish) error {
	return r.db.Save(d).Error
}

func (r *DishRepo) Delete(id int64) error {
	return r.db.Delete(&model.Dish{}, id).Error
}

func (r *DishRepo) PageQuery(categoryID int, name string, status *int, page, pageSize int) ([]model.Dish, int64, error) {
	var list []model.Dish
	var total int64
	q := r.db.Model(&model.Dish{})
	if categoryID > 0 {
		q = q.Where("category_id = ?", categoryID)
	}
	if name != "" {
		q = q.Where("name LIKE ?", "%"+name+"%")
	}
	if status != nil {
		q = q.Where("status = ?", *status)
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (page - 1) * pageSize
	if err := q.Offset(offset).Limit(pageSize).Order("create_time desc").Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *DishRepo) ListByCategoryID(categoryID int64) ([]model.Dish, error) {
	var list []model.Dish
	if err := r.db.Where("category_id = ? AND status = 1", categoryID).Order("create_time desc, id desc").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *DishRepo) UpdateStatus(id int64, status int) error {
	return r.db.Model(&model.Dish{}).Where("id = ?", id).Update("status", status).Error
}

type DishFlavorRepo struct {
	db *gorm.DB
}

func NewDishFlavorRepo(db *gorm.DB) *DishFlavorRepo {
	return &DishFlavorRepo{db: db}
}

func (r *DishFlavorRepo) BatchCreate(flavors []model.DishFlavor) error {
	return r.db.Create(&flavors).Error
}

func (r *DishFlavorRepo) DeleteByDishID(dishID int64) error {
	return r.db.Where("dish_id = ?", dishID).Delete(&model.DishFlavor{}).Error
}

func (r *DishFlavorRepo) FindByDishID(dishID int64) ([]model.DishFlavor, error) {
	var list []model.DishFlavor
	if err := r.db.Where("dish_id = ?", dishID).Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *DishFlavorRepo) FindByDishIDs(dishIDs []int64) ([]model.DishFlavor, error) {
	var list []model.DishFlavor
	if len(dishIDs) == 0 {
		return list, nil
	}
	if err := r.db.Where("dish_id IN ?", dishIDs).Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}
