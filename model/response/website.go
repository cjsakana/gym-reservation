package response

type GetWebsiteResp struct {
	Logo   string `json:"logo"`
	Title  string `json:"title"`
	Time   string `json:"time"`
	Notice string `json:"notice"`
	Phone  string `json:"phone"`
}
