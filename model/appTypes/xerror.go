package appTypes

type XError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e XError) Error() string {
	return e.Message
}

func New(code int, msg string) error {
	return XError{Code: code, Message: msg}
}
