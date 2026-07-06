package api

import (
	"github.com/gin-gonic/gin"
	"grs/model/database"
	"grs/model/request"
	"grs/model/response"
	"grs/xerror"
	"strconv"
)

type VenueApi struct{}

func (api *VenueApi) Create(c *gin.Context) {
	var req request.CreateVenueReq
	err := c.ShouldBindJSON(&req)
	if err != nil {
		response.Fail(c, xerror.FailBindJSON)
		return
	}
	v := &database.Venue{
		VenueTypeID: req.VenueTypeID,
	}

	err = venueService.CreateVenue(v)

	if err != nil {
		response.Fail(c, err)
	}
	response.Ok(c)
}

func (api *VenueApi) Delete(c *gin.Context) {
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
	err = venueService.DeleteById(uint(idInt))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Ok(c)
}

func (api *VenueApi) Update(c *gin.Context) {
	var req request.UpdateVenueReq
	err := c.ShouldBindJSON(&req)
	if err != nil {
		response.Fail(c, xerror.FailBindJSON)
		return
	}
	v, err := venueService.GetVenueById(req.Id)
	if err != nil {
		response.Fail(c, err)
	}
	v.Number = req.Number
	err = venueService.UpdateVenue(v)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Ok(c)
}

func (api *VenueApi) FindVenues(c *gin.Context) {
	page := c.DefaultQuery("page", "1")
	pageInt, _ := strconv.Atoi(page)
	pageSize := c.DefaultQuery("pageSize", "10")
	pageSizeInt, _ := strconv.Atoi(pageSize)

	vtid := c.Param("venue_types_id")
	vtidInt, err := strconv.Atoi(vtid)
	if err != nil {
		response.Fail(c, xerror.ParamError)
		return
	}
	if vtidInt <= 0 {
		response.Fail(c, xerror.ParamEmpty)
		return
	}
	venues, err := venueService.FindVenuesByVTId(uint(vtidInt), pageInt, pageSizeInt)
	if err != nil {
		response.Fail(c, err)
		return
	}
	if len(venues) == 0 {
		response.OkWithMessage(c, "数据记录为空")
		return
	}
	response.OkWithData(c, response.FindVenuesByVTIdResp{Venues: venues, Len: len(venues)})
}

func (api *VenueApi) GetVenueInfoById(c *gin.Context) {
	venueIdStr := c.Query("venueId")
	venueId, _ := strconv.Atoi(venueIdStr)

	if venueId <= 0 {
		response.Fail(c, xerror.ParamEmpty)
		return
	}
	v, err := venueService.GetVenueById(uint(venueId))
	if err != nil {
		response.Fail(c, err)
		return
	}
	venueType, err := venueTypeService.GetVenueType(v.VenueTypeID)
	if err != nil {
		response.Fail(c, err)
		return
	}

	response.OkWithData(c, response.GetVenueInfo{
		ID:           v.ID,
		CreatedAt:    v.CreatedAt,
		UpdatedAt:    v.UpdatedAt,
		VenueTypeID:  v.VenueTypeID,
		Number:       v.Number,
		Name:         venueType.Name,
		PricePerHour: venueType.PricePerHour,
	})
}
