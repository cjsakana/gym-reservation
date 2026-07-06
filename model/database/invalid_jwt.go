package database

import "grs/svc"

type InvalidJWT struct {
	BaseModel
	Jwt string `json:"jwt" gorm:"type:text"` // Jwt
}

type InvalidJWTModel struct{}

func (InvalidJWTModel) Create(jwt string) error {
	return svc.DB.Create(&InvalidJWT{Jwt: jwt}).Error
}

func (InvalidJWTModel) FindOne(jwt string) error {
	err := svc.DB.Where("jwt = ?", jwt).First(&InvalidJWT{}).Error
	return err
}
