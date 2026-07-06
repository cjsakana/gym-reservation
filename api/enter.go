package api

import "grs/service"

type ApiGroup struct {
	UserApi
	BaseApi
	VenueApi
	VenueTypeApi
	ReservationApi
	MaintenanceApi
	WebsiteApi
}

var ApiGroupApp = new(ApiGroup)

var userService = service.ServiceGroupApp.UserService
var jwtService = service.ServiceGroupApp.JwtService
var baseService = service.ServiceGroupApp.BaseService
var venueService = service.ServiceGroupApp.VenueService
var venueTypeService = service.ServiceGroupApp.VenueTypeService
var reservationService = service.ServiceGroupApp.ReservationService
var maintenanceService = service.ServiceGroupApp.MaintenanceService
var websiteService = service.ServiceGroupApp.WebsiteService
