package service

import (
	"encoding/xml"
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"
	"time"

	"wechat-robot-client/model"
)

// ============================================================================
// 聊天记录导出：消息记录模型
//
// 字段命名与结构对齐 Moect（github.com/mofan6/Moect）的导出格式，
// 使导出的 JSON / JSONL / HTML 可以被 Moect 的离线查看器直接读取。
// ============================================================================

// ExportMessage 导出用的单条消息记录，字段与 Moect 的消息结构保持一致。
type ExportMessage struct {
	LocalID    int64  `json:"local_id"`
	ServerID   string `json:"server_id"`
	Shard      int    `json:"shard"`
	Type       int    `json:"type"`
	RawType    int    `json:"raw_type"`
	TypeName   string `json:"type_name"`
	CreateTime int64  `json:"create_time"`
	TimeStr    string `json:"time_str"`
	SenderWxID string `json:"sender_wxid"`
	Sender     string `json:"sender"`
	AvatarURL  string `json:"avatar_url,omitempty"`
	Avatar     string `json:"avatar,omitempty"`
	IsSender   bool   `json:"is_sender"`
	Content    string `json:"-"`
	Session    string `json:"session"`
	Kind       string `json:"kind"`
	Text       string `json:"text"`
	Extra      map[string]any `json:"extra"`

	// AttachmentURL 机器人端保存的媒体地址（图片/视频/语音/文件）。
	// 仅用于下载，不写入导出文件。
	AttachmentURL string `json:"-"`

	// 引用回复与合并转发
	Quote   *ExportMessage  `json:"quote,omitempty"`
	Forward *ExportForward  `json:"forward,omitempty"`

	// 媒体资源
	Resources      []ExportResource `json:"resources,omitempty"`
	ResourceStatus string           `json:"resource_status,omitempty"`
	ResourceNotice string           `json:"resource_notice,omitempty"`
}

// ExportForward 合并转发的聊天记录。
type ExportForward struct {
	Title     string          `json:"title"`
	Count     int             `json:"count"`
	Total     int             `json:"total,omitempty"`
	Truncated bool            `json:"truncated,omitempty"`
	Notice    string          `json:"notice,omitempty"`
	Preview   []ForwardPreview `json:"preview,omitempty"`
	Messages  []*ExportMessage `json:"messages,omitempty"`
	HTML      string          `json:"html,omitempty"`
	JSON      string          `json:"json,omitempty"`
	TXT       string          `json:"txt,omitempty"`
}

// ForwardPreview 合并转发卡片上的预览条目。
type ForwardPreview struct {
	Sender string `json:"sender"`
	Text   string `json:"text"`
}

// ExportResource 单个媒体资源。
// Path 为相对导出目录的 posix 路径。
type ExportResource struct {
	Kind   string `json:"kind"`
	Path   string `json:"path"`
	Name   string `json:"name"`
	Status string `json:"status"`
	Role   string `json:"role,omitempty"`
	Size   int64  `json:"size,omitempty"`
}

// ExportSession 导出目标会话信息。
type ExportSession struct {
	Username string `json:"session"`
	Display  string `json:"name"`
	IsRoom   bool   `json:"-"`
}

// Moect 的消息类型名映射。
var exportTypeNames = map[int]string{
	1: "文本", 3: "图片", 34: "语音", 37: "好友请求", 42: "名片", 43: "视频",
	47: "动画表情", 48: "位置", 49: "应用消息", 50: "音视频通话", 51: "状态",
	62: "小视频", 66: "连线", 10000: "系统消息", 10002: "系统消息",
	11000: "动画表情", 11001: "引用消息", 11002: "文件",
}

// Moect 的应用消息子类型名映射。
var exportAppMsgSubTypes = map[int]string{
	1: "文本", 2: "图片", 3: "音乐", 4: "视频", 5: "链接", 6: "文件",
	7: "合并转发", 8: "动画表情", 9: "小程序", 10: "视频号", 11: "视频号直播",
	13: "卡包", 14: "聊天记录", 15: "位置共享", 16: "音乐", 17: "位置共享",
	19: "合并转发聊天记录", 20: "聊天记录", 21: "卡包", 24: "笔记",
	33: "小程序", 36: "小程序", 44: "微信红包封面", 48: "视频号",
	51: "视频号直播", 53: "接龙", 57: "引用消息", 62: "视频号",
	63: "直播", 87: "群公告", 88: "直播",
	2000: "转账", 2001: "红包", 2003: "红包",
}

