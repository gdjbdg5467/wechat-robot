package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/go-resty/resty/v2"
)

// FlexString 兼容接口返回中「字符串或数字」两种类型的字段。
// 视频号接口的 createtime、likeCountFmt 等字段有时是数字、有时是字符串，
// 用固定 string 类型会导致整体反序列化失败。
type FlexString string

func (f *FlexString) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	if len(b) == 0 || string(b) == "null" {
		*f = ""
		return nil
	}
	if b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		*f = FlexString(s)
		return nil
	}
	// 数字、布尔等非字符串类型，原样保留其字面量
	*f = FlexString(b)
	return nil
}

func (f FlexString) String() string {
	return string(f)
}

const (
	// DefaultDouyinParseAPI 默认 CF 抖音解析 Worker 地址
	DefaultDouyinParseAPI = "https://uco.cc.cd"
	// DefaultSphParseAPI 默认 CF 视频号解析 Worker 地址
	DefaultSphParseAPI = "https://sphapi.half.nyc.mn"
)

// CFVideoParseClient 调用部署在 Cloudflare Workers 上的抖音/视频号解析接口。
type CFVideoParseClient struct {
	ctx context.Context
}

func NewCFVideoParseClient(ctx context.Context) *CFVideoParseClient {
	return &CFVideoParseClient{ctx: ctx}
}

// ---------------- 抖音 ----------------

// CFDouyinAuthor 抖音作者信息
type CFDouyinAuthor struct {
	Name   string `json:"name"`
	ID     string `json:"id"`
	Avatar string `json:"avatar"`
}

// CFDouyinData 抖音解析结果 data 字段
type CFDouyinData struct {
	Type        string         `json:"type"` // video / image
	Title       string         `json:"title"`
	Desc        string         `json:"desc"`
	Author      CFDouyinAuthor `json:"author"`
	Cover       string         `json:"cover"`
	URL         string         `json:"url"`
	Quality     string         `json:"quality"`
	Duration    float64        `json:"duration"`
	Size        int64          `json:"size"`
	SizeLabel   string         `json:"size_label"`
	CreateTime  int64          `json:"create_time"`
	PublishTime string         `json:"publish_time"`
	VideoBackup []string       `json:"video_backup"`
	Images      []string       `json:"images"`
	MusicURL    string         `json:"music_url"`
}

// CFDouyinResponse 抖音解析接口响应
type CFDouyinResponse struct {
	Code int          `json:"code"`
	Msg  string       `json:"msg"`
	Data CFDouyinData `json:"data"`
}

// ParseDouyin 调用 CF 抖音解析 Worker。
// apiBase 为空时使用默认地址；link 支持短链、完整链接或整段分享文案。
func (c *CFVideoParseClient) ParseDouyin(apiBase, link string) (CFDouyinData, error) {
	apiBase = strings.TrimSpace(apiBase)
	if apiBase == "" {
		apiBase = DefaultDouyinParseAPI
	}
	link = strings.TrimSpace(link)
	if link == "" {
		return CFDouyinData{}, fmt.Errorf("抖音链接为空")
	}

	endpoint := strings.TrimRight(apiBase, "/") + "/?url=" + url.QueryEscape(link)
	client := resty.New().SetTimeout(45 * time.Second)

	var respData CFDouyinResponse
	resp, err := client.R().
		SetContext(c.ctx).
		SetHeader("User-Agent", "Mozilla/5.0").
		SetResult(&respData).
		Get(endpoint)
	if err != nil {
		return CFDouyinData{}, fmt.Errorf("请求抖音解析接口失败: %w", err)
	}
	if resp.StatusCode() != http.StatusOK {
		return CFDouyinData{}, fmt.Errorf("抖音解析接口返回状态码: %d", resp.StatusCode())
	}
	if respData.Code != http.StatusOK {
		msg := strings.TrimSpace(respData.Msg)
		if msg == "" {
			msg = "未知错误"
		}
		return CFDouyinData{}, fmt.Errorf("抖音解析失败: %s", msg)
	}
	return respData.Data, nil
}

// ---------------- 视频号 ----------------

// CFSphVideoInfo 视频号视频信息（h264 / h265）
type CFSphVideoInfo struct {
	VideoURL FlexString `json:"videoUrl"`
}

// CFSphFeedInfo 视频号作品信息
type CFSphFeedInfo struct {
	H264VideoInfo   *CFSphVideoInfo `json:"h264VideoInfo"`
	H265VideoInfo   *CFSphVideoInfo `json:"h265VideoInfo"`
	VideoURL        FlexString      `json:"videoUrl"`
	CoverURL        FlexString      `json:"coverUrl"`
	Description     FlexString      `json:"description"`
	LikeCountFmt    FlexString      `json:"likeCountFmt"`
	FavCountFmt     FlexString      `json:"favCountFmt"`
	ForwardCountFmt FlexString      `json:"forwardCountFmt"`
	CommentCountFmt FlexString      `json:"commentCountFmt"`
	CreateTime      FlexString      `json:"createtime"`
}

