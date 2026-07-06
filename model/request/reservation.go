package request

import (
	"grs/model/appTypes"
)

type CreateReservationReq struct {
	VenueId   uint               `json:"venue_id"`
	StartTime string             `json:"start_time"`
	EndTime   string             `json:"end_time"`
	Week      appTypes.Weekday   `json:"week"`
	Mode      appTypes.ModeOfPay `json:"mode"` // 支付方式
	Amount    float64            `json:"amount"`
}

type UpdateReservationReq struct {
	ID     uint            `json:"id"`
	Status appTypes.Status `json:"status"`
}

type FindAllReservationReq struct {
	StartTime string          `json:"start_time"`
	EndTime   string          `json:"end_time"`
	Status    appTypes.Status `json:"status"` // -1 全部
}

type GetReservationCountsByWeekReq struct {
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
}
