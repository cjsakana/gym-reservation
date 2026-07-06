package service

import "grs/model/database"

type ServiceGroup struct {
	JwtService
	UserService
	BaseService
	VenueService
	VenueTypeService
	ReservationService
	MaintenanceService
	WebsiteService
}

var ServiceGroupApp = new(ServiceGroup)

var (
	userModel        = database.UserModel{}
	venueTypeModel   = database.VenueTypeModel{}
	venueModel       = database.VenueModel{}
	reservationModel = database.ReservationModel{}
	maintenanceModel = database.MaintenanceModel{}
)