func exportTypeName(t int) string {
	if name, ok := exportTypeNames[t]; ok {
		return name
	}
	return fmt.Sprintf("其他(%d)", t)
}

func exportAppMsgSubTypeName(t int) string {
	if name, ok := exportAppMsgSubTypes[t]; ok {
		return name
	}
	return fmt.Sprintf("应用消息(%d)", t)
}

// exportTimeZone 导出时间统一使用北京时间。
var exportTimeZone = time.FixedZone("CST", 8*3600)

// ExportTimeZoneName 导出元数据里的时区名。
const ExportTimeZoneName = "CST"

var (
	exportTagRegexp = regexp.MustCompile(`(?s)<[^>]*>`)
	exportSpaceRegexp = regexp.MustCompile(`\s+`)
)

// stripXMLTags 去掉 XML 标签，只保留文本。
func stripXMLTags(s string) string {
	return strings.TrimSpace(exportSpaceRegexp.ReplaceAllString(exportTagRegexp.ReplaceAllString(s, ""), " "))
}

// xmlText 从 XML 片段中取指定标签的文本，标签不存在时返回空串。
func xmlText(fragment, tag string) string {
	if fragment == "" {
		return ""
	}
	open := "<" + tag + ">"
	closeTag := "</" + tag + ">"
	start := strings.Index(fragment, open)
	if start < 0 {
		// 兼容带属性的标签，如 <title attr="x">
		openAttr := "<" + tag + " "
		start = strings.Index(fragment, openAttr)
		if start < 0 {
			return ""
		}
		gt := strings.Index(fragment[start:], ">")
		if gt < 0 {
			return ""
		}
		start += gt + 1
	} else {
		start += len(open)
	}
	end := strings.Index(fragment[start:], closeTag)
	if end < 0 {
		return ""
	}
	value := fragment[start : start+end]
	// 去掉 CDATA 包裹
	value = strings.TrimPrefix(value, "<![CDATA[")
	value = strings.TrimSuffix(value, "]]>")
	return strings.TrimSpace(html.UnescapeString(value))
}

// xmlBlock 取出一个标签的完整内容（含子标签）。
func xmlBlock(fragment, tag string) string {
	open := "<" + tag + ">"
	closeTag := "</" + tag + ">"
	start := strings.Index(fragment, open)
	if start < 0 {
		openAttr := "<" + tag + " "
		start = strings.Index(fragment, openAttr)
		if start < 0 {
			return ""
		}
		gt := strings.Index(fragment[start:], ">")
		if gt < 0 {
			return ""
		}
		start += gt + 1
	} else {
		start += len(open)
	}
	end := strings.Index(fragment[start:], closeTag)
	if end < 0 {
		return ""
	}
	return fragment[start : start+end]
}

// exportAppMsg 解析应用消息（type=49）XML 所需的字段。
type exportAppMsg struct {
	Title       string
	Des         string
	URL         string
	ThumbURL    string
	SourceName  string
	SourceIcon  string
	AppMsgType  int
	WeAppInfo   map[string]string
	ReferMsg    *exportReferMsg
	AppAttach   *exportAppAttach
	WcPayInfo   *exportWcPayInfo
	RecordItems []exportRecordItem
}

type exportReferMsg struct {
	Type       int
	SvrID      string
	FromUsr    string
	DisplayName string
	Content    string
	CreateTime string
}

type exportAppAttach struct {
	FileName  string
	TotalLen  string
	FileURL   string
}

type exportWcPayInfo struct {
	PaySubType   string
	FeeDesc      string
	TranscationID string
	ReceiverTitle string
	SenderTitle  string
	PayMemo      string
	InvalidTime  string
}

type exportRecordItem struct {
	DataDesc    string
	SourceName  string
	FromUser    string
	Time        string
}

