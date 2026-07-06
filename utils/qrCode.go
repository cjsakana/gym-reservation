package utils

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image/png"

	"github.com/skip2/go-qrcode"
)

// GenerateQRCodeBase64FromData 从任意数据生成二维码Base64
func GenerateQRCodeBase64FromData(data interface{}, size int) (string, error) {
	// 1. 将数据序列化为JSON字符串
	content, err := json.Marshal(data)
	if err != nil {
		return "", err
	}

	// 2. 生成二维码
	qr, err := qrcode.New(string(content), qrcode.Medium)
	if err != nil {
		return "", err
	}

	// 3. 设置二维码属性
	qr.DisableBorder = true // 移除边框
	img := qr.Image(size)

	// 4. 将图像编码为PNG
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return "", err
	}

	// 5. 转换为Base64
	return base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}
