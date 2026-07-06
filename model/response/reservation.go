package response

import (
	"grs/model/appTypes"
	"grs/model/database"
)

type CreateReservationResp struct {
	ID uint `json:"id"` // 给前端不断轮询，查看转态是否是已预约
}

type FindReservationResp struct {
	Reservations []database.Reservation `json:"reservations"`
	Total        int64                  `json:"total"`
}

// GetReservationResp 没做分表分库，所以本质上可以从 FindReservationResp 看到某个预约的具体信息
type GetReservationResp struct {
	Reservation database.Reservation `json:"reservation"`
}

type GetFirstAvailableReservationResp struct {
	QR          string `json:"qr"` // base64的信息
	VenueID     uint   `json:"venue_id"`
	VenueTypeID uint   `json:"venue_type_id"` // 运动场类型
	Number      int    `json:"number"`        // 第几号场地
	Name        string `json:"name"`          // 场地名称：如 羽毛球场，篮球场等
}

type GetReservationCountsByWeekResp struct {
	Counts map[appTypes.Weekday]int64 `json:"counts"`
}