// CFSphAuthorInfo 视频号作者信息
type CFSphAuthorInfo struct {
	Nickname    FlexString `json:"nickname"`
	HeadImgURL  FlexString `json:"headImgUrl"`
	AuthIconURL FlexString `json:"authIconUrl"`
}

// CFSphData 视频号解析结果 data 字段
type CFSphData struct {
	FeedInfo   *CFSphFeedInfo   `json:"feedInfo"`
	AuthorInfo *CFSphAuthorInfo `json:"authorInfo"`
}

// CFSphResponse 视频号解析接口响应
type CFSphResponse struct {
	Data  CFSphData  `json:"data"`
	Error FlexString `json:"error"`
}

// BestVideoURL 按 h264 → h265 → videoUrl 顺序取最佳视频地址。
func (d CFSphData) BestVideoURL() string {
	if d.FeedInfo == nil {
		return ""
	}
	if d.FeedInfo.H264VideoInfo != nil && strings.TrimSpace(d.FeedInfo.H264VideoInfo.VideoURL.String()) != "" {
		return strings.TrimSpace(d.FeedInfo.H264VideoInfo.VideoURL.String())
	}
	if d.FeedInfo.H265VideoInfo != nil && strings.TrimSpace(d.FeedInfo.H265VideoInfo.VideoURL.String()) != "" {
		return strings.TrimSpace(d.FeedInfo.H265VideoInfo.VideoURL.String())
	}
	return strings.TrimSpace(d.FeedInfo.VideoURL.String())
}

// AuthorName 取作者昵称。
func (d CFSphData) AuthorName() string {
	if d.AuthorInfo == nil {
		return ""
	}
	return strings.TrimSpace(d.AuthorInfo.Nickname.String())
}

// RawVideoURL 返回原画视频地址。
// 视频号返回的 videoUrl 常带转码参数（如 fmd5、size、idx 等），
// 只保留 encfilekey 与 token 即可拿到未转码的原始视频。
func (d CFSphData) RawVideoURL() string {
	videoURL := d.BestVideoURL()
	if videoURL == "" {
		return ""
	}
	parsed, err := url.Parse(videoURL)
	if err != nil {
		return videoURL
	}
	fileKey := parsed.Query().Get("encfilekey")
	token := parsed.Query().Get("token")
	if fileKey == "" || token == "" {
		return videoURL
	}
	raw := &url.URL{Scheme: parsed.Scheme, Host: parsed.Host, Path: parsed.Path}
	q := raw.Query()
	q.Set("encfilekey", fileKey)
	q.Set("token", token)
	raw.RawQuery = q.Encode()
	return raw.String()
}

// ParseSph 调用 CF 视频号解析 Worker。
// apiBase 为空时使用默认地址。
func (c *CFVideoParseClient) ParseSph(apiBase, link string) (CFSphData, error) {
	apiBase = strings.TrimSpace(apiBase)
	if apiBase == "" {
		apiBase = DefaultSphParseAPI
	}
	link = strings.TrimSpace(link)
	if link == "" {
		return CFSphData{}, fmt.Errorf("视频号链接为空")
	}

	endpoint := strings.TrimRight(apiBase, "/") + "/api/fetch_video_profile"
	client := resty.New().SetTimeout(60 * time.Second)

	var respData CFSphResponse
	resp, err := client.R().
		SetContext(c.ctx).
		SetHeader("Content-Type", "application/json").
		SetHeader("User-Agent", "Mozilla/5.0").
		SetBody(map[string]string{"url": link}).
		SetResult(&respData).
		Post(endpoint)
	if err != nil {
		return CFSphData{}, fmt.Errorf("请求视频号解析接口失败: %w", err)
	}
	if resp.StatusCode() != http.StatusOK {
		errMsg := strings.TrimSpace(respData.Error.String())
		if errMsg == "" {
			errMsg = resp.Status()
		}
		return CFSphData{}, fmt.Errorf("视频号解析失败: %s", errMsg)
	}
	if respData.Error.String() != "" {
		return CFSphData{}, fmt.Errorf("视频号解析失败: %s", respData.Error.String())
	}
	if respData.Data.FeedInfo == nil {
		return CFSphData{}, fmt.Errorf("视频号解析失败: 未获取到作品信息")
	}
	return respData.Data, nil
}

// ExtractShareURL 从分享文案中提取第一个 http(s) 链接，去掉尾部粘连的标点。
func ExtractShareURL(text string) string {
	text = strings.TrimSpace(text)
	idx := strings.Index(text, "http")
	if idx < 0 {
		return ""
	}
	rest := text[idx:]
	end := len(rest)
	for i, r := range rest {
		if r == ' ' || r == '\n' || r == '\t' || r == '\r' {
			end = i
			break
		}
	}
	link := strings.TrimSpace(rest[:end])
	return strings.TrimRight(link, "。,，!！?？、;；)）]】\"'”’")
}
