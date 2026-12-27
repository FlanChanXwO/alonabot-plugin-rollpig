# 开发 今日小猪

使用 asdf 管理 Go 1.27.5。克隆时初始化个人模板子模块：

```fish
git clone --recurse-submodules https://github.com/FlanChanXwO/alonabot-plugin-rollpig.git
cd alonabot-plugin-rollpig
go mod download github.com/AlonaBot/AlonaBot
set -l sdk (go list -m -f '{{.Dir}}' github.com/AlonaBot/AlonaBot)
env GOTOOLCHAIN=(go env GOVERSION) go -C "$sdk" install ./cmd/alonabot
alonabot run . --data-dir ./data
```

已有检出执行 git submodule update --init --recursive。共享技能由 .shared/plugin-template 固定模板提交，.agents/skills 通过相对软链接引用。更新时审阅并提交子模块引用；CI 自动初始化。

```fish
go build ./...
go vet ./...
go test -race ./...
golangci-lint run
alonabot check .
alonabot test .
```

根入口集成测试守住公开行为与持久状态，细项测试放在忽略的 *_local_test.go；五平台构建由 CI 执行。共享 SDK 的间接依赖随 go mod tidy 维护。实际平台联调需要独立测试账号。

## SDK 与质量门禁

CI 与发布使用 `go.mod` 锁定的 SDK 和配套 CLI，避免自动降级到不兼容的组件协议。[Component quality](../../.github/workflows/ci.yml) 在 PR 中检查仓库范围和空白，涉及组件时运行 gofmt、lint、构建和单测。手动运行时追加注释检查、vet、竞态测试、五平台构建、组件声明检查和离线加载。既有 Dependabot 继续维护依赖更新。
