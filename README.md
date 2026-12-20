> 📡 **free trading signals — daily picks** · [open →](https://194-242-56-10.sslip.io/m/gh)

# Aurorix

![Go](https://img.shields.io/badge/Go-1.26-blue)
![License](https://img.shields.io/badge/License-MIT-green)

> A modern QQ Open Platform bot framework built in Go

<p align="center">
  <img alt="Aurorix Screenshot" src="https://p.qlogo.cn/homework/0/hw_h_2ky2ufbezsw0kks6ac9c09528a4e/0" width="100%" />
</p>

> [!NOTE]
> Aurorix is a refactor of [Polarix](https://github.com/YearnstudioYangyi/Polarix) that keeps building on it; the upstream copyright notice and commit history are retained.
>
> **If you just want the original Polarix experience, use the upstream project** — its docs, configuration and plugin ecosystem are all maintained around it.
>
> The refactor changed the module path (upstream uses `Plrx`, here it is `github.com/KasumiYuku/Aurorix`), along with the plugin registration interface, how templates are loaded, the HTTP layer, the admin console and plenty of other internals, so **compatibility with upstream is not guaranteed**: upstream plugins, configs and sample code usually need work before they run here, and conversely this project's plugins may not run directly on the upstream framework. Treat this as a separate project. Quite a few extensions have been added on top — see the sections below for what it can do.

## Quick start

**Requirements**
- [Go](https://go.dev/dl/) >= 1.26
- [Git](https://git-scm.com/downloads)

Aurorix keeps the **framework and instances separate**. Each instance maintains its own config, data and plugins, which leaves the framework source clean and makes seamless upgrades possible. After initialization the directory layout looks like this:

```text
workspace/
├── Aurorix/      # 框架源码
└── mybot/        # 机器人实例 (由 aurx CLI 生成)
```

### Install and run

```bash
# 1. 获取框架源码
git clone https://github.com/KasumiYuku/Aurorix.git
cd Aurorix

# 2. 安装脚手架工具 aurx
# Windows 环境请替换为: go install ./tools/aurx
make install

# 3. 创建机器人实例
cd ..
aurx new mybot --framework Aurorix

# 4. 接入官方示例插件（可选）
cd mybot
aurx add github.com/KasumiYuku/Aurorix/plugins/bind
```

### Configure credentials

Go into the `mybot` directory, edit `config.json` and fill in your bot credentials:
- `appid` / `secret`: the API credentials issued by the platform
- `admin_password`: a password of your choosing for the admin console

Once that's done, start the instance:

```bash
aurx run
```

> **Checking it came up**: on a successful start the terminal prints the admin console URL `http://127.0.0.1:8080/admin`. With `protocol` set to `websocket` you'll also see `WebSocket 网关已启动`; the default `webhook` mode listens on `/webhook`, so you need to register the callback URL on the QQ Open Platform.

---

After startup:

- The bot is online. The sample plugins are ready: @ the bot in a group and send `/uptime` to check service status
- The admin console is at `http://127.0.0.1:8080/admin` (the port comes from `port` in the config), with `admin_password` as the login password

Instance layout:

```text
mybot/
├── main.go              插件接入清单（空导入）
├── config.json          凭证与运行配置
├── data/                运行时数据（数据库在 PostgreSQL 里）
└── plugins/             本地插件
```

## Admin console

| Page | What you can do |
|---|---|
| Overview | Uptime / memory / goroutines / message count / gateway status / recent logs |
| Inbox | Browse sent and received messages from the database: conversation list + history; kept for 90 days, latest 500 per conversation |
| Command panel | Edit / overwrite wholesale / delete QQ server-side panels, synced across scenes, snapshot taken before every change |
| Logs | Filter by level and source, keyword search, SSE live streaming, export |
| Plugins | Directory cards, config editing (saving hot-reloads it), enable/disable, access control |
| Image hosting | Enable/disable providers / priority / config, whitelist passthrough |
| Scheduled tasks | Task list, pause / resume |
| Bans | Add and remove ban entries, one custom message per person |
| Settings | Core parameters grouped, with instant-effect items kept separate from restart-required ones |

A ban stops a user **after a command matches but before permission checks**, and button callbacks are rejected the same way: on a hit the bot replies once using the wording stored for that user, and the same person gets at most one reply every 15 seconds. The entire list is held in memory, so edits take effect immediately.

## Plugins

A plugin is a Go package: commands are registered in `init()`, and once it's wired in, it gets compiled into the binary at build time.

### Adding plugins (three sources)

| Source | How |
|---|---|
| **Official samples** | `aurx add github.com/KasumiYuku/Aurorix/plugins/bind` (same for `echo` / `imagegen` / `uptime`) |
| **Third-party, over the network** | `aurx add github.com/某作者/某插件` (dependencies are fetched automatically) |
| **Plugins inside the instance** | Drop them into the instance's `plugins/` directory → wire them up with `aurx add <实例module>/plugins/<插件名>` |

Importing a local plugin:

```bash
# 把已有的插件文件夹放进实例
cp -r ~/my-plugin mybot/plugins/my-plugin
cd mybot
aurx add mybot/plugins/my-plugin   # mybot 是当前实例 go.mod 的 module 名
aurx run                           # 编译并启动
```

### Writing your own plugin

```bash
cd mybot
aurx new-plugin hello              # 生成插件骨架
aurx add mybot/plugins/hello       # 接入
vim plugins/hello/hello.go         # 写你的指令逻辑
aurx run                           # 重新编译并运行
```

The generated layout looks like this:

```text
mybot/plugins/hello/
├── hello.go              插件主体：注册 + 指令逻辑
└── templates/
    └── markdown/
        └── Hello.md      模板文件（随插件编译进二进制，用户无需手动放置）
```

The generated `hello.go` already comes with the three pieces needed to load templates: the `//go:embed templates/markdown/*.md` directive, the `templateFS` variable, and the `TemplateFS: templateFS` mount. Inside a command, `ctx.MarkdownTemplate("Hello", &templates.Args{...})` sends a message rendered from the template (see the [developer docs](docs/README.md) for usage details).
> `aurx new-plugin` 会在终端打印准确的 `aurx add ...` 路径。上面的 `mybot/plugins/hello` 只在实例 module 名为 `mybot` 时成立。

群里发送 `/hello` 验证。改代码 → `aurx run`，循环迭代。

完整的插件开发流程与 API 参考见[开发文档](docs/README.md)。

## 配置

`config.json` 是唯一配置文件（位于实例目录）。全字段参考见 [docs/configuration.md](docs/configuration.md)，下面是最常用的速查表与可订阅事件：

<details>
<summary>config.json 全字段（点击展开）</summary>

```json
{
  "port": 8080,
  "appid": "你的机器人AppID",
  "secret": "你的机器人AppSecret",
  "proxy": "https://api.bot.qq.com",
  "gateway_url": "",
  "protocol": "webhook",
  "intents": ["GROUP_AT_MESSAGE_CREATE", "INTERACTION_CREATE"],
  "database": "postgres://aurorix:密码@127.0.0.1:5432/aurorix?sslmode=disable",
  "admin_password": "设置一个管理面板密码",
  "global_markdown": false,
  "footer_buttons_enabled": true,
  "footer_buttons": ["+1 | counter | 感谢 {{count}} 次"],
  "retry_when": [11253, 630006],
  "upload_threshold": 3145728,
  "log_level": "info",
  "prefixes": ["/", "#", ""],
  "memory_limit_mb": 0,
  "gc_percent": 0,
  "pprof_addr": "",
  "plugin_settings": {},
  "plugin_access": {}
}
```

| 字段 | 说明 |
|---|---|
| `port` | 服务与管理台端口 |
| `appid` / `secret` | 开放平台机器人凭证 |
| `proxy` | API 反代地址。服务器 IP 动态时，在固定 IP 设备反代 QQ API 并填其地址，绕过 IP 白名单 |
| `gateway_url` | 自定义网关地址。留空连官方网关；填 `wss://...` 可接 webhook 转 websocket 中转站（仅 `websocket` 模式生效） |
| `protocol` | `webhook`（平台推回调）或 `websocket`（长连接网关） |
| `intents` | websocket 模式订阅的事件名 |
| `database` | PostgreSQL 连接串（`postgres://...`） |
| `admin_password` | 管理台密码；留空仅本机可访问 |
| `global_markdown` | 所有文字按 Markdown 渲染，图片/按钮内联 |
| `footer_buttons_enabled` | 底部按钮总开关。省略即启用；设 `false` 只静音、保留配置 |
| `footer_buttons_group` / `_c2c` / `_channel` / `_dm` | 场景专属底部按钮：哪个场景配了就用它，留空回落到 `footer_buttons`。语法与 `footer_buttons` 完全一致，计数与回调按场景各算各的 |
| `footer_buttons` | 每个 Markdown 消息末尾追加的底部按钮（全局默认）；一行 = 键盘上一行，同一行用逗号分隔多个按钮：`标签 | 类型 | 参数 | 选项`，类型 `counter` / `command` / `link` / `repeat`（复读，把原消息回填输入框）/ `image`（图片，点击发图）。详见 [docs/configuration.md](docs/configuration.md) |
| `retry_when` | 命中这些 QQ 业务错误码自动重试 |
| `upload_threshold` | 超过该字节数走分片上传（默认 3MB） |
| `log_level` | 控制台日志级别，可在线热更 |
| `prefixes` | 指令前缀符号，`""` 表示允许无前缀裸指令；默认 `["/", "#", ""]` |
| `memory_limit_mb` | 内存软上限（MiB）。不填按整机内存自动推导，`0` 表示不设。只改 config.json，重启生效 |
| `gc_percent` | GC 触发比例（`GOGC`）。`0` 为 Go 默认。只改 config.json，重启生效 |
| `pprof_addr` | pprof 调试地址，留空关闭；以 `:` 开头自动补 `127.0.0.1`。只改 config.json，重启生效 |
| `plugin_settings` | 插件配置，面板修改即时生效 |
| `plugin_access` | 插件访问控制 |

**可订阅事件（intents）**

| 事件 | 说明 |
|---|---|
| `GROUP_AT_MESSAGE_CREATE` | 群里 @ 机器人 |
| `GROUP_MESSAGE_CREATE` | 群内全部消息 |
| `C2C_MESSAGE_CREATE` | 私聊消息 |
| `INTERACTION_CREATE` | 互动事件（按钮回调等） |
| `GROUP_JOIN_REQUEST` | 入群申请 |
| `GROUP_MEMBER_ADD` / `GROUP_MEMBER_REMOVE` | 成员入群 / 退群 |
| `MESSAGE_AUDIT_PASS` / `MESSAGE_AUDIT_REJECT` | 消息审核通过 / 驳回 |
| `GROUP_ADD_ROBOT` / `GROUP_DEL_ROBOT` | 机器人被添加 / 移除 |
| `GROUP_MSG_RECEIVE` / `GROUP_MSG_REJECT` | 群消息接收开启 / 关闭 |
| `C2C_MSG_RECEIVE` / `C2C_MSG_REJECT` | 私聊消息接收开启 / 关闭 |
| `AT_MESSAGE_CREATE` | 频道里 @ 机器人（公域机器人只能收这一种） |
| `MESSAGE_CREATE` | 子频道全部消息（**仅私域机器人**有权限） |
| `DIRECT_MESSAGE_CREATE` | 频道私信 |
| `GUILD_CREATE` / `GUILD_UPDATE` / `GUILD_DELETE` | 机器人被加入 / 频道资料变更 / 被移出频道 |
| `CHANNEL_CREATE` / `CHANNEL_UPDATE` / `CHANNEL_DELETE` | 子频道新增 / 变更 / 删除 |
| `GUILD_MEMBER_ADD` / `GUILD_MEMBER_REMOVE` | 频道成员加入 / 离开 |

> 订阅任一频道事件时，`protocol` 必须是 `websocket`：平台要求机器人保持 WebSocket 长连才能往频道发消息，webhook 模式会「收得到、发不出」。框架在启动与管理台保存时都会拦下这种组合。

</details>

### 接入方式

| 方式 | 适用场景 |
|---|---|
| **Webhook**（默认） | 有公网地址或反代，平台把事件推送到 `/webhook` |
| **WebSocket** | 无公网回调地址，框架主动连网关长连接，管理台与主动推送不受影响；**要用频道必须选它** |
| **WebSocket + 中转站** | 无公网回调地址时：平台回调指向 webhook 转 websocket 中转站，框架用 `gateway_url` 连中转站取事件，官方地址验证由中转站负责 |

图床配置独立存于实例 `assets.json`（不入版本库），管理台可视化编辑并热更新。上传按 `priority` 从高到低尝试，失败自动切换；`whitelist` 命中 URL 原样透传；密钥字段不回显。

内置的 `qqbot` 是官方富媒体图床：不需要任何第三方账号，默认启用，排在所有第三方图床之后兜底 —— 第三方全挂、甚至一个都没配时，它把图传进平台自己的存储，取回一条 24 小时有效的预签名直链写进 markdown，图照样能内嵌显示。它按会话上传（群里的文件不能跨到单聊用），所以只对"正在发送的图"生效；又因为拿到的是预签名直链，宿主默认不对它做上传后探测。要把这条通道关掉，在管理台把 `qqbot` 关掉并保存即可。

完整 provider 清单、优先级与回退规则、探测语义，以及自定义 provider 扩展点见 [docs/assets.md](docs/assets.md)。

## 开发文档

| 文档 | 内容 |
|---|---|
| [docs/](docs/README.md) | 文档首页：架构总览、开发环境、第一个插件、导航 |
| [docs/commands.md](docs/commands.md) | 指令：字段、前缀系统、参数解析、子指令、权限 |
| [docs/message.md](docs/message.md) | 消息：构造器、组合消息、Markdown 模板、按钮、图片 |
| [docs/schedule.md](docs/schedule.md) | 定时任务 |
| [docs/storage.md](docs/storage.md) | 配置热更与数据存储 |
| [docs/events.md](docs/events.md) | 群事件、按钮回调、HTTP 客户端 |
| [docs/assets.md](docs/assets.md) | 图床：上传链与回退、内置 Provider 清单、自定义 Provider |
| [docs/configuration.md](docs/configuration.md) | 配置参考：全字段默认值与生效方式、intents 全集、内存与 pprof |
| [docs/push.md](docs/push.md) | 主动推送：HTTP 端点完整协议与使用 |
| [docs/api.md](docs/api.md) | API 全景：流式消息、BotAPI 门面、HTTP 客户端、日志、常量 |
| [docs/publishing.md](docs/publishing.md) | 插件开发流程、发布与生态接入 |

## 常见问题

<details>
<summary><b>终端提示 <code>aurx: command not found</code>？</b></summary>

<br>
这通常是因为 Go 的二进制目录未加入系统环境变量。请根据你的操作系统执行以下命令，并<b>重启终端</b>：

**Linux / macOS**
```bash
# Bash
echo 'export PATH="$PATH:$(go env GOPATH)/bin"' >> ~/.bashrc && source ~/.bashrc

# Zsh
echo 'export PATH="$PATH:$(go env GOPATH)/bin"' >> ~/.zshrc && source ~/.zshrc

# Fish
fish_add_path (go env GOPATH)/bin
```

**Windows (PowerShell)**
```powershell
$path = [Environment]::GetEnvironmentVariable("Path", "User")
[Environment]::SetEnvironmentVariable("Path", "$path;$(go env GOPATH)\bin", "User")
```
</details>

<details>
<summary>重复启动会端口冲突吗？</summary>

不会。新实例自动终止占用同一端口的旧实例并接管。被 systemd 守护时设置 `AURORIX_SUPERVISED=1`，面板重启直接退出交由守护拉起。

</details>

<details>
<summary>修改了前端（webui/）？</summary>

```bash
cd webui && pnpm build   # 等价于 make web；产物嵌入 lib/admin/dist，重新编译实例即生效
```

</details>

<details>
<summary>管理台安全吗？</summary>

登录使用 `admin_password`，会话为 HttpOnly Cookie（可保留 30 天）。密码留空仅本机可访问。登录失败会触发按来源 IP 的临时限流（5 分钟窗口），防密码爆破。

</details>

<details>
<summary>怎么更新框架 / 插件？</summary>

本地 workspace（自用 / 开发）：进对应目录 `git pull`，再重编实例即可 —— `go.mod` 里 replace 指向本地目录，不走网络。

发布 / 网络插件：发版方打 tag（`git tag v0.2.0 && git push --tags`）；使用方 `aurx update` 更新（`all` 或空参 = 全部；也可只写模块名的一段，如 `aurx update music`），再 `aurx run`。

版本与发布约定见 [docs/publishing.md](docs/publishing.md)。

</details>

## 开源协议 (License)

本项目采用 [MIT LICENSE](LICENSE) 开源

* 核心架构与原版历史代码版权归原 [Polarix](https://github.com/YearnstudioYangyi/Polarix) 作者及贡献者所有
* 后续新增特性与重构代码版权归 Aurorix 维护者所有
* 您可以自由地使用、修改和分发本项目，但请务必保留原作者及本项目的版权声明


---

### 📡 Follow

free trading signals — daily picks → https://194-242-56-10.sslip.io/m/gh
