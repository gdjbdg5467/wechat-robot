package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"wechat-robot-client/model"
	"wechat-robot-client/repository"
	"wechat-robot-client/vars"
)

// GroupACLService 群管理插件的权限服务（参考 WxPowerBot 的 ACL 机制）。
//
// 与 WxPowerBot 原版的差异：默认 authorized=true，不阻断现有插件，
// 避免已有群聊在启用群管后突然失灵。用户仍可用「关闭授权」手动关掉。
type GroupACLService struct {
	ctx     context.Context
	aclRepo *repository.GroupACL
	crmRepo *repository.ChatRoomMember
}

func NewGroupACLService(ctx context.Context) *GroupACLService {
	return &GroupACLService{
		ctx:     ctx,
		aclRepo: repository.NewGroupACLRepo(ctx, vars.DB),
		crmRepo: repository.NewChatRoomMemberRepo(ctx, vars.DB),
	}
}

// Get 取群 ACL；不存在时返回一条默认记录（已授权、无管理员），不落库。
func (s *GroupACLService) Get(chatRoomID, chatRoomName string) *model.GroupACL {
	acl, err := s.aclRepo.GetByChatRoomID(chatRoomID)
	if err != nil || acl == nil {
		now := time.Now().Unix()
		return &model.GroupACL{
			ChatRoomID:   chatRoomID,
			ChatRoomName: chatRoomName,
			Authorized:   true, // 默认已授权，不阻断
			Admins:       "[]",
			AllowedUsers: "[]",
			CreatedAt:    now,
			UpdatedAt:    now,
		}
	}
	if chatRoomName != "" && acl.ChatRoomName == "" {
		acl.ChatRoomName = chatRoomName
	}
	return acl
}

// Ensure 取群 ACL，不存在则落库一条默认记录。
func (s *GroupACLService) Ensure(chatRoomID, chatRoomName string) (*model.GroupACL, error) {
	acl, err := s.aclRepo.GetByChatRoomID(chatRoomID)
	if err != nil {
		return nil, err
	}
	if acl != nil {
		if chatRoomName != "" && acl.ChatRoomName != chatRoomName {
			acl.ChatRoomName = chatRoomName
			_ = s.aclRepo.UpdateFields(chatRoomID, map[string]any{
				"chat_room_name": chatRoomName,
				"updated_at":     time.Now().Unix(),
			})
		}
		return acl, nil
	}
	now := time.Now().Unix()
	acl = &model.GroupACL{
		ChatRoomID:   chatRoomID,
		ChatRoomName: chatRoomName,
		Authorized:   true,
		Admins:       "[]",
		AllowedUsers: "[]",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.aclRepo.Create(acl); err != nil {
		return nil, err
	}
	return acl, nil
}

// Admins 解析管理员微信ID列表。
func (s *GroupACLService) Admins(acl *model.GroupACL) []string {
	return parseJSONList(acl.Admins)
}

// AllowedUsers 解析已授权用户微信ID列表。
func (s *GroupACLService) AllowedUsers(acl *model.GroupACL) []string {
	return parseJSONList(acl.AllowedUsers)
}

func parseJSONList(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return []string{}
	}
	var list []string
	if err := json.Unmarshal([]byte(raw), &list); err != nil {
		return []string{}
	}
	out := make([]string, 0, len(list))
	for _, v := range list {
		v = strings.TrimSpace(v)
		if v != "" {
			out = append(out, v)
		}
	}
	return out
}

func marshalJSONList(list []string) string {
	if list == nil {
		list = []string{}
	}
	b, err := json.Marshal(list)
	if err != nil {
		return "[]"
	}
	return string(b)
}

func addUnique(list []string, v string) []string {
	v = strings.TrimSpace(v)
	if v == "" {
		return list
	}
	for _, item := range list {
		if item == v {
			return list
		}
	}
	return append(list, v)
}

func removeItem(list []string, v string) []string {
	out := make([]string, 0, len(list))
	for _, item := range list {
		if item != v {
			out = append(out, item)
		}
	}
	return out
}

func contains(list []string, v string) bool {
	for _, item := range list {
		if item == v {
			return true
		}
	}
	return false
}

