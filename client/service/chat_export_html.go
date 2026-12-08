package service

import (
	"bufio"
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

//go:embed export_assets/*
var exportAssets embed.FS

// exportViewerTemplate 读取内嵌的离线查看器模板。
func exportViewerTemplate() (string, error) {
	raw, err := exportAssets.ReadFile("export_assets/viewer.html")
	if err != nil {
		return "", fmt.Errorf("读取查看器模板失败: %w", err)
	}
	template := string(raw)

	// 内联样式与脚本，语义对齐 Moect core/themes.py 的 archive_viewer_template
	markers := []struct {
		marker string
		asset  string
	}{
		{"__ARCHIVE_SHELL_CSS__", "archive-shell.css"},
		{"__ARCHIVE_SHELL__", "archive-shell.js"},
		{"__ARCHIVE_GLASS__", "glass.css"},
		{"__DATE_RANGE_PICKER__", "date-range-picker.js"},
		{"__ARCHIVE_PRINT__", "archive-print.js"},
		{"__ARCHIVE_MEDIA__", "archive-media.js"},
		{"__INLINE_FACES__", "inline-faces.js"},
	}
	for _, item := range markers {
		if !strings.Contains(template, item.marker) {
			continue
		}
		content, err := exportAssets.ReadFile("export_assets/" + item.asset)
		if err != nil {
			return "", fmt.Errorf("读取查看器资源 %s 失败: %w", item.asset, err)
		}
		template = strings.ReplaceAll(template, item.marker, string(content))
	}

	// 归档固定使用浅色模式
	template = strings.ReplaceAll(template, "__ARCHIVE_MODE__", "light")
	return template, nil
}

// exportHTMLChunk HTML 分片信息。
type exportHTMLChunk struct {
	File      string `json:"file"`
	Count     int    `json:"count"`
	StartTime int64  `json:"start_time"`
	EndTime   int64  `json:"end_time"`
}

// writeExportHTMLChunks 把消息写成 window.__wxChunk 分片文件。
// 分片规则对齐 Moect：单片不超过 4MB 或 500 条。
func writeExportHTMLChunks(outDir, prefix string, messages []*ExportMessage) ([]exportHTMLChunk, int, error) {
	var chunks []exportHTMLChunk
	var parts []string
	var stamps []int64
	size := 0
	count := 0

	flush := func() error {
		if len(parts) == 0 {
			return nil
		}
		filename := fmt.Sprintf("%s%06d.js", prefix, len(chunks)+1)
		file, err := os.Create(filepath.Join(outDir, filename))
		if err != nil {
			return fmt.Errorf("创建分片文件失败: %w", err)
		}
		writer := bufio.NewWriterSize(file, 256*1024)
		if _, err := writer.WriteString("window.__wxChunk=[" + strings.Join(parts, ", ") + "];"); err != nil {
			file.Close()
			return err
		}
		if err := writer.Flush(); err != nil {
			file.Close()
			return err
		}
		file.Close()

		chunk := exportHTMLChunk{File: filename, Count: len(parts)}
		if len(stamps) > 0 {
			chunk.StartTime = minInt64(stamps)
			chunk.EndTime = maxInt64(stamps)
		}
		chunks = append(chunks, chunk)
		parts = parts[:0]
		stamps = stamps[:0]
		size = 0
		return nil
	}

	for _, msg := range messages {
		encoded, err := json.Marshal(exportCleanMessage(msg))
		if err != nil {
			continue
		}
		length := len(encoded)
		if len(parts) > 0 && (size+length > 4*1024*1024 || len(parts) >= 500) {
			if err := flush(); err != nil {
				return chunks, count, err
			}
		}
		parts = append(parts, string(encoded))
		stamps = append(stamps, msg.CreateTime)
		size += length
		count++
	}

	if err := flush(); err != nil {
		return chunks, count, err
	}
	return chunks, count, nil
}

// writeExportHTML 生成可离线浏览的 HTML 归档。
// outDir 为会话目录，manifest 通过 __MANIFEST__ 注入模板。
func writeExportHTML(
	outDir string,
	meta ExportMetadata,
	messages []*ExportMessage,
	resourceSummary map[string]any,
) (string, int, error) {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return "", 0, fmt.Errorf("创建 HTML 目录失败: %w", err)
	}

	template, err := exportViewerTemplate()
	if err != nil {
		return "", 0, err
	}

	chunks, count, err := writeExportHTMLChunks(outDir, "c", messages)
	if err != nil {
		return "", count, err
	}

	manifest := map[string]any{
		"application":      meta.Application,
		"version":          meta.Version,
		"session":          meta.Session,
		"name":             meta.Name,
		"exported_at":      meta.ExportedAt,
		"time_zone":        meta.TimeZone,
		"export_options":   meta.ExportOptions,
		"demo":             meta.Demo,
		"filters":          meta.Filters,
		"count":            count,
		"chunks":           chunks,
		"resource_summary": resourceSummary,
	}

	config, err := json.Marshal(manifest)
	if err != nil {
		return "", count, fmt.Errorf("序列化 manifest 失败: %w", err)
	}
	// 防止内联脚本被 </script> 截断
	configStr := strings.ReplaceAll(string(config), "<", `\u003c`)

	html := strings.ReplaceAll(template, "__MANIFEST__", configStr)
	// 追加时间范围提示，避免用户选到没有消息的日期时只看到空白
	html = injectExportRangeHint(html)
	indexPath := filepath.Join(outDir, "index.html")
	if err := os.WriteFile(indexPath, []byte(html), 0o644); err != nil {
		return "", count, fmt.Errorf("写入 index.html 失败: %w", err)
	}
	return indexPath, count, nil
}

