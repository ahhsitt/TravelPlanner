// Package models 定义应用的数据模型
package models

// PhotoInfo 图片信息
type PhotoInfo struct {
	ID           string `json:"id"`           // Unsplash图片ID
	URL          string `json:"url"`          // 常规尺寸图片URL
	ThumbURL     string `json:"thumbUrl"`     // 缩略图URL
	Description  string `json:"description"`  // 图片描述
	Photographer string `json:"photographer"` // 摄影师名称
}
