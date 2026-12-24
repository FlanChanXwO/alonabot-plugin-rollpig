English · [简体中文](README.zh-CN.md)

# Rollpig for AlonaBot

<p align="center">
  <a href="https://github.com/FlanChanXwO/alonabot-plugin-rollpig/actions/workflows/ci.yml"><img src="https://github.com/FlanChanXwO/alonabot-plugin-rollpig/actions/workflows/ci.yml/badge.svg?branch=main" alt="Quality gate"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-blue?style=flat-square" alt="MIT"></a>
  <a href="go.mod"><img src="https://img.shields.io/badge/Go-1.27.5-00ADD8?style=flat-square&amp;logo=go&amp;logoColor=white" alt="Go 1.27.5"></a>
  <a href="#install"><img src="https://img.shields.io/badge/AlonaBot%20Protocol-3.0-22B8CF?style=flat-square" alt="AlonaBot component protocol 3.0"></a>
  <a href="https://hits.sh/github.com/FlanChanXwO/alonabot-plugin-rollpig/"><img src="https://hits.sh/github.com/FlanChanXwO/alonabot-plugin-rollpig.svg?style=flat-square&amp;label=Views&amp;color=22B8CF" alt="Views"></a>
</p>

Send `/pig` to draw one of 96 illustrated cards. On the same adapter, you get the same card in group and private chats that day. Cards are bundled PNGs; the bot replies in Simplified Chinese.

## Install

Source builds require **component protocol 3.0**. Build the CLI from the SDK pinned in `go.mod`. Upgrade Core and all components together; protocol 2 packages cannot run on this Core.

With Go 1.27.5 and the matching AlonaBot CLI, run the following from the plugin checkout. Change `linux/amd64` to your Core host's platform:

```sh
alonabot check .
alonabot pack . --target linux/amd64
```

Import the resulting archive in WebUI, then enable **今日小猪**.

## Use

- `/今日小猪` or `/pig` shows your card. By default, an exact trigger without a prefix also works in private chats or messages addressed to the bot.
- `/pig @someone` shows the mentioned user's card when `at_view_pig` is enabled. Protected users cannot be looked up this way.
- Set `wake_free_trigger` to match triggers at either end of ordinary messages. The default daily reset timezone is `Asia/Shanghai`. See [all settings and defaults](plugin_config_schema.json).

[Usage guide (Chinese)](docs/agent/usage.md) · [Development (Chinese)](docs/agent/development.md) · [Architecture](ARCHITECTURE.md) · [Contributing](CONTRIBUTING.md)

Ported from [MegSopern/astrbot_plugin_rollpig](https://github.com/MegSopern/astrbot_plugin_rollpig). Code retains the [MIT notice](LICENSE) for Bear_lele and MegSopern. Artwork, catalog and font rights remain with their respective owners.
