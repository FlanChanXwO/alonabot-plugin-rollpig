# 今日小猪 架构 / Architecture

本页维护入口、依赖与状态所有者；调整职责或持久化语义时同步更新。This page owns entry points, dependency direction and state ownership.

进程入口 → 根包 New → internal/rollpig 的 Register → 业务函数。依赖只向 SDK、标准库和既有依赖流动。The executable calls the public New constructor, which creates an independent plugin and delegates registration to the internal package.

internal/rollpig 按注册、消息／命令处理和业务操作分文件；只有实际需要的包。

受管 KV 的 daily/<adapter:user> 键及 day/pig JSON 格式保持原状；同平台用户跨群和私聊共享当天记录，日期使用会话配置时区。静态资源在内部业务包嵌入。

The internal package owns its business state and external effects; Core owns managed storage and scheduling lifecycles. Existing plugin IDs, configuration meanings and persisted formats are retained for same-name rebuilds. Group Guard uses a new identity and separate stage state.

公开入口测试驱动真实 Core 与受管存储；外部服务使用本地 HTTP／Adapter 替身。编译检查依赖，审查检查职责与许可。Public-entry integration tests exercise the real Core and storage; platform fixtures are reported separately from live-platform use.
