package plugins

import (
	"fmt"
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"wechat-robot-client/interface/plugin"
	"wechat-robot-client/service"
	"wechat-robot-client/vars"
)

// ChatExportPlugin 聊天记录导出插件（会话内交互式）。
//
// 用法：在好友或群聊会话里直接发送
//
//	导出聊天记录
//
// 随后机器人会按顺序询问：
//  1. 导出格式（回复序号 1-7 或格式名）
//  2. 时间范围（1=全部记录，2=自定义日期）
//  3. 自定义时依次填写开始日期、结束日期
//
// 导出完成后把压缩包发回当前会话。任意步骤回复「取消」可中止。
// 流程状态绑定「会话 + 发起人」，群聊里其他成员的数字消息不会干扰。
type ChatExportPlugin struct{}

func NewChatExportPlugin() plugin.MessageHandler {
	return &ChatExportPlugin{}
}

func (p *ChatExportPlugin) GetName() string { return "ChatExport" }

func (p *ChatExportPlugin) GetLabels() []string { return []string{"text", "chat_export"} }

func (p *ChatExportPlugin) PreAction(ctx *plugin.MessageContext) bool { return true }

func (p *ChatExportPlugin) PostAction(ctx *plugin.MessageContext) {}

const (
	exportCommandText = "导出聊天记录"
	exportCancelText  = "取消"
	exportFlowTTL     = 5 * time.Minute
)

// 流程步骤
const (
	exportStepFormat = iota + 1 // 等待选择格式
	exportStepRange            // 等待选择时间范围
	exportStepStart            // 等待开始日期
	exportStepEnd              // 等待结束日期
)

// exportFlowState 单个发起人的导出流程状态。
type exportFlowState struct {
	Step      int
	Format    string
	StartTime int64
	EndTime   int64
	UpdatedAt time.Time
}

var (
	exportFlowMu    sync.Mutex
	exportFlowStore = make(map[string]*exportFlowState)
)

// exportFormatOption 格式选项，按顺序展示给用户。
type exportFormatOption struct {
	Key   string
	Label string
}

var exportFormatOptions = []exportFormatOption{
	{"html", "HTML 离线查看器（推荐，可看图片与气泡排版）"},
	{"json", "JSON"},
	{"jsonl", "JSONL"},
	{"txt", "TXT 纯文本"},
	{"csv", "CSV 表格"},
	{"md", "Markdown"},
	{"xlsx", "Excel 表格"},
}

var (
	exportDateLooseRegexp   = regexp.MustCompile(`^(\d{4})[-/.](\d{1,2})[-/.](\d{1,2})$`)
	exportDateCompactRegexp = regexp.MustCompile(`^(\d{4})(\d{2})(\d{2})$`)
)

// exportAtSeparator 微信 @机器人 后使用的分隔符（U+2005，UTF-8 占 3 字节）。
const exportAtSeparator = "\u2005"

// normalizeExportContent 去掉 @机器人 前缀并规整空白。
func normalizeExportContent(raw string) string {
	content := strings.TrimSpace(raw)
	if strings.HasPrefix(content, "@") {
		if idx := strings.Index(content, exportAtSeparator); idx >= 0 {
			// 必须跳过整个分隔符，按字节 +1 会残留 2 个非法字节
			content = strings.TrimSpace(content[idx+len(exportAtSeparator):])
		} else if idx := strings.Index(content, " "); idx >= 0 {
			content = strings.TrimSpace(content[idx+1:])
		}
	}
	return strings.TrimSpace(content)
}

func exportFlowKey(fromWxID, senderWxID string) string {
	return fromWxID + "|" + senderWxID
}

// loadExportFlow 读取未过期的流程状态，过期则清理。
func loadExportFlow(key string) *exportFlowState {
	exportFlowMu.Lock()
	defer exportFlowMu.Unlock()

	state, ok := exportFlowStore[key]
	if !ok {
		return nil
	}
	if time.Since(state.UpdatedAt) > exportFlowTTL {
		delete(exportFlowStore, key)
		return nil
	}
	copied := *state
	return &copied
}

func saveExportFlow(key string, state *exportFlowState) {
	exportFlowMu.Lock()
	defer exportFlowMu.Unlock()
	state.UpdatedAt = time.Now()
	exportFlowStore[key] = state
}

