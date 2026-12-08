package vars

import (
	"sync/atomic"

	"wechat-robot-client/model"
)

// DefaultMediaMaxSizeMB 媒体体积上限默认值（MB）。
const DefaultMediaMaxSizeMB int64 = 200

// MinMediaMaxSizeMB 允许配置的最小值（MB），避免误填 0 导致所有媒体都无法处理。
const MinMediaMaxSizeMB int64 = 1

// MaxMediaMaxSizeMB 允许配置的最大值（MB），作为兜底保护，防止误填超大值撑爆内存。
const MaxMediaMaxSizeMB int64 = 2048

// mediaMaxSizeBytes 运行时媒体体积上限（字节），由全局配置热更新。
var mediaMaxSizeBytes atomic.Int64

func init() {
	mediaMaxSizeBytes.Store(DefaultMediaMaxSizeMB * 1024 * 1024)
}

// MediaMaxSizeBytes 返回当前媒体体积上限（字节）。
func MediaMaxSizeBytes() int64 {
	return mediaMaxSizeBytes.Load()
}

// SetMediaMaxSizeMB 按 MB 设置媒体体积上限，越界时收敛到允许区间。
func SetMediaMaxSizeMB(mb int64) {
	if mb < MinMediaMaxSizeMB {
		mb = MinMediaMaxSizeMB
	}
	if mb > MaxMediaMaxSizeMB {
		mb = MaxMediaMaxSizeMB
	}
	mediaMaxSizeBytes.Store(mb * 1024 * 1024)
}

// ApplyMediaMaxSizeFromSettings 从全局配置应用媒体体积上限。
// 配置为空或非法时保持当前值不变。
func ApplyMediaMaxSizeFromSettings(settings *model.GlobalSettings) {
	if settings == nil || settings.MediaMaxSizeMB == nil {
		return
	}
	SetMediaMaxSizeMB(int64(*settings.MediaMaxSizeMB))
}
