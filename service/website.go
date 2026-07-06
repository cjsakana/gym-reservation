package service

import (
	"grs/config"
	"grs/svc"
)

type WebsiteService struct{}

func (*WebsiteService) Get() config.Website {
	return svc.Config.Website
}