// IsAdmin 判断是否群管理员（WxPowerBot _is_group_admin 等价实现）。
func (s *GroupACLService) IsAdmin(acl *model.GroupACL, wxid string) bool {
	if wxid == "" {
		return false
	}
	if wxid == acl.OwnerWxID || wxid == acl.InitialAdminWxID {
		return true
	}
	return contains(s.Admins(acl), wxid)
}

// IsAllowed 判断是否可用机器人（管理员或已授权用户）。
func (s *GroupACLService) IsAllowed(acl *model.GroupACL, wxid string) bool {
	if !acl.Authorized {
		return false
	}
	if s.IsAdmin(acl, wxid) {
		return true
	}
	return contains(s.AllowedUsers(acl), wxid)
}

// SetAuthorized 开启/关闭群授权。
func (s *GroupACLService) SetAuthorized(chatRoomID, chatRoomName string, authorized bool) error {
	if _, err := s.Ensure(chatRoomID, chatRoomName); err != nil {
		return err
	}
	return s.aclRepo.UpdateFields(chatRoomID, map[string]any{
		"authorized": authorized,
		"updated_at": time.Now().Unix(),
	})
}

// Authorize 首次开启授权时把发起人设为初始管理员（WxPowerBot 行为）。
func (s *GroupACLService) Authorize(chatRoomID, chatRoomName, senderWxID string) error {
	acl, err := s.Ensure(chatRoomID, chatRoomName)
	if err != nil {
		return err
	}
	admins := s.Admins(acl)
	admins = addUnique(admins, senderWxID)
	fields := map[string]any{
		"authorized": true,
		"admins":     marshalJSONList(admins),
		"updated_at": time.Now().Unix(),
	}
	if acl.InitialAdminWxID == "" {
		fields["initial_admin_wxid"] = senderWxID
	}
	return s.aclRepo.UpdateFields(chatRoomID, fields)
}

// AddAllowed 授权某成员使用机器人。
func (s *GroupACLService) AddAllowed(chatRoomID, chatRoomName, wxid string) error {
	acl, err := s.Ensure(chatRoomID, chatRoomName)
	if err != nil {
		return err
	}
	users := s.AllowedUsers(acl)
	users = addUnique(users, wxid)
	return s.aclRepo.UpdateFields(chatRoomID, map[string]any{
		"allowed_users": marshalJSONList(users),
		"updated_at":    time.Now().Unix(),
	})
}

// RemoveAllowed 取消某成员的使用授权。
func (s *GroupACLService) RemoveAllowed(chatRoomID, chatRoomName, wxid string) error {
	acl, err := s.Ensure(chatRoomID, chatRoomName)
	if err != nil {
		return err
	}
	if contains(s.Admins(acl), wxid) || wxid == acl.OwnerWxID || wxid == acl.InitialAdminWxID {
		return fmt.Errorf("不能用取消授权命令移除管理员")
	}
	users := removeItem(s.AllowedUsers(acl), wxid)
	return s.aclRepo.UpdateFields(chatRoomID, map[string]any{
		"allowed_users": marshalJSONList(users),
		"updated_at":    time.Now().Unix(),
	})
}

// AddAdmin 设某成员为管理员。
func (s *GroupACLService) AddAdmin(chatRoomID, chatRoomName, wxid string) error {
	acl, err := s.Ensure(chatRoomID, chatRoomName)
	if err != nil {
		return err
	}
	admins := addUnique(s.Admins(acl), wxid)
	return s.aclRepo.UpdateFields(chatRoomID, map[string]any{
		"admins":     marshalJSONList(admins),
		"updated_at": time.Now().Unix(),
	})
}

// RemoveAdmin 取消某成员的管理员身份；群主与初始管理员不可移除。
func (s *GroupACLService) RemoveAdmin(chatRoomID, chatRoomName, wxid string) error {
	acl, err := s.Ensure(chatRoomID, chatRoomName)
	if err != nil {
		return err
	}
	if wxid == acl.OwnerWxID || wxid == acl.InitialAdminWxID {
		return fmt.Errorf("不能移除群主或初始管理员")
	}
	admins := removeItem(s.Admins(acl), wxid)
	return s.aclRepo.UpdateFields(chatRoomID, map[string]any{
		"admins":     marshalJSONList(admins),
		"updated_at": time.Now().Unix(),
	})
}

