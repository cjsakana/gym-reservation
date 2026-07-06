package database

import (
	"gorm.io/gorm"
)

type VenueType struct {
	BaseModel
	Name         string  `json:"name" gorm:"type:varchar(20)"`                           // 场地名称：如 羽毛球场，篮球场等
	PricePerHour float64 `json:"price_per_hour" gorm:"type:decimal(10,2);default:0.00"` // 每小时价格
}

type VenueTypeModel struct{}

func (*VenueTypeModel) Create(db *gorm.DB, vt *VenueType) error {
	return db.Save(vt).Error
}

func (*VenueTypeModel) Find(db *gorm.DB, offset, pageSize int) ([]VenueType, error) {
	var vts []VenueType
	err := db.Offset(offset).Limit(pageSize).Find(&vts).Error
	return vts, err
}
func (*VenueTypeModel) Get(db *gorm.DB, id uint) (VenueType, error) {
	var vt VenueType
	err := db.Where("id = ?", id).Take(&vt).Error
	return vt, err
}

func (*VenueTypeModel) Update(db *gorm.DB, vt *VenueType) error {
	return db.Save(vt).Error
}

func (*VenueTypeModel) Delete(db *gorm.DB, id uint) error {
	return db.Delete(&VenueType{}, id).Error
}
