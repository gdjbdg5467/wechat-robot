package repository

import (
	"context"
	"wechat-robot-client/model"

	"gorm.io/gorm"
)

type GroupACL struct {
	Ctx context.Context
	DB  *gorm.DB
}

func NewGroupACLRepo(ctx context.Context, db *gorm.DB) *GroupACL {
	return &GroupACL{
		Ctx: ctx,
		DB:  db,
	}
}

// GetByChatRoomID 取群 ACL，不存在返回 nil。
func (r *GroupACL) GetByChatRoomID(chatRoomID string) (*model.GroupACL, error) {
	var acl model.GroupACL
	err := r.DB.WithContext(r.Ctx).Where("chat_room_id = ?", chatRoomID).First(&acl).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &acl, nil
}

// Create 新建 ACL 记录。
func (r *GroupACL) Create(acl *model.GroupACL) error {
	return r.DB.WithContext(r.Ctx).Create(acl).Error
}

// Save 保存（存在则更新指定字段，不存在则插入）。
func (r *GroupACL) Save(acl *model.GroupACL) error {
	return r.DB.WithContext(r.Ctx).Save(acl).Error
}

// UpdateFields 只更新指定字段，避免覆盖其他列。
func (r *GroupACL) UpdateFields(chatRoomID string, fields map[string]any) error {
	return r.DB.WithContext(r.Ctx).
		Model(&model.GroupACL{}).
		Where("chat_room_id = ?", chatRoomID).
		Updates(fields).Error
}
