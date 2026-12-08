package model

// TGForwardState 保存 Telegram getUpdates 的游标，避免重启后重复转发。
type TGForwardState struct {
	ID        int64  `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Offset    int64  `gorm:"column:offset;default:0;comment:Telegram update offset" json:"offset"`
	UpdatedAt int64  `gorm:"column:updated_at;autoUpdateTime;not null" json:"updated_at"`
}

func (TGForwardState) TableName() string {
	return "tg_forward_state"
}
