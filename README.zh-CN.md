[English](README.md) · 简体中文

# AlonaBot 今日小猪

发送 `/猪`，从 96 张插画中抽取今天的小猪。同一平台的用户在群聊和私聊中共享当天的抽取结果。卡片随插件嵌入，运行时直接发送 PNG，不依赖 Python 或渲染服务。机器人回复、命令帮助和配置说明固定使用简体中文。

## 安装

需要能访问本仓库的源码副本、Go 1.27.3 和 AlonaBot v0.6.0 CLI。在插件目录检查并打包：

```sh
alonabot check .
alonabot pack . --target linux/amd64
```

按 Core 主机的平台调整构建目标。将生成的归档导入 WebUI，或在 Core 主机执行以下命令，将路径替换为实际归档与已有的 Core 数据目录：

```sh
alonabot install /path/to/archive.tar.gz --data-dir /path/to/data --yes
alonabot enable alonabot-plugin-rollpig --data-dir /path/to/data
```

## 命令

| 示例 | 用途 |
| --- | --- |
| `/今日小猪`、`/pig` | 查看自己的今日卡片。 |
| `/pig @某人` | 开启 `at_view_pig` 后查看对方的卡片。指定多人或受保护用户时只回复文字提示。 |

其他别名：`抽小猪`、`我的小猪`、`rollpig`、`猪咪`、`猪`、`🐖`、`🐷`、`㊗️`。私聊或面向机器人的消息只需发送完整触发词，无须命令前缀。若希望普通消息在开头或结尾出现触发词时也响应，可启用免唤醒匹配。

## 配置

各项支持会话 Profile 覆盖。每日记录保存在 Core 管理的 KV 中，重启后保留。

| 配置 | 默认值 | 用途 |
| --- | --- | --- |
| `at_view_pig` | `false` | 允许查询一个被 @ 的用户；用于唤醒机器人的 @ 不算查询目标。 |
| `at_reply_user` | `true` | 群聊发送卡片时 @ 被抽取的用户。 |
| `wake_free_trigger` | `false` | 普通消息以触发词开头或结尾时也响应。 |
| `timezone` | `Asia/Shanghai` | 判断当天日期所用的 IANA 时区。 |
| `protected_users` | `[]` | 拒绝被 @ 查询的用户，填写平台用户 ID 或 `adapter:user`。 |

## 素材与开发

修改[图鉴、原图或字体](internal/rollpig/resource)后，在已安装 Pillow 的环境运行 `python3 scripts/render_cards.py`，再重新打包。插件嵌入的是[生成的 PNG 卡片](internal/rollpig/cards)。

[开发](docs/development.zh-CN.md) · [架构](ARCHITECTURE.md) · [编码规范](docs/coding-standards.zh-CN.md) · [贡献](CONTRIBUTING.zh-CN.md)

移植自 [MegSopern/astrbot_plugin_rollpig](https://github.com/MegSopern/astrbot_plugin_rollpig)。代码保留 Bear_lele、MegSopern 的 [MIT 许可声明](LICENSE)。小猪资料、插画和字体的权利归各自权利人所有。
