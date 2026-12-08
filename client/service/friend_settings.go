package service

import (
	"context"
	"strings"
	"wechat-robot-client/interface/settings"
	"wechat-robot-client/model"
	"wechat-robot-client/repository"
	"wechat-robot-client/utils"
	"wechat-robot-client/vars"
)

type FriendSettingsService struct {
	ctx            context.Context
	Message        *model.Message
	gsRepo         *repository.GlobalSettings
	fsRepo         *repository.FriendSettings
	contactRepo    *repository.Contact
	globalSettings *model.GlobalSettings
	friendSettings *model.FriendSettings
	sender         *model.Contact
}

var _ settings.Settings = (*FriendSettingsService)(nil)

func NewFriendSettingsService(ctx context.Context) *FriendSettingsService {
	return &FriendSettingsService{
		ctx:         ctx,
		gsRepo:      repository.NewGlobalSettingsRepo(ctx, vars.DB),
		fsRepo:      repository.NewFriendSettingsRepo(ctx, vars.DB),
		contactRepo: repository.NewContactRepo(ctx, vars.DB),
	}
}

func (s *FriendSettingsService) InitByMessage(message *model.Message) error {
	s.Message = message
	globalSettings, err := s.gsRepo.GetGlobalSettings()
	if err != nil {
		return err
	}
	s.globalSettings = globalSettings
	friendSettings, err := s.fsRepo.GetFriendSettings(message.FromWxID)
	if err != nil {
		return err
	}
	s.friendSettings = friendSettings
	contact, err := s.contactRepo.GetContact(message.FromWxID)
	if err != nil {
		return err
	}
	s.sender = contact
	return nil
}

func (s *FriendSettingsService) GetAIConfig() settings.AIConfig {
	aiConfig := settings.AIConfig{}
	if s.globalSettings != nil {
		if s.globalSettings.ChatBaseURL != "" {
			aiConfig.BaseURL = s.globalSettings.ChatBaseURL
		}
		if s.globalSettings.ChatAPIKey != "" {
			aiConfig.APIKey = s.globalSettings.ChatAPIKey
		}
		if s.globalSettings.ChatModel != "" {
			aiConfig.Model = s.globalSettings.ChatModel
		}
		if s.globalSettings.ImageRecognitionModel != "" {
			aiConfig.ImageRecognitionModel = s.globalSettings.ImageRecognitionModel
		}
		if s.globalSettings.ChatPrompt != "" {
			aiConfig.Prompt = s.globalSettings.ChatPrompt
		}
		if s.globalSettings.MaxCompletionTokens != nil {
			aiConfig.MaxCompletionTokens = *s.globalSettings.MaxCompletionTokens
		}
		if s.globalSettings.ImageAISettings != nil {
			aiConfig.ImageAISettings = s.globalSettings.ImageAISettings
		}
		if s.globalSettings.TTSModel != nil && *s.globalSettings.TTSModel != "" {
			aiConfig.TTSModel = *s.globalSettings.TTSModel
		}
		if s.globalSettings.TTSSettings != nil {
			aiConfig.TTSSettings = s.globalSettings.TTSSettings
		}
	}
	if s.friendSettings != nil {
		if s.friendSettings.ChatBaseURL != nil && *s.friendSettings.ChatBaseURL != "" {
			aiConfig.BaseURL = *s.friendSettings.ChatBaseURL
		}
		if s.friendSettings.ChatAPIKey != nil && *s.friendSettings.ChatAPIKey != "" {
			aiConfig.APIKey = *s.friendSettings.ChatAPIKey
		}
		if s.friendSettings.ChatModel != nil && *s.friendSettings.ChatModel != "" {
			aiConfig.Model = *s.friendSettings.ChatModel
		}
		if s.friendSettings.ImageRecognitionModel != nil && *s.friendSettings.ImageRecognitionModel != "" {
			aiConfig.ImageRecognitionModel = *s.friendSettings.ImageRecognitionModel
		}
		if s.friendSettings.ChatPrompt != nil && *s.friendSettings.ChatPrompt != "" {
			aiConfig.Prompt = *s.friendSettings.ChatPrompt
		}
		if s.friendSettings.MaxCompletionTokens != nil {
			aiConfig.MaxCompletionTokens = *s.friendSettings.MaxCompletionTokens
		}
		if s.friendSettings.ImageAISettings != nil {
			aiConfig.ImageAISettings = s.friendSettings.ImageAISettings
		}
		if s.friendSettings.TTSModel != nil && *s.friendSettings.TTSModel != "" {
			aiConfig.TTSModel = *s.friendSettings.TTSModel
		}
		if s.friendSettings.TTSSettings != nil {
			aiConfig.TTSSettings = s.friendSettings.TTSSettings
		}
	}
	aiConfig.BaseURL = utils.NormalizeAIBaseURL(aiConfig.BaseURL)
	return aiConfig
}

