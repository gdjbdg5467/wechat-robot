package dto

type GetFriendSettingsRequest struct {
	ID        int64  `form:"id" json:"id"  binding:"required"`
	ContactID string `form:"contact_id" json:"contact_id"  binding:"required"`
}

type GetFriendSettingsResponse struct {
	ID                    int64          `form:"id" json:"id"`
	ChatAIEnabled         bool           `form:"chat_ai_enabled" json:"chat_ai_enabled"`
	ChatBaseURL           string         `form:"chat_base_url" json:"chat_base_url"`
	ChatAPIKey            string         `form:"chat_api_key" json:"chat_api_key"`
	ChatModel             string         `form:"chat_model" json:"chat_model"`
	ImageRecognitionModel string         `form:"image_recognition_model" json:"image_recognition_model"`
	ChatPrompt            string         `form:"chat_prompt" json:"chat_prompt"`
	MaxCompletionTokens   int            `form:"max_completion_tokens" json:"max_completion_tokens"`
	ImageAIEnabled        bool           `form:"image_ai_enabled" json:"image_ai_enabled"`
	ImageAISettings       map[string]any `form:"image_ai_settings" json:"image_ai_settings"`
	TTSEnabled            bool           `form:"tts_enabled" json:"tts_enabled"`
	TTSModel              string         `form:"tts_model" json:"tts_model"`
	TTSSettings           map[string]any `form:"tts_settings" json:"tts_settings"`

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

type SaveFriendSettingsRequest struct {
	ID                    int64          `form:"id" json:"id"  binding:"required"`
	ConfigID              int64          `form:"config_id" json:"config_id"`
	WeChatID              string         `form:"wechat_id" json:"wechat_id"  binding:"required"`
	ChatAIEnabled         bool           `form:"chat_ai_enabled" json:"chat_ai_enabled"`
	ChatBaseURL           string         `form:"chat_base_url" json:"chat_base_url"`
	ChatAPIKey            string         `form:"chat_api_key" json:"chat_api_key"`
	ChatModel             string         `form:"chat_model" json:"chat_model"`
	ImageRecognitionModel string         `form:"image_recognition_model" json:"image_recognition_model"`
	ChatPrompt            string         `form:"chat_prompt" json:"chat_prompt"`
	MaxCompletionTokens   int            `form:"max_completion_tokens" json:"max_completion_tokens"`
	ImageAIEnabled        bool           `form:"image_ai_enabled" json:"image_ai_enabled"`
	ImageAISettings       map[string]any `form:"image_ai_settings" json:"image_ai_settings"`
	TTSEnabled            bool           `form:"tts_enabled" json:"tts_enabled"`
	TTSModel              string         `form:"tts_model" json:"tts_model"`
	TTSSettings           map[string]any `form:"tts_settings" json:"tts_settings"`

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
