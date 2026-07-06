package service

import (
	"grs/model/database"
	"grs/svc"
	"grs/xerror"
)

type VenueTypeService struct{}

func (*VenueTypeService) CreateVenueType(venueType *database.VenueType) error {
	err := venueTypeModel.Create(svc.DB, venueType)
	if err != nil {
		return xerror.CreateVenueTypeFail
	}
	return nil
}

func (*VenueTypeService) UpdateVenueType(venueType *database.VenueType) error {
	err := venueTypeModel.Update(svc.DB, venueType)
	if err != nil {
		return xerror.UpdateVenueTypeFail
	}
	return nil
}

func (*VenueTypeService) DeleteVenueType(VtId uint) error {
    tx := svc.DB.Begin()
    if tx.Error != nil {
        return xerror.DeleteVenueTypeFail
    }

    err := venueTypeModel.Delete(tx, VtId)
    if err != nil {
        tx.Rollback()
        return xerror.DeleteVenueTypeFail
    }

    err = venueModel.Deletes(tx, VtId)
    if err != nil {
        tx.Rollback()
        return xerror.DeleteVenueFail
    }
    
    return tx.Commit().Error
}

func (*VenueTypeService) FindVenueType(page, pageSize int) ([]database.VenueType, error) {
	offset := (page - 1) * pageSize
	VenueType, err := venueTypeModel.Find(svc.DB, offset, pageSize)
	if err != nil {
		return nil, xerror.VenueTypeAbsent
	}
	return VenueType, nil
}

func (*VenueTypeService) GetVenueType(id uint) (*database.VenueType, error) {
	venueType, err := venueTypeModel.Get(svc.DB, id)
	if err != nil {
		return nil, xerror.VenueTypeAbsent
	}
	return &venueType, nil
}
