package request

type CreateVenueTypeReq struct {
	Name         string  `json:"name"`
	PricePerHour float64 `json:"price_per_hour"`
}
type UpdateVenueTypeReq struct {
	ID           uint    `json:"id"`
	Name         string  `json:"name"`
	PricePerHour float64 `json:"price_per_hour"`
}
