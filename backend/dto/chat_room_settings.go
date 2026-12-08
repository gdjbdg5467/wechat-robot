package dto

type GetChatRoomSettingsRequest struct {
	ID         int64  `form:"id" json:"id"  binding:"required"`
	ChatRoomID string `form:"chat_room_id" json:"chat_room_id"  binding:"required"`
}

type GetChatRoomSettingsResponse struct {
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
	ShortVideoParsingEnabled  bool           `form:"short_video_parsing_enabled" json:"short_video_parsing_enabled"`
	WxhbNotifyEnabled         bool           `form:"wxhb_notify_enabled" json:"wxhb_notify_enabled"`
	WxhbNotifyMemberList      string         `form:"wxhb_notify_member_list" json:"wxhb_notify_member_list"`
	PodcastEnabled            bool           `form:"podcast_enabled" json:"podcast_enabled"`
	PodcastConfig             map[string]any `form:"podcast_config" json:"podcast_config"`
	PatEnabled                bool           `form:"pat_enabled" json:"pat_enabled"`
	PatType                   string         `form:"pat_type" json:"pat_type"`
	PatText                   string         `form:"pat_text" json:"pat_text"`
	PatVoiceTimbre            string         `form:"pat_voice_timbre" json:"pat_voice_timbre"`
	LeaveChatRoomAlertEnabled bool           `form:"leave_chat_room_alert_enabled" json:"leave_chat_room_alert_enabled"`
	LeaveChatRoomAlertText    string         `form:"leave_chat_room_alert_text" json:"leave_chat_room_alert_text"`
	ChatRoomRankingEnabled    bool           `form:"chat_room_ranking_enabled" json:"chat_room_ranking_enabled"`
	ChatRoomSummaryEnabled    bool           `form:"chat_room_summary_enabled" json:"chat_room_summary_enabled"`
	ChatRoomSummaryModel      string         `form:"chat_room_summary_model" json:"chat_room_summary_model"`
	ChatRoomSummaryMode       string         `form:"chat_room_summary_mode" json:"chat_room_summary_mode"`
	NewsEnabled               bool           `form:"news_enabled" json:"news_enabled"`
	NewsType                  string         `form:"news_type" json:"news_type"`
	MorningEnabled            bool           `form:"morning_enabled" json:"morning_enabled"`
	KnowledgeCategories       []string       `form:"knowledge_categories" json:"knowledge_categories"`
	MemoryExtractionBlacklist []string       `form:"memory_extraction_blacklist" json:"memory_extraction_blacklist"`

	// PanSou 盘搜插件（单项覆盖全局）
	PanSouEnabled *bool   `form:"pansou_enabled" json:"pansou_enabled"`
	PanSouCommand *string `form:"pansou_command" json:"pansou_command"`
	PanSouAPI     *string `form:"pansou_api" json:"pansou_api"`
	PanSouTypes   *string `form:"pansou_types" json:"pansou_types"`


	// TG 文件直链插件（单项覆盖全局，API/令牌走全局）
	TGDirectEnabled *bool   `form:"tg_direct_enabled" json:"tg_direct_enabled"`
	TGDirectCommand *string `form:"tg_direct_command" json:"tg_direct_command"`

	// 群管理插件（单项覆盖全局）
	GroupManageEnabled *bool `form:"group_manage_enabled" json:"group_manage_enabled"`

	// 菜单插件（单项覆盖全局）
	MenuEnabled *bool   `form:"menu_enabled" json:"menu_enabled"`
	MenuCommand *string `form:"menu_command" json:"menu_command"`
	MenuText    *string `form:"menu_text" json:"menu_text"`

	// 短视频解析插件（接口地址）
	DouyinParseAPI *string `form:"douyin_parse_api" json:"douyin_parse_api"`
	SphParseAPI    *string `form:"sph_parse_api" json:"sph_parse_api"`

	// 聊天记录导出插件
	ChatExportEnabled *bool `form:"chat_export_enabled" json:"chat_export_enabled"`
}

