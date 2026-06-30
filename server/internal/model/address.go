package model

type AddressBook struct {
	ID           int64  `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID       int64  `json:"userId" gorm:"column:user_id;not null"`
	Consignee    string `json:"consignee" gorm:"type:varchar(50)"`
	Sex          string `json:"sex" gorm:"type:varchar(2)"`
	Phone        string `json:"phone" gorm:"type:varchar(11);not null"`
	ProvinceCode string `json:"provinceCode" gorm:"column:province_code;type:varchar(12)"`
	ProvinceName string `json:"provinceName" gorm:"column:province_name;type:varchar(32)"`
	CityCode     string `json:"cityCode" gorm:"column:city_code;type:varchar(12)"`
	CityName     string `json:"cityName" gorm:"column:city_name;type:varchar(32)"`
	DistrictCode string `json:"districtCode" gorm:"column:district_code;type:varchar(12)"`
	DistrictName string `json:"districtName" gorm:"column:district_name;type:varchar(32)"`
	Detail       string `json:"detail" gorm:"type:varchar(200)"`
	Label        string `json:"label" gorm:"type:varchar(100)"`
	IsDefault    int    `json:"isDefault" gorm:"column:is_default;default:0"`
}

func (AddressBook) TableName() string { return "address_book" }

type AddressBookDTO struct {
	Consignee    string `json:"consignee" binding:"required"`
	Sex          string `json:"sex" binding:"required"`
	Phone        string `json:"phone" binding:"required"`
	ProvinceCode string `json:"provinceCode"`
	ProvinceName string `json:"provinceName"`
	CityCode     string `json:"cityCode"`
	CityName     string `json:"cityName"`
	DistrictCode string `json:"districtCode"`
	DistrictName string `json:"districtName"`
	Detail       string `json:"detail" binding:"required"`
	Label        string `json:"label"`
}
