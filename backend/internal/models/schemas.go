// Package models 定义所有请求和响应的数据结构
package models

// ============ 请求模型 ============

// TripRequest 表示旅行规划请求
type TripRequest struct {
	City           string   `json:"city" binding:"required"`          // 目的地城市
	StartDate      string   `json:"start_date" binding:"required"`    // 开始日期 YYYY-MM-DD
	EndDate        string   `json:"end_date" binding:"required"`      // 结束日期 YYYY-MM-DD
	TravelDays     int      `json:"travel_days" binding:"required,min=1,max=30"` // 旅行天数
	Transportation string   `json:"transportation" binding:"required"` // 交通方式
	Accommodation  string   `json:"accommodation" binding:"required"`  // 住宿偏好
	Preferences    []string `json:"preferences"`                       // 旅行偏好
	FreeTextInput  string   `json:"free_text_input"`                   // 额外要求
}

// POISearchRequest 表示POI搜索请求
type POISearchRequest struct {
	Keywords  string `form:"keywords" binding:"required"` // 搜索关键词
	City      string `form:"city" binding:"required"`     // 城市
	CityLimit bool   `form:"citylimit"`                   // 是否限定城市
}

// RouteRequest 表示路线规划请求
type RouteRequest struct {
	OriginAddress      string `json:"origin_address" binding:"required"`      // 起点地址
	DestinationAddress string `json:"destination_address" binding:"required"` // 终点地址
	OriginCity         string `json:"origin_city"`                            // 起点城市
	DestinationCity    string `json:"destination_city"`                       // 终点城市
	RouteType          string `json:"route_type"`                             // 路线类型: walking, driving, transit
}

// ============ 响应模型 ============

// Location 表示地理位置坐标
type Location struct {
	Longitude float64 `json:"longitude"` // 经度
	Latitude  float64 `json:"latitude"`  // 纬度
}

// Attraction 表示旅游景点
type Attraction struct {
	Name          string   `json:"name"`                    // 景点名称
	Address       string   `json:"address"`                 // 详细地址
	Location      Location `json:"location"`                // 坐标位置
	VisitDuration int      `json:"visit_duration"`          // 建议游览时长（分钟）
	Description   string   `json:"description"`             // 景点描述
	Category      string   `json:"category,omitempty"`      // 景点类别
	Rating        float64  `json:"rating,omitempty"`        // 评分
	Photos        []string `json:"photos,omitempty"`        // 图片列表
	POIID         string   `json:"poi_id,omitempty"`        // POI ID
	ImageURL      string   `json:"image_url,omitempty"`     // 图片URL
	TicketPrice   int      `json:"ticket_price,omitempty"`  // 门票价格
}

// Meal 表示餐饮推荐
type Meal struct {
	Type          string    `json:"type"`                       // 类型: breakfast, lunch, dinner, snack
	Name          string    `json:"name"`                       // 餐厅/餐饮名称
	Address       string    `json:"address,omitempty"`          // 地址
	Location      *Location `json:"location,omitempty"`         // 坐标
	Description   string    `json:"description,omitempty"`      // 描述
	EstimatedCost int       `json:"estimated_cost,omitempty"`   // 预估费用
}

// Hotel 表示酒店信息
type Hotel struct {
	Name          string    `json:"name"`                     // 酒店名称
	Address       string    `json:"address"`                  // 地址
	Location      *Location `json:"location,omitempty"`       // 坐标
	PriceRange    string    `json:"price_range"`              // 价格区间
	Rating        string    `json:"rating"`                   // 评分
	Distance      string    `json:"distance"`                 // 距离景点距离
	Type          string    `json:"type"`                     // 酒店类型
	EstimatedCost int       `json:"estimated_cost,omitempty"` // 预估费用
}

// DayPlan 表示单日行程安排
type DayPlan struct {
	Date           string       `json:"date"`                  // 日期 YYYY-MM-DD
	DayIndex       int          `json:"day_index"`             // 第几天
	Description    string       `json:"description"`           // 当日行程概述
	Transportation string       `json:"transportation"`        // 交通方式
	Accommodation  string       `json:"accommodation"`         // 住宿类型
	Hotel          *Hotel       `json:"hotel,omitempty"`       // 推荐酒店
	Attractions    []Attraction `json:"attractions"`           // 景点列表
	Meals          []Meal       `json:"meals"`                 // 餐饮安排
}

