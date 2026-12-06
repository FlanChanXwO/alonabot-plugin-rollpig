# 今日小猪

[简体中文](README.zh-CN.md)

Draw one of 96 illustrated pigs per platform user and day. Results persist across restarts and are shared across group and private chats.

Send `/pig` or `/今日小猪`. Aliases include 抽小猪, 我的小猪, rollpig, 猪咪, 猪, 🐖, 🐷 and ㊗️. Exact triggers also work privately. `wake_free_trigger=false` controls prefix/suffix matching. `at_view_pig=false` enables querying one mentioned user; `at_reply_user=true` controls group mentions. `timezone=Asia/Shanghai` sets the daily boundary. `protected_users=[]` accepts user IDs or adapter:user identifiers. Records use managed SQLite-backed KV and survive restart. The 96 cards, images and fonts retain their original license notices. To edit assets, use internal/rollpig/resource and regenerate cards with scripts/render_cards.py in an existing Pillow environment using uv; the plugin itself renders no images at runtime. MIT license; upstream MegSopern/astrbot_plugin_rollpig.

## Development

Generated from FlanChanXwO/alonabot-plugin-template and organized like the RSS plugin. SDK updates use `@latest` in CI and release builds; build the CLI from the resolved SDK.

[Usage](docs/usage.md) · [Development](docs/development.md) · [Architecture](ARCHITECTURE.md) · [Standards](docs/coding-standards.md) · [Contributing](CONTRIBUTING.md)
