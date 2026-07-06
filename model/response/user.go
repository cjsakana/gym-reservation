package response

import (
	"time"
)

type UserResp struct {
	CreatedAt time.Time `json:"created_at"`
	No        string    `json:"no"`       // 学号/工号
	Username  string    `json:"username"` // 用户名
	Email     string    `json:"email"`
	Avatar    string    `json:"avatar" gorm:"size:255"` // 头像
}

type Login struct {
	User                 UserResp `json:"user"`
	AccessToken          string   `json:"access_token"`
	AccessTokenExpiresAt int64    `json:"access_token_expires_at"`
}

type FindUsersResp struct {
	Users []UserResp `json:"users"`
	Total int64      `json:"total"`
}