func deleteExportFlow(key string) {
	exportFlowMu.Lock()
	defer exportFlowMu.Unlock()
	delete(exportFlowStore, key)
}

// isRobotSelfMessage 机器人自己发出的消息不参与流程。
func isRobotSelfMessage(senderWxID string) bool {
	return vars.RobotRuntime != nil && senderWxID != "" && senderWxID == vars.RobotRuntime.WxID
}

// isChatExportEnabled 读取三级配置（单项 → 全局 → 默认启用）中的导出开关。
func isChatExportEnabled(ctx *plugin.MessageContext) bool {
	if ctx.Settings == nil {
		// 拿不到设置时保持可用，避免误伤
		return true
	}
	return ctx.Settings.GetChatExportConfig().Enabled
}

// matchExportFormat 解析用户输入的格式（序号或格式名）。
func matchExportFormat(content string) (string, bool) {
	lower := strings.ToLower(strings.TrimSpace(content))
	if idx, err := strconv.Atoi(lower); err == nil {
		if idx >= 1 && idx <= len(exportFormatOptions) {
			return exportFormatOptions[idx-1].Key, true
		}
		return "", false
	}
	switch lower {
	case "excel", "表格":
		return "xlsx", true
	case "markdown":
		return "md", true
	case "文本", "纯文本":
		return "txt", true
	}
	if service.IsExportFormat(lower) {
		return lower, true
	}
	return "", false
}

// isExportRangeAll 判断是否为「全部记录」。
func isExportRangeAll(content string) bool {
	switch strings.ToLower(strings.TrimSpace(content)) {
	case "1", "全部", "所有", "全部记录", "all":
		return true
	}
	return false
}

// isExportRangeCustom 判断是否为「自定义日期」。
func isExportRangeCustom(content string) bool {
	switch strings.ToLower(strings.TrimSpace(content)) {
	case "2", "自定义", "自定义日期", "日期", "custom":
		return true
	}
	return false
}

// parseExportDate 解析日期，支持 2026-01-01 / 2026/01/01 / 2026.01.01 / 20260101。
func parseExportDate(content string) (time.Time, error) {
	text := strings.TrimSpace(content)
	var year, month, day string

	if m := exportDateLooseRegexp.FindStringSubmatch(text); m != nil {
		year, month, day = m[1], m[2], m[3]
	} else if m := exportDateCompactRegexp.FindStringSubmatch(text); m != nil {
		year, month, day = m[1], m[2], m[3]
	} else {
		return time.Time{}, fmt.Errorf("格式应为 2026-01-01")
	}

	y, err1 := strconv.Atoi(year)
	mo, err2 := strconv.Atoi(month)
	d, err3 := strconv.Atoi(day)
	if err1 != nil || err2 != nil || err3 != nil {
		return time.Time{}, fmt.Errorf("格式应为 2026-01-01")
	}

	loc := time.Local
	date := time.Date(y, time.Month(mo), d, 0, 0, 0, 0, loc)
	if date.Year() != y || int(date.Month()) != mo || date.Day() != d {
		return time.Time{}, fmt.Errorf("不存在这一天")
	}
	return date, nil
}

func isExportCancel(content string) bool {
	switch strings.ToLower(strings.TrimSpace(content)) {
	case exportCancelText, "退出", "中止", "cancel", "q":
		return true
	}
	return false
}

// isExpectedExportInput 判断当前步骤下这条消息是否属于流程输入。
func isExpectedExportInput(state *exportFlowState, content string) bool {
	if isExportCancel(content) {
		return true
	}
	switch state.Step {
	case exportStepFormat:
		_, ok := matchExportFormat(content)
		return ok
	case exportStepRange:
		return isExportRangeAll(content) || isExportRangeCustom(content)
	case exportStepStart, exportStepEnd:
		_, err := parseExportDate(content)
		return err == nil
	}
	return false
}

func (p *ChatExportPlugin) Match(ctx *plugin.MessageContext) bool {
	if ctx == nil || ctx.Message == nil {
		return false
	}
	// 开关关闭时既不响应指令，也让进行中的流程自然失效
	if !isChatExportEnabled(ctx) {
		return false
	}
	if isRobotSelfMessage(ctx.Message.SenderWxID) {
		return false
	}
	content := normalizeExportContent(ctx.MessageContent)
	if content == "" {
		return false
	}
	if content == exportCommandText {
		return true
	}
	state := loadExportFlow(exportFlowKey(ctx.Message.FromWxID, ctx.Message.SenderWxID))
	if state == nil {
		return false
	}
	return isExpectedExportInput(state, content)
}

