package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"wechat-robot-client/model"
	"wechat-robot-client/vars"
)

const telegramBaseURL = "https://api.telegram.org"

type tgChannelRule struct {
	Channel string   `json:"channel"`
	Groups  []string `json:"groups"`
}

type tgUpdate struct {
	UpdateID int64           `json:"update_id"`
	Message  tgUpdateMessage `json:"message"`
}

type tgFile struct {
	FileID   string `json:"file_id"`
	FileName string `json:"file_name"`
	FileSize int64  `json:"file_size"`
}

// TGForwardService 把 Telegram 频道消息转发到微信群。
type TGForwardService struct {
	ctx    context.Context
	client *http.Client
}

func NewTGForwardService() *TGForwardService {
	return &TGForwardService{
		ctx:    context.Background(),
		client: &http.Client{Timeout: 30 * time.Second},
	}
}

func (s *TGForwardService) Start() {
	go s.loop()
}

// tgRuntimeConfig TG 转发运行时配置，统一自 GlobalSettings 读取，
// GlobalSettings 未配置时回退到旧的 SystemSettings（兼容历史配置）。
type tgRuntimeConfig struct {
	Enabled   bool
	BotToken  string
	RelayURL  string
	Channels  *string
}

func (s *TGForwardService) loadConfig() tgRuntimeConfig {
	var cfg tgRuntimeConfig
	gs, err := NewGlobalSettingsService(s.ctx).GetGlobalSettings()
	if err == nil && gs != nil {
		if gs.TGForwardEnabled != nil {
			cfg.Enabled = *gs.TGForwardEnabled
		}
		if gs.TGBotToken != nil {
			cfg.BotToken = strings.TrimSpace(*gs.TGBotToken)
		}
		if gs.TGRelayURL != nil {
			cfg.RelayURL = strings.TrimSpace(*gs.TGRelayURL)
		}
		cfg.Channels = gs.TGChannels
	}
	// 全局未启用或没填 token 时，回退到 SystemSettings
	if !cfg.Enabled || cfg.BotToken == "" {
		ss, err := NewSystemSettingService(s.ctx).GetSystemSettings()
		if err == nil && ss != nil {
			if !cfg.Enabled && ss.TGForwardEnabled != nil && *ss.TGForwardEnabled {
				cfg.Enabled = true
			}
			if cfg.BotToken == "" && ss.TGBotToken != nil {
				cfg.BotToken = strings.TrimSpace(*ss.TGBotToken)
			}
			if cfg.RelayURL == "" && ss.TGRelayURL != nil {
				cfg.RelayURL = strings.TrimSpace(*ss.TGRelayURL)
			}
			if cfg.Channels == nil {
				cfg.Channels = ss.TGChannels
			}
		}
	}
	return cfg
}

func (s *TGForwardService) loop() {
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()
	for range ticker.C {
		cfg := s.loadConfig()
		if !cfg.Enabled || cfg.BotToken == "" {
			continue
		}
		base := telegramBaseURL
		if cfg.RelayURL != "" {
			base = strings.TrimRight(cfg.RelayURL, "/")
		}
		if err := s.poll(base, cfg.BotToken, cfg.Channels); err != nil {
			log.Printf("[TGForward] %v", err)
		}
	}
}

func (s *TGForwardService) poll(base, token string, channelsRaw *string) error {
	rules := parseTGChannels(channelsRaw)
	if len(rules) == 0 {
		return nil
	}
	state := model.TGForwardState{ID: 1}
	if err := vars.DB.Where("id = ?", 1).FirstOrCreate(&state).Error; err != nil {
		return err
	}
	u := fmt.Sprintf("%s/bot%s/getUpdates?offset=%d&timeout=10", base, token, state.Offset)
	resp, err := s.client.Get(u)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return err
	}
	var result struct {
		OK     bool       `json:"ok"`
		Result []tgUpdate `json:"result"`
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		return fmt.Errorf("解析 Telegram 响应失败: %w", err)
	}
	if !result.OK {
		return fmt.Errorf("Telegram API 返回错误: %s", string(raw[:min(len(raw), 200)]))
	}
	msgService := NewMessageService(s.ctx)
	for _, upd := range result.Result {
		groups := matchTGGroups(upd.Message.Chat.Username, upd.Message.Chat.ID, rules)
		if len(groups) == 0 {
			continue
		}
		text := formatTGMessage(upd.Message)
		for _, group := range groups {
			if text != "" {
				if err := msgService.SendTextMessage(group, text); err != nil {
					log.Printf("[TGForward] 发送文本到 %s 失败: %v", group, err)
				}
			}
			s.forwardMedia(msgService, base, token, upd.Message, group)
		}
		state.Offset = upd.UpdateID + 1
	}
	if len(result.Result) > 0 {
		if err := vars.DB.Model(&model.TGForwardState{}).Where("id = ?", 1).Update("offset", state.Offset).Error; err != nil {
			return err
		}
	}
	return nil
}

