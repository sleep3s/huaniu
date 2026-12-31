# 花牛音乐 · huaniu

> 用 **Go + [MyGo](https://mygo.egoist.dev) 原生 UI** 编写的本地桌面音乐播放器：没有 Electron、没有 Chromium、没有 WebView、没有 HTML/CSS/JS。

[![License: MIT](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.27+-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![UI: MyGo native](https://img.shields.io/badge/UI-MyGo%20native-ff5fa2)](https://mygo.egoist.dev)
![No Ads](https://img.shields.io/badge/ads-none-brightgreen)
![Offline](https://img.shields.io/badge/offline-no%20network-2ea44f)
![Lightweight](https://img.shields.io/badge/lightweight-~27%20MB-00b4d8)
![Portable](https://img.shields.io/badge/portable-no%20install-22c55e)
[![Latest release](https://img.shields.io/github/v/release/sleep3s/huaniu?color=ff5fa2)](https://github.com/sleep3s/huaniu/releases/latest)

**花牛音乐**（英文副标 HUANIU MUSIC，项目与程序包名 **huaniu**）是一个纯 Go 的原生桌面音乐播放器。界面、唱片与音乐波纹全部由 Go 自绘，音频解码播放、元数据解析、曲库扫描也在 Go 里完成；支持 macOS、Windows 与 Linux。

> **轻量 · 无广告 · 无弹窗 · 无需登录 · 无遥测 · 离线可用 · 绿色免安装 · 免费开源（MIT）**

## 为什么是花牛音乐

- **轻量**：单个可执行文件约 27 MB、安装包约 18 MB，没有浏览器内核，内存占用低、启动快（首次启动需编译一次 Metal 管线，约数秒，之后秒开）；相比动辄上百 MB 的 Electron 桌面应用体积小一个量级。
- **绿色免安装**：Windows 便携 zip 解压后双击 `花牛音乐.exe` 即用，Linux 通用包解压后直接 `./huaniu`；不写注册表、不装服务、不需要管理员 / root 权限，配置只保存在用户目录的 `state.json`，删除程序目录和配置目录即可彻底移除（详见[绿色 / 免安装说明](#绿色--免安装说明)）。
- **无广告**：界面里没有任何广告位、推广卡片、会员提示、弹窗或「猜你喜欢」，只有你的音乐。
- **无登录、无账号**：打开即用，不要求注册、登录、手机号或第三方授权。
- **无遥测、不联网**：不做使用统计、不收集设备信息、不检查更新、不请求任何远程接口；断网也能完整使用。
- **本地优先、隐私友好**：只播放你自己电脑上的音乐文件，歌曲、歌词、收藏与歌曲库都保存在本机，不上传任何内容。
- **免费开源**：MIT 许可，代码可审计、可修改、可分发、可商用。
- **纯 Go 原生 UI**：没有 Electron、Chromium、WebView，也没有 HTML/CSS/JS。

![正在播放（折叠模式：歌词在播放按钮上方，股票 K 线波纹）](docs/screenshots/01-now-playing.png)

## 界面预览

<p>
  <img src="docs/screenshots/02-now-playing-expanded.png" alt="正在播放：展开右侧歌词与播放队列（极光森林皮肤 × 声波涟漪波纹）" width="49%">
  <img src="docs/screenshots/03-appearance.png" alt="外观与皮肤：8 套皮肤、6 种音乐波纹" width="49%">
</p>
<p>
  <img src="docs/screenshots/04-playlists.png" alt="我的歌曲库：自定义歌单与歌曲管理" width="49%">
  <img src="docs/screenshots/05-library.png" alt="全部歌曲：本地曲库与海盐苏打浅色皮肤" width="49%">
</p>

## 功能亮点

- **原生桌面界面（纯 Go）**：单个可执行文件（约 27 MB），无浏览器内核，无广告、无弹窗、无后台联网；Metal / CPU 自绘，内含自绘黑胶唱片、律动可视化与全套原生控件。
- **正在播放页**：
  - 黑胶唱片随播放旋转，专辑封面取色驱动整窗强调色；K 线模式只缩小唱片并保持与背景光晕同心；
  - **右侧「歌词 / 播放队列」面板可折叠**：默认折叠为紧凑模式，歌词显示在播放按钮正上方（当前句高亮 + 下一句预告），点击歌词条或顶栏「展开歌词」恢复右侧面板；面板右上角箭头可再次折叠，状态自动保存；
  - 进度拖动 / 键盘跳转、音量 / 静音、随机、单曲循环 / 列表循环、上一首 / 下一首、播完自动切歌。
- **6 种音乐波纹**（顶栏「外观」切换并保存），全部由当前曲目的**真实音频峰值包络 + 播放位置**驱动：
  - **环形律动**：72 根围绕唱片的放射律动条；
  - **声波涟漪**：向外扩散的多层声波环；
  - **声波曲线**：极坐标波形 + 回声细线；
  - **星环光点**：两圈随节奏呼吸的星点轨道；
  - **频谱柱阵**：舞台上下对称的频谱柱；
  - **股票 K 线**：红涨绿跌的 24 根蜡烛图（含上下影线、水平参考线、最新价虚线），最新一根在最左侧、整排自左向右滚动；暂停时也有红绿交替的待机行情。
- **8 套皮肤**（「外观」面板实时切换并保存）：
  - 深色：**曜夜流光**（默认，主题色跟随封面取色）、**极光森林**、**霓虹夜行**、**复古磁带**、**玫瑰微醺**、**黑胶经典**；
  - 浅色：**奶油日光**、**海盐苏打**；
  - 切换后整窗背景、侧栏、卡片、文字、强调色渐变，以及原生滑块、输入框、对话框、提示同步换肤。
- **我的歌曲库（自定义歌单）**：
  - 侧栏「我的歌曲库」点 **+** 新建任意多个歌曲库，支持重命名、删除（仅删除歌库，不动歌曲文件）；
  - 在全部歌曲 / 收藏 / 歌曲库中，点歌曲行尾 **+** 加入歌曲库（可顺便**新建并加入**）；
  - 进入歌曲库后可用「添加音乐」批量勾选 / 取消，行尾 **×** 从该歌曲库移除；顶部搜索在当前歌曲库范围内过滤。
- **本地曲库**：
  - 启动时后台扫描系统音乐文件夹 `~/Music`（最多 3 层 / 300 首，只读不改文件），自动读取内嵌封面与标签；
  - 「导入音乐」「导入整个文件夹」使用原生文件对话框，也可把音频、`.lrc`、整个文件夹直接拖进窗口；导入的歌曲会被记住，下次启动自动恢复；
  - 「全部歌曲」「我的收藏」、实时搜索、播放队列、移除曲目（仅移出应用，不删除磁盘文件）。
- **封面、歌词与元数据**：
  - 纯 Go 解析 MP3（ID3v2.2 / v2.3 / v2.4、ID3v1）、FLAC（Vorbis Comment + PICTURE）、LRC；内嵌封面解码为位图，没有封面时按标题哈希生成渐变封面；
  - `.lrc` 同名自动关联，逐行高亮 + 自动滚动，点击某句跳转播放；折叠模式下在播放按钮上方同步显示当前句。
- **系统集成**：锁屏 / 系统媒体控制（Now Playing / 媒体键：播放、暂停、上一首、下一首、停止、跳转）；系统「减少动态效果」下自动降低动效。

## 下载与安装

点击文件名即可直接下载（安装包托管在 [GitHub Releases · v1.0.0](https://github.com/sleep3s/huaniu/releases/tag/v1.0.0)，对应源码标签 `v1.0.0`）：

| 平台 | 架构 | 安装包 / 文件 | 说明 |
| --- | --- | --- | --- |
| macOS | Apple Silicon（M 芯片） | [huaniu-1.0.0-arm64.dmg](https://github.com/sleep3s/huaniu/releases/download/v1.0.0/huaniu-1.0.0-arm64.dmg)（17.6 MB） | 双击 DMG，把 **花牛音乐** 拖入 Applications（安装式） |
| macOS | Intel（x86_64） | [huaniu-1.0.0-amd64.dmg](https://github.com/sleep3s/huaniu/releases/download/v1.0.0/huaniu-1.0.0-amd64.dmg)（18.2 MB） | 同上；本机已实机运行验证 |
| Windows | x64 | [huaniu-1.0.0-windows-amd64.zip](https://github.com/sleep3s/huaniu/releases/download/v1.0.0/huaniu-1.0.0-windows-amd64.zip)（19.0 MB） | **绿色免安装**：解压到任意目录，双击 `花牛音乐.exe` 即用（不写注册表、不需要管理员权限，`icon.png` 为快捷方式备用图标） |
| Linux | x86_64 | [huaniu_1.0.0_amd64.deb](https://github.com/sleep3s/huaniu/releases/download/v1.0.0/huaniu_1.0.0_amd64.deb)（18.9 MB） | 安装版（Debian / Ubuntu）：`sudo dpkg -i huaniu_1.0.0_amd64.deb`，依赖由包管理器拉取 |
| Linux | x86_64 | [huaniu-1.0.0-1.x86_64.rpm](https://github.com/sleep3s/huaniu/releases/download/v1.0.0/huaniu-1.0.0-1.x86_64.rpm)（18.9 MB） | 安装版（Fedora / RHEL）：`sudo rpm -i huaniu-1.0.0-1.x86_64.rpm` |
| Linux | x86_64 | [huaniu-1.0.0-linux-amd64.tar.gz](https://github.com/sleep3s/huaniu/releases/download/v1.0.0/huaniu-1.0.0-linux-amd64.tar.gz)（19.2 MB） | **绿色免安装**：解压后直接运行 `./huaniu`（含 `huaniu.desktop` 与图标；不写系统目录、不需要 root；需系统已装 GTK 4.14+ 等桌面库）。可选：下载同目录的 [install.sh](https://github.com/sleep3s/huaniu/releases/download/v1.0.0/install.sh) 配合压缩包注册到应用菜单（`sh install.sh`，用户级安装到 `~/.local/huaniu.app`；`sh install.sh --uninstall` 卸载并保留配置）；Arch 用户另可取 [PKGBUILD](https://github.com/sleep3s/huaniu/releases/download/v1.0.0/PKGBUILD) |

校验文件：[SHA256SUMS.txt](https://github.com/sleep3s/huaniu/releases/download/v1.0.0/SHA256SUMS.txt)（下载后执行 `shasum -a 256 -c SHA256SUMS.txt` 校验安装包完整性）。

> 说明：macOS 版本为 ad-hoc 签名、未做 Apple 公证，首次打开若被 Gatekeeper 拦截，请右键 →「打开」。Windows 便携版未做代码签名，首次运行可能出现 SmartScreen 提示（点「更多信息 → 仍要运行」）。Windows 的 NSIS 安装向导（`huaniu-setup-1.0.0-amd64.exe`）需要在装有 NSIS（`makensis`）的环境执行 `go tool mygo build` 才会生成；当前仅提供便携 zip。

### 绿色 / 免安装说明

- **Windows 便携版（zip）——绿色软件**：解压即用，不写注册表、不装服务、不需要管理员权限，只依赖 Windows 10/11 自带的系统 DLL（DirectX / DirectWrite / WASAPI 等），无需额外运行库。配置只写入 `%AppData%\花牛音乐\` 下的 `state.json` 与 `window-state.json`。彻底移除：删除解压目录 + 删除 `%AppData%\花牛音乐\`。
- **Linux 通用包（tar.gz）——免安装，但不是零依赖**：解压后 `./huaniu` 即可运行，不需要 root、不写系统目录。运行时需要系统已有 **GTK 4.14+**（`.deb` / `.rpm` 同时声明 **WebKitGTK 6.0**，推荐一并安装），以及桌面环境常规的 ALSA / PulseAudio、Vulkan / OpenGL、fontconfig、X11 / Wayland 库。Ubuntu 24.04+、Debian 13+、Fedora 40+、Arch 等较新发行版可直接运行；Ubuntu 22.04 等旧系统因 GTK 版本过低无法启动（`install.sh` 会提前检查并提示；也可改用 `.deb` / `.rpm` 让包管理器拉齐依赖）。配置写入 `~/.config/花牛音乐/` 下的 `state.json` 与 `window-state.json`。彻底移除：删除解压目录 + 删除 `~/.config/花牛音乐\`（若用过 `install.sh`，先执行 `sh install.sh --uninstall`，它会保留配置目录）。
- **macOS（DMG）**：属于安装式分发——把 `花牛音乐.app` 拖入 Applications 即可；卸载为删除 `.app` 与 `~/Library/Application Support/花牛音乐/`。
- **数据说明**：无论哪种版本、哪种安装方式，应用都**只读取**你的音乐文件（`~/Music` 与手动导入的路径），不会复制、移动或删除原文件；「移除曲目」「删除歌曲库」都只改 `state.json`，不动磁盘上的音乐。

## 快捷键

焦点不在输入框时生效：

| 按键 | 功能 |
| --- | --- |
| `Space` | 播放 / 暂停 |
| `←` / `→` | 快退 / 快进 5 秒（进度条聚焦时同样生效） |
| `↑` / `↓` | 音量 +5% / -5% |
| `M` | 静音 / 取消静音 |
| `S` | 随机播放开关 |
| `R` | 循环模式：关 → 列表循环 → 单曲循环 |
| `L` | 收藏 / 取消收藏当前歌曲 |
| `N` / `P` | 下一首 / 上一首 |
| `⌘F` / `Ctrl+F` | 聚焦搜索框 |
| `Esc` | 返回「正在播放」 |

## 支持的音频格式

| 格式 | 播放 | 标签 / 封面 |
| --- | --- | --- |
| MP3 | ✅（纯 Go 解码） | ID3v2.2 / v2.3 / v2.4（标题、艺人、专辑、年份）+ APIC/PIC 封面；ID3v1 兜底 |
| FLAC | ✅（纯 Go 解码） | Vorbis Comment + PICTURE 封面 |
| WAV | ✅（内置 PCM 8–32bit / float） | 无标签，按「歌手 - 歌名」文件名拆分；自动生成渐变封面 |
| M4A（AAC / ALAC） | ✅（macOS 用系统 AudioToolbox 解 AAC，ALAC 纯 Go） | 不解析 ilst 标签（回退文件名）；HE-AAC 与受 DRM 保护的文件无法播放 |
| OGG Vorbis / AAC(ADTS) / AIFF | ✅ | 不解析标签 |

- 歌词支持 LRC（UTF-8，一行多时间戳、`[mm:ss.xx]`）。
- 标签只读取文件头 3 MB；超大封面可能读取不全（会回退为程序生成封面）。

## 从源码运行与构建

环境要求：**Go 1.25+**（`go.mod` 声明 `go 1.27.5` 并带 `tool github.com/egoist/mygo/cmd/mygo`；Go 1.25+ 默认 `GOTOOLCHAIN=auto`，会自动下载并使用 go1.27.5 工具链，也可以直接安装 Go 1.27.5+）。不需要 Node / Bun，也不需要 cgo；macOS 上生成 `.app` / DMG 使用系统自带的 `codesign`、`hdiutil`（有 Xcode Command Line Tools 即可）。首次命令会下载依赖与工具链，需要联网，之后可离线编译。

```bash
git clone https://github.com/sleep3s/huaniu.git
cd huaniu

go tool mygo dev        # 开发模式：编译并启动，改 Go 文件自动重启（关闭应用窗口即结束）
go test ./...           # 无窗口视图测试（ui.NewTester：点击、输入、断言）
go tool mygo vet .      # Go vet + MyGo 原生 UI 检查（未跟踪信号读取、视图构建期间写信号等）
go tool mygo build      # 打包，输出到 build/；-platform 的默认值是 darwin/amd64
```

> 注意：`go tool mygo build` 的 `-platform` **默认固定为 `darwin/amd64`**，不会跟随当前系统；在 Windows / Linux 或 Apple Silicon 上构建时请显式指定平台：

```bash
go tool mygo build -platform darwin/arm64     # macOS Apple Silicon（.app + dmg）
go tool mygo build -platform windows/amd64    # Windows x64（exe + zip）
go tool mygo build -platform linux/amd64      # Linux x86_64（可执行文件 + tar.gz + deb / rpm / PKGBUILD）
```

交叉编译全部平台（不需要 cgo，任意系统都可以构建）：

```bash
go tool mygo build -platform darwin/amd64,darwin/arm64,windows/amd64,linux/amd64
```

- 产物目录：`build/darwin-amd64`、`build/darwin-arm64`、`build/windows-amd64`、`build/linux-amd64`（由 `mygo.json` 的 `out` 决定）。
- macOS 的 `.app` / DMG 需要 macOS 的签名与磁盘镜像工具（`codesign`、`hdiutil`）；Windows 的 NSIS 安装向导 `huaniu-setup-*.exe` 只在有 NSIS（`makensis`）的环境才会生成，在 macOS 上交叉编译 Windows 目标得到的是便携 `花牛音乐.exe` 与 `huaniu-*.zip`（Windows 安装包可直接用 `go tool mygo build -platform windows/amd64` 生成，不生成也可直接使用便携 zip）。
- 应用显示名由 `mygo.json` 的 `name`（花牛音乐）决定，包名 / 安装包 / Linux 可执行文件等 ASCII 名称由 `slug`（`huaniu`）决定；Bundle ID 为 `com.huaniu.music`。
- `mygo.json` 以及 `go tool mygo ...` 里的 **mygo 是开发框架的名字**（类似 Electron 项目里的 `electron`）；配置文件必须叫 `mygo.json`，这是框架固定的文件名（`cmd/mygo/config.go` 里写死）。软件本身的名字是 **花牛音乐 / huaniu**：窗口标题、界面品牌、`.app`、DMG、`.deb` / `.rpm`、配置目录都是花牛音乐，应用界面里不出现 mygo。
- 调试渲染：`MYGO_GPU=0` 强制 CPU 渲染；`MYGO_FRAME_STATS=1` 打印慢帧；开发构建默认带 `mygo-automation` 套接字，可用 `mygo-automation snapshot/screenshot/click` 驱动界面。
- 3 首示例曲目（《晚风电台》《雨停之前》《迷途星》）为项目原创内容，音频由数学合成生成，WAV 与 PNG 封面内嵌在二进制的 `assets/` 中。

## 项目结构

```
huaniu/
├── main 包（纯 Go，第三方依赖仅 MyGo 框架）
│   ├── app.go           # App 状态、信号、主题、面板折叠、主入口
│   ├── ui_shell.go      # 根视图（换肤重建）、侧栏、顶栏、拖放遮罩、迷你播放器
│   ├── ui_now.go        # 正在播放页、黑胶自绘、折叠歌词条、歌词面板、队列、曲库列表
│   ├── ui_dialogs.go    # 对话框：新建/重命名/删除歌曲库、添加音乐、外观与皮肤
│   ├── skins.go         # 8 套皮肤配色、6 种波纹定义、皮肤/波纹切换与持久化
│   ├── viz.go           # 6 种音乐波纹自绘（环形/涟漪/曲线/光点/频谱柱/股票 K 线）
│   ├── playlists.go     # 歌曲库模型：创建、重命名、删除、增删歌曲、查询
│   ├── player.go        # 音频引擎（MyGo audio）、峰值包络、切歌/循环/随机、Now Playing
│   ├── library.go       # 示例曲目、扫描 ~/Music、导入流程、LRC 关联、时长探测
│   ├── track.go         # Track 模型、state.json 读写
│   ├── metadata.go      # ID3v2/ID3v1/FLAC/LRC 解析，封面解码与调色板、程序生成封面
│   ├── assets.go        # 内嵌示例音频/封面、时间格式化
│   ├── icons.go         # SVG 图标（由 MyGo 着色渲染）
│   ├── dialogs.go       # 原生文件对话框封装
│   ├── assets/          # 3 首原创示例 WAV + PNG 封面（go:embed）
│   ├── resources/       # 应用图标 icon.png（1024×1024）
│   ├── main_test.go     # 基础视图测试
│   └── features_test.go # 歌曲库 / 皮肤 / 波纹 / 面板折叠流程测试
├── docs/screenshots/    # README 界面截图
├── mygo.json            # MyGo 框架应用配置（文件名由框架固定；name=花牛音乐, slug=huaniu, identifier, version, MIT）
├── LICENSE              # MIT 开源许可证
├── go.mod / go.sum
└── build/               # 构建产物（已加入 .gitignore，发布时上传 Releases）
```

## 验证说明

- `go test ./...` 与 `go vet ./...` 全部通过，覆盖：播放页 / 歌词 / 收藏 / 搜索 / 队列、歌曲库模型（创建、重名与长度校验、增删、重命名、清理、删除）、皮肤与波纹切换、右侧面板折叠流程（默认折叠 → 歌词条展开 → 面板头折叠 → 顶栏展开）、以及完整界面流程（新建歌曲库 → 添加音乐勾选 → 移除 → 外观换肤换波纹 → 从全部歌曲加入 → 重命名 → 确认删除）。
- 真机自动化（`mygo-automation`）验证了 1060 宽窗口布局、面板折叠 / 展开、播放时紧凑歌词随进度高亮、K 线自左向右滚动、碟片与光晕 / 阴影同心对齐、6 种波纹与多套皮肤切换、状态持久化。
- 已构建并校验：macOS Intel / Apple Silicon（`.app` + DMG 校验通过，Mach-O 架构正确）、Windows x64（PE32+ 可执行文件 + 便携 zip）、Linux x64（ELF + deb / rpm / tar.gz / PKGBUILD）；其中仅 macOS Intel 版本在本机实机运行验证，其余平台为交叉编译产物，尚未在对应系统实机测试。

## 已知限制

- 本地播放器，不含在线音源、账号、歌词搜索或云同步（也因此没有任何广告、推荐与弹窗）。
- 应用不发起任何网络请求，不收集遥测数据。
- 不支持内嵌歌词（SYLT / USLT）、M4A `ilst` 标签、CUE / APE / WMA / Opus。
- 歌曲库暂不支持拖拽排序或手动排序（按曲库顺序显示）；播放队列仍为全曲库顺序，不随当前歌曲库变化。
- 未使用 Apple Developer ID 签名 / 公证，也未做 Windows 代码签名；对外分发时对方系统可能提示风险，需要右键打开或手动允许。
- 仅验证了 macOS x64 的本机运行；macOS arm64、Windows 与 Linux 为交叉编译产物，尚未在对应平台实机运行验证。Windows 版面向 Windows 10/11 x64（依赖系统自带的 DirectX / DirectWrite / WASAPI）；Linux 版需要 GTK 4.14+（`.deb`/`.rpm` 另声明 WebKitGTK 6.0），旧发行版可能无法启动。

## 开源许可

本项目采用 **MIT License**，见 [LICENSE](LICENSE)。你可以自由使用、修改、分发、商用，只需保留版权与许可声明。

- 应用显示名：**花牛音乐**（窗口标题、侧栏品牌、`.app` 显示名、DMG 内应用名均使用此名称；侧栏英文副标 HUANIU MUSIC）。
- 项目 / 程序包名：**huaniu**（GitHub 仓库目录、Go module、DMG / 安装包 / Linux 可执行文件与桌面图标名称）；Bundle ID：`com.huaniu.music`。
- 第三方框架：[MyGo](https://github.com/egoist/mygo)（`github.com/egoist/mygo`，原生 UI 与音频能力）。
- 欢迎 Issue 与 Pull Request。
