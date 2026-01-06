package services

import (
	"encoding/json"
	"testing"

	"github.com/ahhsitt/travel-planner/internal/models"
)

// TestParseUnsplashResponse 测试Unsplash响应解析
func TestParseUnsplashResponse(t *testing.T) {
	jsonData := `{
		"results": [
			{
				"id": "abc123",
				"description": "Beautiful Beijing",
				"alt_description": "Beijing skyline",
				"urls": {
					"regular": "https://images.unsplash.com/photo-abc?w=1080",
					"thumb": "https://images.unsplash.com/photo-abc?w=200"
				},
				"user": {
					"name": "John Doe"
				}
			},
			{
				"id": "def456",
				"description": null,
				"alt_description": "Great Wall of China",
				"urls": {
					"regular": "https://images.unsplash.com/photo-def?w=1080",
					"thumb": "https://images.unsplash.com/photo-def?w=200"
				},
				"user": {
					"name": "Jane Smith"
				}
			}
		]
	}`

	var result unsplashSearchResult
	err := json.Unmarshal([]byte(jsonData), &result)
	if err != nil {
		t.Fatalf("解析JSON失败: %v", err)
	}

	if len(result.Results) != 2 {
		t.Errorf("期望2个结果, 得到 %d", len(result.Results))
	}

	// 验证第一个结果
	photo1 := result.Results[0]
	if photo1.ID != "abc123" {
		t.Errorf("期望ID为abc123, 得到 %s", photo1.ID)
	}
	if photo1.Description != "Beautiful Beijing" {
		t.Errorf("期望Description为Beautiful Beijing, 得到 %s", photo1.Description)
	}
	if photo1.User.Name != "John Doe" {
		t.Errorf("期望摄影师为John Doe, 得到 %s", photo1.User.Name)
	}

	// 验证第二个结果（description为空时使用alt_description）
	photo2 := result.Results[1]
	if photo2.AltDescription != "Great Wall of China" {
		t.Errorf("期望AltDescription为Great Wall of China, 得到 %s", photo2.AltDescription)
	}
}

// TestConvertToPhotoInfo 测试转换到PhotoInfo模型
func TestConvertToPhotoInfo(t *testing.T) {
	unsplashPhoto := unsplashPhoto{
		ID:             "test123",
		Description:    "",
		AltDescription: "Fallback description",
		URLs: unsplashURLs{
			Regular: "https://example.com/regular.jpg",
			Thumb:   "https://example.com/thumb.jpg",
		},
		User: unsplashUser{
			Name: "Test Photographer",
		},
	}

	// 当Description为空时使用AltDescription
	description := unsplashPhoto.Description
	if description == "" {
		description = unsplashPhoto.AltDescription
	}

	photo := models.PhotoInfo{
		ID:           unsplashPhoto.ID,
		URL:          unsplashPhoto.URLs.Regular,
		ThumbURL:     unsplashPhoto.URLs.Thumb,
		Description:  description,
		Photographer: unsplashPhoto.User.Name,
	}

	if photo.ID != "test123" {
		t.Errorf("期望ID为test123, 得到 %s", photo.ID)
	}
	if photo.Description != "Fallback description" {
		t.Errorf("期望Description为Fallback description, 得到 %s", photo.Description)
	}
	if photo.Photographer != "Test Photographer" {
		t.Errorf("期望Photographer为Test Photographer, 得到 %s", photo.Photographer)
	}
}

// TestSearchPhotosWithoutAPIKey 测试无API密钥时返回空列表
func TestSearchPhotosWithoutAPIKey(t *testing.T) {
	// 重置服务以确保使用新的配置
	ResetUnsplashService()

	svc := GetUnsplashService()
	// 由于没有配置UNSPLASH_ACCESS_KEY，应返回空列表
	photos, err := svc.SearchPhotos("test", 5)
	if err != nil {
		t.Errorf("不应返回错误: %v", err)
	}
	if len(photos) != 0 {
		t.Errorf("无API密钥时应返回空列表, 得到 %d 个结果", len(photos))
	}
}

// TestGetPhotoURLWithoutAPIKey 测试无API密钥时GetPhotoURL返回空字符串
func TestGetPhotoURLWithoutAPIKey(t *testing.T) {
	ResetUnsplashService()

	svc := GetUnsplashService()
	url := svc.GetPhotoURL("test")
	if url != "" {
		t.Errorf("无API密钥时应返回空字符串, 得到 %s", url)
	}
}

// TestIsConfigured 测试IsConfigured方法
func TestIsConfigured(t *testing.T) {
	ResetUnsplashService()

	svc := GetUnsplashService()
	// 默认情况下没有配置API密钥
	if svc.IsConfigured() {
		t.Error("未配置API密钥时IsConfigured应返回false")
	}
}
