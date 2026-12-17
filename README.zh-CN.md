[English](README.md) · 简体中文

# AlonaBot 今日小猪

<p align="center">
  <a href="https://github.com/FlanChanXwO/alonabot-plugin-rollpig/actions/workflows/ci.yml"><img src="https://github.com/FlanChanXwO/alonabot-plugin-rollpig/actions/workflows/ci.yml/badge.svg?branch=main" alt="Quality gate"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-blue?style=flat-square" alt="MIT"></a>
  <a href="go.mod"><img src="https://img.shields.io/badge/Go-1.27.3-00ADD8?style=flat-square&amp;logo=go&amp;logoColor=white" alt="Go 1.27.3"></a>
  <a href="#安装"><img src="https://img.shields.io/badge/AlonaBot%20Protocol-3.0-22B8CF?style=flat-square" alt="AlonaBot component protocol 3.0"></a>
  <a href="https://hits.sh/github.com/FlanChanXwO/alonabot-plugin-rollpig/"><img src="https://hits.sh/github.com/FlanChanXwO/alonabot-plugin-rollpig.svg?style=flat-square&amp;label=Views&amp;color=22B8CF" alt="Views"></a>
</p>

发送 `/pig`，从 96 张插画中抽取今天的小猪。同一账号在同一适配器的群聊和私聊里抽到同一张。插件自带 PNG 卡片，机器人固定用简体中文回复。

## 安装

从源码构建的插件仅支持**组件协议 3.0**。请用 `go.mod` 锁定的 SDK 构建 CLI，并成套升级 Core 和全部组件，不能混用协议 2 的包。

在插件源码目录中使用 Go 1.27.3 和 配套的 AlonaBot CLI 打包。将 `linux/amd64` 换成 Core 主机的平台：

```sh
alonabot check .
alonabot pack . --target linux/amd64
```

在 WebUI 中导入生成的归档，然后启用**今日小猪**。

## 用法

- `/今日小猪` 或 `/pig` 查看自己的卡片。私聊或消息明确发给机器人时，直接发送完整触发词也能触发，无需命令前缀。
- 开启 `at_view_pig` 后，`/pig @某人` 可查看对方的卡片；受保护的用户无法被这样查询。
- 开启 `wake_free_trigger` 后，普通消息以触发词开头或结尾时也会响应。每日重置默认使用 `Asia/Shanghai` 时区。见[全部配置与默认值](plugin_config_schema.json)。

[使用指南](docs/agent/usage.md) · [开发指南](docs/agent/development.md) · [架构](ARCHITECTURE.md) · [贡献](CONTRIBUTING.zh-CN.md)

移植自 [MegSopern/astrbot_plugin_rollpig](https://github.com/MegSopern/astrbot_plugin_rollpig)。代码保留 Bear_lele 和 MegSopern 的 [MIT 许可声明](LICENSE)；小猪资料、插画和字体的权利归各自权利人所有。
