package controller

import (
	"errors"
	"wechat-robot-admin-backend/pkg/appx"
	"wechat-robot-admin-backend/service"

	"github.com/gin-gonic/gin"
)

type AIModels struct {
}

func NewAIModelsController() *AIModels {
	return &AIModels{}
}

// GetAIModels 获取第三方 OpenAI 兼容 API 的模型列表
func (ct *AIModels) GetAIModels(c *gin.Context) {
	resp := appx.NewResponse(c)
	baseURL := c.Query("base_url")
	apiKey := c.Query("api_key")
	if baseURL == "" {
		resp.ToErrorResponse(errors.New("API地址不能为空"))
		return
	}
	models, err := service.NewAIModelsService(c).ListModels(baseURL, apiKey)
	if err != nil {
		resp.ToErrorResponse(err)
		return
	}
	resp.ToResponse(models)
}
