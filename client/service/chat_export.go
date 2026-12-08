package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gorm.io/gorm"

	"wechat-robot-client/model"
	"wechat-robot-client/vars"
)

// ============================================================================
// 聊天记录导出：主服务
// ============================================================================

// ExportAppName 导出元数据里的应用名。
const ExportAppName = "wechat-robot-client"

// ExportAppVersion 导出元数据里的版本号。
const ExportAppVersion = "1.0.0"

// ExportFormats 支持的导出格式，与 Moect 保持一致。
var ExportFormats = []string{"html", "json", "jsonl", "txt", "csv", "md", "xlsx"}

// IsExportFormat 判断格式是否受支持。
func IsExportFormat(format string) bool {
	format = strings.ToLower(strings.TrimSpace(format))
	for _, f := range ExportFormats {
		if f == format {
			return true
		}
	}
	return false
}

// ChatExportRequest 导出请求。
type ChatExportRequest struct {
	// Session 目标会话的微信 ID（好友 wxid 或群 xxx@chatroom）。
	Session string
	// Display 会话显示名，用于文件名与标题。
	Display string
	// Format 导出格式。
	Format string
	// StartTime / EndTime 时间范围（unix 秒），0 表示不限。
	StartTime int64
	EndTime   int64
	// WithMedia 是否下载媒体附件。
	WithMedia bool
	// OutputRoot 导出根目录，为空时使用默认目录。
	OutputRoot string
}

// ChatExportResult 导出结果。
type ChatExportResult struct {
	Name            string         `json:"name"`
	Count           int            `json:"count"`
	Format          string         `json:"format"`
	Path            string         `json:"path"`
	ZipPath         string         `json:"zip_path"`
	StartTime       int64          `json:"start_time"`
	EndTime         int64          `json:"end_time"`
	ResourceSummary map[string]any `json:"resource_summary"`
}

// ChatExportService 聊天记录导出服务。
type ChatExportService struct {
	ctx context.Context
	db  *gorm.DB
}

// NewChatExportService 创建导出服务。
func NewChatExportService(ctx context.Context, db *gorm.DB) *ChatExportService {
	return &ChatExportService{ctx: ctx, db: db}
}

// exportSenderResolverImpl 基于 contacts / chat_room_members 解析发送者信息。
type exportSenderResolverImpl struct {
	ctx     context.Context
	db      *gorm.DB
	session string
	isRoom  bool
	cache   map[string]*exportSenderInfo
}

type exportSenderInfo struct {
	Name   string
	Avatar string
}

func (r *exportSenderResolverImpl) lookup(wxid string) *exportSenderInfo {
	if wxid == "" {
		return nil
	}
	if r.cache == nil {
		r.cache = map[string]*exportSenderInfo{}
	}
	if info, ok := r.cache[wxid]; ok {
		return info
	}

	info := &exportSenderInfo{}
	if r.isRoom {
		var member model.ChatRoomMember
		err := r.db.WithContext(r.ctx).
			Where("chat_room_id = ? AND wechat_id = ?", r.session, wxid).
			First(&member).Error
		if err == nil {
			if member.Remark != "" {
				info.Name = member.Remark
			} else {
				info.Name = member.Nickname
			}
			info.Avatar = member.Avatar
		}
	}
	if info.Name == "" {
		var contact model.Contact
		err := r.db.WithContext(r.ctx).
			Where("wechat_id = ?", wxid).
			First(&contact).Error
		if err == nil {
			if contact.Remark != "" {
				info.Name = contact.Remark
			} else if contact.Nickname != nil {
				info.Name = *contact.Nickname
			}
			info.Avatar = contact.Avatar
		}
	}
	r.cache[wxid] = info
	return info
}

func (r *exportSenderResolverImpl) NameOf(wxid string) string {
	if info := r.lookup(wxid); info != nil {
		return info.Name
	}
	return ""
}

