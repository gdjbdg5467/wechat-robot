package service

import (
	"archive/zip"
	"context"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// ============================================================================
// 聊天记录导出：媒体资源下载与打包
// ============================================================================

// ExportMediaOptions 媒体下载选项。
type ExportMediaOptions struct {
	// Enabled 是否下载媒体。
	Enabled bool
	// Concurrency 并发下载数。
	Concurrency int
	// Timeout 单个资源下载超时。
	Timeout time.Duration
	// MaxBytes 单个资源体积上限，超出则跳过。
	MaxBytes int64
}

// DefaultExportMediaOptions 默认媒体下载选项。
func DefaultExportMediaOptions() ExportMediaOptions {
	return ExportMediaOptions{
		Enabled:     true,
		Concurrency: 4,
		Timeout:     60 * time.Second,
		MaxBytes:    512 * 1024 * 1024,
	}
}

// exportMediaCandidate 待下载的媒体候选。
type exportMediaCandidate struct {
	msg      *ExportMessage
	kind     string
	role     string
	name     string
	url      string
	identity string
}

// collectExportMediaCandidates 从消息树中收集可下载的媒体地址。
func collectExportMediaCandidates(messages []*ExportMessage) []exportMediaCandidate {
	var out []exportMediaCandidate
	seen := map[string]bool{}

	add := func(msg *ExportMessage, kind, role, name, rawURL string) {
		rawURL = strings.TrimSpace(rawURL)
		if rawURL == "" || !strings.HasPrefix(strings.ToLower(rawURL), "http") {
			return
		}
		if seen[rawURL] {
			return
		}
		seen[rawURL] = true
		out = append(out, exportMediaCandidate{
			msg:      msg,
			kind:     kind,
			role:     role,
			name:     name,
			url:      rawURL,
			identity: exportMediaIdentity(rawURL),
		})
	}

	for _, msg := range messages {
		for _, item := range ExportMessageTree(msg) {
			extra := item.Extra
			if extra == nil {
				extra = map[string]any{}
			}
			thumbURL, _ := extra["thumbnail_url"].(string)

			switch item.Kind {
			case "image", "emoji":
				add(item, "image", "main", "", exportFirstMediaURL(item))
				if thumbURL != "" {
					add(item, "image", "thumbnail", "缩略图", thumbURL)
				}
			case "video":
				add(item, "video", "main", "", exportFirstMediaURL(item))
				if thumbURL != "" {
					add(item, "image", "thumbnail", "封面", thumbURL)
				}
			case "voice":
				add(item, "audio", "main", "", exportFirstMediaURL(item))
			case "file":
				name, _ := extra["filename"].(string)
				add(item, "file", "main", name, exportFirstMediaURL(item))
			default:
				// 链接卡片等只保留缩略图
				if thumbURL != "" {
					add(item, "image", "thumbnail", "缩略图", thumbURL)
				}
			}
		}
	}
	return out
}

// exportFirstMediaURL 取消息的主媒体地址。
// 机器人端媒体存的是 attachment_url，这里兼容 extra 中的地址。
func exportFirstMediaURL(msg *ExportMessage) string {
	if msg.AttachmentURL != "" {
		return msg.AttachmentURL
	}
	if extra := msg.Extra; extra != nil {
		for _, key := range []string{"media_url", "url", "cdn_url"} {
			if v, ok := extra[key].(string); ok && v != "" {
				return v
			}
		}
	}
	return ""
}

// exportMediaIdentity 生成资源文件标识，用于去重与命名。
func exportMediaIdentity(rawURL string) string {
	sum := md5.Sum([]byte(rawURL))
	return hex.EncodeToString(sum[:])[:24]
}

// exportMediaExtension 根据 URL 与 Content-Type 推断扩展名。
func exportMediaExtension(rawURL, contentType string) string {
	if parsed, err := url.Parse(rawURL); err == nil {
		ext := strings.ToLower(path.Ext(parsed.Path))
		if ext != "" && len(ext) <= 6 && !strings.Contains(ext, "?") {
			return ext
		}
	}
	switch {
	case strings.Contains(contentType, "jpeg"), strings.Contains(contentType, "jpg"):
		return ".jpg"
	case strings.Contains(contentType, "png"):
		return ".png"
	case strings.Contains(contentType, "gif"):
		return ".gif"
	case strings.Contains(contentType, "webp"):
		return ".webp"
	case strings.Contains(contentType, "mp4"):
		return ".mp4"
	case strings.Contains(contentType, "mpeg"), strings.Contains(contentType, "mp3"):
		return ".mp3"
	case strings.Contains(contentType, "wav"):
		return ".wav"
	case strings.Contains(contentType, "silk"):
		return ".silk"
	case strings.Contains(contentType, "pdf"):
		return ".pdf"
	case strings.Contains(contentType, "zip"):
		return ".zip"
	default:
		return ".bin"
	}
}

// exportMediaCategory 资源落盘子目录。
func exportMediaCategory(kind string) string {
	switch kind {
	case "image":
		return "images"
	case "video":
		return "videos"
	case "audio":
		return "audios"
	case "file":
		return "files"
	default:
		return "others"
	}
}

// downloadExportMedia 下载消息引用的媒体到 outDir/resources 下。
// 返回资源统计信息；下载失败的资源会在对应消息上写 resource_notice。
func downloadExportMedia(
	ctx context.Context,
	outDir string,
	messages []*ExportMessage,
	opts ExportMediaOptions,
) map[string]any {
	stats := map[string]any{
		"total":      0,
		"available":  0,
		"failed":     0,
		"skipped":    0,
		"bytes":      int64(0),
		"by_kind":    map[string]int{},
	}

	candidates := collectExportMediaCandidates(messages)
	stats["total"] = len(candidates)
	if !opts.Enabled || len(candidates) == 0 {
		if !opts.Enabled {
			stats["skipped"] = len(candidates)
		}
		return stats
	}

	concurrency := opts.Concurrency
	if concurrency <= 0 {
		concurrency = 4
	}
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = 60 * time.Second
	}

	client := &http.Client{Timeout: timeout}
	sem := make(chan struct{}, concurrency)
	var wg sync.WaitGroup
	var mu sync.Mutex

	for _, candidate := range candidates {
		wg.Add(1)
		go func(c exportMediaCandidate) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			resource, err := downloadExportResource(ctx, client, outDir, c, opts.MaxBytes)
			mu.Lock()
			defer mu.Unlock()

			byKind, _ := stats["by_kind"].(map[string]int)
			if err != nil {
				stats["failed"] = stats["failed"].(int) + 1
				// 记录到消息上，便于导出文件里体现
				c.msg.ResourceStatus = "unavailable"
				if c.msg.ResourceNotice == "" {
					c.msg.ResourceNotice = fmt.Sprintf("%s下载失败: %v", exportMediaLabel(c.kind), err)
				}
				return
			}
			if resource == nil {
				stats["skipped"] = stats["skipped"].(int) + 1
				return
			}
			c.msg.Resources = append(c.msg.Resources, *resource)
			stats["available"] = stats["available"].(int) + 1
			stats["bytes"] = stats["bytes"].(int64) + resource.Size
			byKind[c.kind]++
			stats["by_kind"] = byKind
		}(candidate)
	}
	wg.Wait()

	// 失败时补一个占位资源，避免查看器里图片位置空白
	for _, msg := range messages {
		for _, item := range ExportMessageTree(msg) {
			switch item.Kind {
			case "image", "emoji", "video", "voice", "file":
				if len(item.Resources) == 0 && item.ResourceStatus == "" {
					item.ResourceStatus = "unavailable"
				}
			}
		}
	}

	return stats
}