// parseExportAppMsg 从消息 XML 中解析 appmsg 字段。
func parseExportAppMsg(content string) *exportAppMsg {
	appmsgBlock := xmlBlock(content, "appmsg")
	if appmsgBlock == "" {
		return nil
	}
	out := &exportAppMsg{
		Title:      xmlText(appmsgBlock, "title"),
		Des:        xmlText(appmsgBlock, "des"),
		URL:        xmlText(appmsgBlock, "url"),
		ThumbURL:   xmlText(appmsgBlock, "thumburl"),
		SourceName: xmlText(appmsgBlock, "sourcedisplayname"),
		SourceIcon: xmlText(appmsgBlock, "sourceiconurl"),
	}
	if v := xmlText(appmsgBlock, "type"); v != "" {
		out.AppMsgType, _ = strconv.Atoi(v)
	}
	if out.SourceName == "" {
		out.SourceName = xmlText(appmsgBlock, "appname")
	}

	// 小程序
	if weapp := xmlBlock(appmsgBlock, "weappinfo"); weapp != "" {
		out.WeAppInfo = map[string]string{
			"appid":     xmlText(weapp, "appid"),
			"username":  xmlText(weapp, "username"),
			"page_path": xmlText(weapp, "pagepath"),
			"icon_url":  xmlText(weapp, "weappiconurl"),
			"version":   xmlText(weapp, "version"),
		}
	}

	// 引用回复
	if refer := xmlBlock(appmsgBlock, "refermsg"); refer != "" {
		r := &exportReferMsg{
			SvrID:       xmlText(refer, "svrid"),
			FromUsr:     xmlText(refer, "fromusr"),
			DisplayName: xmlText(refer, "displayname"),
			Content:     xmlText(refer, "content"),
			CreateTime:  xmlText(refer, "createtime"),
		}
		if r.SvrID == "" {
			r.SvrID = xmlText(refer, "msgid")
		}
		if v := xmlText(refer, "type"); v != "" {
			r.Type, _ = strconv.Atoi(v)
		}
		out.ReferMsg = r
	}

	// 附件
	if attach := xmlBlock(appmsgBlock, "appattach"); attach != "" {
		out.AppAttach = &exportAppAttach{
			FileName: xmlText(attach, "filename"),
			TotalLen: xmlText(attach, "totallen"),
			FileURL:  xmlText(attach, "cdnattachurl"),
		}
	}

	// 转账/红包
	if pay := xmlBlock(appmsgBlock, "wcpayinfo"); pay != "" {
		out.WcPayInfo = &exportWcPayInfo{
			PaySubType:    xmlText(pay, "paysubtype"),
			FeeDesc:       xmlText(pay, "feedesc"),
			TranscationID: xmlText(pay, "transcationid"),
			ReceiverTitle: xmlText(pay, "receivertitle"),
			SenderTitle:   xmlText(pay, "sendertitle"),
			PayMemo:       xmlText(pay, "paymemo"),
			InvalidTime:   xmlText(pay, "invalidtime"),
		}
	}

	// 合并转发记录条目
	if record := xmlBlock(appmsgBlock, "recorditem"); record != "" {
		rest := record
		for {
			item := xmlBlock(rest, "dataitem")
			if item == "" {
				break
			}
			out.RecordItems = append(out.RecordItems, exportRecordItem{
				DataDesc:   xmlText(item, "datadesc"),
				SourceName: xmlText(item, "sourcename"),
				FromUser:   xmlText(item, "fromusr"),
				Time:       xmlText(item, "time"),
			})
			idx := strings.Index(rest, "</dataitem>")
			if idx < 0 {
				break
			}
			rest = rest[idx+len("</dataitem>"):]
		}
	}

	return out
}

// exportSenderResolver 提供发送者昵称与头像查询。
type exportSenderResolver interface {
	// NameOf 返回发送者显示名（优先备注，其次昵称）。
	NameOf(wxid string) string
	// AvatarOf 返回发送者头像地址。
	AvatarOf(wxid string) string
}

