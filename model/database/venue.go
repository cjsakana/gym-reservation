package database

import (
	"gorm.io/gorm"
)

type Venue struct {
	BaseModel
	VenueTypeID uint `json:"venue_type_id" gorm:"index"` // 运动场类型
	Number      int  `json:"number"`                     // 第几号场地
}

// BeforeCreate 创建场馆时自动设置Number
func (v *Venue) BeforeCreate(tx *gorm.DB) (err error) {
	var maxNumber int
	tx.Model(&Venue{}).Where("venue_type_id = ?", v.VenueTypeID).Select("COALESCE(MAX(number), 0)").Scan(&maxNumber)
	v.Number = maxNumber + 1
	return nil
}

type VenueModel struct{}

func (*VenueModel) Create(db *gorm.DB, v *Venue) error {
	return db.Create(v).Error
}
func (*VenueModel) Delete(db *gorm.DB, id uint) error {
	return db.Delete(&Venue{}, id).Error
}
func (*VenueModel) Deletes(db *gorm.DB, vtid uint) error {
	return db.Delete(&Venue{}, "venue_type_id = ?", vtid).Error
}
func (*VenueModel) Update(db *gorm.DB, v *Venue) error {
	return db.Updates(v).Error
}
func (*VenueModel) FindByVTID(db *gorm.DB, vtId uint, offset, pageSize int) ([]Venue, error) {
	var venues []Venue
	err := db.Where("venue_type_id = ?", vtId).Offset(offset).Limit(pageSize).Find(&venues).Error
	return venues, err
}

func (*VenueModel) GetByVTIdAndNum(db *gorm.DB, vtId uint, num int) (*Venue, error) {
	var venues Venue
	err := db.Where("venue_type_id = ?", vtId).
		Where("number = ?", num).Take(&venues).Error
	return &venues, err
}

func (*VenueModel) GetByID(db *gorm.DB, id uint) (*Venue, error) {
	var venue Venue
	err := db.Where("id = ?", id).Take(&venue).Error
	return &venue, err
}
