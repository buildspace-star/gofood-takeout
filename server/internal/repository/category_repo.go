package repository

import (
	"gofood-takeout/internal/model"

	"gorm.io/gorm"
)

type CategoryRepo struct {
	db *gorm.DB
}

func NewCategoryRepo(db *gorm.DB) *CategoryRepo {
	return &CategoryRepo{db: db}
}

func (r *CategoryRepo) Create(c *model.Category) error {
	return r.db.Create(c).Error
}

func (r *CategoryRepo) FindByID(id int64) (*model.Category, error) {
	var c model.Category
	if err := r.db.First(&c, id).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *CategoryRepo) Update(c *model.Category) error {
	return r.db.Save(c).Error
}

func (r *CategoryRepo) Delete(id int64) error {
	return r.db.Delete(&model.Category{}, id).Error
}

func (r *CategoryRepo) PageQuery(name string, catType, page, pageSize int) ([]model.Category, int64, error) {
	var list []model.Category
	var total int64
	q := r.db.Model(&model.Category{})
	if name != "" {
		q = q.Where("name LIKE ?", "%"+name+"%")
	}
	if catType > 0 {
		q = q.Where("type = ?", catType)
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (page - 1) * pageSize
	if err := q.Offset(offset).Limit(pageSize).Order("sort, create_time desc").Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *CategoryRepo) ListByType(catType int) ([]model.Category, error) {
	var list []model.Category
	q := r.db.Where("status = 1")
	if catType > 0 {
		q = q.Where("type = ?", catType)
	}
	if err := q.Order("sort, create_time desc").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *CategoryRepo) CountDishByCategoryID(categoryID int64) (int64, error) {
	var count int64
	err := r.db.Model(&model.Dish{}).Where("category_id = ?", categoryID).Count(&count).Error
	return count, err
}

func (r *CategoryRepo) CountSetmealByCategoryID(categoryID int64) (int64, error) {
	var count int64
	err := r.db.Model(&model.Setmeal{}).Where("category_id = ?", categoryID).Count(&count).Error
	return count, err
}
