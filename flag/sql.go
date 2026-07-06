package flag

import (
	"grs/model/database"
	"grs/svc"
)

// SQL 表结构迁移，如果表不存在，它会创建新表；如果表已经存在，它会根据结构更新表
func SQL() error {
	return svc.DB.Set("gorm:table_options", "ENGINE=InnoDB").AutoMigrate(
		&database.User{},
		&database.VenueType{},
		&database.Venue{},
		&database.Reservation{},
		&database.Maintenance{},
		&database.InvalidJWT{},
	)
}
