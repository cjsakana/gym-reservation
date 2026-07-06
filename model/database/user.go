package database

import (
	"grs/model/appTypes"
	"grs/svc"
)

// User 用户表
type User struct {
	BaseModel
	No       string `json:"no" gorm:"type:char(10);unique"` // 学号/工号
	Username string `json:"username"`                       // 用户名
	Password string `json:"-"`                              // 密码
	/*
		学校邮箱没有开启：
		SMTP：发送功能
		IMAP/POP3：接受功能
	*/
	Email  string          `json:"email"`                  // 邮箱
	Avatar string          `json:"avatar" gorm:"size:255"` // 头像
	RoleID appTypes.RoleID `json:"role_id"`                // 角色 ID
}

type UserModel struct{}

func (*UserModel) Create(user *User) error {
	return svc.DB.Create(user).Error
}

func (*UserModel) FindOneByNo(No string) (*User, error) {
	var user User
	err := svc.DB.Where("no=?", No).First(&user).Error
	return &user, err
}

func (*UserModel) FindOneByEmail(email string) (*User, error) {
	var user User
	err := svc.DB.Where("email=?", email).First(&user).Error
	return &user, err
}

func (*UserModel) Update(user *User) error {
	return svc.DB.Where("no = ?", user.No).Updates(user).Error
}

func (m *UserModel) GetRoleIDByNo(no string) (appTypes.RoleID, error) {
	var rawRoleID int

	err := svc.DB.Model(&User{}).Where("no = ?", no).Pluck("role_id", &rawRoleID).Error
	return appTypes.RoleID(rawRoleID), err
}

func (*UserModel) FindUsers(no, email string, offset, pageSize int) ([]User, error) {
	var user []User
	db := svc.DB.Select("no", "username", "email", "avatar").Offset(offset).Limit(pageSize)
	if no != "" {
		db.Where("no like ?", "%"+no+"%")
	}
	if email != "" {
		db.Where("email like ?", "%"+email+"%")
	}
	err := db.Where("role_id != ?", 2).Find(&user).Error
	return user, err
}

func (*UserModel) CountUser() (int64, error) {
	var count int64
	err := svc.DB.Model(&User{}).Where("role_id != ?", 2).Count(&count).Error
	return count, err
}
