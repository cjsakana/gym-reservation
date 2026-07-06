package api

import (
	"github.com/gin-gonic/gin"
	"grs/model/response"
)

type WebsiteApi struct{}

func (*WebsiteApi) Get(c *gin.Context) {
	website := websiteService.Get()
	response.OkWithData(c, response.GetWebsiteResp{
		Logo:   website.Logo,
		Title:  website.Title,
		Time:   website.Time,
		Notice: website.Notice,
		Phone:  website.Phone,
	})
}
