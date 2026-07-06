package database

import (
	"gorm.io/gorm"
	"grs/model/appTypes"
	"grs/svc"
	"time"
)

type Reservation struct {
	BaseModel
	No        string             `json:"no" gorm:"index"`
	VenueId   uint               `json:"venue_id"`
	StartTime time.Time          `json:"start_time"`
	EndTime   time.Time          `json:"end_time"`
	Week      appTypes.Weekday   `json:"week"`
	Status    appTypes.Status    `json:"status"`
	Mode      appTypes.ModeOfPay `json:"mode"` // 支付方式
	Amount    float64            `json:"amount"`
}

type ReservationModel struct{}

func (*ReservationModel) Create(rez *Reservation) error {
	return svc.DB.Create(rez).Error
}

func (*ReservationModel) Update(id uint, status appTypes.Status) error {
	return svc.DB.Model(&Reservation{}).Where("id = ?", id).Update("status", status).Error
}

func (*ReservationModel) FindByNo(No string, status, offset, pageSize int) ([]Reservation, int64, error) {
	var reservations []Reservation
	var total int64
	sort := "desc"
	db := svc.DB.Model(&Reservation{}).Where("no = ?", No)
	if status == 1 {
		db = db.Where("start_time >= CURDATE()").Where("status = 2")
		sort = "asc"
	}
	if err := db.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := db.Order("start_time " + sort).
		Offset(offset).Limit(pageSize).Find(&reservations).Error

	return reservations, total, err
}

func (*ReservationModel) FindById(id uint) (*Reservation, error) {
	var reservation Reservation
	err := svc.DB.Where("id = ?", id).Take(&reservation).Error
	return &reservation, err
}

func (*ReservationModel) FindAll(startTime, endTime time.Time, status appTypes.Status, offset, pageSize int) ([]Reservation, int64, error) {
	var reservations []Reservation
	var total int64
	db := svc.DB.Model(&Reservation{})

	// 按时间范围查询
	if !startTime.IsZero() {
		db = db.Where("start_time >= ?", startTime)
	}
	if !endTime.IsZero() {
		db = db.Where("end_time <= ?", endTime)
	}
	if status != -1 {
		db = db.Where("status = ?", status)
	}

	if err := db.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := db.Order("start_time DESC").
		Offset(offset).Limit(pageSize).Find(&reservations).Error

	return reservations, total, err
}

func (*ReservationModel) GetRecentlyAvailable(no string) (*Reservation, error) {
	var reservation Reservation
	err := svc.DB.Where("no = ?", no).
		Where("status = 2").Where("start_time >= NOW()").
		Order("start_time ASC").First(&reservation).Error
	return &reservation, err
}

func (*ReservationModel) Expiry() error {
	return svc.DB.Model(&Reservation{}).Where(" status = 2").Where("end_time <= NOW()").
		Update("status", 5).Error
}

func (*ReservationModel) GetReservationCountsByWeek(startTime, endTime time.Time) (map[appTypes.Weekday]int64, error) {
	var results []struct {
		Week  appTypes.Weekday
		Count int64
	}

	db := svc.DB.Model(&Reservation{}).
		Select("week, COUNT(*) as count")
	if !startTime.IsZero() {
		db = db.Where("start_time >= ?", startTime)
	}
	if !endTime.IsZero() {
		db = db.Where("end_time <= ?", endTime)
	}
	err := db.Group("week").Find(&results).Error

	if err != nil {
		return nil, err
	}

	counts := make(map[appTypes.Weekday]int64)
	for _, result := range results {
		counts[result.Week] = result.Count
	}

	return counts, nil
}
