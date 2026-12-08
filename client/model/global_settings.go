package model

import (
	"gorm.io/datatypes"
)

type WelcomeType string

const (
	WelcomeTypeText  WelcomeType = "text"  // 文本
	WelcomeTypeEmoji WelcomeType = "emoji" // 表情
	WelcomeTypeImage WelcomeType = "image" // 图片
	WelcomeTypeURL   WelcomeType = "url"   // 链接
)

type PatType string

const (
	PatTypeText  PatType = "text"  // 文本
	PatTypeVoice PatType = "voice" // 语音
)

type NewsType string

const (
	NewsTypeNone  NewsType = ""
	NewsTypeText  NewsType = "text"  // 文本
	NewsTypeImage NewsType = "image" // 图片
)

type ChatRoomSummaryMode string

const (
	ChatRoomSummaryModeText  ChatRoomSummaryMode = "text"  // 文本
	ChatRoomSummaryModeImage ChatRoomSummaryMode = "image" // 图片
)

type GlobalSettings struct {
	ID                        int64               `gorm:"column:id;primaryKey;autoIncrement;comment:公共配置表主键ID" json:"id"`
	ChatAIEnabled             *bool               `gorm:"column:chat_ai_enabled;default:false;comment:是否启用AI聊天功能" json:"chat_ai_enabled"`
	ChatAITrigger             *string             `gorm:"column:chat_ai_trigger;type:varchar(20);default:'';comment:触发聊天AI的关键词" json:"chat_ai_trigger"`
	ChatBaseURL               string              `gorm:"column:chat_base_url;type:varchar(255);default:'';comment:聊天AI的基础URL地址" json:"chat_base_url"`
	ChatAPIKey                string              `gorm:"column:chat_api_key;type:varchar(255);default:'';comment:聊天AI的API密钥" json:"chat_api_key"`
	ChatModel                 string              `gorm:"column:chat_model;type:varchar(100);default:'';comment:聊天AI使用的模型名称" json:"chat_model"`
	ImageRecognitionModel     string              `gorm:"column:image_recognition_model;type:varchar(100);default:''" json:"image_recognition_model"`
	ChatPrompt                string              `gorm:"column:chat_prompt;type:text;comment:聊天AI系统提示词" json:"chat_prompt"`
	MaxCompletionTokens       *int                `gorm:"column:max_completion_tokens;default:0;comment:最大回复" json:"max_completion_tokens"`
	ImageAIEnabled            *bool               `gorm:"column:image_ai_enabled;default:false;comment:是否启用AI绘图功能" json:"image_ai_enabled"`
	ImageAISettings           datatypes.JSON      `gorm:"column:image_ai_settings;type:json;comment:绘图AI配置项" json:"image_ai_settings"`
	TTSEnabled                *bool               `gorm:"column:tts_enabled;default:false;comment:是否启用AI文本转语音功能" json:"tts_enabled"`
	TTSModel                  *string             `gorm:"column:tts_model;type:varchar(100);default:'';comment:文本转语音使用的AI模型名称" json:"tts_model"`
	TTSSettings               datatypes.JSON      `gorm:"column:tts_settings;type:json;comment:文本转语音AI配置项" json:"tts_settings"`
	PatEnabled                *bool               `gorm:"column:pat_enabled;default:false;comment:是否启用AI拍一拍功能" json:"pat_enabled"`
	PatType                   PatType             `gorm:"column:pat_type;type:enum('text','voice');default:'text';comment:拍一拍方式：text-文本，voice-语音" json:"pat_type"`
	PatText                   string              `gorm:"column:pat_text;type:varchar(255);default:''" json:"pat_text"`
	PatVoiceTimbre            string              `gorm:"column:pat_voice_timbre;type:varchar(100);default:''" json:"pat_voice_timbre"`
	WelcomeEnabled            *bool               `gorm:"column:welcome_enabled;default:false;comment:是否启用新成员加群欢迎功能" json:"welcome_enabled"`
	WelcomeType               WelcomeType         `gorm:"column:welcome_type;type:enum('text','emoji','image','url');default:'text';comment:欢迎方式：text-文本，emoji-表情，image-图片，url-链接" json:"welcome_type"`
	WelcomeText               string              `gorm:"column:welcome_text;type:varchar(255);default:'';comment:欢迎新成员的文本" json:"welcome_text"`
	WelcomeEmojiMD5           string              `gorm:"column:welcome_emoji_md5;type:varchar(64);default:'';comment:欢迎新成员的表情MD5" json:"welcome_emoji_md5"`
	WelcomeEmojiLen           int64               `gorm:"column:welcome_emoji_len;default:0;comment:欢迎新成员的表情MD5长度" json:"welcome_emoji_len"`
	WelcomeImageURL           string              `gorm:"column:welcome_image_url;type:varchar(255);default:'';comment:欢迎新成员的图片URL" json:"welcome_image_url"`
	WelcomeURL                string              `gorm:"column:welcome_url;type:varchar(255);default:'';comment:欢迎新成员的URL" json:"welcome_url"`
	LeaveChatRoomAlertEnabled *bool               `gorm:"column:leave_chat_room_alert_enabled;default:false;comment:是否启用群聊退出提醒功能" json:"leave_chat_room_alert_enabled"`
	LeaveChatRoomAlertText    string              `gorm:"column:leave_chat_room_alert_text;type:varchar(255);default:'';comment:群聊退出提醒文本" json:"leave_chat_room_alert_text"`
	ChatRoomRankingEnabled    *bool               `gorm:"column:chat_room_ranking_enabled;default:false;comment:是否启用群聊排行榜功能" json:"chat_room_ranking_enabled"`
	ChatRoomRankingDailyCron  string              `gorm:"column:chat_room_ranking_daily_cron;type:varchar(255);default:'';comment:每日定时任务表达式" json:"chat_room_ranking_daily_cron"`
	ChatRoomRankingWeeklyCron *string             `gorm:"column:chat_room_ranking_weekly_cron;type:varchar(255);default:'';comment:每周定时任务表达式" json:"chat_room_ranking_weekly_cron"`
	ChatRoomRankingMonthCron  *string             `gorm:"column:chat_room_ranking_month_cron;type:varchar(255);default:'';comment:每月定时任务表达式" json:"chat_room_ranking_month_cron"`
	ChatRoomSummaryEnabled    *bool               `gorm:"column:chat_room_summary_enabled;default:false;comment:是否启用聊天记录总结功能" json:"chat_room_summary_enabled"`
	ChatRoomSummaryModel      string              `gorm:"column:chat_room_summary_model;type:varchar(100);default:'';comment:聊天总结使用的AI模型名称" json:"chat_room_summary_model"`
	ChatRoomSummaryMode       ChatRoomSummaryMode `gorm:"column:chat_room_summary_mode;type:enum('text','image');not null;default:'text';comment:群聊总结模式：text-文本，image-图片" json:"chat_room_summary_mode"`
	ChatRoomSummaryCron       string              `gorm:"column:chat_room_summary_cron;type:varchar(100);default:'';comment:群聊总结的定时任务表达式" json:"chat_room_summary_cron"`
	NewsEnabled               *bool               `gorm:"column:news_enabled;default:false;comment:是否启用每日早报功能" json:"news_enabled"`
	NewsType                  NewsType            `gorm:"column:news_type;type:enum('text','image');default:'text';comment:是否启用每日早报功能" json:"news_type"`
	NewsCron                  string              `gorm:"column:news_cron;type:varchar(100);default:'';comment:每日早报的定时任务表达式" json:"news_cron"`
	MorningEnabled            *bool               `gorm:"column:morning_enabled;default:false;comment:是否启用早安问候功能" json:"morning_enabled"`
	MorningCron               string              `gorm:"column:morning_cron;type:varchar(100);default:'';comment:早安问候的定时任务表达式" json:"morning_cron"`
	FriendSyncCron            string              `gorm:"column:friend_sync_cron;type:varchar(100);default:'';comment:好友同步的定时任务表达式" json:"friend_sync_cron"`
	MemoryEnabled             *bool               `gorm:"column:memory_enabled;not null;default:true;comment:是否启用长期记忆功能" json:"memory_enabled"`
	TextEmbeddingModel        *string             `gorm:"column:text_embedding_model;type:varchar(100);default:'';comment:文本嵌入模型名称" json:"text_embedding_model"`
	TextEmbeddingDimension    *int                `gorm:"column:text_embedding_dimension;default:2048;comment:文本嵌入向量维度" json:"text_embedding_dimension"`
	ImageEmbeddingModel       *string             `gorm:"column:image_embedding_model;type:varchar(100);default:'';comment:图片嵌入模型名称" json:"image_embedding_model"`
	ImageEmbeddingBaseURL     *string             `gorm:"column:image_embedding_base_url;type:varchar(255);default:'';comment:图片嵌入API地址(为空时复用ChatBaseURL)" json:"image_embedding_base_url"`
	ImageEmbeddingAPIKey      *string             `gorm:"column:image_embedding_api_key;type:varchar(255);default:'';comment:图片嵌入API密钥(为空时复用ChatAPIKey)" json:"image_embedding_api_key"`
	ImageEmbeddingDimension   *int                `gorm:"column:image_embedding_dimension;default:0;comment:图片嵌入向量维度" json:"image_embedding_dimension"`

	// PanSou 盘搜插件（全局默认，群/好友单项可覆盖）
	PanSouEnabled  *bool   `gorm:"column:pansou_enabled;default:false;comment:启用盘搜插件" json:"pansou_enabled"`
	PanSouCommand  *string `gorm:"column:pansou_command;type:varchar(50);default:'搜索';comment:盘搜触发指令" json:"pansou_command"`
	PanSouAPI      *string `gorm:"column:pansou_api;type:varchar(255);default:'';comment:PanSou 搜索 API 地址" json:"pansou_api"`
	PanSouTypes    *string `gorm:"column:pansou_types;type:varchar(255);default:'';comment:盘搜来源白名单，逗号分隔" json:"pansou_types"`


	// Telegram 转发插件
	TGForwardEnabled *bool   `gorm:"column:tg_forward_enabled;default:false;comment:启用 TG 转发插件" json:"tg_forward_enabled"`
	TGBotToken       *string `gorm:"column:tg_bot_token;type:varchar(255);default:'';comment:Telegram Bot Token" json:"tg_bot_token"`
	TGRelayURL       *string `gorm:"column:tg_relay_url;type:varchar(255);default:'';comment:Telegram API 中转地址，走 CF 时填" json:"tg_relay_url"`
	TGChannels       *string `gorm:"column:tg_channels;type:text;comment:TG 转发规则 JSON" json:"tg_channels"`

	// TG 文件直链插件（全局默认，群/好友单项可覆盖开关与指令）
	TGDirectEnabled  *bool   `gorm:"column:tg_direct_enabled;default:false;comment:启用 TG 文件直链插件" json:"tg_direct_enabled"`
	TGDirectCommand  *string `gorm:"column:tg_direct_command;type:varchar(50);default:'转直链';comment:TG 文件直链触发指令" json:"tg_direct_command"`
	TGDirectAPI      *string `gorm:"column:tg_direct_api;type:varchar(255);default:'';comment:TG 文件直链上传接口地址" json:"tg_direct_api"`
	TGDirectToken    *string `gorm:"column:tg_direct_token;type:varchar(255);default:'';comment:TG 文件直链上传令牌" json:"tg_direct_token"`

	// 群管理插件（全局默认，群单项可覆盖开关）
	GroupManageEnabled *bool `gorm:"column:group_manage_enabled;default:true;comment:启用群管理插件" json:"group_manage_enabled"`

	// 菜单插件（全局默认，群/好友单项可覆盖）
	MenuEnabled *bool   `gorm:"column:menu_enabled;default:true;comment:启用菜单插件" json:"menu_enabled"`
	MenuCommand *string `gorm:"column:menu_command;type:varchar(255);default:'';comment:菜单触发词，逗号分隔" json:"menu_command"`
	MenuText    *string `gorm:"column:menu_text;type:text;comment:菜单文本内容" json:"menu_text"`

	// 短视频解析插件（全局默认，群/好友单项可覆盖接口地址）
	DouyinParseAPI *string `gorm:"column:douyin_parse_api;type:varchar(255);default:'';comment:抖音解析接口地址(CF Worker)" json:"douyin_parse_api"`
	SphParseAPI    *string `gorm:"column:sph_parse_api;type:varchar(255);default:'';comment:视频号解析接口地址(CF Worker)" json:"sph_parse_api"`

	// 聊天记录导出插件（全局默认，群/好友单项可覆盖开关）
	ChatExportEnabled *bool `gorm:"column:chat_export_enabled;default:true;comment:启用聊天记录导出插件" json:"chat_export_enabled"`

	// 媒体体积上限（MB），影响视频发送、OSS 转存等路径
	MediaMaxSizeMB *int `gorm:"column:media_max_size_mb;default:200;comment:媒体文件体积上限(MB)" json:"media_max_size_mb"`
}

// TableName 设置表名
func (GlobalSettings) TableName() string {
	return "global_settings"
}
