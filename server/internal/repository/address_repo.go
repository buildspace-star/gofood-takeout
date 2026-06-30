package repository

import (
	"gofood-takeout/internal/model"

	"gorm.io/gorm"
)

type AddressBookRepo struct {
	db *gorm.DB
}

func NewAddressBookRepo(db *gorm.DB) *AddressBookRepo {
	return &AddressBookRepo{db: db}
}

func (r *AddressBookRepo) Create(a *model.AddressBook) error {
	return r.db.Create(a).Error
}

func (r *AddressBookRepo) FindByID(id int64) (*model.AddressBook, error) {
	var a model.AddressBook
	if err := r.db.First(&a, id).Error; err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *AddressBookRepo) Update(a *model.AddressBook) error {
	return r.db.Save(a).Error
}

func (r *AddressBookRepo) Delete(id int64) error {
	return r.db.Delete(&model.AddressBook{}, id).Error
}

func (r *AddressBookRepo) ListByUserID(userID int64) ([]model.AddressBook, error) {
	var list []model.AddressBook
	if err := r.db.Where("user_id = ?", userID).Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *AddressBookRepo) FindDefaultByUserID(userID int64) (*model.AddressBook, error) {
	var a model.AddressBook
	if err := r.db.Where("user_id = ? AND is_default = 1", userID).First(&a).Error; err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *AddressBookRepo) ResetDefault(userID int64) error {
	return r.db.Model(&model.AddressBook{}).Where("user_id = ?", userID).Update("is_default", 0).Error
}
