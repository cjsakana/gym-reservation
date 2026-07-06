package svc

import (
	"github.com/go-redis/redis/v8"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"grs/config"
)

var (
	Config *config.Config
	Log    *zap.Logger
	DB     *gorm.DB
	Redis  redis.Client
)