type SaveChatRoomSettingsRequest struct {
	ID                        int64          `form:"id" json:"id"  binding:"required"`
	ConfigID                  int64          `form:"config_id" json:"config_id"`
	ChatRoomID                string         `form:"chat_room_id" json:"chat_room_id"`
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
	ShortVideoParsingEnabled  bool           `form:"short_video_parsing_enabled" json:"short_video_parsing_enabled"`
	WxhbNotifyEnabled         bool           `form:"wxhb_notify_enabled" json:"wxhb_notify_enabled"`
	WxhbNotifyMemberList      string         `form:"wxhb_notify_member_list" json:"wxhb_notify_member_list"`
	PodcastEnabled            bool           `form:"podcast_enabled" json:"podcast_enabled"`
	PodcastConfig             map[string]any `form:"podcast_config" json:"podcast_config"`
	PatEnabled                bool           `form:"pat_enabled" json:"pat_enabled"`
	PatType                   string         `form:"pat_type" json:"pat_type"`
	PatText                   string         `form:"pat_text" json:"pat_text"`
	PatVoiceTimbre            string         `form:"pat_voice_timbre" json:"pat_voice_timbre"`
	LeaveChatRoomAlertEnabled bool           `form:"leave_chat_room_alert_enabled" json:"leave_chat_room_alert_enabled"`
	LeaveChatRoomAlertText    string         `form:"leave_chat_room_alert_text" json:"leave_chat_room_alert_text"`
	ChatRoomRankingEnabled    bool           `form:"chat_room_ranking_enabled" json:"chat_room_ranking_enabled"`
	ChatRoomSummaryEnabled    bool           `form:"chat_room_summary_enabled" json:"chat_room_summary_enabled"`
	ChatRoomSummaryModel      string         `form:"chat_room_summary_model" json:"chat_room_summary_model"`
	ChatRoomSummaryMode       string         `form:"chat_room_summary_mode" json:"chat_room_summary_mode"`
	NewsEnabled               bool           `form:"news_enabled" json:"news_enabled"`
	NewsType                  string         `form:"news_type" json:"news_type"`
	MorningEnabled            bool           `form:"morning_enabled" json:"morning_enabled"`
	KnowledgeCategories       []string       `form:"knowledge_categories" json:"knowledge_categories"`
	MemoryExtractionBlacklist []string       `form:"memory_extraction_blacklist" json:"memory_extraction_blacklist"`

	// PanSou 盘搜插件（单项覆盖全局）
	PanSouEnabled *bool   `form:"pansou_enabled" json:"pansou_enabled"`
	PanSouCommand *string `form:"pansou_command" json:"pansou_command"`
	PanSouAPI     *string `form:"pansou_api" json:"pansou_api"`
	PanSouTypes   *string `form:"pansou_types" json:"pansou_types"`


	// TG 文件直链插件（单项覆盖全局，API/令牌走全局）
	TGDirectEnabled *bool   `form:"tg_direct_enabled" json:"tg_direct_enabled"`
	TGDirectCommand *string `form:"tg_direct_command" json:"tg_direct_command"`

	// 群管理插件（单项覆盖全局）
	GroupManageEnabled *bool `form:"group_manage_enabled" json:"group_manage_enabled"`

	// 菜单插件（单项覆盖全局）
	MenuEnabled *bool   `form:"menu_enabled" json:"menu_enabled"`
	MenuCommand *string `form:"menu_command" json:"menu_command"`
	MenuText    *string `form:"menu_text" json:"menu_text"`

	// 短视频解析插件（接口地址）
	DouyinParseAPI *string `form:"douyin_parse_api" json:"douyin_parse_api"`
	SphParseAPI    *string `form:"sph_parse_api" json:"sph_parse_api"`

	// 聊天记录导出插件
	ChatExportEnabled *bool `form:"chat_export_enabled" json:"chat_export_enabled"`
}
