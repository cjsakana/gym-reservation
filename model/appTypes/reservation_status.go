package appTypes

type Status int

const (
	Unpaid    Status = iota //未支付
	Paid                    //已支付
	Reserved                // 已预约
	Canceled                // 已取消
	CheckedIn               // 已核销
	Expired                 // 已过期
)
