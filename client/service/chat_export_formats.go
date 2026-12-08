package service

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// ============================================================================
// 聊天记录导出：文本类格式写入器（json / jsonl / txt / csv / md）
// 语义对齐 Moect core/exporting.py
// ============================================================================

var (
	markdownInlineRe = regexp.MustCompile(`([\\` + "`" + `*_{}\[\]<>!#&|~])`)
	markdownBlockRe  = regexp.MustCompile(`(?m)^([ ]{0,3})([=+-]|[0-9]{1,9}[.)])`)
	markdownURLRe    = regexp.MustCompile("(?i)https?://[^\\s\\x00-\\x1f<>\"`，。！？、；：“”]+")
	csvFormulaRe     = regexp.MustCompile("^[\\s\ufeff]*[=+\\-@＝＋－＠]")
	decimalIDRe      = regexp.MustCompile(`-?[0-9]+`)
	unsafeNameRe     = regexp.MustCompile(`[\\/:*?"<>|\x00-\x1f]`)
)

var windowsDeviceNames = map[string]bool{
	"CON": true, "PRN": true, "AUX": true, "NUL": true,
	"CONIN$": true, "CONOUT$": true,
	"COM1": true, "COM2": true, "COM3": true, "COM4": true, "COM5": true,
	"COM6": true, "COM7": true, "COM8": true, "COM9": true,
	"LPT1": true, "LPT2": true, "LPT3": true, "LPT4": true, "LPT5": true,
	"LPT6": true, "LPT7": true, "LPT8": true, "LPT9": true,
}

// ExportSafeName 生成安全的文件名，等价于 Moect 的 safe_name。
// 截断按字符（rune）而非字节，避免把中文截成半个字符导致文件名乱码。
func ExportSafeName(value string) string {
	text := unsafeNameRe.ReplaceAllString(value, "_")
	text = strings.Trim(text, " .")
	text = truncateRunes(text, 70)
	text = strings.TrimRight(text, " .")
	if text == "" {
		return "chat"
	}
	head := text
	if idx := strings.Index(head, "."); idx >= 0 {
		head = head[:idx]
	}
	if windowsDeviceNames[strings.ToUpper(strings.TrimRight(head, " "))] {
		text = "_" + text
	}
	return text
}

// truncateRunes 按字符数截断字符串。
func truncateRunes(value string, limit int) string {
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	return string(runes[:limit])
}

// ExportFolderName 生成导出目录名：可读名称 + 会话标识 + 时间戳。
func ExportFolderName(name, uid string, now string) string {
	if now == "" {
		now = time.Now().In(exportTimeZone).Format("2006-01-02_15-04-05")
	}
	n := truncateRunes(ExportSafeName(name), 36)
	u := truncateRunes(ExportSafeName(uid), 42)
	return n + "_" + u + "_" + now
}