func (p *ChatExportPlugin) Run(ctx *plugin.MessageContext) {
	if !p.PreAction(ctx) {
		return
	}

	content := normalizeExportContent(ctx.MessageContent)
	if content == "" {
		return
	}
	if vars.DB == nil {
		ctx.MessageService.SendTextMessage(ctx.Message.FromWxID, "导出失败: 数据库未就绪")
		return
	}

	key := exportFlowKey(ctx.Message.FromWxID, ctx.Message.SenderWxID)

	// 发起导出流程
	if content == exportCommandText {
		p.startFlow(ctx, key)
		return
	}

	state := loadExportFlow(key)
	if state == nil {
		return
	}

	if isExportCancel(content) {
		deleteExportFlow(key)
		ctx.MessageService.SendTextMessage(ctx.Message.FromWxID, "已取消导出")
		return
	}

	switch state.Step {
	case exportStepFormat:
		format, ok := matchExportFormat(content)
		if !ok {
			ctx.MessageService.SendTextMessage(ctx.Message.FromWxID, p.formatPrompt())
			return
		}
		state.Format = format
		state.Step = exportStepRange
		saveExportFlow(key, state)
		ctx.MessageService.SendTextMessage(ctx.Message.FromWxID, p.rangePrompt(format))

	case exportStepRange:
		switch {
		case isExportRangeAll(content):
			state.StartTime = 0
			state.EndTime = 0
			deleteExportFlow(key)
			p.runExport(ctx, state)
		case isExportRangeCustom(content):
			state.Step = exportStepStart
			saveExportFlow(key, state)
			ctx.MessageService.SendTextMessage(ctx.Message.FromWxID,
				"请输入开始日期\n格式：2026-01-01\n\n回复「取消」可中止")
		default:
			ctx.MessageService.SendTextMessage(ctx.Message.FromWxID, p.rangePrompt(state.Format))
		}

	case exportStepStart:
		date, err := parseExportDate(content)
		if err != nil {
			ctx.MessageService.SendTextMessage(ctx.Message.FromWxID,
				fmt.Sprintf("开始日期无效：%v\n\n请重新输入，例如 2026-01-01\n回复「取消」可中止", err))
			return
		}
		state.StartTime = date.Unix()
		state.Step = exportStepEnd
		saveExportFlow(key, state)
		ctx.MessageService.SendTextMessage(ctx.Message.FromWxID,
			fmt.Sprintf("开始日期：%s\n\n请输入结束日期\n格式：2026-12-31\n\n回复「取消」可中止", date.Format("2006-01-02")))

	case exportStepEnd:
		date, err := parseExportDate(content)
		if err != nil {
			ctx.MessageService.SendTextMessage(ctx.Message.FromWxID,
				fmt.Sprintf("结束日期无效：%v\n\n请重新输入，例如 2026-12-31\n回复「取消」可中止", err))
			return
		}
		// 结束日期包含当天全天
		end := date.Add(24*time.Hour - time.Second).Unix()
		if state.StartTime > 0 && state.StartTime > end {
			ctx.MessageService.SendTextMessage(ctx.Message.FromWxID,
				fmt.Sprintf("结束日期 %s 早于开始日期 %s，请重新输入结束日期",
					date.Format("2006-01-02"), time.Unix(state.StartTime, 0).Format("2006-01-02")))
			return
		}
		state.EndTime = end
		deleteExportFlow(key)
		p.runExport(ctx, state)
	}
}

// startFlow 开启新的导出流程。
func (p *ChatExportPlugin) startFlow(ctx *plugin.MessageContext, key string) {
	session := ctx.Message.FromWxID
	exportService := service.NewChatExportService(ctx.Context, vars.DB)
	info, err := exportService.ExportSessionInfo(session)
	if err != nil {
		ctx.MessageService.SendTextMessage(ctx.Message.FromWxID, fmt.Sprintf("读取当前会话失败: %v", err))
		return
	}

	kind := "好友"
	if info.IsRoom {
		kind = "群聊"
	}

	saveExportFlow(key, &exportFlowState{Step: exportStepFormat})

	ctx.MessageService.SendTextMessage(ctx.Message.FromWxID,
		fmt.Sprintf("聊天记录导出\n当前%s：%s\n\n%s\n\n默认包含图片/视频等媒体附件\n回复「取消」可中止",
			kind, info.Display, p.formatList()))
}