// WeatherInfo 表示天气信息
type WeatherInfo struct {
	Date          string `json:"date"`           // 日期 YYYY-MM-DD
	DayWeather    string `json:"day_weather"`    // 白天天气
	NightWeather  string `json:"night_weather"`  // 夜间天气
	DayTemp       int    `json:"day_temp"`       // 白天温度
	NightTemp     int    `json:"night_temp"`     // 夜间温度
	WindDirection string `json:"wind_direction"` // 风向
	WindPower     string `json:"wind_power"`     // 风力
}

// Budget 表示旅行预算明细
type Budget struct {
	TotalAttractions    int `json:"total_attractions"`    // 景点门票总费用
	TotalHotels         int `json:"total_hotels"`         // 住宿总费用
	TotalMeals          int `json:"total_meals"`          // 餐饮总费用
	TotalTransportation int `json:"total_transportation"` // 交通总费用
	Total               int `json:"total"`                // 总计
}

// TripPlan 表示完整的旅行计划
type TripPlan struct {
	City               string        `json:"city"`                // 目的地城市
	StartDate          string        `json:"start_date"`          // 开始日期
	EndDate            string        `json:"end_date"`            // 结束日期
	Days               []DayPlan     `json:"days"`                // 每日行程
	WeatherInfo        []WeatherInfo `json:"weather_info"`        // 天气预报
	OverallSuggestions string        `json:"overall_suggestions"` // 总体建议
	Budget             *Budget       `json:"budget,omitempty"`    // 预算明细
}

// ============ API响应封装 ============

// Response 通用API响应封装
type Response struct {
	Success bool        `json:"success"` // 是否成功
	Message string      `json:"message"` // 消息
	Data    interface{} `json:"data,omitempty"` // 数据
}

// TripPlanResponse 旅行计划响应封装
type TripPlanResponse struct {
	Success bool      `json:"success"`
	Message string    `json:"message"`
	Data    *TripPlan `json:"data,omitempty"`
}

// POIInfo 表示单个POI信息
type POIInfo struct {
	ID       string   `json:"id"`                // POI ID
	Name     string   `json:"name"`              // 名称
	Type     string   `json:"type"`              // 类型
	Address  string   `json:"address"`           // 地址
	Location Location `json:"location"`          // 坐标
	Tel      string   `json:"tel,omitempty"`     // 电话
}

// POISearchResponse POI搜索响应封装
type POISearchResponse struct {
	Success bool      `json:"success"`
	Message string    `json:"message"`
	Data    []POIInfo `json:"data"`
}

// RouteInfo 表示路线信息
type RouteInfo struct {
	Distance    float64 `json:"distance"`    // 距离（米）
	Duration    int     `json:"duration"`    // 时长（秒）
	RouteType   string  `json:"route_type"`  // 路线类型
	Description string  `json:"description"` // 描述
}

// RouteResponse 路线规划响应封装
type RouteResponse struct {
	Success bool       `json:"success"`
	Message string     `json:"message"`
	Data    *RouteInfo `json:"data,omitempty"`
}

// WeatherResponse 天气查询响应封装
type WeatherResponse struct {
	Success bool          `json:"success"`
	Message string        `json:"message"`
	Data    []WeatherInfo `json:"data"`
}

// ErrorResponse 错误响应
type ErrorResponse struct {
	Success   bool   `json:"success"`
	Message   string `json:"message"`
	ErrorCode string `json:"error_code,omitempty"` // 错误码
}

// HealthResponse 健康检查响应
type HealthResponse struct {
	Status     string `json:"status"`               // 状态
	Service    string `json:"service"`              // 服务名称
	Version    string `json:"version"`              // 版本
	AgentName  string `json:"agent_name,omitempty"` // Agent名称
	ToolsCount int    `json:"tools_count,omitempty"` // 可用工具数量
}
