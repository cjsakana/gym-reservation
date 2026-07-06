package response

import "grs/model/database"

type FindVenueTypesResp struct {
	VenueTypes []database.VenueType `json:"venue_types"`
	Len        int                  `json:"len"`
}
