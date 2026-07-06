package database

import (
	"gorm.io/gorm"
	"grs/svc"
	"time"
)

type Maintenance struct {
	BaseModel
	AdminNo   string    `json:"admin_no"` //操作人id
	VenueID   uint      `json:"venue_id"` // 0 为全部，具体某个场地
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
	Reason    string    `json:"reason"`
}

type MaintenanceModel struct{}

func (*MaintenanceModel) Create(maint *Maintenance) error {
	return svc.DB.Create(maint).Error
}

func (*MaintenanceModel) Update(maint *Maintenance) error {
	return svc.DB.Updates(maint).Error
}

func (*MaintenanceModel) Delete(id uint) error {
	return svc.DB.Delete(&Maintenance{}, id).Error
}

func (*MaintenanceModel) Get(id uint) (Maintenance, error) {
	var maint Maintenance
	err := svc.DB.Model(&Maintenance{}).Where("id = ?", id).First(&maint).Error
	return maint, err
}

func (*MaintenanceModel) Find(m *Maintenance, venueTypeId uint, offset, pageSize int) ([]Maintenance, int64, error) {
	var maints []Maintenance
	var total int64
	db := svc.DB.Model(&Maintenance{})
	if m != nil {
		if venueTypeId != 0 {
			// venueTypeId 关联到 venueID
			var venueIDs []uint
			svc.DB.Model(&Venue{}).Where("venue_type_id = ?", venueTypeId).Pluck("id", &venueIDs)
			if len(venueIDs) > 0 {
				db = db.Where("venue_id IN ?", venueIDs)
			} else {
				// 没有对应场地，直接返回空
				return []Maintenance{}, 0, nil
			}
		}
		if m.Reason != "" {
			db = db.Where("reason like ?", "%"+m.Reason+"%")
		}
	}

	startTime, endTime := m.StartTime, m.EndTime
	// 按时间范围查询
	if !startTime.IsZero() && !endTime.IsZero() {
		db = db.Where("start_time  BETWEEN ? AND ?", startTime, endTime)
	} else if !startTime.IsZero() {
		db = db.Where("start_time  >= ?", startTime)
	} else if !endTime.IsZero() {
		db = db.Where("start_time  <= ?", endTime)
	}
	// 查询总数
	if err := db.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	// 排序和分页
	err := db.Order("start_time  DESC").Offset(offset).Limit(pageSize).Find(&maints).Error
	return maints, total, err
}
