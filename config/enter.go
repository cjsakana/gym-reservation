package config

type Config struct {
	Email   Email   `json:"email" yaml:"email"`
	Jwt     Jwt     `json:"jwt" yaml:"jwt"`
	Mysql   Mysql   `json:"mysql" yaml:"mysql"`
	Redis   Redis   `json:"redis" yaml:"redis"`
	System  System  `json:"system" yaml:"system"`
	Upload  Upload  `json:"upload" yaml:"upload"`
	Website Website `json:"website" yaml:"website"`
	Zap     Zap     `json:"zap" yaml:"zap"`
}