func exportMediaLabel(kind string) string {
	switch kind {
	case "image":
		return "图片"
	case "video":
		return "视频"
	case "audio":
		return "语音"
	case "file":
		return "文件"
	default:
		return "资源"
	}
}

// downloadExportResource 下载单个资源并落盘。
func downloadExportResource(
	ctx context.Context,
	client *http.Client,
	outDir string,
	candidate exportMediaCandidate,
	maxBytes int64,
) (*ExportResource, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, candidate.url, nil)
	if err != nil {
		return nil, fmt.Errorf("构造请求失败: %w", err)
	}
	req.Header.Set("User-Agent", "Mozilla/5.0")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusPartialContent {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	contentType := resp.Header.Get("Content-Type")
	ext := exportMediaExtension(candidate.url, contentType)
	category := exportMediaCategory(candidate.kind)
	dir := filepath.Join(outDir, "resources", category)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("创建资源目录失败: %w", err)
	}

	name := candidate.name
	if name == "" {
		name = candidate.identity + ext
	} else if filepath.Ext(name) == "" {
		name += ext
	}
	// 文件名里可能有路径分隔符，统一净化
	name = ExportSafeName(name)

	relPath := path.Join("resources", category, candidate.identity+ext)
	absPath := filepath.Join(outDir, filepath.FromSlash(relPath))

	file, err := os.Create(absPath)
	if err != nil {
		return nil, fmt.Errorf("创建资源文件失败: %w", err)
	}
	defer file.Close()

	var reader io.Reader = resp.Body
	if maxBytes > 0 {
		reader = io.LimitReader(resp.Body, maxBytes+1)
	}
	written, err := io.Copy(file, reader)
	if err != nil {
		os.Remove(absPath)
		return nil, fmt.Errorf("写入失败: %w", err)
	}
	if maxBytes > 0 && written > maxBytes {
		os.Remove(absPath)
		return nil, fmt.Errorf("超过体积上限 %dMB", maxBytes/(1024*1024))
	}

	return &ExportResource{
		Kind:   candidate.kind,
		Path:   relPath,
		Name:   name,
		Status: "available",
		Role:   candidate.role,
		Size:   written,
	}, nil
}

// ExportZipDirectory 把目录打包成 ZIP。
func ExportZipDirectory(sourceDir, zipPath string) error {
	file, err := os.Create(zipPath)
	if err != nil {
		return fmt.Errorf("创建压缩包失败: %w", err)
	}
	defer file.Close()

	writer := zip.NewWriter(file)
	defer writer.Close()

	baseDir := filepath.Dir(sourceDir)
	return filepath.Walk(sourceDir, func(currentPath string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(baseDir, currentPath)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)

		header, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		header.Name = rel
		header.Method = zip.Deflate

		target, err := writer.CreateHeader(header)
		if err != nil {
			return err
		}
		source, err := os.Open(currentPath)
		if err != nil {
			return err
		}
		defer source.Close()
		_, err = io.Copy(target, source)
		return err
	})
}
