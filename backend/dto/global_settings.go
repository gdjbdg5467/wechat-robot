package dto

type GetGlobalSettingsRequest struct {
	ID int64 `form:"id" json:"id"  binding:"required"`
}

type GetGlobalSettingsResponse struct {
	ID                        int64          `form:"id" json:"id"`
	ChatAIEnabled             bool           `form:"chat_ai_enabled" json:"chat_ai_enabled"`
	ChatAITrigger             string         `form:"chat_ai_trigger" json:"chat_ai_trigger"`
	ChatBaseURL               string         `form:"chat_base_url" json:"chat_base_url"`
	ChatAPIKey                string         `form:"chat_api_key" json:"chat_api_key"`
	ChatModel                 string         `form:"chat_model" json:"chat_model"`
	ImageRecognitionModel     string         `form:"image_recognition_model" json:"image_recognition_model"`
	ChatPrompt                string         `form:"chat_prompt" json:"chat_prompt"`
	MaxCompletionTokens       int            `form:"max_completion_tokens" json:"max_completion_tokens"`
	ImageAIEnabled            bool           `form:"image_ai_enabled" json:"image_ai_enabled"`
	ImageAISettings           map[string]any `form:"image_ai_settings" json:"image_ai_settings"`
	TTSEnabled                bool           `form:"tts_enabled" json:"tts_enabled"`
	TTSModel                  string         `form:"tts_model" json:"tts_model"`
	TTSSettings               map[string]any `form:"tts_settings" json:"tts_settings"`
	WelcomeEnabled            bool           `form:"welcome_enabled" json:"welcome_enabled"`
	WelcomeType               string         `form:"welcome_type" json:"welcome_type"`
	WelcomeText               string         `form:"welcome_text" json:"welcome_text"`
	WelcomeEmojiMD5           string         `form:"welcome_emoji_md5" json:"welcome_emoji_md5"`
	WelcomeEmojiLen           int64          `form:"welcome_emoji_len" json:"welcome_emoji_len"`
	WelcomeImageURL           string         `form:"welcome_image_url" json:"welcome_image_url"`
	WelcomeURL                string         `form:"welcome_url" json:"welcome_url"`
	PatEnabled                bool           `form:"pat_enabled" json:"pat_enabled"`
	PatType                   string         `form:"pat_type" json:"pat_type"`
	PatText                   string         `form:"pat_text" json:"pat_text"`
	PatVoiceTimbre            string         `form:"pat_voice_timbre" json:"pat_voice_timbre"`
	LeaveChatRoomAlertEnabled bool           `form:"leave_chat_room_alert_enabled" json:"leave_chat_room_alert_enabled"`
	LeaveChatRoomAlertText    string         `form:"leave_chat_room_alert_text" json:"leave_chat_room_alert_text"`
	ChatRoomRankingEnabled    bool           `form:"chat_room_ranking_enabled" json:"chat_room_ranking_enabled"`
	ChatRoomRankingDailyCron  string         `form:"chat_room_ranking_daily_cron" json:"chat_room_ranking_daily_cron"`
	ChatRoomRankingWeeklyCron string         `form:"chat_room_ranking_weekly_cron" json:"chat_room_ranking_weekly_cron"`
	ChatRoomRankingMonthCron  string         `form:"chat_room_ranking_month_cron" json:"chat_room_ranking_month_cron"`
	ChatRoomSummaryEnabled    bool           `form:"chat_room_summary_enabled" json:"chat_room_summary_enabled"`
	ChatRoomSummaryModel      string         `form:"chat_room_summary_model" json:"chat_room_summary_model"`
	ChatRoomSummaryMode       string         `form:"chat_room_summary_mode" json:"chat_room_summary_mode"`
	ChatRoomSummaryCron       string         `form:"chat_room_summary_cron" json:"chat_room_summary_cron"`
	NewsEnabled               bool           `form:"news_enabled" json:"news_enabled"`
	NewsType                  string         `form:"news_type" json:"news_type"`
	NewsCron                  string         `form:"news_cron" json:"news_cron"`
	MorningEnabled            bool           `form:"morning_enabled" json:"morning_enabled"`
	MorningCron               string         `form:"morning_cron" json:"morning_cron"`
	FriendSyncCron            string         `form:"friend_sync_cron" json:"friend_sync_cron"`
	MemoryEnabled             bool           `form:"memory_enabled" json:"memory_enabled"`
	TextEmbeddingDimension    int            `form:"text_embedding_dimension" json:"text_embedding_dimension"`
	TextEmbeddingModel        string         `form:"text_embedding_model" json:"text_embedding_model"`
	ImageEmbeddingModel       string         `form:"image_embedding_model" json:"image_embedding_model"`
	ImageEmbeddingBaseURL     string         `form:"image_embedding_base_url" json:"image_embedding_base_url"`
	ImageEmbeddingAPIKey      string         `form:"image_embedding_api_key" json:"image_embedding_api_key"`
	ImageEmbeddingDimension   int            `form:"image_embedding_dimension" json:"image_embedding_dimension"`

	// PanSou 盘搜插件（全局默认）
	PanSouEnabled *bool   `form:"pansou_enabled" json:"pansou_enabled"`
	PanSouCommand *string `form:"pansou_command" json:"pansou_command"`
	PanSouAPI     *string `form:"pansou_api" json:"pansou_api"`
	PanSouTypes   *string `form:"pansou_types" json:"pansou_types"`


	// Telegram 转发插件（仅全局）
	TGForwardEnabled *bool   `form:"tg_forward_enabled" json:"tg_forward_enabled"`
	TGBotToken       *string `form:"tg_bot_token" json:"tg_bot_token"`
	TGRelayURL       *string `form:"tg_relay_url" json:"tg_relay_url"`
	TGChannels       *string `form:"tg_channels" json:"tg_channels"`

	// TG 文件直链插件（全局默认）
	TGDirectEnabled *bool   `form:"tg_direct_enabled" json:"tg_direct_enabled"`
	TGDirectCommand *string `form:"tg_direct_command" json:"tg_direct_command"`
	TGDirectAPI     *string `form:"tg_direct_api" json:"tg_direct_api"`
	TGDirectToken   *string `form:"tg_direct_token" json:"tg_direct_token"`

	// 群管理插件（全局默认）
	GroupManageEnabled *bool `form:"group_manage_enabled" json:"group_manage_enabled"`

	// 菜单插件（全局默认）
	MenuEnabled *bool   `form:"menu_enabled" json:"menu_enabled"`
	MenuCommand *string `form:"menu_command" json:"menu_command"`
	MenuText    *string `form:"menu_text" json:"menu_text"`

	// 短视频解析插件（接口地址）
	DouyinParseAPI *string `form:"douyin_parse_api" json:"douyin_parse_api"`
	SphParseAPI    *string `form:"sph_parse_api" json:"sph_parse_api"`

	// 聊天记录导出插件
	ChatExportEnabled *bool `form:"chat_export_enabled" json:"chat_export_enabled"`

	// 媒体体积上限（MB）
	MediaMaxSizeMB *int `form:"media_max_size_mb" json:"media_max_size_mb"`
}

