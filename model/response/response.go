package response

import (
	"errors"
	"github.com/gin-gonic/gin"
	"grs/model/appTypes"
	"net/http"
)

type Response struct {
	Code int         `json:"code"`
	Data interface{} `json:"data"`
	Msg  string      `json:"msg"`
}

const (
	SUCCESS = 200
)

func Result(c *gin.Context, code int, data interface{}, msg string) {
	c.JSON(http.StatusOK, Response{
		code,
		data,
		msg,
	})
}

func Ok(c *gin.Context) {
	Result(c, 200, nil, "success")
}

func OkWithMessage(c *gin.Context, message string) {
	Result(c, SUCCESS, map[string]interface{}{}, message)
}

func OkWithData(c *gin.Context, data interface{}) {
	Result(c, SUCCESS, data, "success")
}

func OkWithDetailed(c *gin.Context, data interface{}, message string) {
	Result(c, SUCCESS, data, message)
}

func Fail(c *gin.Context, err error) {

	var xerr appTypes.XError
	errors.As(err, &xerr)
	Result(c, xerr.Code, nil, xerr.Error())
}

//func NoAuth(message string, c *gin.Context) {
//	Result(ERROR, gin.H{"reload": true}, message, c)
//}
//
//func Forbidden(message string, c *gin.Context) {
//	c.JSON(http.StatusForbidden, Response{
//		Code: ERROR,
//		Data: nil,
//		Msg:  message,
//	})
//}
