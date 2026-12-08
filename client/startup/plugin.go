package startup

import (
	"wechat-robot-client/plugin"
	"wechat-robot-client/plugin/plugins"
	"wechat-robot-client/vars"
)

func RegisterMessagePlugin() {
	vars.MessagePlugin = plugin.NewMessagePlugin()
	// 群聊聊天插件
	vars.MessagePlugin.Register(plugins.NewChatRoomAIChatPlugin())
	vars.MessagePlugin.Register(plugins.NewChatRoomMemberBlacklistPlugin())
	vars.MessagePlugin.Register(plugins.NewSwitchChatModelPlugin())
	vars.MessagePlugin.Register(plugins.NewSliderAccessSecretPlugin())
	vars.MessagePlugin.Register(plugins.NewChatRoomWxhbNotifyPlugin())
	vars.MessagePlugin.Register(plugins.NewPodcastPlugin())
	vars.MessagePlugin.Register(plugins.NewKnowledgeBasePlugin())
	// 朋友聊天插件
	vars.MessagePlugin.Register(plugins.NewFriendAIChatPlugin())
	// 群聊拍一拍交互插件
	vars.MessagePlugin.Register(plugins.NewPatPlugin())
	// 抖音解析插件
	vars.MessagePlugin.Register(plugins.NewDouyinVideoParsePlugin())
	// 视频号解析插件
	vars.MessagePlugin.Register(plugins.NewSphVideoParsePlugin())
	// B站视频解析插件
	vars.MessagePlugin.Register(plugins.NewBilibiliVideoParsePlugin())
	// 图片自动上传插件
	vars.MessagePlugin.Register(plugins.NewImageAutoUploadPlugin())
	// PanSou 盘搜插件
	vars.MessagePlugin.Register(plugins.NewPanSouPlugin())
	// TG 文件直链插件
	vars.MessagePlugin.Register(plugins.NewTGDirectPlugin())
	// 群管理插件
	vars.MessagePlugin.Register(plugins.NewGroupManagePlugin())
	// 菜单插件
	vars.MessagePlugin.Register(plugins.NewMenuPlugin())
	// 聊天记录导出插件
	vars.MessagePlugin.Register(plugins.NewChatExportPlugin())
}
