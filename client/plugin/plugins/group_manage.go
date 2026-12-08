package plugins

import (
	"fmt"
	"log"
	"strings"

	"wechat-robot-client/interface/plugin"
	"wechat-robot-client/service"
)

// GroupManagePlugin 群管理插件（参考 WxPowerBot 的 ACL 命令）。
//
// 支持指令：
//   开启授权 / 关闭授权            群总开关（默认已授权，不阻断现有插件）
//   授权 @某人 / 取消授权 @某人    成员使用权限白名单
//   设管理员 @某人 / 取消管理员    管理员名单
//   权限列表 / 名单                查看当前权限
//   刷新成员 / 刷新群成员          刷新群成员缓存
//
// 仅在群聊生效；好友私聊不响应。
type GroupManagePlugin struct{}

func NewGroupManagePlugin() plugin.MessageHandler {
	return &GroupManagePlugin{}
}

func (p *GroupManagePlugin) GetName() string { return "GroupManage" }

func (p *GroupManagePlugin) GetLabels() []string { return []string{"text", "groupmanage", "acl"} }

// 指令别名表（对齐 WxPowerBot）
var (
	groupAuthorizeCmds   = map[string]bool{"授权此群聊": true, "授权本群": true, "启用本群": true, "开启本群": true, "开启授权": true, "authorizegroup": true, "/authorizegroup": true}
	groupDeauthorizeCmds = map[string]bool{"关闭授权": true, "关闭本群": true, "禁用本群": true, "deauthorizegroup": true, "/deauthorizegroup": true}
	groupAllowCmds       = map[string]bool{"/allow": true, "allow": true, "授权": true, "添加权限": true, "加权限": true}
	groupDenyCmds        = map[string]bool{"/deny": true, "deny": true, "取消授权": true, "移除权限": true, "删权限": true}
	groupAdminCmds       = map[string]bool{"/admin": true, "admin": true, "设管理员": true, "添加管理员": true, "管理员": true}
	groupUnadminCmds     = map[string]bool{"/unadmin": true, "unadmin": true, "取消管理员": true, "移除管理员": true}
	groupListCmds        = map[string]bool{"/acl": true, "acl": true, "权限列表": true, "名单": true}
	groupRefreshCmds     = map[string]bool{"/refresh": true, "refresh": true, "刷新成员": true, "刷新群成员": true}
)

// 中文前缀（支持「授权张三」这种不带空格的写法）
var groupChinesePrefixes = []string{"取消管理员", "移除管理员", "取消授权", "移除权限", "添加管理员", "设管理员", "添加权限", "加权限", "删权限", "管理员", "授权"}

// parseGroupCmd 解析指令，返回 (指令类别, 目标参数)。
func parseGroupCmd(text string) (string, string, bool) {
	s := strings.TrimSpace(text)
	if s == "" {
		return "", "", false
	}
	// 去掉 @机器人 前缀
	if strings.HasPrefix(s, "@") {
		if idx := strings.Index(s, "\u2005"); idx >= 0 {
			s = strings.TrimSpace(s[idx+1:])
		} else if idx := strings.Index(s, " "); idx >= 0 {
			s = strings.TrimSpace(s[idx+1:])
		}
	}
	if s == "" {
		return "", "", false
	}

	// 先尝试「指令 + 空格 + 参数」
	fields := strings.Fields(s)
	if len(fields) > 0 {
		head := strings.ToLower(fields[0])
		rest := strings.TrimSpace(strings.TrimPrefix(s, fields[0]))
		if groupAuthorizeCmds[head] {
			return "authorize", rest, true
		}
		if groupDeauthorizeCmds[head] {
			return "deauthorize", rest, true
		}
		if groupListCmds[head] {
			return "list", rest, true
		}
		if groupRefreshCmds[head] {
			return "refresh", rest, true
		}
		if groupAllowCmds[head] {
			return "allow", rest, true
		}
		if groupDenyCmds[head] {
			return "deny", rest, true
		}
		if groupAdminCmds[head] {
			return "admin", rest, true
		}
		if groupUnadminCmds[head] {
			return "unadmin", rest, true
		}
	}

	// 再尝试中文前缀连写（授权张三 / 取消管理员李四）
	lower := strings.ToLower(s)
	for _, prefix := range groupChinesePrefixes {
		if strings.HasPrefix(lower, prefix) && len(s) > len(prefix) {
			target := strings.TrimSpace(s[len(prefix):])
			if target == "" {
				continue
			}
			switch prefix {
			case "取消管理员", "移除管理员":
				return "unadmin", target, true
			case "取消授权", "移除权限":
				return "deny", target, true
			case "添加管理员", "设管理员", "管理员":
				return "admin", target, true
			case "添加权限", "加权限", "授权":
				return "allow", target, true
			case "删权限":
				return "deny", target, true
			}
		}
	}
	return "", "", false
}

