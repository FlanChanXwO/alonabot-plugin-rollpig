// alonabot-plugin-rollpig 命令运行独立插件进程。
package main

import (
	"log/slog"
	"os"

	"github.com/AlonaBot/AlonaBot/sdk"
	plugin "github.com/FlanChanXwO/alonabot-plugin-rollpig"
)

// main 运行插件协议循环，异常退出时将错误写入日志并返回失败状态。
func main() {
	if err := sdk.Run(plugin.New()); err != nil {
		slog.Error("Plugin process stopped", "error", err)
		os.Exit(1)
	}
}