func parseTGChannels(raw *string) []tgChannelRule {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return nil
	}
	var rules []tgChannelRule
	if err := json.Unmarshal([]byte(*raw), &rules); err != nil {
		log.Printf("[TGForward] 转发规则 JSON 解析失败: %v", err)
		return nil
	}
	return rules
}

func matchTGGroups(username string, chatID int64, rules []tgChannelRule) []string {
	name := strings.TrimPrefix(strings.TrimSpace(username), "@")
	idStr := strconv.FormatInt(chatID, 10)
	for _, rule := range rules {
		ch := strings.TrimPrefix(strings.TrimSpace(rule.Channel), "@")
		if (name != "" && strings.EqualFold(name, ch)) || idStr == ch {
			return rule.Groups
		}
	}
	return nil
}

func formatTGMessage(m tgUpdateMessage) string {
	text := strings.TrimSpace(m.Text)
	if text == "" {
		text = strings.TrimSpace(m.Caption)
	}
	prefix := ""
	switch {
	case len(m.Photo) > 0:
		prefix = "📷"
	case m.Video != nil || m.Animation != nil:
		prefix = "🎬"
	case m.Document != nil:
		prefix = "📄 " + m.Document.FileName
	case m.Audio != nil:
		prefix = "🎵 " + m.Audio.FileName
	case m.Voice != nil:
		prefix = "🎤"
	}
	out := prefix
	if text != "" {
		if out != "" {
			out += "\n"
		}
		out += text
	}
	runes := []rune(out)
	if len(runes) > 3500 {
		return string(runes[:3500])
	}
	return out
}

// tgUpdateMessage 是 Telegram message 的最小结构。
type tgUpdateMessage struct {
	MessageID int64 `json:"message_id"`
	Chat      struct {
		ID       int64  `json:"id"`
		Username string `json:"username"`
		Title    string `json:"title"`
	} `json:"chat"`
	Text      string `json:"text"`
	Caption   string `json:"caption"`
	Photo     []struct {
		FileID   string `json:"file_id"`
		FileSize int64  `json:"file_size"`
	} `json:"photo"`
	Video     *tgFile `json:"video"`
	Document  *tgFile `json:"document"`
	Audio     *tgFile `json:"audio"`
	Voice     *tgFile `json:"voice"`
	Animation *tgFile `json:"animation"`
}

func (s *TGForwardService) forwardMedia(msgService *MessageService, base, token string, m tgUpdateMessage, group string) {
	file, ext := tgResolveFile(m)
	if file == nil || file.FileSize > 20<<20 {
		return
	}
	path, err := s.tgDownload(base, token, file.FileID, ext)
	if err != nil {
		log.Printf("[TGForward] 下载媒体失败: %v", err)
		return
	}
	defer os.Remove(path)
	switch ext {
	case ".jpg", ".jpeg", ".png", ".gif", ".webp", ".bmp":
		err = msgService.SendImageMessageByLocalPath(group, path)
	case ".mp4", ".mov", ".m4v", ".webm":
		err = msgService.SendVideoMessageByLocalPath(group, path)
	default:
		err = msgService.SendFileMessageByLocalPath(group, path)
	}
	if err != nil {
		log.Printf("[TGForward] 转发媒体到 %s 失败: %v", group, err)
	}
}

func tgResolveFile(m tgUpdateMessage) (*tgFile, string) {
	if len(m.Photo) > 0 {
		best := m.Photo[0]
		for _, p := range m.Photo {
			if p.FileSize > best.FileSize {
				best = p
			}
		}
		return &tgFile{FileID: best.FileID, FileSize: best.FileSize}, ".jpg"
	}
	for _, f := range []*tgFile{m.Video, m.Animation, m.Document, m.Audio, m.Voice} {
		if f != nil {
			ext := filepath.Ext(f.FileName)
			if ext == "" {
				ext = ".bin"
			}
			return f, ext
		}
	}
	return nil, ""
}

func (s *TGForwardService) tgDownload(base, token, fileID, ext string) (string, error) {
	u := fmt.Sprintf("%s/bot%s/getFile?file_id=%s", base, token, url.QueryEscape(fileID))
	resp, err := s.client.Get(u)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var result struct {
		OK     bool `json:"ok"`
		Result struct {
			FilePath string `json:"file_path"`
		} `json:"result"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}
	if !result.OK || result.Result.FilePath == "" {
		return "", fmt.Errorf("getFile 失败")
	}
	dlURL := fmt.Sprintf("%s/file/bot%s/%s", base, token, result.Result.FilePath)
	dlResp, err := s.client.Get(dlURL)
	if err != nil {
		return "", err
	}
	defer dlResp.Body.Close()
	dir := filepath.Join(os.TempDir(), "wxpowerbot-tg")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	f, err := os.CreateTemp(dir, "tg-*"+ext)
	if err != nil {
		return "", err
	}
	name := f.Name()
	defer f.Close()
	if _, err := io.Copy(f, io.LimitReader(dlResp.Body, 25<<20)); err != nil {
		os.Remove(name)
		return "", err
	}
	return name, nil
}
