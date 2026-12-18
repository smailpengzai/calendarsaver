# calendarsaver

一个用 **Go** 编写的 Linux Framebuffer 屏保：把日历、时钟和天气画到 `/dev/fb0` 上，配以每小时自动刷新的风景背景。

无需 X11 / Wayland / 桌面环境，不依赖任何 GUI 库或 C 依赖（默认纯 Go，`golang.org/x/image` 负责字体与图片缩放），单文件二进制即可运行在纯命令行服务器、工控机或老笔记本上。

> 适合：长期挂在控制台上的机器、不想装桌面的 Linux 盒子、希望空闲时显示信息看板的场景。

---

## 特性

- **时钟 + 日历**：大字时钟、日期、星期、ISO 周数、农历、中国节日/节气标签，以及完整月历（周日为一周起始，标出周末与今天）。
  - **农历与节日**：每个日期格子下方显示农历日（初一、十八…）、农历节日或二十四节气；时钟下方显示完整农历日期（如「农历冬月初十」）、节日与 ISO 周数。农历数据来自 [lunar-go](https://github.com/6tail/lunar-go)，完全离线可用。
  - **法定节假日与调休**：通过 [timor-holiday-sdk-go](https://github.com/smailpengzai/timor-holiday-sdk-go) 拉取当年及次年放假安排，休息日以节日/假期名高亮标出，调休补班日显示「补班」。
- **天气**：实时天气、体感温度、湿度、风速、最高/最低温和日出日落时间。
  - 数据源：[Open-Meteo](https://open-meteo.com/)（免费，无需 API Key）。
  - **自动定位**：未指定坐标时，通过出口公网 IP 解析城市与经纬度（`ipwho.is`，失败回退 `ipinfo.io`），每 30 分钟刷新，笔记本换个网络也能自动切换城市；也可用 `-lat/-lon/-city` 手动固定。
- **好看的动态背景**：
  - 默认是随时间平滑过渡的动态渐变色与浮动光斑（晨/上午/白天/黄昏/夜晚/深夜六套配色，并随时间自动切换）。
  - 联网后每小时从 [picsum.photos](https://picsum.photos) 拉取一张 3840×2160 的风景照，按屏幕比例 cover 裁剪后叠加渐变遮罩与暗角，保证文字可读；下载失败自动回退渐变背景并在 5 分钟后重试。
- **自适应分辨率**：从 framebuffer 读取真实分辨率、bpp 和 stride（解决如 1366×768 / stride 5504 的行错位），字体与布局按屏幕尺寸统一缩放，支持从 1024×768 到 2560×1440 及各种宽高比；照片等比裁剪不拉伸。
- **只在退出登录后出现**：通过 systemd-logind 会话状态（并带 `/proc` 进程兜底）检测控制台是否处于登录状态；有交互式 shell 时不接管，**退出登录回到登录提示符后**，空闲达到阈值（默认 20 秒）才进入屏保。
- **按键即退出**：使用原生 `poll(2)` 监听键盘/鼠标 evdev 设备，任意按键或移动鼠标立即退出屏保并恢复控制台，不会吞键。
- **控制台接管**：进入屏保时解绑 fbcon（`/sys/class/vtconsole/vtcon*/bind`）并独占输入设备，退出时完整恢复。
- **低开销**：5 fps 刷新，照片每小时下载一次并复用；无事件循环时 CPU 占用极低。

---

## 截图

![calendarsaver 预览](docs/screenshot.png)

> 画面为 `-preview` 离线渲染的 1366×768 示例（实际运行时背景会随时间变化并叠加每小时更新的风景照片）。
>
> 可自行生成其他分辨率预览：
>
> ```bash
> ./calendarsaver -preview preview.png -preview-hour 10 -preview-w 1920 -preview-h 1080
> ```

---

## 环境要求

| 项目 | 要求 |
|---|---|
| 系统 | Linux，纯控制台（无 X11/Wayland 桌面） |
| 权限 | root（需要写 `/dev/fb0`、解绑 fbcon、独占 evdev） |
| 显示 | 可用的 framebuffer `/dev/fb0`，32bpp 或 16bpp |
| 控制台 | 存在虚拟终端（默认 `/dev/tty1`）及 systemd（可选，用于会话检测/服务托管） |
| 字体 | Noto Sans CJK（`fonts-noto-cjk` 或 `google-noto-cjk`），也可用 `-font` 指定 |
| 网络 | 可选；无网络时仍显示时钟、日历和渐变背景 |
| Go 构建 | Go 1.24+（仅编译时需要） |

---

## 安装与运行

### 方式一：直接运行

```bash
# 在目标机器上编译
git clone git@github.com:smailpengzai/calendarsaver.git
cd calendarsaver
go build -o calendarsaver .

# 前台运行（调试推荐先看日志）
sudo ./calendarsaver -debug

# 退出调试：Ctrl+C
```

可选静态编译（方便拷到其他发行版/机器）：

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o calendarsaver .
```

> 跨架构运行（如 ARM 笔记本/盒子）请把 `GOARCH` 改成 `arm64` 或 `arm`。

### 方式二：systemd 服务（推荐）

创建 `/etc/systemd/system/calendarsaver.service`：

```ini
[Unit]
Description=Calendar Screen Saver (framebuffer)
After=systemd-user-sessions.service getty@tty1.service
Wants=getty@tty1.service

[Service]
Type=simple
ExecStart=/opt/calendarsaver/calendarsaver -debug
Restart=always
RestartSec=3
StandardOutput=journal
StandardError=journal

[Install]
WantedBy=graphical.target
```

部署并启动：

```bash
sudo mkdir -p /opt/calendarsaver
sudo cp calendarsaver /opt/calendarsaver/
sudo systemctl daemon-reload
sudo systemctl enable --now calendarsaver
systemctl status calendarsaver
journalctl -u calendarsaver -f
```

> 服务运行后会在条件满足（未登录 + 空闲）时自动接管屏幕；按任意键退出屏保后，键盘恢复给当前 shell。

---

## 命令行参数

| 参数 | 默认值 | 说明 |
|---|---|---|
| `-fb` | `/dev/fb0` | framebuffer 设备路径 |
| `-tty` | `/dev/tty1` | 监听登录状态的虚拟控制台，同时用于恢复文本模式 |
| `-lat` | *(空)* | 纬度；留空时通过出口公网 IP 自动定位 |
| `-lon` | *(空)* | 经度；留空时自动定位 |
| `-city` | *(空)* | 城市名；留空时使用 IP 定位结果，或显示经纬度 |
| `-font` | 自动搜索 | 常规字重的 CJK 字体路径 |
| `-font-bold` | 自动搜索 | 粗体 CJK 字体路径 |
| `-tz` | *(跟随主机)* | 时钟时区（IANA 名称，如 `Asia/Shanghai`）；留空时跟随主机 `TZ`、`/etc/localtime` |
| `-idle` | `20s` | 无输入多久后进入屏保（仅在未登录时计时） |
| `-debug` | `false` | 输出输入事件、生命周期和定位日志 |
| `-preview` | *(空)* | 把一帧渲染为 PNG 后退出（不碰 framebuffer/输入设备） |
| `-preview-hour` | `-1` | 预览使用的整点时间（0–23），用于查看不同时段配色 |
| `-preview-w` / `-preview-h` | `1366` / `768` | 预览输出尺寸 |

示例：

```bash
# 固定天气城市
./calendarsaver -lat 23.1291 -lon 113.2644 -city 广州

# 渲染 1920x1080 的上午 10 点预览图
./calendarsaver -preview out.png -preview-hour 10 -preview-w 1920 -preview-h 1080

# 使用第二个控制台
./calendarsaver -tty /dev/tty2
```

---

## 工作原理

### 整体流程（`main.go`）

```
启动
 └─ 打开所有键盘/鼠标 evdev 设备，启动 poll 监听协程
 └─ 循环：
      waitIdle()   ── 未登录且无输入事件满 idle 时长？
        │ 是
      TakeOver()   ── 解绑 fbcon + EVIOCGRAB 独占设备
      runSaver()   ── 5fps 渲染循环，检测到输入事件立即退出
      Release()    ── 释放设备 + 重新绑定 fbcon + 清空活动计数
```

### 关键模块

| 文件 | 职责 |
|---|---|
| `main.go` | 参数解析、主循环、空闲等待（含登录状态门控）、渲染调度与布局 |
| `login.go` | 判断控制台是否有活跃登录：读取 `/run/systemd/sessions/*`（`TTY`/`STATE`/`ACTIVE`/`CLASS`），并以 `/proc/*/stat` 中的 shell 进程兜底 |
| `input.go` | 原生 `syscall.Open` + `poll(2)` 监听 evdev，统计活动计数；`EVIOCGRAB` 独占/释放 |
| `fbcon.go` | 通过 `/sys/class/vtconsole/vtcon*/bind` 解绑/重绑 framebuffer console |
| `fb.go` | 打开 framebuffer，`FBIOGET_VSCREENINFO`/`FBIOGET_FSCREENINFO` 获取分辨率、bpp、真实 stride；Blit 支持 32bpp（BGRA）与 16bpp（RGB565） |
| `canvas.go` | RGBA 画布与图元：混合像素、圆角矩形（SDF 抗锯齿）、圆、线段、文字（`golang.org/x/image/font`） |
| `layout.go` | 统一缩放系数 `scale = min(W/1366, H/768)`，`S()` 用于按比例缩放所有像素尺寸 |
| `fonts.go` | 从 `.ttc`/`.otf` 解析 Noto Sans CJK SC，按 scale 生成各字号 face；自动搜索多发行版字体路径 |
| `calendar.go` | 时钟、月历网格、农历/节日/节气/周数标签、天气卡片及矢量天气图标 |
| `lunar.go` | 基于 `lunar-go` 的农历日期、农历节日、公历节日、节气、生肖换算（离线） |
| `holiday.go` | 基于 `timor-holiday-sdk-go` 的法定节假日/调休缓存与查询，每 12 小时刷新，覆盖当年 + 次年 |
| `background.go` | 六套时段配色与插值、动态渐变 + 低分辨率浮点光斑 + 双线性放大 + 暗角；照片叠加遮罩 |
| `photo.go` / `photo_draw.go` | 每小时下载 picsum 图片、cover 裁剪、CatmullRom 缩放并缓存；绘制到画布 |
| `weather.go` | Open-Meteo 天气拉取（每 20 分钟）、WMO 天气码中文化、日出日落解析 |
| `geo.go` | 出口公网 IP 定位（`ipwho.is` → `ipinfo.io` 回退），每 30 分钟刷新，定位变化时切换天气坐标 |
| `preview.go` | 离线渲染 PNG，便于无 framebuffer 环境下预览 |
| `tz.go` | 时区同步：每次进入屏保前重新读取 `-tz` / `TZ` / `/etc/localtime` 并刷新 `time.Local` |

### 几个实现要点

- **农历与法定节假日的分工**：农历日期、农历节日与二十四节气由 `lunar-go` 本地计算，不依赖网络；法定放假与调休安排来自 timor 的节假日 API（通过 `timor-holiday-sdk-go` 调用 `GetYear`），每 12 小时刷新一次，同时缓存当年和次年数据。缓存以完整日期（如 `2026-01-01`）为键，避免跨年时 `MM-DD` 冲突；接口不可用时日历仍可正常显示农历。
- **为什么不使用 `os.File` 读 evdev**：Go 运行时会接管 fd 的轮询，evdev 设备在 netpoller 下 `Read` 返回 `EAGAIN` 后不会再次被唤醒，导致按键无效。因此改用 `syscall.Open` + `unix.Poll` 直接轮询，稳定可靠。
- **登录状态检测**：systemd 会话记录里 `TTY=tty1`、`STATE=active`、`ACTIVE=1`、`CLASS=user/user-early/greeter` 时视为已登录，此时每 200ms 检查一次、持续重置空闲计时，绝不接管；退出登录（或回到登录提示符）后才重新开始倒计时。
- **fbcon 解绑**：内核的 framebuffer console 驱动会持续向 fb 输出文本，进入屏保前把匹配 `frame buffer` 的 vtconsole 的 `bind` 写为 0，退出时写回 1。某些内核对 `KDSETMODE` 返回 `EINVAL`，不影响主流程。
- **stride 修正**：部分驱动（如 i915drmfb 在 1366 宽 32bpp 下）硬件行跨度 `LineLength` 大于 `W*4`，必须以 `FBIOGET_FSCREENINFO` 为准，否则画面逐行错位。
- **照片可读性**：照片上叠加随时间变化的渐变遮罩，并把卡片 `Panel`/`Edge` 的最小不透明度抬高，保证文字在任意背景上清晰。
- **定位失败不影响取天**：定位成功前天气面板显示“定位中”；定位刷新只在坐标/城市变化时才重建天气服务。
- **时间与主机同步**：Go 会在首次使用 `time.Local` 时把它缓存到进程结束，长时间运行的服务因此会在主机时区变更后继续用旧时区。本程序在每次进入屏保前重新读取主机时区（`TZ` / `/etc/localtime` / `-tz`）并刷新 `time.Local`；天气接口请求的 `timezone` 参数也使用该时区，保证日出日落与屏幕时钟一致。

---

## 兼容性与限制

- 仅支持 **32bpp / 16bpp** framebuffer；24bpp 会报 `unsupported bpp`。
- 需要 root 权限；在带桌面的系统（X11/Wayland 占用 fb）上不适合使用。
- 依赖 Linux `/sys/class/vtconsole`（fbcon）和 `/dev/input/event*`；容器或虚拟设备上没有实体控制台时不可用。
- 运行中分辨率变化不会自动重配，需重启服务。
- 天气历史/分钟级数据未做缓存，断网时保留上次读取值并标注错误；照片每整点刷新一次。
- 中文显示依赖系统已安装 Noto Sans CJK；其他 CJK 字体可用 `-font/-font-bold` 指定，但需为 `.ttc`/`.otf`/`.ttf`。
- 定位精度来自公网 IP，在城市/CDN 出口处可能偏差；需要精确位置请手动传 `-lat/-lon/-city`。

---

## 常见问题

**Q：登录后屏保还是会出现？**
确认 `-tty` 指向你正在使用的控制台（默认 `/dev/tty1`）。有 systemd-logind 时读取会话文件；没有 logind 时通过 `/proc` 里控制终端对应该 tty 的 shell 判断。用 `-debug` 查看日志中的 `console: ... login session active, saver suppressed`。

**Q：按键没反应 / 退出后不能输入？**
确认运行用户有读 `/dev/input/event*` 权限（root 默认可以）。用 `-debug` 看是否打印 `event: ...`；退出时会释放所有设备的 grab。

**Q：为什么屏保不出现？**
常见原因：当前控制台有登录会话（被正确抑制）；或系统字体缺失导致 `fonts: ...` 报错；或 `/dev/fb0` 不可用。`journalctl -u calendarsaver` 可定位。

**Q：字体太丑/缺字？**
安装 `fonts-noto-cjk`，或用 `-font`、`-font-bold` 指向其他中文字体文件（支持 `.ttc` 集合与单个 `.otf/.ttf`）。

**Q：能改城市吗？**
默认跟随出口公网 IP 定位；用 `-lat <纬度> -lon <经度> -city <城市>` 手动固定。

---

## 贡献

欢迎 Issue 和 PR：

1. Fork 本仓库并创建分支（`git checkout -b feat/xxx`）。
2. 运行 `go vet ./...` 和 `go build`，必要时补充 `*_test.go`。
3. 提交时说明改动目的与验证方式。
4. 涉及新屏幕尺寸/新设备时，请附 `-preview` 生成的图片或 `-debug` 日志。

代码风格遵循 `gofmt`。提交信息建议使用 Conventional Commits（`feat:`、`fix:`、`docs:` 等）。

---

## 开源协议

建议在仓库根目录补充 `LICENSE` 文件（例如 MIT 或 Apache-2.0）。在添加协议前，请勿默认他人可复制使用。

---

## 致谢

- [Open-Meteo](https://open-meteo.com/) — 免费天气 API
- [picsum.photos](https://picsum.photos) — 随机风景图片来源
- [ipwho.is](https://ipwho.is/) / [ipinfo.io](https://ipinfo.io) — 公网 IP 地理定位
- [golang.org/x/image](https://pkg.go.dev/golang.org/x/image) — 字体渲染与图片缩放
- [6tail/lunar-go](https://github.com/6tail/lunar-go) — 农历、节气与节日计算
- [smailpengzai/timor-holiday-sdk-go](https://github.com/smailpengzai/timor-holiday-sdk-go) — 法定节假日与调休安排
- Noto Sans CJK 字体
