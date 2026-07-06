package service

import (
	"grs/model/appTypes"
	"grs/model/database"
	"grs/xerror"
	"time"
)

type ReservationService struct{}

func (*ReservationService) Create(rez *database.Reservation) (uint, error) {
	err := reservationModel.Create(rez)
	if err != nil {
		return 0, xerror.CreateReservationFail
	}
	return rez.ID, nil
}

func (*ReservationService) Update(id uint, status appTypes.Status) error {
	err := reservationModel.Update(id, status)
	if err != nil {
		// 支付情况
		if status == appTypes.Paid {
			return xerror.PayFail
		}
		// 取消情况
		return xerror.CancelReservationFail
	}
	return nil
}

func (*ReservationService) FindByNo(no string, status, page, pageSize int) ([]database.Reservation, int64, error) {
	offset := (page - 1) * pageSize
	rezs, total, err := reservationModel.FindByNo(no, status, offset, pageSize)
	if err != nil {
		return nil, -1, xerror.FindReservationFail
	}
	if total == 0 {
		return nil, 0, nil
	}
	return rezs, total, nil
}

func (*ReservationService) FindById(id uint) (*database.Reservation, error) {
	rez, err := reservationModel.FindById(id)
	if err != nil {
		return nil, xerror.ReservationAbsent
	}
	return rez, nil
}

func (*ReservationService) FindAll(startTime, endTime time.Time, status appTypes.Status, page, pageSize int) ([]database.Reservation, int64, error) {
	offset := (page - 1) * pageSize
	rez, total, err := reservationModel.FindAll(startTime, endTime, status, offset, pageSize)
	if err != nil {
		return nil, 0, xerror.ReservationAbsent
	}
	if total == 0 {
		return rez, total, nil
	}
	return rez, total, nil
}

func (*ReservationService) GetRecentlyAvailable(no string) (*database.Reservation, error) {
	rez, err := reservationModel.GetRecentlyAvailable(no)
	if err != nil {
		return nil, xerror.ReservationAbsent
	}
	return rez, nil
}
func (*ReservationService) Expiry() error {
	err := reservationModel.Expiry()
	return err
}

func (*ReservationService) GetReservationCountsByWeek(startTime, endTime time.Time) (map[appTypes.Weekday]int64, error) {
	counts, err := reservationModel.GetReservationCountsByWeek(startTime, endTime)
	return counts, err
}
