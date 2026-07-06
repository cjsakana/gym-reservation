package api

import (
	"github.com/gin-gonic/gin"
	"grs/model/database"
	"grs/model/request"
	"grs/model/response"
	"grs/xerror"
	"strconv"
)

type VenueTypeApi struct{}

func (api *VenueTypeApi) Create(c *gin.Context) {
	var req request.CreateVenueTypeReq
	err := c.ShouldBindJSON(&req)
	if err != nil {
		response.Fail(c, xerror.FailBindJSON)
		return
	}

	vt := &database.VenueType{}

	vt.Name = req.Name
	vt.PricePerHour = req.PricePerHour
	err = venueTypeService.CreateVenueType(vt)

	if err != nil {
		response.Fail(c, err)
	}
	response.Ok(c)
}

func (api *VenueTypeApi) Delete(c *gin.Context) {
	id := c.Param("id")
	idInt, err := strconv.Atoi(id)
	if err != nil {
		response.Fail(c, xerror.ParamError)
		return
	}
	if idInt <= 0 {
		response.Fail(c, xerror.ParamEmpty)
		return
	}
	err = venueTypeService.DeleteVenueType(uint(idInt))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Ok(c)
}

func (api *VenueTypeApi) Update(c *gin.Context) {
	var req request.UpdateVenueTypeReq
	err := c.ShouldBindJSON(&req)
	if err != nil {
		response.Fail(c, xerror.FailBindJSON)
		return
	}
	vt, err := venueTypeService.GetVenueType(req.ID)
	if err != nil {
		response.Fail(c, err)
	}
	vt.Name = req.Name
	vt.PricePerHour = req.PricePerHour
	err = venueTypeService.UpdateVenueType(vt)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Ok(c)
}

func (api *VenueTypeApi) FindVenueType(c *gin.Context) {
	page := c.DefaultQuery("page", "1")
	pageInt, _ := strconv.Atoi(page)
	pageSize := c.DefaultQuery("pageSize", "10")
	pageSizeInt, _ := strconv.Atoi(pageSize)

	venueTypes, err := venueTypeService.FindVenueType(pageInt, pageSizeInt)
	if err != nil {
		response.Fail(c, err)
		return
	}
	if len(venueTypes) == 0 {
		response.OkWithMessage(c, "数据记录为空")
		return
	}
	response.OkWithData(c, response.FindVenueTypesResp{VenueTypes: venueTypes, Len: len(venueTypes)})
}