// markdownEscape 转义 Markdown 行内与块级特殊字符。
func markdownEscape(value string) string {
	text := markdownInlineRe.ReplaceAllString(value, `\$1`)
	return markdownBlockRe.ReplaceAllStringFunc(text, func(m string) string {
		groups := markdownBlockRe.FindStringSubmatch(m)
		if len(groups) < 3 {
			return m
		}
		marker := groups[2]
		return groups[1] + marker[:len(marker)-1] + `\` + marker[len(marker)-1:]
	})
}

// markdownText 处理换行、自动链接与缩进，等价于 Moect 的 markdown_text。
func markdownText(value string) string {
	value = strings.ReplaceAll(value, "\r\n", "\n")
	value = strings.ReplaceAll(value, "\r", "\n")

	var parts []string
	start := 0
	for _, match := range markdownURLRe.FindAllStringIndex(value, -1) {
		url := value[match[0]:match[1]]
		url = strings.TrimRight(url, ".,:;!?）】")
		for _, pair := range [][2]string{{"(", ")"}, {"[", "]"}} {
			opening, closing := pair[0], pair[1]
			surplus := strings.Count(url, closing) - strings.Count(url, opening)
			trimmed := len(url) - len(strings.TrimRight(url, closing))
			if surplus > trimmed {
				surplus = trimmed
			}
			if surplus > 0 {
				url = url[:len(url)-surplus]
			}
		}
		if strings.HasSuffix(url, "://") {
			continue
		}
		parts = append(parts, markdownEscape(value[start:match[0]]), "<"+url+">")
		start = match[0] + len(url)
	}
	parts = append(parts, markdownEscape(value[start:]))
	joined := strings.Join(parts, "")

	// 行首缩进转为不换行空格。
	// Go 的 regexp 不支持前瞻断言，这里逐行处理：
	// 只转换「后面还有非空白字符」的行首空白，等价于 Moect 的 (?=[^ \t\n])。
	lines := strings.Split(joined, "\n")
	for i, line := range lines {
		trimmed := strings.TrimLeft(line, " \t")
		if trimmed == "" {
			continue
		}
		indent := line[:len(line)-len(trimmed)]
		expanded := strings.ReplaceAll(indent, "\t", "    ")
		lines[i] = strings.Repeat("&#160;", len(expanded)) + trimmed
	}
	joined = strings.Join(lines, "\n")
	return strings.ReplaceAll(joined, "\n", "  \n")
}

// markdownAttachment 生成 Markdown 附件链接。
func markdownAttachment(label, path string, image bool) string {
	prefix := ""
	if image {
		prefix = "!"
	}
	return prefix + "[" + markdownEscape(label) + "](<" + path + ">)"
}

// ExportReadableText 生成消息的可读文本，语义对齐 Moect 的 readable_text。
func ExportReadableText(msg *ExportMessage, markdown bool) string {
	text := msg.Text
	extra := msg.Extra
	if extra == nil {
		extra = map[string]any{}
	}

	url, _ := extra["url"].(string)
	kind := msg.Kind

	if kind == "link" || kind == "miniprogram" {
		var details []string
		if desc, ok := extra["description"].(string); ok && desc != "" {
			details = append(details, desc)
		}
		lower := strings.ToLower(url)
		if strings.HasPrefix(lower, "https://") || strings.HasPrefix(lower, "http://") {
			details = append(details, url)
		}
		if kind == "miniprogram" {
			if mini, ok := extra["miniprogram"].(map[string]string); ok {
				for _, key := range []string{"appid", "username", "page_path"} {
					if v := mini[key]; v != "" {
						details = append(details, v)
					}
				}
			}
		}
		for _, detail := range details {
			if detail != "" && !strings.Contains(text, detail) {
				if text != "" {
					text += "\n"
				}
				text += detail
			}
		}
	}

	display := func(s string) string {
		if markdown {
			return markdownEscape(s)
		}
		return s
	}
	if markdown {
		text = markdownText(text)
	}

	separator := "\n"
	if markdown {
		separator = "\n\n"
	}

	// 引用回复
	if reply := msg.Quote; reply != nil {
		reference := ExportReadableText(reply, markdown)
		prefix := "↳ "
		indent := "\n  "
		if markdown {
			prefix = "> "
			indent = "\n> "
		}
		text += separator + prefix + display(reply.Sender) + ": " + strings.ReplaceAll(reference, "\n", indent)
	}

	// 合并转发
	if forward := msg.Forward; forward != nil {
		title := forward.Title
		if title == "" {
			title = "转发的聊天记录"
		}
		text += separator + "【" + display(title) + "】"
		for _, child := range forward.Messages {
			text += separator + "[" + display(child.TimeStr) + "] " + display(child.Sender)
			if markdown {
				text += "  \n"
			} else {
				text += "\n"
			}
			text += ExportReadableText(child, markdown)
		}
		if forward.Notice != "" {
			text += separator + display(forward.Notice)
		}
	}

	// 媒体资源
	for _, resource := range msg.Resources {
		if markdown {
			label := resource.Name
			isImage := resource.Kind == "image" && resource.Status == "available"
			if isImage {
				label = "图片"
			}
			text += separator + markdownAttachment(label, resource.Path, isImage)
		} else {
			text += "\n" + resource.Path
		}
	}

	if msg.ResourceNotice != "" {
		text += separator + display(msg.ResourceNotice)
	}

	return text
}

// exportCSVCell 防止 CSV 公式注入。
func exportCSVCell(value string) string {
	if csvFormulaRe.MatchString(value) {
		return "'" + value
	}
	return value
}

// exportPortablePaths 把消息树里的头像与资源路径改成相对导出文档的路径。
func exportPortablePaths(msg *ExportMessage, prefix string) {
	for _, item := range ExportMessageTree(msg) {
		if item.Avatar != "" {
			item.Avatar = prefix + item.Avatar
		}
		for i := range item.Resources {
			item.Resources[i].Path = prefix + item.Resources[i].Path
		}
	}
}

// exportCleanMessage 去掉内部字段，供 JSON 输出。
func exportCleanMessage(msg *ExportMessage) map[string]any {
	raw, err := json.Marshal(msg)
	if err != nil {
		return map[string]any{}
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		return map[string]any{}
	}
	// content 字段已在结构体上标记 json:"-"，这里兜底移除
	delete(out, "content")
	delete(out, "packed_hex")
	return out
}

// ExportMetadata 导出元数据，字段对齐 Moect。
type ExportMetadata struct {
	Application   string         `json:"application"`
	Version       string         `json:"version"`
	Session       string         `json:"session"`
	Name          string         `json:"name"`
	ExportedAt    string         `json:"exported_at"`
	TimeZone      string         `json:"time_zone"`
	ExportOptions map[string]any `json:"export_options"`
	Demo          bool           `json:"demo"`
	Filters       map[string]any `json:"filters"`
}

// writeExportTextFormats 写出 json/jsonl/txt/csv/md 五种文本格式。
// folder 为导出根目录，stem 为文件名前缀，outDirName 为资源目录名。
func writeExportTextFormats(
	format string,
	folder string,
	stem string,
	outDirName string,
	title string,
	meta ExportMetadata,
	messages []*ExportMessage,
) (string, int, error) {
	path := filepath.Join(folder, stem+"."+format)
	file, err := os.Create(path)
	if err != nil {
		return "", 0, fmt.Errorf("创建导出文件失败: %w", err)
	}
	defer file.Close()

	writer := bufio.NewWriterSize(file, 256*1024)
	defer writer.Flush()

	metaJSON, err := json.Marshal(meta)
	if err != nil {
		return "", 0, fmt.Errorf("序列化元数据失败: %w", err)
	}

	count := 0
	switch format {
	case "json":
		if _, err := writer.WriteString(`{"metadata":` + string(metaJSON) + `,"messages":[`); err != nil {
			return "", 0, err
		}
	case "jsonl":
		line, _ := json.Marshal(map[string]any{"metadata": meta})
		if _, err := writer.WriteString(string(line) + "\n"); err != nil {
			return "", 0, err
		}
	case "txt", "md":
		heading := title
		if format == "md" {
			heading = "# " + markdownEscape(title)
		}
		if _, err := writer.WriteString(heading + "\n由 " + meta.Application + " 导出\n\n"); err != nil {
			return "", 0, err
		}
	case "csv":
		// CSV 需要 UTF-8 BOM 才能在 Excel 中正确显示中文
		if _, err := writer.WriteString("\ufeff"); err != nil {
			return "", 0, err
		}
	}

	var csvWriter *csv.Writer
	if format == "csv" {
		csvWriter = csv.NewWriter(writer)
		if err := csvWriter.Write([]string{"时间", "会话", "发送者", "类型", "内容", "消息ID"}); err != nil {
			return "", 0, err
		}
	}

	prefix := outDirName + "/"
	for _, msg := range messages {
		exportPortablePaths(msg, prefix)

		switch format {
		case "json":
			body, err := json.Marshal(exportCleanMessage(msg))
			if err != nil {
				continue
			}
			if count > 0 {
				if _, err := writer.WriteString(","); err != nil {
					return "", count, err
				}
			}
			if _, err := writer.Write(body); err != nil {
				return "", count, err
			}
		case "jsonl":
			body, err := json.Marshal(exportCleanMessage(msg))
			if err != nil {
				continue
			}
			if _, err := writer.Write(body); err != nil {
				return "", count, err
			}
			if _, err := writer.WriteString("\n"); err != nil {
				return "", count, err
			}
		case "csv":
			identifier := msg.ServerID
			idCell := identifier
			if !decimalIDRe.MatchString(identifier) {
				idCell = exportCSVCell(identifier)
			}
			row := []string{
				exportCSVCell(msg.TimeStr),
				exportCSVCell(title),
				exportCSVCell(msg.Sender),
				exportCSVCell(msg.TypeName),
				exportCSVCell(ExportReadableText(msg, false)),
				idCell,
			}
			if err := csvWriter.Write(row); err != nil {
				return "", count, err
			}
		case "md":
			sender := markdownEscape(msg.Sender)
			stamp := markdownEscape(msg.TimeStr)
			if _, err := writer.WriteString(fmt.Sprintf("[%s] %s  \n%s\n\n", stamp, sender, ExportReadableText(msg, true))); err != nil {
				return "", count, err
			}
		default: // txt
			if _, err := writer.WriteString(fmt.Sprintf("[%s] %s\n%s\n\n", msg.TimeStr, msg.Sender, ExportReadableText(msg, false))); err != nil {
				return "", count, err
			}
		}
		count++
	}

	if format == "csv" {
		csvWriter.Flush()
		if err := csvWriter.Error(); err != nil {
			return "", count, err
		}
	}
	if format == "json" {
		if _, err := writer.WriteString(`],"count":` + fmt.Sprintf("%d", count) + `}`); err != nil {
			return "", count, err
		}
	}

	if err := writer.Flush(); err != nil {
		return "", count, err
	}
	return path, count, nil
}
