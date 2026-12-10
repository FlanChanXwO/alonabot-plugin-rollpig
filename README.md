English · [简体中文](README.zh-CN.md)

# Rollpig for AlonaBot

Send `/pig` to draw one of 96 illustrated pig cards. Group and private chats on the same adapter share your daily result. The card is sent as an embedded PNG; running the plugin requires neither Python nor a rendering service. Bot replies, command help and setting descriptions use Simplified Chinese regardless of locale.

## Install

Build from an authorized checkout with Go 1.27.3 and the AlonaBot v0.6.0 CLI. In the plugin directory:

```sh
alonabot check .
alonabot pack . --target linux/amd64
```

Choose a target matching the Core host. Import the resulting archive in WebUI, or run these on the Core host, replacing the paths with the archive and the existing Core data directory:

```sh
alonabot install /path/to/archive.tar.gz --data-dir /path/to/data --yes
alonabot enable alonabot-plugin-rollpig --data-dir /path/to/data
```

## Commands

| Example | Result |
| --- | --- |
| `/今日小猪` or `/pig` | Send the caller's card for today. |
| `/pig @someone` | Send the mentioned user's card when `at_view_pig` is enabled. Multiple targets or a protected target get a text response instead. |

Other aliases: `抽小猪`, `我的小猪`, `rollpig`, `猪咪`, `猪`, `🐖`, `🐷`, `㊗️`. Without a command prefix, an exact trigger works in private chats or when the message is addressed to the bot. The optional prefix/suffix rule below also accepts ordinary messages.

## Configuration

Settings support conversation Profiles. Records use Core-managed KV and survive restarts.

| Setting | Default | Effect |
| --- | --- | --- |
| `at_view_pig` | `false` | Allow looking up a single mentioned user. The bot's own mention is not a target. |
| `at_reply_user` | `true` | Mention the selected user in group card replies. |
| `wake_free_trigger` | `false` | Match ordinary messages starting or ending with a trigger. |
| `timezone` | `Asia/Shanghai` | IANA timezone used to determine today's date. |
| `protected_users` | `[]` | Block mention-based lookups for these platform user IDs or `adapter:user` IDs. |

## Assets and development

To edit a card, update the [catalog, artwork or fonts](internal/rollpig/resource), then run `python3 scripts/render_cards.py` in an environment with Pillow before repacking. The plugin embeds the resulting [PNG files](internal/rollpig/cards).

[Development](docs/development.md) · [Architecture](ARCHITECTURE.md) · [Coding standards](docs/coding-standards.md) · [Contributing](CONTRIBUTING.md)

Ported from [MegSopern/astrbot_plugin_rollpig](https://github.com/MegSopern/astrbot_plugin_rollpig). The code retains the [MIT notice](LICENSE) for Bear_lele and MegSopern. Rights to the artwork, catalog and fonts remain with their respective owners.
