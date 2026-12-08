package plugins

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"wechat-robot-client/interface/plugin"
	"wechat-robot-client/pkg/robot"
	"wechat-robot-client/service"
)

// SphVideoParsePlugin 视频号视频解析插件。
// 命中视频号分享链接（weixin.qq.com/sph/...）后调用部署在 Cloudflare Workers 上的解析接口，
// 输出格式与抖音解析保持一致：解析成功提示文本 + 带视频号图标的详情卡片（点击即播放） + 直接发送原画视频。
type SphVideoParsePlugin struct{}

func NewSphVideoParsePlugin() plugin.MessageHandler {
	return &SphVideoParsePlugin{}
}

func (p *SphVideoParsePlugin) GetName() string { return "SphVideoParse" }

func (p *SphVideoParsePlugin) GetLabels() []string { return []string{"text", "sph"} }

func (p *SphVideoParsePlugin) PreAction(ctx *plugin.MessageContext) bool {
	if ctx.Message.IsChatRoom {
		// 只做黑名单校验，不因群成员记录缺失而拦截；
		// 解析是公开能力，群内任意成员直接发链接即触发，无需 @机器人。
		if member, err := ctx.MessageService.GetChatRoomMember(ctx.Message.FromWxID, ctx.Message.SenderWxID); err == nil && member != nil {
			if member.IsBlacklisted != nil && *member.IsBlacklisted {
				return false
			}
		}
		if !ctx.Settings.IsShortVideoParsingEnabled() {
			return false
		}
	}
	return true
}

func (p *SphVideoParsePlugin) PostAction(ctx *plugin.MessageContext) {}

func (p *SphVideoParsePlugin) Match(ctx *plugin.MessageContext) bool {
	if ctx.ReferMessage != nil || ctx.Message == nil {
		return false
	}
	content := ctx.MessageContent
	return strings.Contains(content, "weixin.qq.com/sph/") ||
		strings.Contains(content, "channels.weixin.qq.com/")
}

func (p *SphVideoParsePlugin) Run(ctx *plugin.MessageContext) {
	if !p.PreAction(ctx) {
		return
	}

	shareURL := service.ExtractShareURL(ctx.MessageContent)
	if shareURL == "" {
		ctx.MessageService.SendTextMessage(ctx.Message.FromWxID, "未找到视频号链接")
		return
	}

	cfg := ctx.Settings.GetVideoParseConfig()
	if cfg.SphAPI == "" {
		// 未配置解析接口时不打扰
		return
	}

	data, err := service.NewCFVideoParseClient(ctx.Context).ParseSph(cfg.SphAPI, shareURL)
	if err != nil {
		log.Printf("[SphParse] 解析失败: %v", err)
		ctx.MessageService.SendTextMessage(ctx.Message.FromWxID, fmt.Sprintf("视频号解析失败: %v", err))
		return
	}

	videoURL := data.RawVideoURL()
	if videoURL == "" {
		ctx.MessageService.SendTextMessage(ctx.Message.FromWxID, "视频号解析失败: 未获取到视频地址")
		return
	}

	author := data.AuthorName()
	if author == "" {
		author = "未知作者"
	}
	desc := strings.TrimSpace(data.FeedInfo.Description.String())

	// 1) 解析成功提示，单独一条文本消息
	ctx.MessageService.SendTextMessage(ctx.Message.FromWxID, "视频号解析成功")

	// 2) 带视频号图标的卡片：作者/标题/大小/发布时间写进卡片，卡片链接指向解析出的视频直链，点击即可播放
	detailLines := []string{
		fmt.Sprintf("作者: %s", author),
		fmt.Sprintf("标题: %s", desc),
	}
	if sizeLabel := probeSphVideoSize(ctx, videoURL); sizeLabel != "" {
		detailLines = append(detailLines, fmt.Sprintf("大小: %s（原画）", sizeLabel))
	}
	if publishTime := formatSphPublishTime(data.FeedInfo.CreateTime.String()); publishTime != "" {
		detailLines = append(detailLines, fmt.Sprintf("发布时间: %s", publishTime))
	}

	shareLink := robot.ShareLinkMessage{
		Title:    cardTitle(desc, author),
		Des:      strings.Join(detailLines, "\n"),
		Url:      videoURL,
		ThumbUrl: robot.CDATAString(sphIconThumb),
	}
	_ = ctx.MessageService.ShareLink(ctx.Message.FromWxID, shareLink)

	// 3) 直接发送可播放的视频到会话
	if err := ctx.MessageService.SendVideoMessageByRemoteURLWithLimit(ctx.Message.FromWxID, videoURL, parseVideoMaxSize()); err != nil {
		log.Printf("[SphParse] 发送原画视频失败，退回直链: %v", err)
		ctx.MessageService.SendTextMessage(ctx.Message.FromWxID, fmt.Sprintf("视频体积较大，无法直接发送\n原画直链:\n%s", videoURL))
	}
}

// probeSphVideoSize 用 Range 请求探测视频体积，返回如「61.56MB」的可读文本。
// 视频号解析接口不返回体积字段，探测失败时返回空字符串（卡片不展示大小行）。
func probeSphVideoSize(ctx *plugin.MessageContext, videoURL string) string {
	req, err := http.NewRequestWithContext(ctx.Context, http.MethodGet, videoURL, nil)
	if err != nil {
		return ""
	}
	req.Header.Set("Range", "bytes=0-0")
	req.Header.Set("User-Agent", douyinUserAgent)

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("[SphParse] 探测视频体积失败: %v", err)
		return ""
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusPartialContent && resp.StatusCode != http.StatusOK {
		return ""
	}

	// 优先用 Content-Range: bytes 0-0/总字节数
	total := int64(0)
	contentRange := resp.Header.Get("Content-Range")
	if idx := strings.LastIndex(contentRange, "/"); idx >= 0 {
		if v, err := strconv.ParseInt(strings.TrimSpace(contentRange[idx+1:]), 10, 64); err == nil {
			total = v
		}
	}
	if total <= 0 && resp.StatusCode == http.StatusOK {
		if v, err := strconv.ParseInt(resp.Header.Get("Content-Length"), 10, 64); err == nil {
			total = v
		}
	}
	if total <= 0 {
		return ""
	}

	const mb = 1024 * 1024
	if total >= mb {
		return fmt.Sprintf("%.2fMB", float64(total)/float64(mb))
	}
	return fmt.Sprintf("%.2fKB", float64(total)/1024)
}

// formatSphPublishTime 把视频号 createtime 归一化为「2006-01-02 15:04:05」。
// 接口可能返回 unix 秒级时间戳，也可能直接返回已格式化的字符串。
func formatSphPublishTime(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if ts, err := strconv.ParseInt(raw, 10, 64); err == nil && ts > 0 {
		// 兼容秒与毫秒
		if ts > 1e12 {
			ts /= 1000
		}
		return time.Unix(ts, 0).Local().Format("2006-01-02 15:04:05")
	}
	return raw
}
