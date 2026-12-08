package startup

import (
	"context"
	"log"

	"wechat-robot-client/model"
	"wechat-robot-client/service"
	"wechat-robot-client/vars"
)

// InitMediaMaxSize 加载全局配置中的媒体体积上限，并注册热更新回调。
// 配置变更后无需重启即可生效。
func InitMediaMaxSize() error {
	ctx := context.Background()

	settings, err := service.NewGlobalSettingsService(ctx).GetGlobalSettings()
	if err != nil {
		return err
	}
	vars.ApplyMediaMaxSizeFromSettings(settings)
	log.Printf("[MediaSize] 媒体体积上限: %dMB", vars.MediaMaxSizeBytes()/(1024*1024))

	vars.SettingsObserver.Register("媒体体积上限", func(s *model.GlobalSettings) error {
		vars.ApplyMediaMaxSizeFromSettings(s)
		log.Printf("[MediaSize] 媒体体积上限已更新: %dMB", vars.MediaMaxSizeBytes()/(1024*1024))
		return nil
	})
	return nil
}
