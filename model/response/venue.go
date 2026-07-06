package response

import (
	"grs/model/database"
	"time"
)

type FindVenuesByVTIdResp struct {
	Venues []database.Venue `json:"venues"`
	Len    int              `json:"len"`
}

type GetVenueInfo struct {
	ID           uint      `json:"id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	VenueTypeID  uint      `json:"venue_type_id"`  // 运动场类型
	Number       int       `json:"number"`         // 第几号场地
	Name         string    `json:"name"`           // 场地名称：如 羽毛球场，篮球场等
	PricePerHour float64   `json:"price_per_hour"` // 每小时价格
}
