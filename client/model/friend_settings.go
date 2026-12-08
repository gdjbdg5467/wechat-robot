package model

import (
	"gorm.io/datatypes"
)

type FriendSettings struct {
	ID                    int64          `gorm:"column:id;primaryKey;autoIncrement;comment:公共配置表主键ID" json:"id"`
	WeChatID              string         `gorm:"column:wechat_id;type:varchar(64);default:'';index:idx_wechat_id;comment:好友微信ID" json:"wechat_id"`
	ChatAIEnabled         *bool          `gorm:"column:chat_ai_enabled;default:false;comment:是否启用AI聊天功能" json:"chat_ai_enabled"`
	ChatBaseURL           *string        `gorm:"column:chat_base_url;type:varchar(255);default:'';comment:聊天AI的基础URL地址" json:"chat_base_url"`
	ChatAPIKey            *string        `gorm:"column:chat_api_key;type:varchar(255);default:'';comment:聊天AI的API密钥" json:"chat_api_key"`
	ChatModel             *string        `gorm:"column:chat_model;type:varchar(100);default:'';comment:聊天AI使用的模型名称" json:"chat_model"`
	ImageRecognitionModel *string        `gorm:"column:image_recognition_model;type:varchar(100);default:''" json:"image_recognition_model"`
	ChatPrompt            *string        `gorm:"column:chat_prompt;type:text;comment:聊天AI系统提示词" json:"chat_prompt"`
	MaxCompletionTokens   *int           `gorm:"column:max_completion_tokens;default:0;comment:最大回复" json:"max_completion_tokens"`
	ImageAIEnabled        *bool          `gorm:"column:image_ai_enabled;default:false;comment:是否启用AI绘图功能" json:"image_ai_enabled"`
	ImageAISettings       datatypes.JSON `gorm:"column:image_ai_settings;type:json;comment:绘图AI配置项" json:"image_ai_settings"`
	TTSEnabled            *bool          `gorm:"column:tts_enabled;default:false;comment:是否启用AI文本转语音功能" json:"tts_enabled"`
	TTSModel              *string        `gorm:"column:tts_model;type:varchar(100);default:'';comment:文本转语音使用的AI模型名称" json:"tts_model"`
	TTSSettings           datatypes.JSON `gorm:"column:tts_settings;type:json;comment:文本转语音AI配置项" json:"tts_settings"`

	// PanSou 盘搜插件（单项覆盖全局）
	PanSouEnabled *bool   `gorm:"column:pansou_enabled;default:false;comment:启用盘搜插件" json:"pansou_enabled"`
	PanSouCommand *string `gorm:"column:pansou_command;type:varchar(50);default:'';comment:盘搜触发指令(留空用全局)" json:"pansou_command"`
	PanSouAPI     *string `gorm:"column:pansou_api;type:varchar(255);default:'';comment:PanSou 搜索 API 地址(留空用全局)" json:"pansou_api"`
	PanSouTypes   *string `gorm:"column:pansou_types;type:varchar(255);default:'';comment:盘搜来源白名单(留空用全局)" json:"pansou_types"`


	// TG 文件直链插件（单项覆盖全局，API/令牌仍用全局）
	TGDirectEnabled *bool   `gorm:"column:tg_direct_enabled;default:false;comment:启用 TG 文件直链插件(留空用全局)" json:"tg_direct_enabled"`
	TGDirectCommand *string `gorm:"column:tg_direct_command;type:varchar(50);default:'';comment:TG 文件直链触发指令(留空用全局)" json:"tg_direct_command"`

	// 群管理插件（单项覆盖全局）
	GroupManageEnabled *bool `gorm:"column:group_manage_enabled;comment:启用群管理插件(留空用全局)" json:"group_manage_enabled"`

	// 菜单插件（单项覆盖全局）
	MenuEnabled *bool   `gorm:"column:menu_enabled;comment:启用菜单插件(留空用全局)" json:"menu_enabled"`
	MenuCommand *string `gorm:"column:menu_command;type:varchar(255);default:'';comment:菜单触发词(留空用全局)" json:"menu_command"`
	MenuText    *string `gorm:"column:menu_text;type:text;comment:菜单文本(留空用全局)" json:"menu_text"`

	// 短视频解析插件（单项覆盖全局接口地址）
	DouyinParseAPI *string `gorm:"column:douyin_parse_api;type:varchar(255);comment:抖音解析接口地址(留空用全局)" json:"douyin_parse_api"`
	SphParseAPI    *string `gorm:"column:sph_parse_api;type:varchar(255);comment:视频号解析接口地址(留空用全局)" json:"sph_parse_api"`

	// 聊天记录导出插件（单项覆盖全局）
	ChatExportEnabled *bool `gorm:"column:chat_export_enabled;comment:启用聊天记录导出插件(留空用全局)" json:"chat_export_enabled"`
}

// TableName 设置表名
func (FriendSettings) TableName() string {
	return "friend_settings"
}