// exportRangeHintScript 在页头显示本归档的消息时间范围，
// 并在筛选结果为空时把范围一并提示出来，避免用户误以为页面坏了。
//
// 依赖 viewer.html 顶层的 const manifest，因此必须在主脚本之后执行。
const exportRangeHintScript = `<script>
(function(){
  try{
    if(typeof manifest==='undefined'||!manifest||!Array.isArray(manifest.chunks)||!manifest.chunks.length)return;
    var pad=function(n){return (n<10?'0':'')+n};
    var fmt=function(ts){var d=new Date(ts*1000);return d.getFullYear()+'-'+pad(d.getMonth()+1)+'-'+pad(d.getDate())+' '+pad(d.getHours())+':'+pad(d.getMinutes())};
    var s=Infinity,e=-Infinity;
    manifest.chunks.forEach(function(c){
      if(typeof c.start_time==='number'&&c.start_time<s)s=c.start_time;
      if(typeof c.end_time==='number'&&c.end_time>e)e=c.end_time;
    });
    if(!isFinite(s)||!isFinite(e))return;
    var range=fmt(s)+' 至 '+fmt(e);
    var meta=document.querySelector('#meta');
    if(meta&&meta.parentNode){
      var line=document.createElement('div');
      line.className='archive-range-hint';
      line.style.cssText='font-size:12px;color:#6b7280;margin-top:4px';
      line.textContent='本归档消息时间范围：'+range;
      meta.insertAdjacentElement('afterend',line);
    }
    var notice=document.querySelector('#notice');
    if(!notice)return;
    var mark=function(){
      var t=notice.textContent||'';
      if(t.indexOf('没有匹配的消息')===0&&t.indexOf('本归档消息时间范围')<0){
        notice.textContent=t+' · 本归档消息时间范围：'+range+'（请在该范围内选择日期）';
      }
    };
    new MutationObserver(mark).observe(notice,{childList:true,characterData:true,subtree:true});
    mark();
  }catch(err){}
})();
</script>
`

// injectExportRangeHint 把提示脚本插到 </html> 之前。
func injectExportRangeHint(html string) string {
	if idx := strings.LastIndex(html, "</html>"); idx >= 0 {
		return html[:idx] + exportRangeHintScript + html[idx:]
	}
	return html + exportRangeHintScript
}

func minInt64(values []int64) int64 {
	if len(values) == 0 {
		return 0
	}
	out := values[0]
	for _, v := range values[1:] {
		if v < out {
			out = v
		}
	}
	return out
}

func maxInt64(values []int64) int64 {
	if len(values) == 0 {
		return 0
	}
	out := values[0]
	for _, v := range values[1:] {
		if v > out {
			out = v
		}
	}
	return out
}