func (r *exportSenderResolverImpl) AvatarOf(wxid string) string {
	if info := r.lookup(wxid); info != nil {
		return info.Avatar
	}
	return ""
}

// ExportSessionInfo 查询会话显示名与类型。
func (s *ChatExportService) ExportSessionInfo(session string) (*ExportSession, error) {
	if session == "" {
		return nil, fmt.Errorf("会话标识为空")
	}
	isRoom := strings.HasSuffix(session, "@chatroom")

	var contact model.Contact
	err := s.db.WithContext(s.ctx).Where("wechat_id = ?", session).First(&contact).Error
	display := session
	if err == nil {
		if contact.Remark != "" {
			display = contact.Remark
		} else if contact.Nickname != nil && *contact.Nickname != "" {
			display = *contact.Nickname
		}
	}
	return &ExportSession{
		Username: session,
		Display:  display,
		IsRoom:   isRoom,
	}, nil
}

// FindSessionByName 按备注/昵称/群名查找会话。
// 返回所有匹配的会话，调用方决定用哪个。
func (s *ChatExportService) FindSessionByName(keyword string) ([]*ExportSession, error) {
	keyword = strings.TrimSpace(keyword)
	if keyword == "" {
		return nil, fmt.Errorf("关键词为空")
	}
	like := "%" + keyword + "%"

	var contacts []*model.Contact
	err := s.db.WithContext(s.ctx).
		Where("wechat_id = ? OR remark LIKE ? OR nickname LIKE ? OR alias LIKE ?", keyword, like, like, like).
		Limit(20).
		Find(&contacts).Error
	if err != nil {
		return nil, fmt.Errorf("查询会话失败: %w", err)
	}

	var out []*ExportSession
	for _, c := range contacts {
		display := c.WechatID
		if c.Remark != "" {
			display = c.Remark
		} else if c.Nickname != nil && *c.Nickname != "" {
			display = *c.Nickname
		}
		out = append(out, &ExportSession{
			Username: c.WechatID,
			Display:  display,
			IsRoom:   c.Type == model.ContactTypeChatRoom,
		})
	}
	return out, nil
}

// loadMessages 加载会话消息（按时间正序）。
func (s *ChatExportService) loadMessages(req ChatExportRequest) ([]*model.Message, error) {
	query := s.db.WithContext(s.ctx).Model(&model.Message{}).Where("from_wxid = ?", req.Session)
	if req.StartTime > 0 {
		query = query.Where("created_at >= ?", req.StartTime)
	}
	if req.EndTime > 0 {
		query = query.Where("created_at <= ?", req.EndTime)
	}

	var messages []*model.Message
	if err := query.Order("created_at ASC, id ASC").Find(&messages).Error; err != nil {
		return nil, fmt.Errorf("查询消息失败: %w", err)
	}
	return messages, nil
}