// BuildExportMessage 把数据库消息转换为 Moect 兼容的导出记录。
// resolver 用于补全发送者昵称与头像；selfWxID 用于标记自己发的消息。
func BuildExportMessage(m *model.Message, session string, selfWxID string, resolver exportSenderResolver) *ExportMessage {
	mtype := int(m.Type)
	rawType := mtype
	content := m.Content

	sender := m.SenderWxID
	senderName := ""
	if resolver != nil {
		senderName = resolver.NameOf(sender)
	}
	if senderName == "" {
		senderName = m.SenderNickname
	}
	if senderName == "" {
		if mtype == 10000 || mtype == 10002 {
			senderName = "系统"
		} else {
			senderName = "未知发送者"
		}
	}

	avatarURL := ""
	if resolver != nil {
		avatarURL = resolver.AvatarOf(sender)
	}
	if avatarURL == "" {
		avatarURL = m.SenderAvatar
	}

	timeStr := ""
	if m.CreatedAt > 0 {
		timeStr = time.Unix(m.CreatedAt, 0).In(exportTimeZone).Format("2006-01-02 15:04:05")
	}

	out := &ExportMessage{
		LocalID:    m.ID,
		ServerID:   strconv.FormatInt(m.MsgId, 10),
		Type:       mtype,
		RawType:    rawType,
		TypeName:   exportTypeName(mtype),
		CreateTime: m.CreatedAt,
		TimeStr:    timeStr,
		SenderWxID: sender,
		Sender:     senderName,
		AvatarURL:  avatarURL,
		IsSender:   sender != "" && sender == selfWxID,
		Content:    content,
		Session:    session,
		Extra:      map[string]any{},

		AttachmentURL: m.AttachmentUrl,
	}

	describeExportMessage(out, m)
	return out
}

// describeExportMessage 按消息类型生成可读文本与 kind，语义对齐 Moect 的 _describe。
func describeExportMessage(out *ExportMessage, m *model.Message) {
	mtype := out.Type
	content := out.Content

	switch mtype {
	case 1:
		out.Kind = "text"
		out.Text = content
	case 3:
		out.Kind = "image"
		out.Text = "[图片]"
	case 43, 62:
		out.Kind = "video"
		out.Text = "[视频]"
	case 34:
		out.Kind = "voice"
		sec := xmlText(content, "voicelength")
		if sec != "" {
			out.Extra["voice_length"] = sec
		}
		dur := ""
		if v, err := strconv.Atoi(sec); err == nil && v > 0 {
			dur = fmt.Sprintf("%d\"", v/1000)
		}
		out.Text = fmt.Sprintf("[语音%s]", dur)
	case 47:
		out.Kind = "emoji"
		out.Text = "[动画表情]"
	case 42:
		out.Kind = "card"
		out.Text = "[名片] " + xmlText(content, "nickname")
	case 48:
		out.Kind = "location"
		title := xmlText(content, "poiname")
		if title == "" {
			title = xmlText(content, "label")
		}
		desc := xmlText(content, "poidesc")
		if desc == "" {
			desc = xmlText(content, "poiaddress")
		}
		out.Extra["title"] = title
		out.Extra["description"] = desc
		out.Extra["latitude"] = xmlText(content, "latitude")
		out.Extra["longitude"] = xmlText(content, "longitude")
		parts := make([]string, 0, 2)
		if title != "" {
			parts = append(parts, title)
		}
		if desc != "" {
			parts = append(parts, desc)
		}
		out.Text = "[位置] " + strings.Join(parts, " · ")
	case 50:
		out.Kind = "voip"
		out.Text = "[音视频通话]"
	case 10000, 10002:
		out.Kind = "system"
		out.Text = exportSystemText(content)
	case 49:
		describeExportAppMsg(out, m)
	default:
		out.Kind = "other"
		out.Text = fmt.Sprintf("[%s]", out.TypeName)
	}
}

// exportSystemText 提取系统消息的可读文本。
func exportSystemText(content string) string {
	if content == "" {
		return "[系统消息]"
	}
	if replacement := xmlText(content, "replacemsg"); replacement != "" {
		return replacement
	}
	if plain := xmlText(content, "plain"); plain != "" {
		return plain
	}
	if template := xmlText(content, "template"); template != "" {
		return template
	}
	// 纯文本系统消息（无 XML）
	if !strings.Contains(content, "<") {
		return content
	}
	if text := stripXMLTags(content); text != "" {
		return text
	}
	return "[系统消息内容不完整]"
}

