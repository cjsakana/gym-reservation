package service

import (
	"grs/model/database"
	"grs/svc"
	"grs/xerror"
)

type VenueService struct{}

func (*VenueService) CreateVenue(venue *database.Venue) error {
	db := svc.DB

	_, err := venueModel.GetByVTIdAndNum(db, venue.VenueTypeID, venue.Number)
	if err == nil {
		return xerror.VenueExisted
	}
	err = venueModel.Create(db, venue)
	if err != nil {
		return xerror.CreateVenueFail
	}
	return nil
}

func (*VenueService) UpdateVenue(venue *database.Venue) error {
	err := venueModel.Update(svc.DB, venue)
	if err != nil {
		return xerror.UpdateVenueFail
	}
	return nil
}

func (*VenueService) DeleteById(id uint) error {
	err := venueModel.Delete(svc.DB, id)
	if err != nil {
		return xerror.DeleteVenueFail
	}
	return nil
}

func (*VenueService) FindVenuesByVTId(VtId uint, page, pageSize int) ([]database.Venue, error) {
	offset := (page - 1) * pageSize
	venues, err := venueModel.FindByVTID(svc.DB, VtId, offset, pageSize)
	if err != nil {
		return nil, xerror.VenueAbsent
	}
	return venues, nil
}

func (*VenueService) GetVenueById(id uint) (*database.Venue, error) {
	v, err := venueModel.GetByID(svc.DB, id)
	if err != nil {
		return nil, xerror.VenueAbsent
	}
	return v, nil
}
