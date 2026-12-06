# 今日小猪 · AlonaBot

使用 AlonaBot v0.5.0 Go SDK 重写的每日抽猪插件，移植自 [MegSopern/astrbot_plugin_rollpig](https://github.com/MegSopern/astrbot_plugin_rollpig)。包含原版 96 种小猪插画、描述与性格解析。

发送 `/今日小猪` 或 `/pig` 获取今日卡片。同一平台用户跨群聊与私聊共享当天结果，记录保存在 SDK 受管 SQLite 中，重启后保留。默认按 `Asia/Shanghai` 的日期重置。

## 命令

以下名称均可加命令前缀使用：

`今日小猪`、`抽小猪`、`我的小猪`、`rollpig`、`pig`、`猪咪`、`猪`、`🐖`、`🐷`、`㊗️`。

私聊直接发送触发词也会响应。开启 `wake_free_trigger` 后，普通消息以触发词开头或结尾也会响应。

## 配置

在 AlonaBot 插件配置页修改，支持会话 Profile 覆盖。

| 配置 | 默认值 | 用途 |
| --- | --- | --- |
| `at_view_pig` | `false` | 允许命令携带一个 @，查看对方的今日小猪 |
| `at_reply_user` | `true` | 群聊回复时 @ 抽取对象 |
| `wake_free_trigger` | `false` | 开启首尾触发词匹配 |
| `timezone` | `Asia/Shanghai` | 每日重置所用的 IANA 时区 |
| `protected_users` | `[]` | 拒绝被 @ 查询的用户，填写平台用户 ID 或 `adapter:user` |

原版依据 AstrBot 全局管理员名单保护被查询对象；本插件通过 `protected_users` 显式配置保护名单。@ 查询默认关闭。

## 检查与打包

需要 Go 1.27.3+，CLI 和 SDK 均使用 v0.5.0：

```fish
go run github.com/AlonaBot/AlonaBot/cmd/alonabot@v0.5.0 check .
go run github.com/AlonaBot/AlonaBot/cmd/alonabot@v0.5.0 test .
go run github.com/AlonaBot/AlonaBot/cmd/alonabot@v0.5.0 pack . --target linux/amd64
```

将 `bin/` 中的归档复制到 Core 可读取的位置，然后安装并启用：

```fish
alonabot install /path/to/alonabot-plugin-rollpig-0.1.1-linux-amd64.tar.gz --data-dir /path/to/data --yes
alonabot enable alonabot-plugin-rollpig --data-dir /path/to/data
```

## 修改小猪卡片

卡片在构建前生成，随 Go 程序嵌入。每次请求只读取静态卡片并以内联图片发送，运行期间无 Python 依赖，也无需创建或清理临时图片。

修改 `internal/rollpig/resource/pig.json`、`internal/rollpig/resource/image/` 或 `internal/rollpig/resource/font/` 后，在已有 Pillow 的 Python 环境中执行 `scripts/render_cards.py`，再重新打包安装。图片按 `.png`、`.jpg`、`.jpeg`、`.webp`、`.gif` 顺序查找；每张卡片生成时检查画布高度和 SDK 的 1 MiB 内联媒体限额。

```fish
uv run --no-project /path/to/python-with-pillow scripts/render_cards.py
```

## 来源与许可

上游代码使用 MIT 许可证，原作者 Bear_lele、MegSopern 的版权声明保留在 [LICENSE](LICENSE)。小猪资料、图片和字体随上游资源一并移植；资源原有权利归各自权利人所有。

## 工程与开发

每日为同平台用户固定抽取一种小猪，跨群和私聊共享结果，保留 96 种插画与受管持久记录。

基于个人模板创建，工程维护方式沿用 RSS 插件。SDK 与 CI／发行使用 `@latest`，CLI 与实际解析的 SDK 匹配。

[使用](docs/usage.zh-CN.md) · [开发](docs/development.zh-CN.md) · [架构](ARCHITECTURE.md) · [规范](docs/coding-standards.zh-CN.md) · [贡献](CONTRIBUTING.zh-CN.md)