// describeExportAppMsg 处理应用消息（type=49）的各子类型。
func describeExportAppMsg(out *ExportMessage, m *model.Message) {
	app := parseExportAppMsg(out.Content)
	if app == nil {
		out.Kind = "appmsg"
		out.Text = "[应用消息]"
		return
	}

	sub := app.AppMsgType
	if sub == 0 {
		sub = int(m.AppMsgType)
	}
	subName := exportAppMsgSubTypeName(sub)

	out.Extra["appmsg_type"] = sub
	out.Extra["title"] = app.Title
	out.Extra["url"] = app.URL
	out.Extra["description"] = app.Des
	out.Extra["thumbnail_url"] = app.ThumbURL
	out.Extra["source_name"] = app.SourceName
	out.Extra["source_icon_url"] = app.SourceIcon
	if app.WeAppInfo != nil {
		out.Extra["miniprogram"] = app.WeAppInfo
	}

	switch {
	case sub == 1:
		out.Kind = "text"
		out.Text = firstNonEmpty(app.Title, app.Des, out.Content)
		out.Extra = map[string]any{}

	case sub == 57:
		// 引用回复
		out.Kind = "quote"
		if app.ReferMsg != nil {
			refer := app.ReferMsg
			out.Extra["refer_from"] = refer.FromUsr
			quoteText := exportReferText(refer)
			quote := &ExportMessage{
				ServerID:   refer.SvrID,
				SenderWxID: refer.FromUsr,
				Sender:     refer.DisplayName,
				Type:       refer.Type,
				TypeName:   exportTypeName(refer.Type),
				Text:       quoteText,
				Kind:       exportReferKind(refer.Type),
				Extra:      map[string]any{},
			}
			if ts, err := strconv.ParseInt(refer.CreateTime, 10, 64); err == nil && ts > 0 {
				quote.CreateTime = ts
				quote.TimeStr = time.Unix(ts, 0).In(exportTimeZone).Format("2006-01-02 15:04:05")
			}
			out.Quote = quote
			out.Extra["reply"] = map[string]any{
				"server_id":   refer.SvrID,
				"sender":      refer.DisplayName,
				"sender_wxid": refer.FromUsr,
				"text":        quoteText,
				"type":        refer.Type,
			}
			out.Text = firstNonEmpty(app.Title, "[引用回复]")
		} else {
			out.Text = firstNonEmpty(app.Title, "[引用消息]")
		}

	case sub == 19 || sub == 20 || sub == 7 || sub == 14:
		// 合并转发聊天记录
		out.Kind = "chatrecord"
		items := app.RecordItems
		out.Extra["forward_count"] = len(items)
		preview := make([]string, 0, 3)
		for i, item := range items {
			if i >= 3 {
				break
			}
			label := item.DataDesc
			if label == "" {
				label = item.SourceName
			}
			if len(label) > 100 {
				label = label[:100]
			}
			preview = append(preview, label)
		}
		out.Extra["forward_preview"] = preview
		title := firstNonEmpty(app.Title, "转发的聊天记录")
		out.Text = "[聊天记录] " + title

		forward := &ExportForward{
			Title:  title,
			Count:  len(items),
			Total:  len(items),
			Notice: app.Des,
		}
		for _, item := range items {
			if len(forward.Preview) < 3 {
				text := item.DataDesc
				if len(text) > 100 {
					text = text[:100]
				}
				forward.Preview = append(forward.Preview, ForwardPreview{
					Sender: item.SourceName,
					Text:   text,
				})
			}
			child := &ExportMessage{
				Sender:  firstNonEmpty(item.SourceName, item.FromUser),
				SenderWxID: item.FromUser,
				Text:    item.DataDesc,
				Kind:    "text",
				Extra:   map[string]any{},
			}
			if ts, err := strconv.ParseInt(item.Time, 10, 64); err == nil && ts > 0 {
				child.CreateTime = ts
				child.TimeStr = time.Unix(ts, 0).In(exportTimeZone).Format("2006-01-02 15:04:05")
			}
			forward.Messages = append(forward.Messages, child)
		}
		out.Forward = forward

	case sub == 6:
		// 文件附件
		out.Kind = "file"
		fname := app.Title
		size := ""
		if app.AppAttach != nil {
			if app.AppAttach.FileName != "" {
				fname = app.AppAttach.FileName
			}
			size = app.AppAttach.TotalLen
		}
		out.Extra["filename"] = fname
		out.Extra["filesize"] = size
		out.Text = fmt.Sprintf("[文件] %s", firstNonEmpty(fname, app.Des))

	case sub == 8:
		out.Kind = "emoji"
		out.Text = firstNonEmpty(app.Title, "[动画表情]")

	case sub == 2000 || sub == 2001 || sub == 2003:
		// 转账与红包：保留展示字段，丢弃可执行的支付链接
		delete(out.Extra, "url")
		pay := app.WcPayInfo
		if sub == 2000 || (pay != nil && (pay.PaySubType != "" || pay.FeeDesc != "")) {
			out.Kind = "transfer"
			amount := ""
			memo := ""
			statusText := ""
			if pay != nil {
				amount = pay.FeeDesc
				memo = pay.PayMemo
				statusText = firstNonEmpty(pay.ReceiverTitle, pay.SenderTitle)
			}
			out.Extra["transfer"] = map[string]any{
				"amount":      amount,
				"status_text": statusText,
				"memo":        memo,
			}
			parts := make([]string, 0, 3)
			for _, v := range []string{amount, statusText, memo} {
				if v != "" {
					parts = append(parts, v)
				}
			}
			out.Text = "[微信转账] " + strings.Join(parts, " · ")
		} else {
			out.Kind = "hongbao"
			senderTitle := ""
			if pay != nil {
				senderTitle = pay.SenderTitle
			}
			out.Text = "[微信红包] " + firstNonEmpty(app.Title, senderTitle, app.Des)
		}

	default:
		// 链接、小程序、直播、群公告等
		simple := map[int]struct {
			kind  string
			label string
		}{
			5:  {"link", "[链接]"},
			33: {"miniprogram", "[小程序]"},
			36: {"miniprogram", "[小程序]"},
			44: {"miniprogram", "[小程序]"},
			63: {"live", "[直播]"},
			88: {"live", "[直播]"},
			51: {"live", "[直播]"},
			11: {"live", "[直播]"},
			87: {"announce", "[群公告]"},
		}
		if s, ok := simple[sub]; ok {
			out.Kind = s.kind
			tail := joinNonEmpty(" · ", app.Title, app.Des, app.URL)
			if s.kind == "miniprogram" && app.WeAppInfo != nil {
				tail += "\n" + joinNonEmpty(" · ", app.WeAppInfo["appid"], app.WeAppInfo["username"], app.WeAppInfo["page_path"])
			}
			out.Text = strings.TrimSpace(s.label + " " + tail)
			return
		}
		out.Kind = "appmsg"
		out.Text = strings.TrimSpace(fmt.Sprintf("[%s] %s %s", subName, app.Title, app.Des))
	}
}

