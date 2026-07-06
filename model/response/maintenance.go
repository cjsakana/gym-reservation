package response

import "grs/model/database"

type FindMaintenancesResp struct {
	Maintenances []database.Maintenance `json:"maintenances"`
	Total        int64                  `json:"total"`
}

type GetMaintenanceResp struct {
	Maintenance database.Maintenance `json:"maintenance"`
}