func (p *GroupManagePlugin) Match(ctx *plugin.MessageContext) bool {
	if ctx.Message == nil || ctx.Settings == nil {
		return false
	}
	// 仅群聊生效
	if !ctx.Message.IsChatRoom {
		return false
	}
	cfg := ctx.Settings.GetGroupManageConfig()
	if !cfg.Enabled {
		return false
	}
	_, _, ok := parseGroupCmd(ctx.MessageContent)
	return ok
}

func (p *GroupManagePlugin) PreAction(ctx *plugin.MessageContext) bool { return true }

func (p *GroupManagePlugin) PostAction(ctx *plugin.MessageContext) {}

func (p *GroupManagePlugin) Run(ctx *plugin.MessageContext) {
	action, target, ok := parseGroupCmd(ctx.MessageContent)
	if !ok {
		return
	}

	chatRoomID := ctx.Message.FromWxID
	senderWxID := ctx.Message.SenderWxID
	aclSvc := service.NewGroupACLService(ctx.Context)
	acl := aclSvc.Get(chatRoomID, "")

	isAdmin := aclSvc.IsAdmin(acl, senderWxID)

	switch action {
	case "authorize":
		// 首次开启授权：发起人成为初始管理员
		if err := aclSvc.Authorize(chatRoomID, "", senderWxID); err != nil {
			p.reply(ctx, fmt.Sprintf("授权失败：%v", err))
			return
		}
		p.reply(ctx, fmt.Sprintf("本群已授权成功。\n管理员：%s", p.senderName(ctx, aclSvc)))

	case "deauthorize":
		if !isAdmin {
			p.reply(ctx, "你没有权限关闭本群的授权。")
			return
		}
		if err := aclSvc.SetAuthorized(chatRoomID, "", false); err != nil {
			p.reply(ctx, fmt.Sprintf("关闭授权失败：%v", err))
			return
		}
		p.reply(ctx, "本群已关闭授权，机器人将不再响应群消息。\n如需重新开启，请发送：开启授权")

	case "list":
		p.reply(ctx, aclSvc.FormatACL(chatRoomID, ""))

	case "refresh":
		count, err := aclSvc.RefreshMembers(chatRoomID)
		if err != nil {
			p.reply(ctx, fmt.Sprintf("刷新成员失败：%v", err))
			return
		}
		p.reply(ctx, fmt.Sprintf("成员列表已刷新。\n当前缓存成员数：%d", count))

	case "allow", "deny", "admin", "unadmin":
		if !acl.Authorized {
			p.reply(ctx, "当前群尚未授权。请发送：开启授权")
			return
		}
		if !isAdmin {
			p.reply(ctx, "你没有权限管理本群机器人。")
			return
		}
		if target == "" {
			p.reply(ctx, "格式：授权/取消授权/设管理员/取消管理员 + 昵称（可 @ 对方）")
			return
		}
		wxid, err := aclSvc.FindMember(chatRoomID, target)
		if err != nil {
			p.reply(ctx, err.Error())
			return
		}
		label := aclSvc.MemberDisplay(chatRoomID, wxid)
		var actionLabel string
		switch action {
		case "allow":
			err = aclSvc.AddAllowed(chatRoomID, "", wxid)
			actionLabel = "已授权"
		case "deny":
			err = aclSvc.RemoveAllowed(chatRoomID, "", wxid)
			actionLabel = "已取消授权"
		case "admin":
			err = aclSvc.AddAdmin(chatRoomID, "", wxid)
			actionLabel = "已设为管理员"
		case "unadmin":
			err = aclSvc.RemoveAdmin(chatRoomID, "", wxid)
			actionLabel = "已取消管理员"
		}
		if err != nil {
			p.reply(ctx, err.Error())
			return
		}
		log.Printf("[GroupManage] %s %s in %s", action, wxid, chatRoomID)
		p.reply(ctx, fmt.Sprintf("%s：%s", actionLabel, label))
	}
}

func (p *GroupManagePlugin) senderName(ctx *plugin.MessageContext, aclSvc *service.GroupACLService) string {
	if name := aclSvc.MemberDisplay(ctx.Message.FromWxID, ctx.Message.SenderWxID); name != "" {
		return name
	}
	return ctx.Message.SenderWxID
}

func (p *GroupManagePlugin) reply(ctx *plugin.MessageContext, text string) {
	_ = ctx.MessageService.SendTextMessage(ctx.Message.FromWxID, text, ctx.Message.SenderWxID)
}
