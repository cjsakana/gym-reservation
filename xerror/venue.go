package xerror

import "grs/model/appTypes"

const (
	createVenueTypeFailCode = 3000 + iota
	updateVenueTypeFailCode
	venueTypeAbsentCode
	deleteVenueTypeFailCode

	createVenueFailCode
	updateVenueFailCode
	venueAbsentCode
	deleteVenueFailCode

	venueTypeExistedCode
	venueExistedCode
	venueEmptyCode
	venueTypeEmptyCode
)

var (
	CreateVenueTypeFail = appTypes.New(createVenueTypeFailCode, "创建运动场类型失败，请重试")
	UpdateVenueTypeFail = appTypes.New(updateVenueTypeFailCode, "更新运动场类型信息失败，请重试")
	VenueTypeAbsent     = appTypes.New(venueTypeAbsentCode, "该运动场类型不存在，请重试")
	DeleteVenueTypeFail = appTypes.New(deleteVenueTypeFailCode, "删除运动场类型失败，请重试")

	CreateVenueFail = appTypes.New(createVenueFailCode, "创建运动场失败，请重试")
	UpdateVenueFail = appTypes.New(updateVenueFailCode, "更新运动场信息失败，请重试")
	VenueAbsent     = appTypes.New(venueAbsentCode, "该运动场不存在，请重试")
	DeleteVenueFail = appTypes.New(deleteVenueFailCode, "删除运动场失败，请重试")

	VenueTypeExisted = appTypes.New(venueTypeExistedCode, "运动场类型已存在，请勿重复添加")
	VenueExisted     = appTypes.New(venueExistedCode, "运动场已存在，请勿重复添加")

	VenueEmpty     = appTypes.New(venueEmptyCode, "查询结果为空")
	VenueTypeEmpty = appTypes.New(venueTypeEmptyCode, "查询结果为空")
)
