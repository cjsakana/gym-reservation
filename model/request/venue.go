package request

type CreateVenueReq struct {
	VenueTypeID uint `json:"venue_types_id"`
	//Number      int  `json:"number"`
}

type UpdateVenueReq struct {
	Id     uint `json:"id"`
	Number int  `json:"number"`
}
