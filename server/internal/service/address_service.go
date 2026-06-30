package service

import (
	"gofood-takeout/internal/model"
	"gofood-takeout/internal/repository"
)

type AddressBookService struct {
	repo *repository.AddressBookRepo
}

func NewAddressBookService(repo *repository.AddressBookRepo) *AddressBookService {
	return &AddressBookService{repo: repo}
}

func (s *AddressBookService) Create(userID int64, dto model.AddressBookDTO) error {
	a := &model.AddressBook{
		UserID:       userID,
		Consignee:    dto.Consignee,
		Sex:          dto.Sex,
		Phone:        dto.Phone,
		ProvinceCode: dto.ProvinceCode,
		ProvinceName: dto.ProvinceName,
		CityCode:     dto.CityCode,
		CityName:     dto.CityName,
		DistrictCode: dto.DistrictCode,
		DistrictName: dto.DistrictName,
		Detail:       dto.Detail,
		Label:        dto.Label,
		IsDefault:    0,
	}
	return s.repo.Create(a)
}

func (s *AddressBookService) FindByID(id int64) (*model.AddressBook, error) {
	return s.repo.FindByID(id)
}

func (s *AddressBookService) Update(id int64, dto model.AddressBookDTO) error {
	a, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	a.Consignee = dto.Consignee
	a.Sex = dto.Sex
	a.Phone = dto.Phone
	a.ProvinceCode = dto.ProvinceCode
	a.ProvinceName = dto.ProvinceName
	a.CityCode = dto.CityCode
	a.CityName = dto.CityName
	a.DistrictCode = dto.DistrictCode
	a.DistrictName = dto.DistrictName
	a.Detail = dto.Detail
	a.Label = dto.Label
	return s.repo.Update(a)
}

func (s *AddressBookService) SetDefault(userID, id int64) error {
	s.repo.ResetDefault(userID)
	a, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	a.IsDefault = 1
	return s.repo.Update(a)
}

func (s *AddressBookService) Delete(id int64) error {
	return s.repo.Delete(id)
}

func (s *AddressBookService) ListByUserID(userID int64) ([]model.AddressBook, error) {
	return s.repo.ListByUserID(userID)
}

func (s *AddressBookService) FindDefaultByUserID(userID int64) (*model.AddressBook, error) {
	return s.repo.FindDefaultByUserID(userID)
}
