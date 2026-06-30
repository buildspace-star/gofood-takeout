package repository

import (
	"gofood-takeout/internal/model"

	"gorm.io/gorm"
)

type EmployeeRepo struct {
	db *gorm.DB
}

func NewEmployeeRepo(db *gorm.DB) *EmployeeRepo {
	return &EmployeeRepo{db: db}
}

func (r *EmployeeRepo) FindByUsername(username string) (*model.Employee, error) {
	var emp model.Employee
	if err := r.db.Where("username = ?", username).First(&emp).Error; err != nil {
		return nil, err
	}
	return &emp, nil
}

func (r *EmployeeRepo) FindByID(id int64) (*model.Employee, error) {
	var emp model.Employee
	if err := r.db.First(&emp, id).Error; err != nil {
		return nil, err
	}
	return &emp, nil
}

func (r *EmployeeRepo) Create(emp *model.Employee) error {
	return r.db.Create(emp).Error
}

func (r *EmployeeRepo) Update(emp *model.Employee) error {
	return r.db.Save(emp).Error
}

func (r *EmployeeRepo) PageQuery(name string, page, pageSize int) ([]model.Employee, int64, error) {
	var list []model.Employee
	var total int64
	q := r.db.Model(&model.Employee{})
	if name != "" {
		q = q.Where("name LIKE ?", "%"+name+"%")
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
