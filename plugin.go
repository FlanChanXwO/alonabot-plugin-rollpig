// Package rollpig 提供插件的公开构造入口。
package rollpig

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/FlanChanXwO/alonabot-plugin-rollpig/internal/handler"
	"github.com/FlanChanXwO/alonabot-plugin-rollpig/internal/rollpig"
)

// New 返回独立的每日抽猪插件实例。每个实例在启动时加载图鉴，两个聊天入口共用其抽取状态。
func New() *sdk.Plugin {
	p := sdk.NewPlugin()
	daily := &rollpig.Daily{}
	p.OnStart(daily.Load)
	handler.Register(p, daily)
	return p
}
