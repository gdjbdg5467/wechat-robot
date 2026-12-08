package plugins

import (
	"fmt"
	"io"
	"log"
	"strings"

	"wechat-robot-client/dto"
	"wechat-robot-client/interface/plugin"
	"wechat-robot-client/model"
	"wechat-robot-client/service"
)

// TGDirectPlugin 引用文件/图片/视频/语音后发送「转直链」，
// 把媒体上传到 CF FileStreamBot 并回复生成的直链。
// 支持群聊/好友/全局三级配置（开关、指令；API/令牌走全局）。
type TGDirectPlugin struct{}

func NewTGDirectPlugin() plugin.MessageHandler {
	return &TGDirectPlugin{}
}

func (p *TGDirectPlugin) GetName() string { return "TGDirect" }

// 必须带 text label：引用消息 ProcessReferMessage 只遍历带 text label 的插件。
func (p *TGDirectPlugin) GetLabels() []string { return []string{"text", "tgdirect", "direct"} }

func (p *TGDirectPlugin) Match(ctx *plugin.MessageContext) bool {
	// 引用消息：Message.Type 为 MsgTypeApp，靠 ReferMessage 判断
	if ctx.Message == nil || ctx.ReferMessage == nil || ctx.Settings == nil {
		return false
	}
	cfg := ctx.Settings.GetTGDirectConfig()
	if !cfg.Enabled {
		return false
	}
	command := cfg.Command
	if command == "" {
		command = "转直链"
	}
	return strings.TrimSpace(ctx.MessageContent) == command
}

func (p *TGDirectPlugin) PreAction(ctx *plugin.MessageContext) bool { return true }

func (p *TGDirectPlugin) PostAction(ctx *plugin.MessageContext) {}

func (p *TGDirectPlugin) Run(ctx *plugin.MessageContext) {
	cfg := ctx.Settings.GetTGDirectConfig()
	refer := ctx.ReferMessage

	data, filename, mime, err := downloadReferMedia(ctx, refer)
	if err != nil {
		p.reply(ctx, fmt.Sprintf("[TG直链] 下载媒体失败: %v", err))
		return
	}
	if len(data) == 0 {
		p.reply(ctx, "[TG直链] 引用的媒体为空")
		return
	}

	link, err := service.UploadTGDirect(ctx.Context, cfg.API, cfg.Token, data, filename, mime)
	if err != nil {
		log.Printf("[TGDirect] 上传失败: %v", err)
		p.reply(ctx, fmt.Sprintf("[TG直链] 上传失败: %v", err))
		return
	}
	p.reply(ctx, fmt.Sprintf("🔗 直链已生成：\n%s", link))
}

func (p *TGDirectPlugin) reply(ctx *plugin.MessageContext, text string) {
	if ctx.Message.IsChatRoom {
		_ = ctx.MessageService.SendTextMessage(ctx.Message.FromWxID, text, ctx.Message.SenderWxID)
	} else {
		_ = ctx.MessageService.SendTextMessage(ctx.Message.FromWxID, text)
	}
}

// downloadReferMedia 按被引用消息类型下载媒体，返回字节、文件名、mime。
func downloadReferMedia(ctx *plugin.MessageContext, msg *model.Message) ([]byte, string, string, error) {
	svc := service.NewAttachDownloadService(ctx.Context)
	switch {
	case msg.Type == model.MsgTypeImage:
		data, contentType, ext, err := svc.DownloadImage(msg.ID)
		if err != nil {
			return nil, "", "", err
		}
		mime := contentType
		if mime == "" {
			mime = "image/jpeg"
		}
		name := "image" + normalizeExt(ext)
		return data, name, mime, nil

	case msg.Type == model.MsgTypeApp && msg.AppMsgType == model.AppMsgTypeAttach:
		reader, filename, err := svc.DownloadFile(msg.ID)
		if err != nil {
			return nil, "", "", err
		}
		defer reader.Close()
		data, err := io.ReadAll(io.LimitReader(reader, 2<<30))
		if err != nil {
			return nil, "", "", err
		}
		if filename == "" {
			filename = "file.bin"
		}
		return data, filename, "application/octet-stream", nil

	case msg.Type == model.MsgTypeVideo:
		reader, _, err := svc.DownloadVideo(dto.AttachDownloadRequest{MessageID: msg.ID})
		if err != nil {
			return nil, "", "", err
		}
		defer reader.Close()
		data, err := io.ReadAll(io.LimitReader(reader, 2<<30))
		if err != nil {
			return nil, "", "", err
		}
		return data, "video" + normalizeExt(".mp4"), "video/mp4", nil

	case msg.Type == model.MsgTypeVoice:
		data, contentType, ext, err := svc.DownloadVoice(dto.AttachDownloadRequest{MessageID: msg.ID})
		if err != nil {
			return nil, "", "", err
		}
		mime := contentType
		if mime == "" {
			mime = "audio/amr"
		}
		return data, "voice" + normalizeExt(ext), mime, nil

	default:
		return nil, "", "", fmt.Errorf("不支持的引用消息类型(type=%d, app=%d)，请引用图片/视频/文件/语音", msg.Type, msg.AppMsgType)
	}
}

func normalizeExt(ext string) string {
	ext = strings.TrimSpace(ext)
	if ext == "" {
		return ""
	}
	if !strings.HasPrefix(ext, ".") {
		return "." + ext
	}
	return ext
}
