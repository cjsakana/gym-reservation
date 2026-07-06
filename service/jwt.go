package service

import (
	"context"
	"errors"
	"gorm.io/gorm"
	"grs/model/database"
	"grs/svc"
	"grs/utils"
)

// JwtService 提供与JWT相关的服务
type JwtService struct{}

var invalidJWTModel = database.InvalidJWTModel{}

// SetRedisJWT 将JWT存储到Redis中
func (jwtService *JwtService) SetRedisJWT(jwt string, No string) error {
	// 解析配置中的JWT过期时间
	dr, err := utils.ParseDuration(svc.Config.Jwt.RefreshTokenExpiryTime)
	if err != nil {
		return err
	}
	// 设置JWT在Redis中的过期时间
	return svc.Redis.Set(context.Background(), No, jwt, dr).Err()
}

// GetRedisJWT 从Redis中获取JWT
func (jwtService *JwtService) GetRedisJWT(No string) (string, error) {
	// 从Redis获取指定uuid对应的JWT
	return svc.Redis.Get(context.Background(), No).Result()
}

func (jwtService *JwtService) JoinInInvalidJWT(jwt string) error {
	return invalidJWTModel.Create(jwt)
}

func (jwtService *JwtService) ExitsInInvalidJWTList(refreshJwt string) bool {
	err := invalidJWTModel.FindOne(refreshJwt)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false
	}
	return true
}
