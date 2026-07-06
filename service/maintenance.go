package service

import (
	"grs/model/database"
	"grs/xerror"
)

type MaintenanceService struct{}

func (*MaintenanceService) Create(maintenance *database.Maintenance) error {
	err := maintenanceModel.Create(maintenance)
	if err != nil {
		return xerror.CreateMaintFail
	}
	return nil
}

func (*MaintenanceService) Update(maintenance *database.Maintenance) error {
	err := maintenanceModel.Update(maintenance)
	if err != nil {
		return xerror.UpdateMaintFail
	}
	return nil
}

func (*MaintenanceService) Delete(id uint) error {
	err := maintenanceModel.Delete(id)
	if err != nil {
		return xerror.DeleteMaintFail
	}
	return nil
}

func (*MaintenanceService) Find(m *database.Maintenance, venueTypeId uint, page, pageSize int) ([]database.Maintenance, int64, error) {
	offset := (page - 1) * pageSize

	maints, total, err := maintenanceModel.Find(m, venueTypeId, offset, pageSize)
	if err != nil {
		return nil, -1, xerror.FindMaintFail
	}
	if total == 0 {
		return nil, 0, nil
	}
	return maints, total, err
}

func (*MaintenanceService) Get(id uint) (*database.Maintenance, error) {
	maint, err := maintenanceModel.Get(id)
	if err != nil {
		return nil, xerror.MaintAbsent
	}
	return &maint, nil
}
