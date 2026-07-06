package utils

import (
	"github.com/gin-gonic/gin"
	"gopkg.in/yaml.v3"
	"grs/svc"
	"io/fs"
	"os"
)

var configFile = "config-dev.yaml"

// LoadYAML 从文件中读取 YAML 数据并返回字节数组
func LoadYAML() ([]byte, error) {
	mode := gin.Mode()
	if mode == gin.ReleaseMode {
		configFile = "config-prod.yaml"
	}
	return os.ReadFile(configFile)
}

// SaveYAML 将全局配置对象保存为 YAML 格式到文件
func SaveYAML() error {
	byteData, err := yaml.Marshal(svc.Config)
	if err != nil {
		return err
	}
	return os.WriteFile(configFile, byteData, fs.ModePerm)
}