// exportReferKind 引用消息的 kind。
func exportReferKind(t int) string {
	switch t {
	case 1:
		return "text"
	case 3:
		return "image"
	case 34:
		return "voice"
	case 43, 62:
		return "video"
	case 47:
		return "emoji"
	case 42:
		return "card"
	case 48:
		return "location"
	case 49:
		return "appmsg"
	case 10000, 10002:
		return "system"
	default:
		return "other"
	}
}

// exportReferText 引用消息的可读文本。
func exportReferText(refer *exportReferMsg) string {
	switch refer.Type {
	case 1:
		return refer.Content
	case 3:
		return "[图片]"
	case 34:
		return "[语音]"
	case 43, 62:
		return "[视频]"
	case 47:
		return "[动画表情]"
	case 42:
		return "[名片] " + xmlText(refer.Content, "nickname")
	case 48:
		return "[位置]"
	case 10000, 10002:
		return exportSystemText(refer.Content)
	case 49:
		if app := parseExportAppMsg(refer.Content); app != nil {
			return firstNonEmpty(app.Title, app.Des, "[应用消息]")
		}
		return "[应用消息]"
	default:
		if text := stripXMLTags(refer.Content); text != "" {
			return text
		}
		return "[消息]"
	}
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func joinNonEmpty(sep string, values ...string) string {
	parts := make([]string, 0, len(values))
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			parts = append(parts, v)
		}
	}
	return strings.Join(parts, sep)
}

// ExportMessageTree 遍历消息及其引用的子消息，用于批量处理资源路径。
func ExportMessageTree(msg *ExportMessage) []*ExportMessage {
	out := []*ExportMessage{msg}
	if msg.Quote != nil {
		out = append(out, ExportMessageTree(msg.Quote)...)
	}
	if msg.Forward != nil {
		for _, child := range msg.Forward.Messages {
			out = append(out, ExportMessageTree(child)...)
		}
	}
	return out
}

// 保留 xml 包引用，供将来扩展解析结构体使用。
var _ = xml.Name{}
