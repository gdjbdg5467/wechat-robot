package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"wechat-robot-admin-backend/dto"

	"github.com/go-resty/resty/v2"
)

type AIModelsService struct {
	ctx context.Context
}

func NewAIModelsService(ctx context.Context) *AIModelsService {
	return &AIModelsService{
		ctx: ctx,
	}
}

var aiBaseURLVersionRegex = regexp.MustCompile(`/v\d+$`)

// ListModels 调用第三方 OpenAI 兼容接口的 /models 获取模型列表
// 由服务端发起请求，避免浏览器直连第三方 API 被 CORS 拦截
func (sv *AIModelsService) ListModels(baseURL, apiKey string) ([]dto.AIModel, error) {
	baseURL = strings.TrimSpace(baseURL)
	apiKey = strings.TrimSpace(apiKey)
	if baseURL == "" {
		return nil, errors.New("API地址不能为空")
	}
	baseURL = strings.TrimRight(baseURL, "/")
	if !aiBaseURLVersionRegex.MatchString(baseURL) {
		baseURL += "/v1"
	}

	var raw struct {
		Data []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"data"`
	}

	resp, err := resty.New().SetTimeout(20 * time.Second).R().
		SetHeader("Authorization", "Bearer "+apiKey).
		SetHeader("Accept", "application/json").
		SetResult(&raw).
		Get(baseURL + "/models")
	if err != nil {
		return nil, fmt.Errorf("请求模型列表失败: %v", err)
	}
	if resp.IsError() {
		body := strings.TrimSpace(string(resp.Body()))
		if len(body) > 300 {
			body = body[:300]
		}
		return nil, fmt.Errorf("接口返回错误(%d): %s", resp.StatusCode(), body)
	}

	models := make([]dto.AIModel, 0, len(raw.Data))
	seen := make(map[string]struct{}, len(raw.Data))
	for _, item := range raw.Data {
		if item.ID == "" {
			continue
		}
		if _, ok := seen[item.ID]; ok {
			continue
		}
		seen[item.ID] = struct{}{}
		name := item.Name
		if name == "" {
			name = item.ID
		}
		models = append(models, dto.AIModel{ID: item.ID, Name: name})
	}
	if len(models) == 0 {
		return nil, errors.New("未获取到任何模型，请检查API地址与密钥")
	}
	return models, nil
}
