package xerror

import "grs/model/appTypes"

const (
	PayFailCode = 5000 + iota
)

var (
	PayFail = appTypes.New(PayFailCode, "支付失败，请重试")
)
