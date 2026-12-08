package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// TG 文件直链默认接入点（Cloudflare-TG-FileStreamBot，域名 ixvv.us.ci）。
// 后台可在全局设置里覆盖。
const (
	defaultTGDirectAPI    = "https://ixvv.us.ci/api/upload"
	defaultTGDirectToken  = "wxtg-direct-2f8a7c1e9b4d6f03"
	defaultTGDirectCmd    = "转直链"
)

// UploadTGDirect 把文件字节上传到 CF FileStreamBot 的上传接口，返回直链。
// 走二进制方式（application/octet-stream），Worker 侧以 document 形式归档，
// 对图片/视频/文件都稳定。
func UploadTGDirect(ctx context.Context, api, token string, data []byte, filename, mime string) (string, error) {
	api = strings.TrimSpace(api)
	if api == "" {
		api = defaultTGDirectAPI
	}
	token = strings.TrimSpace(token)
	if token == "" {
		token = defaultTGDirectToken
	}
	if filename == "" {
		filename = "file.bin"
	}
	if mime == "" {
		mime = "application/octet-stream"
	}

	u, err := url.Parse(api)
	if err != nil {
		return "", fmt.Errorf("上传地址无效: %w", err)
	}
	q := u.Query()
	q.Set("filename", filename)
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u.String(), bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	// 统一用二进制方式，避免 teleproto 的图片处理路径在 Workers 下失败
	req.Header.Set("Content-Type", "application/octet-stream")
	req.Header.Set("X-Upload-Token", token)
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; wechat-robot-client)")

	client := &http.Client{Timeout: 180 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("上传接口返回 %d: %s", resp.StatusCode, string(bytes.TrimSpace(raw)))
	}
	var result struct {
		OK    bool   `json:"ok"`
		Link  string `json:"link"`
		Error string `json:"error"`
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		return "", fmt.Errorf("解析上传响应失败: %w", err)
	}
	if !result.OK || result.Link == "" {
		return "", fmt.Errorf("上传失败: %s", result.Error)
	}
	return result.Link, nil
}
