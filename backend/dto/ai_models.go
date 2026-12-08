package dto

// AIModel 第三方 OpenAI 兼容接口返回的模型信息
type AIModel struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
