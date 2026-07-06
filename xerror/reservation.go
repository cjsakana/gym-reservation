package xerror

import "grs/model/appTypes"

const (
	createReservationFailCode = 4000 + iota
	cancelReservationFailCode
	findReservationFailCode
	reservationAbsentCode
)

var (
	CreateReservationFail = appTypes.New(createReservationFailCode, "预约失败，请重试")
	CancelReservationFail = appTypes.New(cancelReservationFailCode, "修改失败，请重试")
	FindReservationFail   = appTypes.New(findReservationFailCode, "查找所有预约信息失败，请重试")
	ReservationAbsent     = appTypes.New(reservationAbsentCode, "查找预约信息失败，请重试")
)