func (s *FriendSettingsService) GetPatConfig() settings.PatConfig {
	return settings.PatConfig{}
}

func (s *FriendSettingsService) IsAIChatEnabled() bool {
	if s.friendSettings != nil && s.friendSettings.ChatAIEnabled != nil {
		return *s.friendSettings.ChatAIEnabled
	}
	// 公众号默认不开启 AI 聊天
	if s.sender == nil {
		if gh, ok := vars.OfficialAccount[s.Message.FromWxID]; ok && gh {
			return false
		}
		if strings.HasPrefix(s.Message.FromWxID, "gh_") {
			return false
		}
	}
	if s.sender != nil && s.sender.Type == model.ContactTypeOfficialAccount {
		return false
	}
	if s.globalSettings != nil && s.globalSettings.ChatAIEnabled != nil {
		return *s.globalSettings.ChatAIEnabled
	}
	return false
}

func (s *FriendSettingsService) IsAIDrawingEnabled() bool {
	if s.friendSettings != nil && s.friendSettings.ImageAIEnabled != nil {
		return *s.friendSettings.ImageAIEnabled
	}
	if s.globalSettings != nil && s.globalSettings.ImageAIEnabled != nil {
		return *s.globalSettings.ImageAIEnabled
	}
	return false
}

func (s *FriendSettingsService) IsTTSEnabled() bool {
	if s.friendSettings != nil && s.friendSettings.TTSEnabled != nil {
		return *s.friendSettings.TTSEnabled
	}
	if s.globalSettings != nil && s.globalSettings.TTSEnabled != nil {
		return *s.globalSettings.TTSEnabled
	}
	return false
}

func (s *FriendSettingsService) IsShortVideoParsingEnabled() bool {
	return true
}

func (s *FriendSettingsService) IsAITrigger() bool {
	return s.IsAIChatEnabled()
}

func (s *FriendSettingsService) GetAITriggerWord() string {
	return ""
}

func (s *FriendSettingsService) GetFriendSettings(contactID string) (*model.FriendSettings, error) {
	return s.fsRepo.GetFriendSettings(contactID)
}

func (s *FriendSettingsService) SaveFriendSettings(data *model.FriendSettings) error {
	if data.ID == 0 {
		return s.fsRepo.Create(data)
	}
	return s.fsRepo.Update(data)
}

// GetPanSouConfig 盘搜配置：好友单项 → 全局 → 默认值 回退。
func (s *FriendSettingsService) GetPanSouConfig() settings.PanSouConfig {
	cfg := settings.PanSouConfig{}
	if s.globalSettings != nil {
		if s.globalSettings.PanSouAPI != nil {
			cfg.API = strings.TrimSpace(*s.globalSettings.PanSouAPI)
		}
		if s.globalSettings.PanSouTypes != nil {
			cfg.Types = strings.TrimSpace(*s.globalSettings.PanSouTypes)
		}
		if s.globalSettings.PanSouCommand != nil && strings.TrimSpace(*s.globalSettings.PanSouCommand) != "" {
			cfg.Command = strings.TrimSpace(*s.globalSettings.PanSouCommand)
		}
		if s.globalSettings.PanSouEnabled != nil {
			cfg.Enabled = *s.globalSettings.PanSouEnabled
		}
	}
	if s.friendSettings != nil {
		if s.friendSettings.PanSouEnabled != nil {
			cfg.Enabled = *s.friendSettings.PanSouEnabled
		}
		if s.friendSettings.PanSouCommand != nil && strings.TrimSpace(*s.friendSettings.PanSouCommand) != "" {
			cfg.Command = strings.TrimSpace(*s.friendSettings.PanSouCommand)
		}
		if s.friendSettings.PanSouAPI != nil && strings.TrimSpace(*s.friendSettings.PanSouAPI) != "" {
			cfg.API = strings.TrimSpace(*s.friendSettings.PanSouAPI)
		}
		if s.friendSettings.PanSouTypes != nil && strings.TrimSpace(*s.friendSettings.PanSouTypes) != "" {
			cfg.Types = strings.TrimSpace(*s.friendSettings.PanSouTypes)
		}
	}
	if cfg.Command == "" {
		cfg.Command = "搜索"
	}
	return cfg
}


