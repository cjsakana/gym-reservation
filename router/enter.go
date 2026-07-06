package router

type RouterGroup struct {
	UserRouter
	BaseRouter
	VenueRouter
	VenueTypeRouter
	ReservationRouter
	MaintenanceRouter
	WebsiteRouter
}

var RouterGroupApp = new(RouterGroup)
