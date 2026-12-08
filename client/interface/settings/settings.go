package settings

import (
	"wechat-robot-client/model"

	"gorm.io/datatypes"
)

type AIConfig struct {
	BaseURL               string
	APIKey                string
	Model                 string
	WorkflowModel         string
	ImageRecognitionModel string
	Prompt                string
	MaxCompletionTokens   int
	ImageAISettings       datatypes.JSON
	TTSModel              string
	TTSSettings           datatypes.JSON
}

type PatConfig struct {
	PatEnabled     bool
	PatType        model.PatType
	PatText        string
	PatVoiceTimbre string
}

// PanSouConfig 盘搜插件配置（已按 单项→全局 回退）
type PanSouConfig struct {
	Enabled bool
	Command string
	API     string
	Types   string
}

// TGDirectConfig TG 文件直链插件配置（已按 单项→全局 回退）
type TGDirectConfig struct {
	Enabled bool
	Command string
	API     string
	Token   string
}

// GroupManageConfig 群管理插件配置（已按 单项→全局 回退）
type GroupManageConfig struct {
	Enabled bool
}

// MenuConfig 菜单插件配置（已按 单项→全局 回退）
type MenuConfig struct {
	Enabled bool
	Command string
	Text    string
}

// VideoParseConfig 短视频解析插件配置（已按 单项→全局 回退）
type VideoParseConfig struct {
	DouyinAPI string
	SphAPI    string
}

// ChatExportConfig 聊天记录导出插件配置（已按 单项→全局 回退）
type ChatExportConfig struct {
	Enabled bool
}

type Settings interface {
	InitByMessage(message *model.Message) error
	GetAIConfig() AIConfig
	IsAIChatEnabled() bool
	IsAIDrawingEnabled() bool
	IsTTSEnabled() bool
	IsShortVideoParsingEnabled() bool
	IsAITrigger() bool
	GetAITriggerWord() string
	GetPatConfig() PatConfig
	GetPanSouConfig() PanSouConfig
	GetTGDirectConfig() TGDirectConfig
	GetGroupManageConfig() GroupManageConfig
	GetMenuConfig() MenuConfig
	GetVideoParseConfig() VideoParseConfig
	GetChatExportConfig() ChatExportConfig
}
