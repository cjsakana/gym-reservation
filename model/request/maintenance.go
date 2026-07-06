package request

type CreateMaintenanceReq struct {
	VenueID   uint   `json:"venue_id"`
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
	Reason    string `json:"reason"`
	RezIds    []uint `json:"rez_ids"`
}

type UpdateMaintenanceReq struct {
	ID        uint   `json:"id"`
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
	Reason    string `json:"reason"`
}

type FindMaintenancesReq struct {
	VenueTypeID uint   `json:"venue_type_id"`
	StartTime   string `json:"start_time"`
	EndTime     string `json:"end_time"`
	Reason      string `json:"reason"`
}
