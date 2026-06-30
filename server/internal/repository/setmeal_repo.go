package repository

import (
	"gofood-takeout/internal/model"

	"gorm.io/gorm"
)

type SetmealRepo struct {
	db *gorm.DB
}

func NewSetmealRepo(db *gorm.DB) *SetmealRepo {
	return &SetmealRepo{db: db}
}

func (r *SetmealRepo) Create(s *model.Setmeal) error {
	return r.db.Create(s).Error
}

func (r *SetmealRepo) FindByID(id int64) (*model.Setmeal, error) {
	var s model.Setmeal
	if err := r.db.First(&s, id).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *SetmealRepo) Update(s *model.Setmeal) error {
	return r.db.Save(s).Error
}

func (r *SetmealRepo) Delete(id int64) error {
	return r.db.Delete(&model.Setmeal{}, id).Error
}

func (r *SetmealRepo) PageQuery(categoryID int, name string, status *int, page, pageSize int) ([]model.Setmeal, int64, error) {
	var list []model.Setmeal
	var total int64
	q := r.db.Model(&model.Setmeal{})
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

func (r *SetmealRepo) ListByCategoryID(categoryID int64) ([]model.Setmeal, error) {
	var list []model.Setmeal
	if err := r.db.Where("category_id = ? AND status = 1", categoryID).Order("create_time desc").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *SetmealRepo) UpdateStatus(id int64, status int) error {
	return r.db.Model(&model.Setmeal{}).Where("id = ?", id).Update("status", status).Error
}

type SetmealDishRepo struct {
	db *gorm.DB
}

func NewSetmealDishRepo(db *gorm.DB) *SetmealDishRepo {
	return &SetmealDishRepo{db: db}
}

func (r *SetmealDishRepo) BatchCreate(dishes []model.SetmealDish) error {
	return r.db.Create(&dishes).Error
}

func (r *SetmealDishRepo) DeleteBySetmealID(setmealID int64) error {
	return r.db.Where("setmeal_id = ?", setmealID).Delete(&model.SetmealDish{}).Error
}

func (r *SetmealDishRepo) FindBySetmealID(setmealID int64) ([]model.SetmealDish, error) {
	var list []model.SetmealDish
	if err := r.db.Where("setmeal_id = ?", setmealID).Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}
