package model

// GroupACL 群管理插件的权限配置（参考 WxPowerBot 的 ACL 机制）。
// 每个群一条记录，保存群授权状态、管理员名单、已授权用户名单。
// 默认 authorized=true，不阻断现有插件（与 WxPowerBot 原版默认未授权不同）。
type GroupACL struct {
	ID          int64  `gorm:"column:id;type:bigint;primaryKey;autoIncrement;comment:主键ID" json:"id"`
	ChatRoomID  string `gorm:"column:chat_room_id;type:varchar(64);not null;uniqueIndex:uk_chat_room_id;comment:群ID" json:"chat_room_id"`
	ChatRoomName string `gorm:"column:chat_room_name;type:varchar(255);default:'';comment:群名称" json:"chat_room_name"`
	// Authorized 群是否已授权。默认 true，不阻断现有插件。
	Authorized bool `gorm:"column:authorized;type:tinyint(1);not null;default:1;comment:群是否已授权" json:"authorized"`
	// InitialAdminWxID 首次授权人（开启授权的人），不能被取消管理员。
	InitialAdminWxID string `gorm:"column:initial_admin_wxid;type:varchar(64);default:'';comment:初始管理员微信ID" json:"initial_admin_wxid"`
	// OwnerWxID 群主微信ID，不能被取消管理员。
	OwnerWxID string `gorm:"column:owner_wxid;type:varchar(64);default:'';comment:群主微信ID" json:"owner_wxid"`
	// Admins 管理员微信ID列表，JSON 数组。
	Admins string `gorm:"column:admins;type:text;comment:管理员微信ID JSON数组" json:"admins"`
	// AllowedUsers 已授权用户微信ID列表，JSON 数组。
	AllowedUsers string `gorm:"column:allowed_users;type:text;comment:已授权用户微信ID JSON数组" json:"allowed_users"`
	CreatedAt    int64  `gorm:"column:created_at;type:bigint;not null;comment:创建时间" json:"created_at"`
	UpdatedAt    int64  `gorm:"column:updated_at;type:bigint;not null;comment:更新时间" json:"updated_at"`
}

// TableName 设置表名
func (GroupACL) TableName() string {
	return "group_acl"
}