// GetTGDirectConfig TG 文件直链配置：好友单项 → 全局 → 默认值 回退。
func (s *FriendSettingsService) GetTGDirectConfig() settings.TGDirectConfig {
	cfg := settings.TGDirectConfig{}
	if s.globalSettings != nil {
		if s.globalSettings.TGDirectAPI != nil {
			cfg.API = strings.TrimSpace(*s.globalSettings.TGDirectAPI)
		}
		if s.globalSettings.TGDirectToken != nil {
			cfg.Token = strings.TrimSpace(*s.globalSettings.TGDirectToken)
		}
		if s.globalSettings.TGDirectCommand != nil && strings.TrimSpace(*s.globalSettings.TGDirectCommand) != "" {
			cfg.Command = strings.TrimSpace(*s.globalSettings.TGDirectCommand)
		} else {
			cfg.Command = defaultTGDirectCmd
		}
		if s.globalSettings.TGDirectEnabled != nil {
			cfg.Enabled = *s.globalSettings.TGDirectEnabled
		}
	}
	if s.friendSettings != nil {
		if s.friendSettings.TGDirectEnabled != nil {
			cfg.Enabled = *s.friendSettings.TGDirectEnabled
		}
		if s.friendSettings.TGDirectCommand != nil && strings.TrimSpace(*s.friendSettings.TGDirectCommand) != "" {
			cfg.Command = strings.TrimSpace(*s.friendSettings.TGDirectCommand)
		}
	}
	if cfg.Command == "" {
		cfg.Command = defaultTGDirectCmd
	}
	return cfg
}

// GetGroupManageConfig 群管理插件配置：好友单项 → 全局 → 默认值 回退。
// 群管理仅群聊生效，好友侧保留接口以满足 Settings 接口。
func (s *FriendSettingsService) GetGroupManageConfig() settings.GroupManageConfig {
	cfg := settings.GroupManageConfig{Enabled: true}
	if s.globalSettings != nil && s.globalSettings.GroupManageEnabled != nil {
		cfg.Enabled = *s.globalSettings.GroupManageEnabled
	}
	if s.friendSettings != nil && s.friendSettings.GroupManageEnabled != nil {
		cfg.Enabled = *s.friendSettings.GroupManageEnabled
	}
	return cfg
}

// GetMenuConfig 菜单插件配置：好友单项 → 全局 → 默认值 回退。
func (s *FriendSettingsService) GetMenuConfig() settings.MenuConfig {
	cfg := settings.MenuConfig{Enabled: true}
	if s.globalSettings != nil {
		if s.globalSettings.MenuEnabled != nil {
			cfg.Enabled = *s.globalSettings.MenuEnabled
		}
		if s.globalSettings.MenuCommand != nil {
			cfg.Command = strings.TrimSpace(*s.globalSettings.MenuCommand)
		}
		if s.globalSettings.MenuText != nil {
			cfg.Text = *s.globalSettings.MenuText
		}
	}
	if s.friendSettings != nil {
		if s.friendSettings.MenuEnabled != nil {
			cfg.Enabled = *s.friendSettings.MenuEnabled
		}
		if s.friendSettings.MenuCommand != nil && strings.TrimSpace(*s.friendSettings.MenuCommand) != "" {
			cfg.Command = strings.TrimSpace(*s.friendSettings.MenuCommand)
		}
		if s.friendSettings.MenuText != nil && strings.TrimSpace(*s.friendSettings.MenuText) != "" {
			cfg.Text = *s.friendSettings.MenuText
		}
	}
	return cfg
}

// GetVideoParseConfig 短视频解析配置：好友单项 → 全局 → 默认值 回退。
func (s *FriendSettingsService) GetVideoParseConfig() settings.VideoParseConfig {
	cfg := settings.VideoParseConfig{}
	if s.globalSettings != nil {
		if s.globalSettings.DouyinParseAPI != nil {
			cfg.DouyinAPI = strings.TrimSpace(*s.globalSettings.DouyinParseAPI)
		}
		if s.globalSettings.SphParseAPI != nil {
			cfg.SphAPI = strings.TrimSpace(*s.globalSettings.SphParseAPI)
		}
	}
	if s.friendSettings != nil {
		if s.friendSettings.DouyinParseAPI != nil && strings.TrimSpace(*s.friendSettings.DouyinParseAPI) != "" {
			cfg.DouyinAPI = strings.TrimSpace(*s.friendSettings.DouyinParseAPI)
		}
		if s.friendSettings.SphParseAPI != nil && strings.TrimSpace(*s.friendSettings.SphParseAPI) != "" {
			cfg.SphAPI = strings.TrimSpace(*s.friendSettings.SphParseAPI)
		}
	}
	return cfg
}

// GetChatExportConfig 聊天记录导出插件配置：好友单项 → 全局 → 默认值 回退。
func (s *FriendSettingsService) GetChatExportConfig() settings.ChatExportConfig {
	cfg := settings.ChatExportConfig{Enabled: true}
	if s.globalSettings != nil && s.globalSettings.ChatExportEnabled != nil {
		cfg.Enabled = *s.globalSettings.ChatExportEnabled
	}
	if s.friendSettings != nil && s.friendSettings.ChatExportEnabled != nil {
		cfg.Enabled = *s.friendSettings.ChatExportEnabled
	}
	return cfg
}
