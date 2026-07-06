package config

// Website 网站信息
type Website struct {
	Logo   string `json:"logo" yaml:"logo"`
	Title  string `json:"title" yaml:"title"`
	Time   string `json:"time" yaml:"time"`
	Notice string `json:"notice" yaml:"notice"`
	Phone  string `json:"phone" yaml:"phone"`
}
