package xerror

import "grs/model/appTypes"

const (
	createMaintFailCode = 6000 + iota
	updateMaintFailCode
	deleteMaintFailCode
	findMaintFailCode
	maintAbsentCode
)

var (
	CreateMaintFail = appTypes.New(createMaintFailCode, "创建维护记录失败，请重试")
	UpdateMaintFail = appTypes.New(updateMaintFailCode, "修改维护记录失败，请重试")
	DeleteMaintFail = appTypes.New(deleteMaintFailCode, "删除维护记录失败，请重试")
	FindMaintFail   = appTypes.New(findMaintFailCode, "查询所有维护记录失败，请重试")
	MaintAbsent     = appTypes.New(maintAbsentCode, "查询维护记录失败，请重试")
)