// Export 执行导出，返回结果。导出的 ZIP 路径在 result.ZipPath。
func (s *ChatExportService) Export(req ChatExportRequest) (*ChatExportResult, error) {
	format := strings.ToLower(strings.TrimSpace(req.Format))
	if format == "" {
		format = "html"
	}
	if !IsExportFormat(format) {
		return nil, fmt.Errorf("不支持的导出格式: %s（支持 %s）", format, strings.Join(ExportFormats, " / "))
	}
	req.Format = format

	sessionInfo, err := s.ExportSessionInfo(req.Session)
	if err != nil {
		return nil, err
	}
	display := req.Display
	if display == "" {
		display = sessionInfo.Display
	}

	rawMessages, err := s.loadMessages(req)
	if err != nil {
		return nil, err
	}
	if len(rawMessages) == 0 {
		return nil, fmt.Errorf("会话「%s」没有可导出的消息记录", display)
	}

	selfWxID := ""
	if vars.RobotRuntime != nil {
		selfWxID = vars.RobotRuntime.WxID
	}

	resolver := &exportSenderResolverImpl{
		ctx:     s.ctx,
		db:      s.db,
		session: req.Session,
		isRoom:  sessionInfo.IsRoom,
	}

	// 构建导出记录
	messages := make([]*ExportMessage, 0, len(rawMessages))
	var firstTime, lastTime int64
	for _, m := range rawMessages {
		record := BuildExportMessage(m, req.Session, selfWxID, resolver)
		if firstTime == 0 {
			firstTime = record.CreateTime
		}
		lastTime = record.CreateTime
		messages = append(messages, record)
	}

	// 准备目录
	root := req.OutputRoot
	if root == "" {
		root = DefaultExportRoot()
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, fmt.Errorf("创建导出根目录失败: %w", err)
	}
	folderName := ExportFolderName(display, req.Session, time.Now().In(exportTimeZone).Format("2006-01-02_15-04-05"))
	folder := filepath.Join(root, folderName)
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return nil, fmt.Errorf("创建导出目录失败: %w", err)
	}

	// 文件名前缀：显示名 + 会话标识哈希，与 Moect 一致
	sum := sha256.Sum256([]byte(req.Session))
	stem := ExportSafeName(display) + "_" + hex.EncodeToString(sum[:])[:8]

	// HTML 用会话子目录承载分片与资源，其余格式用 <stem>_assets
	outDirName := stem + "_assets"
	outDir := filepath.Join(folder, outDirName)
	if format == "html" {
		outDirName = stem
		outDir = filepath.Join(folder, stem)
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, fmt.Errorf("创建资源目录失败: %w", err)
	}

	// 下载媒体
	mediaOpts := DefaultExportMediaOptions()
	mediaOpts.Enabled = req.WithMedia
	resourceSummary := downloadExportMedia(s.ctx, outDir, messages, mediaOpts)

	exportedAt := time.Now().In(exportTimeZone).Format("2006-01-02T15:04:05")
	meta := ExportMetadata{
		Application: ExportAppName,
		Version:     ExportAppVersion,
		Session:     req.Session,
		Name:        display,
		ExportedAt:  exportedAt,
		TimeZone:    ExportTimeZoneName,
		ExportOptions: map[string]any{
			"format":                  format,
			"with_media":              req.WithMedia,
			"include_system_messages": true,
		},
		Demo: false,
		Filters: map[string]any{
			"start": req.StartTime,
			"end":   req.EndTime,
		},
	}

	var path string
	var count int
	switch format {
	case "html":
		// HTML 资源路径相对 index.html，无需加前缀
		path, count, err = writeExportHTML(outDir, meta, messages, resourceSummary)
	case "xlsx":
		for _, msg := range messages {
			exportPortablePaths(msg, outDirName+"/")
		}
		path = filepath.Join(folder, stem+".xlsx")
		count, err = writeExportExcel(path, display, messages)
	default:
		path, count, err = writeExportTextFormats(format, folder, stem, outDirName, display, meta, messages)
	}
	if err != nil {
		return nil, err
	}

	// 打包 ZIP
	zipPath := filepath.Join(root, folderName+".zip")
	if err := ExportZipDirectory(folder, zipPath); err != nil {
		return nil, fmt.Errorf("打包失败: %w", err)
	}
	// 打包完成后删除源目录，节省空间
	if err := os.RemoveAll(folder); err != nil {
		log.Printf("[ChatExport] 清理导出目录失败: %v", err)
	}

	return &ChatExportResult{
		Name:            display,
		Count:           count,
		Format:          format,
		Path:            path,
		ZipPath:         zipPath,
		StartTime:       firstTime,
		EndTime:         lastTime,
		ResourceSummary: resourceSummary,
	}, nil
}

// DefaultExportRoot 默认导出根目录。
func DefaultExportRoot() string {
	if dir := os.Getenv("CHAT_EXPORT_DIR"); dir != "" {
		return dir
	}
	return "/app/exports"
}
