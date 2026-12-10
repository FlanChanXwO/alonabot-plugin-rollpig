# 今日小猪架构 / Rollpig architecture

`cmd/alonabot-plugin-rollpig` → `New` → `internal/handler` → `internal/rollpig`

- **Plugin lifecycle / 插件生命周期**: `New` creates one daily draw state per plugin, registers its catalog loader with `OnStart`, then binds the chat routes. 每个插件实例独立持有图鉴和首抽互斥锁。
- **Chat / 聊天**: `internal/handler/routes.go` registers the menu command, aliases and wake-free regex in that order. Both routes use the same target selection and card reply. 命令和正则使用各自的 SDK 上下文；已由命令消费的消息不重复匹配。
- **Persistence / 持久化**: `internal/rollpig` reads and writes `daily/<adapter:user>` using managed KV. The JSON fields `day` and `pig` preserve the original date and full pig snapshot. 同平台的群聊与私聊共享记录；比较日期时使用会话配置的时区。
- **Artwork / 素材**: `scripts/render_cards.py` renders the catalog, source images and fonts at build preparation time. Only the catalog and final PNGs are embedded in the plugin. 运行时读取现成 PNG，不生成临时文件。