// formatList 格式选项列表。
func (p *ChatExportPlugin) formatList() string {
	var lines []string
	lines = append(lines, "请选择导出格式（回复序号）：")
	for i, opt := range exportFormatOptions {
		lines = append(lines, fmt.Sprintf("%d. %s", i+1, opt.Label))
	}
	return strings.Join(lines, "\n")
}

func (p *ChatExportPlugin) formatPrompt() string {
	return "未能识别该格式，请回复序号：\n\n" + p.formatList()
}

// rangePrompt 时间范围选择提示。
func (p *ChatExportPlugin) rangePrompt(format string) string {
	return fmt.Sprintf("已选格式：%s\n\n请选择时间范围（回复序号）：\n1. 全部记录\n2. 自定义日期\n\n回复「取消」可中止",
		strings.ToUpper(format))
}

// runExport 执行导出并把压缩包发回当前会话。
func (p *ChatExportPlugin) runExport(ctx *plugin.MessageContext, state *exportFlowState) {
	session := ctx.Message.FromWxID
	exportService := service.NewChatExportService(ctx.Context, vars.DB)

	info, err := exportService.ExportSessionInfo(session)
	if err != nil {
		ctx.MessageService.SendTextMessage(session, fmt.Sprintf("读取当前会话失败: %v", err))
		return
	}

	kind := "好友"
	if info.IsRoom {
		kind = "群聊"
	}

	ctx.MessageService.SendTextMessage(session,
		fmt.Sprintf("正在导出%s「%s」\n格式: %s\n范围: %s\n含媒体附件\n\n导出完成后会把压缩包发到本会话，请稍候...",
			kind, info.Display, strings.ToUpper(state.Format), exportRangeText(state.StartTime, state.EndTime)))

	// 异步导出，避免阻塞消息处理
	go func() {
		result, err := exportService.Export(service.ChatExportRequest{
			Session:    info.Username,
			Display:    info.Display,
			Format:     state.Format,
			StartTime:  state.StartTime,
			EndTime:    state.EndTime,
			WithMedia:  true,
			OutputRoot: service.DefaultExportRoot(),
		})
		if err != nil {
			log.Printf("[ChatExport] 导出失败: %v", err)
			ctx.MessageService.SendTextMessage(session, fmt.Sprintf("导出失败: %v", err))
			return
		}

		summary := fmt.Sprintf("导出完成\n会话: %s\n格式: %s\n消息数: %d",
			result.Name, strings.ToUpper(result.Format), result.Count)
		if stats := result.ResourceSummary; stats != nil {
			available, _ := stats["available"].(int)
			failed, _ := stats["failed"].(int)
			if available > 0 || failed > 0 {
				summary += fmt.Sprintf("\n媒体: 成功 %d 个，失败 %d 个", available, failed)
			}
		}
		ctx.MessageService.SendTextMessage(session, summary)

		if err := ctx.MessageService.SendFileMessageByLocalPath(session, result.ZipPath); err != nil {
			log.Printf("[ChatExport] 发送导出文件失败: %v", err)
			ctx.MessageService.SendTextMessage(session,
				fmt.Sprintf("发送导出文件失败: %v\n文件保存在服务器: %s", err, result.ZipPath))
			return
		}
		// 发送成功后删除压缩包
		if err := os.Remove(result.ZipPath); err != nil {
			log.Printf("[ChatExport] 清理压缩包失败: %v", err)
		}
	}()
}

// exportRangeText 生成时间范围的可读描述。
func exportRangeText(start, end int64) string {
	if start <= 0 && end <= 0 {
		return "全部记录"
	}
	layout := "2006-01-02"
	if start > 0 && end > 0 {
		return time.Unix(start, 0).Format(layout) + " 至 " + time.Unix(end, 0).Format(layout)
	}
	if start > 0 {
		return time.Unix(start, 0).Format(layout) + " 起"
	}
	return "至 " + time.Unix(end, 0).Format(layout)
}
