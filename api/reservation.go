package api

import (
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"grs/model/appTypes"
	"grs/model/database"
	"grs/model/request"
	"grs/model/response"
	"grs/utils"
	"grs/xerror"
	"io/ioutil"
	"strconv"
	"time"
)

type ReservationApi struct{}

func (*ReservationApi) Create(c *gin.Context) {
	var req request.CreateReservationReq

	body, _ := ioutil.ReadAll(c.Request.Body)

	err := json.Unmarshal(body, &req)
	//err := c.ShouldBindJSON(req)
	if err != nil {
		response.Fail(c, xerror.FailBindJSON)
		return
	}

	data := make(map[string]interface{})
	json.Unmarshal(body, &data)
	fmt.Println(data)

	layout := "2006-01-02 15:04:05"
	loc, _ := time.LoadLocation("Asia/Shanghai")

	// 解析时间
	t1, _ := time.ParseInLocation(layout, req.StartTime, loc)
	t2, _ := time.ParseInLocation(layout, req.EndTime, loc)

	no := c.GetString("no")
	rez := &database.Reservation{
		No:        no,
		VenueId:   req.VenueId,
		StartTime: t1,
		EndTime:   t2,
		Week:      req.Week,
		Status:    appTypes.Unpaid,
		Mode:      req.Mode,
		Amount:    req.Amount,
	}

	id, err := reservationService.Create(rez)
	if err != nil {
		response.Fail(c, err)
		return
	}

	// 协程 异步
	go func() {
		// TODO 调用支付 service
		time.Sleep(5 * time.Second)
		reservationService.Update(id, appTypes.Reserved)
	}()

	response.OkWithData(c, response.CreateReservationResp{ID: id})
}

func (*ReservationApi) Update(c *gin.Context) {
	var req request.UpdateReservationReq
	err := c.ShouldBindJSON(&req)
	if err != nil {
		response.Fail(c, xerror.FailBindJSON)
		return
	}
	err = reservationService.Update(req.ID, req.Status)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Ok(c)
}

func (*ReservationApi) FindByNo(c *gin.Context) {
	status := c.DefaultQuery("status", "1") // 0 查找全部，1 只查找可用的
	statusInt, _ := strconv.Atoi(status)

	page := c.DefaultQuery("page", "1")
	pageInt, _ := strconv.Atoi(page)
	pageSize := c.DefaultQuery("pageSize", "10")
	pageSizeInt, _ := strconv.Atoi(pageSize)

	no := c.GetString("no")
	rezs, total, err := reservationService.FindByNo(no, statusInt, pageInt, pageSizeInt)
	if err != nil {
		response.Fail(c, err)
		return
	}
	if len(rezs) == 0 {
		response.OkWithMessage(c, "数据记录为空")
		return
	}
	response.OkWithData(c, response.FindReservationResp{
		Reservations: rezs,
		Total:        total,
	})
}

func (*ReservationApi) FindAll(c *gin.Context) {
	page := c.DefaultQuery("page", "1")
	pageInt, _ := strconv.Atoi(page)
	pageSize := c.DefaultQuery("pageSize", "10")
	pageSizeInt, _ := strconv.Atoi(pageSize)

	body, _ := ioutil.ReadAll(c.Request.Body)

	var req request.FindAllReservationReq
	err := json.Unmarshal(body, &req)
	if err != nil {
		response.Fail(c, xerror.FailBindJSON)
		return
	}

	layout := "2006-01-02"
	loc, _ := time.LoadLocation("Asia/Shanghai")

	// 解析时间
	startTime, _ := time.ParseInLocation(layout, req.StartTime, loc)
	endTime, _ := time.ParseInLocation(layout, req.EndTime, loc)

	rezs, total, err := reservationService.FindAll(startTime, endTime, req.Status, pageInt, pageSizeInt)
	if err != nil {
		response.Fail(c, err)
		return
	}
	if len(rezs) == 0 {
		response.OkWithMessage(c, "数据记录为空")
		return
	}
	response.OkWithData(c, response.FindReservationResp{
		Reservations: rezs,
		Total:        total,
	})
}

func (*ReservationApi) Get(c *gin.Context) {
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
	rez, err := reservationService.FindById(uint(idInt))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OkWithData(c, response.GetReservationResp{
		Reservation: *rez,
	})
}

func (*ReservationApi) First(c *gin.Context) {
	no := c.GetString("no")

	rez, err := reservationService.GetRecentlyAvailable(no)
	if err != nil {
		response.Fail(c, err)
		return
	}
	v, err := venueService.GetVenueById(rez.VenueId)
	if err != nil {
		response.Fail(c, err)
		return
	}
	venueType, err := venueTypeService.GetVenueType(v.VenueTypeID)
	if err != nil {
		response.Fail(c, err)
		return
	}
	data := map[string]interface{}{
		"reservation": rez,
		"VenueTypeID": venueType.ID,
		"Number":      v.Number,
		"Name":        venueType.Name,
	}
	base64FromData, err := utils.GenerateQRCodeBase64FromData(data, 256)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OkWithData(c, response.GetFirstAvailableReservationResp{
		QR:          base64FromData,
		VenueID:     rez.VenueId,
		VenueTypeID: venueType.ID,
		Number:      v.Number,
		Name:        venueType.Name,
	})
}

func (*ReservationApi) GetReservationCountsByWeek(c *gin.Context) {
	body, _ := ioutil.ReadAll(c.Request.Body)

	var req request.FindAllReservationReq
	err := json.Unmarshal(body, &req)
	if err != nil {
		response.Fail(c, xerror.FailBindJSON)
		return
	}

	layout := "2006-01-02"
	loc, _ := time.LoadLocation("Asia/Shanghai")

	// 解析时间
	startTime, _ := time.ParseInLocation(layout, req.StartTime, loc)
	endTime, _ := time.ParseInLocation(layout, req.EndTime, loc)
	counts, err := reservationService.GetReservationCountsByWeek(startTime, endTime)
	if err != nil {
		response.Fail(c, err)
	}
	response.OkWithData(c, response.GetReservationCountsByWeekResp{Counts: counts})
}
