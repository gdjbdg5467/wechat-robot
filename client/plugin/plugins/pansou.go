package plugins

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"wechat-robot-client/interface/plugin"
	"wechat-robot-client/model"
)

const defaultPanSouAPI = "http://192.168.10.216:850/api/search"

type panSouResponse struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data struct {
		MergedByType map[string][]struct {
			URL      string `json:"url"`
			Password string `json:"password"`
			Note     string `json:"note"`
			Datetime string `json:"datetime"`
		} `json:"merged_by_type"`
	} `json:"data"`
}

type panSouItem struct {
	Source   string
	Note     string
	URL      string
	Datetime string
}

// PanSouPlugin 发送「搜索 关键词」时调用 PanSou 并返回网盘资源。
// 支持群聊/好友/全局三级配置（开关、指令、API、来源白名单）。
type PanSouPlugin struct{}

func NewPanSouPlugin() plugin.MessageHandler {
	return &PanSouPlugin{}
}

func (p *PanSouPlugin) GetName() string { return "PanSou" }

func (p *PanSouPlugin) GetLabels() []string { return []string{"text", "pansou", "search"} }

func (p *PanSouPlugin) Match(ctx *plugin.MessageContext) bool {
	if ctx.Message == nil || ctx.Message.Type != model.MsgTypeText {
		return false
	}
	if ctx.Settings == nil {
		return false
	}
	cfg := ctx.Settings.GetPanSouConfig()
	if !cfg.Enabled {
		return false
	}
	s := strings.TrimSpace(ctx.MessageContent)
	command := cfg.Command
	if command == "" {
		command = "搜索"
	}
	return strings.HasPrefix(s, command) && len(strings.TrimSpace(strings.TrimPrefix(s, command))) > 0
}

func (p *PanSouPlugin) PreAction(ctx *plugin.MessageContext) bool { return true }

func (p *PanSouPlugin) PostAction(ctx *plugin.MessageContext) {}

func (p *PanSouPlugin) Run(ctx *plugin.MessageContext) {
	cfg := ctx.Settings.GetPanSouConfig()
	api := cfg.API
	if strings.TrimSpace(api) == "" {
		api = defaultPanSouAPI
	}
	command := cfg.Command
	if command == "" {
		command = "搜索"
	}
	keyword := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(ctx.MessageContent), command))
	items, err := queryPanSou(api, keyword, cfg.Types)
	if err != nil {
		ctx.MessageService.SendTextMessage(ctx.Message.FromWxID, fmt.Sprintf("[盘搜] 请求失败: %v", err))
		return
	}
	if len(items) == 0 {
		ctx.MessageService.SendTextMessage(ctx.Message.FromWxID, fmt.Sprintf("🔍 搜索「%s」没找到匹配的资源", keyword))
		return
	}
	grouped := map[string][]panSouItem{}
	for _, it := range items {
		grouped[it.Source] = append(grouped[it.Source], it)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "🔍 搜索「%s」共 %d 条结果\n", keyword, len(items))
	for _, src := range sortedKeys(grouped) {
		fmt.Fprintf(&b, "\n━━━ %s ━━━\n", src)
		for i, it := range grouped[src] {
			if i >= 5 {
				break
			}
			fmt.Fprintf(&b, "%d. %s\n   📎 %s\n", i+1, it.Note, it.URL)
		}
	}
	ctx.MessageService.SendLongTextMessage(ctx.Message.FromWxID, b.String())
}

func queryPanSou(api, keyword, types string) ([]panSouItem, error) {
	u, err := url.Parse(api)
	if err != nil {
		return nil, err
	}
	q := u.Query()
	q.Set("kw", keyword)
	q.Set("page", "1")
	q.Set("size", "400")
	u.RawQuery = q.Encode()

	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Get(u.String())
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var parsed panSouResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, err
	}
	allowed := map[string]bool{}
	if strings.TrimSpace(types) != "" {
		for _, t := range strings.Split(strings.ReplaceAll(types, "，", ","), ",") {
			if t = strings.TrimSpace(strings.ToLower(t)); t != "" {
				allowed[t] = true
			}
		}
	}
	items := make([]panSouItem, 0, 40)
	for src, list := range parsed.Data.MergedByType {
		if len(allowed) > 0 && !allowed[strings.ToLower(src)] {
			continue
		}
		for _, it := range list {
			link := it.URL
			if it.Password != "" {
				link = fmt.Sprintf("%s 密码:%s", link, it.Password)
			}
			items = append(items, panSouItem{Source: src, Note: it.Note, URL: link, Datetime: it.Datetime})
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Datetime > items[j].Datetime })
	if len(items) > 40 {
		items = items[:40]
	}
	return items, nil
}

func sortedKeys(m map[string][]panSouItem) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
