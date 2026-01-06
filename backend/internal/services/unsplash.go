// Package services 提供外部服务集成功能
package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/ahhsitt/travel-planner/internal/config"
	"github.com/ahhsitt/travel-planner/internal/logger"
	"github.com/ahhsitt/travel-planner/internal/models"
)

// UnsplashService Unsplash图片服务
type UnsplashService struct {
	accessKey string
	baseURL   string
	client    *http.Client
}

var (
	unsplashService     *UnsplashService
	unsplashServiceOnce sync.Once
)

// GetUnsplashService 返回单例的Unsplash服务实例
func GetUnsplashService() *UnsplashService {
	unsplashServiceOnce.Do(func() {
		cfg := config.Get()
		unsplashService = &UnsplashService{
			accessKey: cfg.UnsplashAccessKey,
			baseURL:   "https://api.unsplash.com",
			client: &http.Client{
				Timeout: 10 * time.Second,
			},
		}
	})
	return unsplashService
}

// ResetUnsplashService 重置服务（用于测试）
func ResetUnsplashService() {
	unsplashServiceOnce = sync.Once{}
	unsplashService = nil
}

// SearchPhotos 搜索图片
func (s *UnsplashService) SearchPhotos(query string, perPage int) ([]models.PhotoInfo, error) {
	if s.accessKey == "" {
		return []models.PhotoInfo{}, nil
	}

	if perPage <= 0 {
		perPage = 5
	}

	// 构建请求URL
	reqURL := fmt.Sprintf("%s/search/photos?query=%s&per_page=%d&client_id=%s",
		s.baseURL,
		url.QueryEscape(query),
		perPage,
		s.accessKey,
	)

	resp, err := s.client.Get(reqURL)
	if err != nil {
		logger.Warn("Unsplash请求失败", "error", err)
		return []models.PhotoInfo{}, nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		logger.Warn("Unsplash返回错误状态码", "status", resp.StatusCode)
		return []models.PhotoInfo{}, nil
	}

	// 解析响应
	var result unsplashSearchResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		logger.Warn("Unsplash响应解析失败", "error", err)
		return []models.PhotoInfo{}, nil
	}

	// 转换为内部模型
	photos := make([]models.PhotoInfo, 0, len(result.Results))
	for _, photo := range result.Results {
		description := photo.Description
		if description == "" {
			description = photo.AltDescription
		}

		photos = append(photos, models.PhotoInfo{
			ID:           photo.ID,
			URL:          photo.URLs.Regular,
			ThumbURL:     photo.URLs.Thumb,
			Description:  description,
			Photographer: photo.User.Name,
		})
	}

	return photos, nil
}

// GetPhotoURL 获取单张图片URL
func (s *UnsplashService) GetPhotoURL(query string) string {
	photos, _ := s.SearchPhotos(query, 1)
	if len(photos) > 0 {
		return photos[0].URL
	}
	return ""
}

// IsConfigured 检查服务是否已配置
func (s *UnsplashService) IsConfigured() bool {
	return s.accessKey != ""
}

// GetAccessKey 返回accessKey（用于调试）
func (s *UnsplashService) GetAccessKey() string {
	return s.accessKey
}

// Unsplash API响应结构
type unsplashSearchResult struct {
	Results []unsplashPhoto `json:"results"`
}

type unsplashPhoto struct {
	ID             string       `json:"id"`
	Description    string       `json:"description"`
	AltDescription string       `json:"alt_description"`
	URLs           unsplashURLs `json:"urls"`
	User           unsplashUser `json:"user"`
}

type unsplashURLs struct {
	Regular string `json:"regular"`
	Thumb   string `json:"thumb"`
}

type unsplashUser struct {
	Name string `json:"name"`
}