// FindMember 按 群昵称/备注/微信号/微信ID 查找成员，返回微信ID。
// 与 WxPowerBot _find_member_uid 行为一致：@开头视为直接给 wxid；
// 多个同名时返回歧义错误。
func (s *GroupACLService) FindMember(chatRoomID, target string) (string, error) {
	target = strings.TrimSpace(target)
	if target == "" {
		return "", fmt.Errorf("请提供群内昵称")
	}
	// 去掉 @ 前缀（微信 @ 昵称）
	target = strings.TrimPrefix(target, "@")
	if target == "" {
		return "", fmt.Errorf("请提供群内昵称")
	}
	// 形如 wxid_xxx 的直接当 wxid 用
	if strings.HasPrefix(target, "wxid_") {
		return target, nil
	}

	members, err := s.crmRepo.GetChatRoomMembers(chatRoomID)
	if err != nil {
		return "", fmt.Errorf("读取群成员失败: %w", err)
	}
	matches := make([]string, 0, 2)
	for _, m := range members {
		if m == nil || m.IsLeaved != nil && *m.IsLeaved {
			continue
		}
		names := map[string]bool{
			strings.TrimSpace(m.Nickname): true,
			strings.TrimSpace(m.Remark):   true,
			strings.TrimSpace(m.Alias):    true,
			strings.TrimSpace(m.WechatID): true,
		}
		if names[target] {
			matches = append(matches, m.WechatID)
		}
	}
	if len(matches) == 0 {
		// 找不到时按 wxid 原样处理（可能是新成员尚未同步）
		return target, nil
	}
	if len(matches) > 1 {
		labels := make([]string, 0, len(matches))
		for i, wxid := range matches {
			if i >= 5 {
				break
			}
			labels = append(labels, s.MemberDisplay(chatRoomID, wxid))
		}
		return "", fmt.Errorf("找到多个叫“%s”的成员，请使用更完整的群昵称。匹配：%s", target, strings.Join(labels, "、"))
	}
	return matches[0], nil
}

// MemberDisplay 取成员展示名（优先级：备注 > 昵称 > 微信ID）。
func (s *GroupACLService) MemberDisplay(chatRoomID, wxid string) string {
	if wxid == "" {
		return ""
	}
	member, err := s.crmRepo.GetChatRoomMember(chatRoomID, wxid)
	if err != nil || member == nil {
		return wxid
	}
	if v := strings.TrimSpace(member.Remark); v != "" {
		return v
	}
	if v := strings.TrimSpace(member.Nickname); v != "" {
		return v
	}
	return wxid
}

// FormatACL 生成「权限列表」回复文本（对齐 WxPowerBot _format_acl）。
func (s *GroupACLService) FormatACL(chatRoomID, chatRoomName string) string {
	acl := s.Get(chatRoomID, chatRoomName)
	name := acl.ChatRoomName
	if name == "" {
		name = chatRoomName
	}
	if name == "" {
		name = chatRoomID
	}
	status := "未授权"
	if acl.Authorized {
		status = "已授权"
	}

	admins := s.Admins(acl)
	adminLines := make([]string, 0, len(admins))
	for _, wxid := range admins {
		adminLines = append(adminLines, "- "+s.MemberDisplay(chatRoomID, wxid))
	}
	if len(adminLines) == 0 {
		adminLines = append(adminLines, "- 无")
	}

	users := s.AllowedUsers(acl)
	userLines := make([]string, 0, len(users))
	for _, wxid := range users {
		userLines = append(userLines, "- "+s.MemberDisplay(chatRoomID, wxid))
	}
	if len(userLines) == 0 {
		userLines = append(userLines, "- 无")
	}

	lines := []string{
		fmt.Sprintf("当前群：%s", name),
		fmt.Sprintf("状态：%s", status),
		"",
		"管理员：",
	}
	lines = append(lines, adminLines...)
	lines = append(lines, "", "已授权用户：")
	lines = append(lines, userLines...)
	return strings.Join(lines, "\n")
}

// RefreshMembers 刷新群成员缓存，返回成员数。
func (s *GroupACLService) RefreshMembers(chatRoomID string) (int, error) {
	members, err := s.crmRepo.GetChatRoomMembers(chatRoomID)
	if err != nil {
		return 0, err
	}
	return len(members), nil
}
