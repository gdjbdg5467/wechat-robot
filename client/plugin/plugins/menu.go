package plugins

import (
	"strings"

	"wechat-robot-client/interface/plugin"
)

// MenuPlugin 菜单插件：发送「菜单」或「帮助」返回功能列表。
//
// 菜单文本可在后台配置（全局设置），群聊/好友可单独覆盖。
// 触发词可配置，默认「菜单」「帮助」「help」「功能」。
type MenuPlugin struct{}

func NewMenuPlugin() plugin.MessageHandler {
	return &MenuPlugin{}
}

func (p *MenuPlugin) GetName() string { return "Menu" }

func (p *MenuPlugin) GetLabels() []string { return []string{"text", "menu", "help"} }

// 默认菜单文本
const defaultMenuText = `🤖 机器人已就绪

━━━ 群管理 ━━━
开启授权 / 关闭授权
授权 @某人 / 取消授权 @某人
设管理员 @某人 / 取消管理员 @某人
权限列表 / 刷新成员

━━━ 使用 ━━━
搜索 <关键词> — 盘搜资源
转直链 — 引用图片/视频/文件后发送，生成下载直链

发送「菜单」或「帮助」可再次查看本列表`

func (p *MenuPlugin) Match(ctx *plugin.MessageContext) bool {
	if ctx.Message == nil || ctx.Settings == nil {
		return false
	}
	cfg := ctx.Settings.GetMenuConfig()
	if !cfg.Enabled {
		return false
	}
	content := strings.TrimSpace(ctx.MessageContent)
	if content == "" {
		return false
	}
	// 支持 @机器人 前缀
	if strings.HasPrefix(content, "@") {
		if idx := strings.Index(content, "\u2005"); idx >= 0 {
			content = strings.TrimSpace(content[idx+1:])
		} else if idx := strings.Index(content, " "); idx >= 0 {
			content = strings.TrimSpace(content[idx+1:])
		}
	}
	lower := strings.ToLower(content)
	// 触发词列表（可配置，逗号分隔）
	triggers := splitMenuTriggers(cfg.Command)
	for _, t := range triggers {
		if lower == t {
			return true
		}
	}
	return false
}

func (p *MenuPlugin) PreAction(ctx *plugin.MessageContext) bool { return true }

func (p *MenuPlugin) PostAction(ctx *plugin.MessageContext) {}

func (p *MenuPlugin) Run(ctx *plugin.MessageContext) {
	cfg := ctx.Settings.GetMenuConfig()
	text := strings.TrimSpace(cfg.Text)
	if text == "" {
		text = defaultMenuText
	}
	if ctx.Message.IsChatRoom {
		_ = ctx.MessageService.SendTextMessage(ctx.Message.FromWxID, text, ctx.Message.SenderWxID)
	} else {
		_ = ctx.MessageService.SendTextMessage(ctx.Message.FromWxID, text)
	}
}

// splitMenuTriggers 解析触发词，空则用默认值。
func splitMenuTriggers(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return []string{"菜单", "帮助", "help", "功能"}
	}
	parts := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == '，' || r == ';' || r == '；' || r == ' ' || r == '|'
	})
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.ToLower(strings.TrimSpace(p))
		if p != "" {
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		return []string{"菜单", "帮助", "help", "功能"}
	}
	return out
}