type SaveGlobalSettingsRequest struct {
	ID                        int64          `form:"id" json:"id"  binding:"required"`
	ChatAIEnabled             bool           `form:"chat_ai_enabled" json:"chat_ai_enabled"`
	ChatAITrigger             string         `form:"chat_ai_trigger" json:"chat_ai_trigger"`
	ChatBaseURL               string         `form:"chat_base_url" json:"chat_base_url"`
	ChatAPIKey                string         `form:"chat_api_key" json:"chat_api_key"`
	ChatModel                 string         `form:"chat_model" json:"chat_model"`
	ImageRecognitionModel     string         `form:"image_recognition_model" json:"image_recognition_model"`
	ChatPrompt                string         `form:"chat_prompt" json:"chat_prompt"`
	MaxCompletionTokens       int            `form:"max_completion_tokens" json:"max_completion_tokens"`
	ImageAIEnabled            bool           `form:"image_ai_enabled" json:"image_ai_enabled"`
	ImageAISettings           map[string]any `form:"image_ai_settings" json:"image_ai_settings"`
	TTSEnabled                bool           `form:"tts_enabled" json:"tts_enabled"`
	TTSModel                  string         `form:"tts_model" json:"tts_model"`
	TTSSettings               map[string]any `form:"tts_settings" json:"tts_settings"`
	WelcomeEnabled            bool           `form:"welcome_enabled" json:"welcome_enabled"`
	WelcomeType               string         `form:"welcome_type" json:"welcome_type"`
	WelcomeText               string         `form:"welcome_text" json:"welcome_text"`
	WelcomeEmojiMD5           string         `form:"welcome_emoji_md5" json:"welcome_emoji_md5"`
	WelcomeEmojiLen           int64          `form:"welcome_emoji_len" json:"welcome_emoji_len"`
	WelcomeImageURL           string         `form:"welcome_image_url" json:"welcome_image_url"`
	WelcomeURL                string         `form:"welcome_url" json:"welcome_url"`
	PatEnabled                bool           `form:"pat_enabled" json:"pat_enabled"`
	PatType                   string         `form:"pat_type" json:"pat_type"`
	PatText                   string         `form:"pat_text" json:"pat_text"`
	PatVoiceTimbre            string         `form:"pat_voice_timbre" json:"pat_voice_timbre"`
	LeaveChatRoomAlertEnabled bool           `form:"leave_chat_room_alert_enabled" json:"leave_chat_room_alert_enabled"`
	LeaveChatRoomAlertText    string         `form:"leave_chat_room_alert_text" json:"leave_chat_room_alert_text"`
	ChatRoomRankingEnabled    bool           `form:"chat_room_ranking_enabled" json:"chat_room_ranking_enabled"`
	ChatRoomRankingDailyCron  string         `form:"chat_room_ranking_daily_cron" json:"chat_room_ranking_daily_cron"`
	ChatRoomRankingWeeklyCron string         `form:"chat_room_ranking_weekly_cron" json:"chat_room_ranking_weekly_cron"`
	ChatRoomRankingMonthCron  string         `form:"chat_room_ranking_month_cron" json:"chat_room_ranking_month_cron"`
	ChatRoomSummaryEnabled    bool           `form:"chat_room_summary_enabled" json:"chat_room_summary_enabled"`
	ChatRoomSummaryModel      string         `form:"chat_room_summary_model" json:"chat_room_summary_model"`
	ChatRoomSummaryMode       string         `form:"chat_room_summary_mode" json:"chat_room_summary_mode"`
	ChatRoomSummaryCron       string         `form:"chat_room_summary_cron" json:"chat_room_summary_cron"`
	NewsEnabled               bool           `form:"news_enabled" json:"news_enabled"`
	NewsType                  string         `form:"news_type" json:"news_type"`
	NewsCron                  string         `form:"news_cron" json:"news_cron"`
	MorningEnabled            bool           `form:"morning_enabled" json:"morning_enabled"`
	MorningCron               string         `form:"morning_cron" json:"morning_cron"`
	FriendSyncCron            string         `form:"friend_sync_cron" json:"friend_sync_cron"`
	MemoryEnabled             bool           `form:"memory_enabled" json:"memory_enabled"`
	TextEmbeddingModel        string         `form:"text_embedding_model" json:"text_embedding_model"`
	TextEmbeddingDimension    int            `form:"text_embedding_dimension" json:"text_embedding_dimension"`
	ImageEmbeddingModel       string         `form:"image_embedding_model" json:"image_embedding_model"`
	ImageEmbeddingBaseURL     string         `form:"image_embedding_base_url" json:"image_embedding_base_url"`
	ImageEmbeddingAPIKey      string         `form:"image_embedding_api_key" json:"image_embedding_api_key"`
	ImageEmbeddingDimension   int            `form:"image_embedding_dimension" json:"image_embedding_dimension"`

	// PanSou 盘搜插件（全局默认）
	PanSouEnabled *bool   `form:"pansou_enabled" json:"pansou_enabled"`
	PanSouCommand *string `form:"pansou_command" json:"pansou_command"`
	PanSouAPI     *string `form:"pansou_api" json:"pansou_api"`
	PanSouTypes   *string `form:"pansou_types" json:"pansou_types"`


	// Telegram 转发插件（仅全局）
	TGForwardEnabled *bool   `form:"tg_forward_enabled" json:"tg_forward_enabled"`
	TGBotToken       *string `form:"tg_bot_token" json:"tg_bot_token"`
	TGRelayURL       *string `form:"tg_relay_url" json:"tg_relay_url"`
	TGChannels       *string `form:"tg_channels" json:"tg_channels"`

	// TG 文件直链插件（全局默认）
	TGDirectEnabled *bool   `form:"tg_direct_enabled" json:"tg_direct_enabled"`
	TGDirectCommand *string `form:"tg_direct_command" json:"tg_direct_command"`
	TGDirectAPI     *string `form:"tg_direct_api" json:"tg_direct_api"`
	TGDirectToken   *string `form:"tg_direct_token" json:"tg_direct_token"`

	// 群管理插件（全局默认）
	GroupManageEnabled *bool `form:"group_manage_enabled" json:"group_manage_enabled"`

	// 菜单插件（全局默认）
	MenuEnabled *bool   `form:"menu_enabled" json:"menu_enabled"`
	MenuCommand *string `form:"menu_command" json:"menu_command"`
	MenuText    *string `form:"menu_text" json:"menu_text"`

	// 短视频解析插件（接口地址）
	DouyinParseAPI *string `form:"douyin_parse_api" json:"douyin_parse_api"`
	SphParseAPI    *string `form:"sph_parse_api" json:"sph_parse_api"`

	// 聊天记录导出插件
	ChatExportEnabled *bool `form:"chat_export_enabled" json:"chat_export_enabled"`

	// 媒体体积上限（MB）
	MediaMaxSizeMB *int `form:"media_max_size_mb" json:"media_max_size_mb"`
}
