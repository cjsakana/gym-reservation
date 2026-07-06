package api

import (
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"grs/model/appTypes"
	"grs/model/database"
	"grs/model/request"
	"grs/model/response"
	"grs/xerror"
	"io/ioutil"
	"strconv"
	"time"
)

type MaintenanceApi struct{}

func (*MaintenanceApi) Create(c *gin.Context) {
	no := c.GetString("no")
	var req request.CreateMaintenanceReq

	body, _ := ioutil.ReadAll(c.Request.Body)

	err := json.Unmarshal(body, &req)
	//err := c.ShouldBindJSON(req)
	if err != nil {
		response.Fail(c, xerror.FailBindJSON)
		return
	}

	layout := "2006-01-02 15:04:05"
	loc, _ := time.LoadLocation("Asia/Shanghai")

	// 解析时间
	t1, _ := time.ParseInLocation(layout, req.StartTime, loc)
	t2, _ := time.ParseInLocation(layout, req.EndTime, loc)

	m := &database.Maintenance{
		AdminNo:   no,
		VenueID:   req.VenueID,
		StartTime: t1,
		EndTime:   t2,
		Reason:    req.Reason,
	}
	err = maintenanceService.Create(m)
	if err != nil {
		response.Fail(c, err)
	}

	for _, id := range req.RezIds {
		rez, err := reservationService.FindById(uint(id))
		if err != nil {
			continue
		}
		reservationService.Update(uint(id), appTypes.Canceled)
		v, _ := venueService.GetVenueById(req.VenueID)
		venueType, _ := venueTypeService.GetVenueType(v.VenueTypeID)
		u, _ := userService.UserInfoByNo(rez.No)

		date := rez.StartTime.Format("2006-01-02")
		startTime := rez.StartTime.Format("15:04:05")
		endTime := rez.EndTime.Format("15:04:05")
		rezName := fmt.Sprintf("%s %s-第%d号场 %s-%s", date, venueType.Name, v.Number, startTime, endTime)
		baseService.SendEmailCancelRez(rezName, req.Reason, u.Email)
	}

	response.Ok(c)
}

func (*MaintenanceApi) Delete(c *gin.Context) {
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

	err = maintenanceService.Delete(uint(idInt))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Ok(c)
}

func (*MaintenanceApi) Update(c *gin.Context) {
	no := c.GetString("no")
	var req request.UpdateMaintenanceReq

	body, _ := ioutil.ReadAll(c.Request.Body)

	err := json.Unmarshal(body, &req)
	if err != nil {
		response.Fail(c, xerror.FailBindJSON)
		return
	}

	layout := "2006-01-02 15:04:05"
	loc, _ := time.LoadLocation("Asia/Shanghai")

	// 解析时间
	t1, _ := time.ParseInLocation(layout, req.StartTime, loc)
	t2, _ := time.ParseInLocation(layout, req.EndTime, loc)

	m := &database.Maintenance{
		BaseModel: database.BaseModel{
			ID: req.ID,
		},
		AdminNo:   no,
		StartTime: t1,
		EndTime:   t2,
		Reason:    req.Reason,
	}
	err = maintenanceService.Update(m)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Ok(c)
}

func (*MaintenanceApi) Find(c *gin.Context) {
	page := c.DefaultQuery("page", "1")
	pageInt, _ := strconv.Atoi(page)
	pageSize := c.DefaultQuery("pageSize", "10")
	pageSizeInt, _ := strconv.Atoi(pageSize)

	body, _ := ioutil.ReadAll(c.Request.Body)

	var req request.FindMaintenancesReq

	err := json.Unmarshal(body, &req)

	//err := c.ShouldBindJSON(&req)
	if err != nil {
		response.Fail(c, xerror.FailBindJSON)
		return
	}

	layout := "2006-01-02"
	loc, _ := time.LoadLocation("Asia/Shanghai")

	// 解析时间
	t1, _ := time.ParseInLocation(layout, req.StartTime, loc)
	t2, _ := time.ParseInLocation(layout, req.EndTime, loc)

	m := &database.Maintenance{
		StartTime: t1,
		EndTime:   t2,
		Reason:    req.Reason,
	}
	fmt.Println("Create maintenance ", m)
	maints, total, err := maintenanceService.Find(m, req.VenueTypeID, pageInt, pageSizeInt)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OkWithData(c, response.FindMaintenancesResp{
		Maintenances: maints,
		Total:        total,
	})
}

func (*MaintenanceApi) Get(c *gin.Context) {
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

	maint, err := maintenanceService.Get(uint(idInt))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OkWithData(c, response.GetMaintenanceResp{Maintenance: *maint})
}
