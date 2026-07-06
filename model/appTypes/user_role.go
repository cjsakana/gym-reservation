package appTypes

// RoleID 用户角色
type RoleID int

const (
	Student RoleID = iota // 学生
	Teacher               // 老师
	Admin                 // 管理员
)
