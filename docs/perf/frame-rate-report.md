# 前端帧率测量与优化报告

## 结论摘要

本轮通过 Chrome DevTools Protocol 在 4x CPU 降速下完成 16 个重点路由的桌面端与移动端测量，保留 6 组有数据支撑的修改，回退 4 组无收益或造成退化的修改。基线、修复后测量使用同一构建入口、同一数据集、同一操作序列与同一套脚本。

- 桌面端 101 条配对记录：平均 FPS `72.13 → 72.57`，平均 P95 帧时间 `13.98 → 13.47ms`（-3.7%），`>33ms` 帧数 `137 → 112`，`>50ms` 帧数 `105 → 91`，Long Task `102 → 88`（-13.7%），最长 Long Task `580 → 409ms`，Layout `2159 → 926`（-57.1%），平均 JS 堆 `9.91 → 9.36MB`，平均 DOM 节点 `1834 → 1553`。
- 移动端 89 条配对记录：平均 FPS `72.00 → 72.32`，平均 P95 `13.60 → 13.47ms`，Long Task `101 → 90`，最长 Long Task `549 → 401ms`，Layout `1391 → 377`，平均脚本执行时间 `92.70 → 83.79ms`。
- 侧边栏连续折叠/展开：`/usage` 从 `66.47 FPS / P95 26.6ms / 5 次 Long Task` 提升到 `72.74 FPS / P95 13.5ms / 0 次`；`/admin/users` 从 `67.25 FPS / P95 26.7ms / 3 次` 提升到 `73.00 FPS / P95 13.5ms / 0 次`；`/dashboard` 为 `73.50 FPS / 1 次（54ms）`，`/admin/dashboard` 为 `73.49 FPS / 0 次`，`/admin/ops` 为 `74.25 FPS / 0 次`。
- 主题切换场景 6 个路由：平均 FPS `66.89 → 71.21`，平均 P95 `24.52 → 13.48ms`（-45.0%），`>50ms` 帧数 `24 → 9`，Long Task `25 → 7`（-72.0%）；`/usage` 单次样本出现 `228ms` Long Task，随后三轮复测均为 `64–66ms`。
- `/admin/ops` 空闲态 Layout `301 → 0`，SSE 更新场景 Layout `715 → 0`；`/admin/settings` 冷加载 DOM 节点 `4842 → 921`，XHR `39 → 20`，主线程任务时间 `2001.6 → 1546.7ms`。
- 空闲态 16 个桌面端与 16 个移动端记录中 rAF 回调计数均为 0；62 秒后台记录中隐藏态 rAF、timer、interval 回调与请求数均为 0，隐藏 5 秒与 30 秒快照中所有 CSS 动画为 `paused` 且 `currentTime` 完全一致，后台 FPS 为 `74.98–75.02`、Long Task 为 0。
- 视觉对照 28 张截图（7 个路由 × 2 个视口 × 2 个主题）中 24 张像素完全一致，4 张 `/admin/ops` 差异来自脉冲线相位，差异像素占比 `0.14%–0.43%`。
- 未达到项集中在约束冲突与既有长任务：Chrome 以 75Hz 输出 rAF，平滑页面 P95 已处于 `13.4–13.5ms` 测量下限，整体 P95 无法再下降 30%；冷加载与路由切换仍有超过 100ms 的 Long Task；`test:run` 存在 3 项未改动模块的既有失败。

## 测试环境

| 项目 | 内容 |
| --- | --- |
| 设备 | 13th Gen Intel Core i7-13700，16 核 24 线程 |
| 内存 | 63.68GB |
| 系统 | Microsoft Windows 11 家庭中文版 10.0.22621 |
| 浏览器 | Chrome 158.0.8127.108，headless 模式 |
| Node.js | v25.2.1 |
| 前端构建 | Vue 3.5、Vite 5 生产构建，静态服务 `http://127.0.0.1:43174` |
| 后端 | Go 服务 `http://127.0.0.1:18080`，本地 PostgreSQL 与 Redis |
| CPU 降速 | 4x |
| 视口 | 1440x900；390x844；DPR 1 |
| 基线工作区 | `C:\Users\EDY\.codex\worktrees\sub2api\perf-baseline`，静态服务 `http://127.0.0.1:43175` |
| 基线采集时间 | 桌面端 2026-12-17 19:02（本地时间），移动端 19:24 |
| 修复后采集时间 | 最终构建 22:25；桌面端 22:26–22:35，移动端 22:36–22:44；后台与主题专项 22:46–22:55 |

基线构建产物保存在独立 worktree 中，修复后构建输出到主仓库 `backend/internal/web/dist`，两者均通过同一套 `tools/perf/serve.mjs` 静态服务与 18080 后端运行。

完整场景采集后完成 Chart.js 延迟修改回退与后台动画暂停逻辑，随后重新执行生产构建、完整质量门禁，并以最终构建重新采集桌面端、移动端完整集及后台、主题、自动刷新与 SSE 专项。报告中的修复后完整集均来自 `after-final-desktop-v3.json`、`after-final-desktop-modal-v3.json`、`after-final-mobile-v3.json`、`after-final-mobile-modal-v3.json`。

## 页面与场景

覆盖路由：

| 分组 | 路由 |
| --- | --- |
| 公共页面 | `/home`、`/login`、`/register` |
| 用户端 | `/dashboard`、`/key-usage`、`/usage`、`/keys`、`/available-channels` |
| 管理端 | `/admin/dashboard`、`/admin/ops`、`/admin/channels/monitor`、`/monitor`、`/admin/users`、`/admin/audit-logs`、`/admin/channels/pricing`、`/admin/settings` |

场景：

- `cold`：清空浏览器缓存并禁用缓存后首次加载。
- `warm`：热缓存重新加载。
- `idle`：页面空闲 4 秒。
- `scroll`：连续滚动 4 秒。
- `sidebar`：桌面端连续折叠、展开侧边栏。
- `dropdown`：打开、关闭用户菜单。
- `modal`：打开、关闭页面弹窗。
- `route-switch`：连续切换同组路由。
- `chart-update`：连续两次切换图表粒度，等待接口返回与图表重绘，验证实际发出对应粒度请求。
- `theme-toggle`：连续切换浅色与暗色主题两次。
- `auto-refresh`：等待渠道监控自动刷新。
- `background`：切换到后台标签页并保持 62 秒。
- `sse`：连续执行 6 次设置更新，通过 SSE `notice` 触发前端刷新。

默认完整集覆盖 `cold`、`warm`、`idle`、`scroll`、`sidebar`、`dropdown`、`route-switch`；6 个具备弹窗入口的路由单独采集 `modal`；图表更新、主题切换、自动刷新、后台与 SSE 使用独立结果文件。

## 指标定义

- 帧间隔：页面内 `requestAnimationFrame` 连续时间戳差值。
- 平均 FPS：`1000 / 平均帧间隔`。
- P95 帧时间：帧间隔排序后的第 95 百分位。当前环境 Chrome 以 75Hz 输出 rAF，平滑页面 P95 下限为 `13.4–13.5ms`。
- `>33ms`、`>50ms` 帧数：分别统计帧间隔超过 33.335ms、50ms 的样本数。
- Long Task：`PerformanceObserver` 的 `longtask` 条目，持续时间大于 50ms；同时采集 `long-animation-frame` 与 `layout-shift`。
- Layout、Recalc Style、脚本时间、JS 堆、DOM 节点：来自 CDP `Performance.getMetrics` 在采样开始与结束时的差值或终值。
- 回调统计：对页面内 rAF、定时器、interval 做调用计数、耗时、隐藏态调用计数，并记录调用栈和回调源码片段。
- 主线程归因：使用 CDP Performance trace，按主线程事件总耗时、Long Task 子事件和脚本归属汇总。

## 基线问题清单

| 优先级 | 问题 | 基线证据 | 处理结果 |
| --- | --- | --- | --- |
| P0 | 后台标签页继续执行轮询 | 62 秒后台记录中，7 个路由各产生 1 次隐藏态 `/auth/me`；`/monitor` 的 1 秒 interval 在隐藏态执行 18 次 | 已修复 |
| P0 | 后台标签页 CSS 动画持续运行 | 62 秒后台记录中 `ping`、`pulse`、`spin` 在隐藏态保持 `running`，`currentTime` 达到约 65 秒，动画持续运行 | 已修复 |
| P1 | Ops 脉冲线动画每帧触发布局 | `/admin/ops` 空闲 4 秒 Layout `301`，SSE 场景 Layout `715`，约等于 75 次/秒 | 已修复 |
| P1 | 设置页一次挂载全部标签 DOM 并启动全部加载器 | 冷加载 DOM `4842`、XHR `39`、Recalc Style `480`、主线程任务 `2001.6ms` | 已修复，冷加载长任务仍存在 |
| P1 | 主题切换触发全页元素级颜色过渡 | 五个后台路由平均 FPS `65.47`，平均 P95 `26.72ms`，Long Task `25`；trace 中 `UpdateLayoutTree` 每页 `640–717ms` | 已修复 |
| P2 | 侧边栏宽度过渡逐帧触发布局与图表重绘 | `/usage` 侧边栏 P95 `26.6ms`、Long Task `5`、rAF 回调 `318.4ms`；`/admin/users` P95 `26.7ms`、Long Task `3` | 已修复 |
| P2 | 冷加载与路由切换存在长任务 | 基线桌面端最长 Long Task `580ms`；`/dashboard` 路由切换最长 `150ms` | 未解决 |
| P3 | 为循环动画统一增加 `will-change` | 复测 Layout、Recalc Style 次数不变 | 已回退 |
| P3 | SSE 合并窗口与设置字段差分写入 | 6 次设置更新间隔约 1.5 秒，帧率、P95、Long Task 无改善 | 已回退 |
| P3 | Chart.js `resizeDelay: 320` 与图表容器 `overflow-hidden` | 保留时 `/dashboard` 路由切换退化为 `59 FPS / 最长 319ms` | 已回退 |

## 根因与修改

### 1. 后台可见性感知计时

实现位置：

- `frontend/src/utils/visibilityTimer.ts`
- `frontend/src/utils/__tests__/visibilityTimer.spec.ts`
- `frontend/src/composables/useAutoRefresh.ts`
- `frontend/src/stores/auth.ts`
- `frontend/src/stores/subscriptions.ts`
- `frontend/src/views/user/KeysView.vue`
- `frontend/src/views/KeyUsageView.vue`
- `frontend/src/views/user/ChannelStatusV2View.vue`
- `frontend/src/views/admin/ops/OpsDashboard.vue`

`createVisibilityTimer` 在 `visibilitychange` 到隐藏态时清除 interval，恢复可见时按原周期重新调度，停止时移除监听。认证刷新、订阅轮询、自动刷新、Ops 倒计时、Key 页面时间刷新和渠道监控轮询统一使用该计时器，现有刷新周期与接口调用保持不变。

后台复测：

| 路由 | 基线 62 秒隐藏态回调 | 基线隐藏态请求 | 修复后 62 秒隐藏态回调 | 修复后隐藏态请求 | 修复后 FPS / P95 / Long Task |
| --- | --- | --- | --- | --- | --- |
| `/dashboard` | timer 1、interval 1 | `/api/v1/auth/me` 1 次 | 0 | 0 | 74.98 / 13.4ms / 0 |
| `/monitor` | timer 18、interval 18，其中 1 秒 interval 18 次 | `/api/v1/auth/me` 1 次 | 0 | 0 | 75.02 / 13.5ms / 0 |

修复后 `/monitor` 自动刷新场景在可见态继续发出 `/api/v1/channel-monitors`：`75 FPS`、P95 `13.4ms`、Long Task `0`。证据文件为 `after-final-background-62s-v2.json`、`final-monitor-auto-refresh-v2.json`。

### 2. Ops 脉冲线几何动画改为盒级位移动画

实现位置：`frontend/src/views/admin/ops/components/OpsDashboardHeader.vue`

trace 显示 `/admin/ops` 即使空闲也持续产生 `Layout`、`UpdateLayoutTree`、`PrePaint`。通过 `--inject-css` 选择性停用动画复测：

| 探针 | Layout | Recalc Style |
| --- | ---: | ---: |
| 停用全部 animation、transition | 0 | 0 |
| 仅停用 `.animate-ping` | 301 | 301 |
| 仅停用 `.ops-pulse-line` | 0 | 301 |

原实现使用 SVG `<animate attributeName="d">` 每帧改写 `path d`。新实现保持静态 `path` 几何不变，使用 120% 宽度的 SVG 盒在 `overflow-hidden` 容器内以 `translateX(-16.6667%) ↔ 0` 往返 2 秒，动画属性为 `transform`，视觉内容仍为同一条蓝色脉冲线。

| 场景 | 基线 FPS / P95 / Long Task | 修复后 FPS / P95 / Long Task | 基线 Layout / Recalc Style | 修复后 Layout / Recalc Style |
| --- | --- | --- | --- | --- |
| `/admin/ops` 空闲 | 75.00 / 13.5ms / 0 | 75.00 / 13.4ms / 0 | 301 / 301 | 0 / 301 |
| `/admin/ops` SSE 更新 | 75.00 / 13.4ms / 0 | 75.00 / 13.5ms / 0 | 715 / 715 | 0 / 701 |

SSE 场景修复后仍完成 6 次设置更新并触发 6 次前端应用，Layout 由逐帧执行降为 0。证据文件为 `after-final-desktop-v3.json`、`after-final-sse-key-pages.json`、`probe-ops-no-anim.json`、`probe-ops-no-ping.json`、`probe-ops-no-pulse.json`。

### 3. 设置页按标签访问延迟挂载与加载

实现位置：

- `frontend/src/views/admin/SettingsView.vue`
- `frontend/src/views/admin/__tests__/SettingsView.spec.ts`

原页面 10 个标签全部通过 `v-show` 首次挂载，`onMounted` 同时调用 13 个数据加载函数。修改后 `visitedTabs` 初始仅包含 `general`，首次访问某标签时挂载该标签的 DOM；已访问标签继续由 `v-show` 保持表单状态；`initializedTabs` 保证每个标签的加载函数只在首次访问时执行一次。`security`、`users`、`gateway`、`payment` 分别绑定原有加载函数，`general` 保留原有 `loadSettings()`。

配对 trace 冷加载复测（`baseline-trace-cold-desktop.json` 与 `after-settings-lazy-data-cold-desktop.json`）：

| 指标 | 基线 | 修复后 | 变化 |
| --- | ---: | ---: | ---: |
| DOM 节点 | 4842 | 921 | -81.0% |
| XHR 数量 | 39 | 20 | -48.7% |
| Recalc Style | 480 | 269 | -44.0% |
| JS 堆 | 10.77MB | 7.28MB | -32.4% |
| 主线程任务时间 | 2001.6ms | 1546.7ms | -22.7% |
| 脚本执行时间 | 221.3ms | 138.3ms | -37.5% |
| 冷加载 FPS（完整集） | 60.76 | 66.89 | +6.13 |
| 冷加载 Long Task / 最长 | 5 / 580ms | 3 / 220ms | 次数 -2，最长 -62.1% |

普通冷加载结果中设置页 DOM 节点为 921，冷加载仍有 3 次超过 100ms 的 Long Task，来源包括路由模块解析与初始化渲染。

### 4. 侧边栏过渡从逐帧布局改为一次性布局加 transform 合成过渡

实现位置：`frontend/src/components/layout/AppLayout.vue`

原实现通过 `transition-all` 对主内容区 `margin-left` 做 300ms 过渡，每帧触发内容区、侧边栏、表格与图表的布局和绘制。修改后：

- `sidebarCollapsed` 切换时立即落位最终 `margin-left`，只产生一次布局。
- 通过 `translate3d` 计算视觉偏移，使主内容区从旧位置视觉平移到新位置，只对 `transform` 做 300ms 合成过渡。
- 使用序列号、`requestAnimationFrame`、`nextTick` 与清理定时器处理连续切换和组件卸载。
- 根节点增加 `overflow-x-clip`，避免平移动画阶段出现水平滚动条。

探针对照（`probe-sidebar-no-transition.json`、`probe-sidebar-width-only.json`、`probe-sidebar-main-only.json`）：

| 探针 | `/usage` FPS / P95 / Long Task | `/admin/users` FPS / P95 / Long Task | 结论 |
| --- | --- | --- | --- |
| 停用全部过渡 | 75.00 / 13.4ms / 0 | 74.04 / 13.4ms / 0 | 掉帧来自过渡过程 |
| 仅保留侧边栏宽度过渡 | 70.71 / 26.6ms / 0 | 73.82 / 13.4ms / 0 | 宽度过渡仍逐帧触发布局 |
| 仅保留主内容区 margin 过渡 | 67.97 / 26.7ms / 0 | 66.82 / 39.9ms / 2 | 主内容区过渡是主因 |
| 最终实现（布局一次切换加 transform） | 74.75 / 13.5ms / 0 | 74.50 / 13.5ms / 0 | 保留 |

最终完整集结果（`after-final-desktop-v3.json`）：

| 路由 | 基线 FPS / P95 / Long Task / 最长 / rAF 回调 | 修复后 FPS / P95 / Long Task / 最长 / rAF 回调 |
| --- | --- | --- |
| `/dashboard` | 69.73 / 13.5ms / 1 / 66ms / 393.2ms | 73.50 / 13.5ms / 1 / 54ms / 70.2ms |
| `/usage` | 66.47 / 26.6ms / 5 / 91ms / 318.4ms | 72.74 / 13.5ms / 0 / 0 / 53.7ms |
| `/admin/dashboard` | 69.23 / 26.6ms / 1 / 53ms / 464.4ms | 73.49 / 13.5ms / 0 / 0 / 48.2ms |
| `/admin/users` | 67.25 / 26.7ms / 3 / 65ms / 2.0ms | 73.00 / 13.5ms / 0 / 0 / 0.3ms |
| `/admin/ops` | 69.98 / 13.5ms / 2 / 60ms / 0ms | 74.25 / 13.5ms / 0 / 0 / 0.1ms |

最终构建的另两轮侧边栏复测（`after-final-sidebar-r1.json`、`after-final-sidebar-r2.json`）中，`/dashboard` 为 `74.50 FPS / P95 13.4ms / 0 Long Task`，`/usage` 为 `73.50 FPS / P95 13.4ms / 0`，`/admin/dashboard` 为 `74.00 FPS / P95 13.4–13.5ms / 0`，`/admin/users` 为 `73.75–74.00 FPS / P95 13.4ms / 0–1（最长 52ms）`。侧边栏场景的 Layout 计数包含落位时的一次布局与其他组件的独立更新，单看 Layout 次数不反映收益；rAF 回调耗时、每帧布局与 Long Task 的变化直接对应过渡实现。

### 5. 主题切换改为根快照交叉淡入

实现位置：

- `frontend/src/utils/themeTransition.ts`
- `frontend/src/style.css`
- `frontend/src/components/layout/AppSidebar.vue`
- `frontend/src/views/HomeView.vue`
- `frontend/src/views/KeyUsageView.vue`

基线 trace 显示主题切换期间每个路由的 `UpdateLayoutTree` 累计 `640–689ms`、`Paint` 累计 `114–264ms`（`after-theme-toggle-r1.json`）。源码包含 526 处 `transition-colors`、176 处 `transition-all` 与大量 `dark:` 选择器，切换 `html.dark` 会触发数百个元素同时执行颜色过渡，导致逐帧样式重算与重绘。

修改后 `applyThemeChange` 使用 View Transitions API：先对根快照做 200ms 交叉淡入，在回调中一次性切换 `dark` 类与持久化状态，并在切换期间通过 `.theme-transitioning` 禁用元素级过渡。对不支持 View Transitions 的环境直接执行原有切换逻辑。修改后 trace 中 `UpdateLayoutTree` 降至 `265–482ms`，`Paint` 降至 `15–68ms`（`after-p4-theme-transition.json`）。

主题切换专项 6 个路由：

| 页面 | 基线/修复后 FPS | 基线/修复后 P95(ms) | 基线/修复后 Long Task | 基线/修复后最长(ms) |
| --- | --- | --- | --- | --- |
| `/dashboard` | 66.47 / 71.49 | 26.70 / 13.40 | 2 / 1 | 57 / 73 |
| `/usage` | 63.21 / 62.75 | 26.80 / 13.50 | 10 / 4 | 104 / 228 |
| `/admin/dashboard` | 68.48 / 74.00 | 26.70 / 13.50 | 0 / 0 | 0 / 0 |
| `/admin/ops` | 62.46 / 71.00 | 26.70 / 13.50 | 10 / 2 | 91 / 84 |
| `/admin/settings` | 66.75 / 73.75 | 26.70 / 13.50 | 3 / 0 | 76 / 0 |
| `/home` | 74.00 / 74.25 | 13.50 / 13.50 | 0 / 0 | 0 / 0 |

整体：平均 FPS `66.89 → 71.21`，平均 P95 `24.52 → 13.48ms`（-45.0%），`>33ms` 帧数 `45 → 11`，`>50ms` 帧数 `24 → 9`，Long Task `25 → 7`（-72.0%）。最终表中 `/usage` 单次样本出现 `228ms` Long Task，该路由另做三轮复测，结果为 `70.74–71.00 FPS`、P95 `13.4–13.5ms`、Long Task `2–3 次`、最长 `64–66ms`。结果文件为 `baseline-theme-toggle.json`、`baseline-home-theme-toggle.json`、`after-final-theme-toggle-v2.json`、`after-final-theme-usage-r1.json` 至 `r3.json`。

### 6. 后台标签页暂停 CSS 动画

实现位置：

- `frontend/src/utils/backgroundAnimationPause.ts`
- `frontend/src/utils/__tests__/backgroundAnimationPause.spec.ts`
- `frontend/src/main.ts`
- `frontend/src/style.css`

基线 62 秒后台记录中，隐藏态 rAF 回调为 0，但 `document.getAnimations()` 仍显示 `ping`、`pulse`、`spin` 处于 `running` 状态，`currentTime` 达到约 65 秒，动画在后台持续运行并占用合成器资源。

`installBackgroundAnimationPause` 在应用启动时监听 `visibilitychange`：隐藏时给 `html` 增加 `background-animations-paused` 并触发一次样式刷新，使暂停立即生效；恢复可见时移除类，动画从原相位继续。`style.css` 对 `html.background-animations-paused` 下的元素与伪元素设置 `animation-play-state: paused !important`。前台动画、时长、缓动与视觉效果保持不变。

最终 62 秒后台数据（`after-final-background-62s-v2.json`）：

| 路由 | 隐藏瞬间运行数 | 隐藏 5 秒运行数 / 动画状态 | 隐藏 30 秒运行数 / 动画状态 | 隐藏态 rAF / timer / interval / 请求 | FPS / P95 / Long Task |
| --- | ---: | --- | --- | --- | --- |
| `/dashboard` | 1（`ping`） | 0；`ping: paused`，`currentTime 3760.0ms` | 0；`ping: paused`，`currentTime 3760.0ms` | 0 / 0 / 0 / 0 | 74.98 / 13.4ms / 0 |
| `/monitor` | 3（`ping`、`pulse`、`spin`） | 0；三个动画均为 `paused`，`currentTime 2396.6 / 2849.9 / 2849.9ms` | 0；三个动画保持 `paused`，`currentTime` 与 5 秒快照完全一致 | 0 / 0 / 0 / 0 | 75.02 / 13.5ms / 0 |

隐藏瞬间快照读取发生在浏览器完成样式刷新前，因此仍显示 `running`；隐藏后 5 秒与 30 秒快照中运行数为 0，`currentTime` 完全一致，动画已冻结。基线同一场景中动画 `currentTime` 持续推进到约 65 秒。

## 回退项

| 修改 | 复测结果 | 处理 |
| --- | --- | --- |
| 为 `.animate-ping`、`.animate-pulse`、`.animate-spin` 及首页光标增加 `will-change` | `/home`、`/usage`、`/admin/ops`、`/dashboard`、`/monitor` 的空闲 Layout、Recalc Style 次数未下降 | 回退 |
| `AppLayout` 的 `transition-all` 收窄为 `transition-[margin-left]` | 未带来可测收益，`/admin/users` 仍出现 P95 波动 | 回退，随后由第 4 项替代 |
| SSE `notice` 500ms 合并窗口与设置对象字段差分写入 | 6 次设置更新间隔约 1.5 秒，请求数仍为 6，帧率、P95、Long Task 未改善 | 回退 |
| Chart.js `resizeDelay: 320` 与图表容器 `relative overflow-hidden` | 保留时 `/dashboard` 路由切换 `59 FPS / 最长 319ms`；移除后复测 `64.0–64.5 FPS / 最长 143–176ms`，侧边栏 `73.5–74.5 FPS / P95 13.4–13.5ms`，无超过 100ms 的 Long Task | 回退；最终完整集中 `/dashboard` 路由切换为 `64.75 FPS / 最长 243ms` |
| 全局 `*` 80ms 颜色过渡探针 | 产生严重长任务，探针无效 | 不采用 |

## 视觉对照

工具：`tools/perf/capture-visual.mjs`、`tools/perf/compare-visual.mjs`。覆盖 `/home`、`/login`、`/dashboard`、`/usage`、`/admin/dashboard`、`/admin/ops`、`/admin/settings` 共 7 个路由，`1440x900` 与 `390x844` 两个视口，浅色与暗色两个主题，合计 28 张截图。

结果（`visual-diff-final.json`）：

| 指标 | 结果 |
| --- | ---: |
| 截图数量 | 28 |
| 页面异常 | 0 |
| 像素完全一致截图 | 24 |
| 存在差异截图 | 4（全部为 `/admin/ops`） |
| 差异像素占比 | 0.14%–0.43% |
| 平均绝对像素差 | 0.0199 |

`/admin/ops` 的差异像素集中在 2 秒周期的脉冲线位置，由截图采样时刻不同产生。`/admin/settings` 在 DOM 节点从基线 2392 降到 429 的情况下截图像素完全一致，颜色、布局与间距未变化。

## 数据对比

### 桌面端整体汇总

101 条配对记录，覆盖 16 个路由的默认场景与弹窗场景。

| 指标 | 基线 | 修复后 | 变化 |
| --- | ---: | ---: | ---: |
| 有效记录 | 101 | 101 | — |
| 平均 FPS | 72.13 | 72.57 | +0.43 |
| 平均 P95 帧时间 | 13.98ms | 13.47ms | -3.7% |
| `>33ms` 帧数合计 | 137 | 112 | -18.2% |
| `>50ms` 帧数合计 | 105 | 91 | -13.3% |
| Long Task 合计 | 102 | 88 | -13.7% |
| 最长 Long Task | 580ms | 409ms | -29.5% |
| Layout 合计 | 2159 | 926 | -57.1% |
| Recalc Style 合计 | 24705 | 25798 | +4.4% |
| 平均脚本执行时间 | 82.43ms | 84.13ms | +2.1% |
| 平均 JS 堆 | 9.91MB | 9.36MB | -5.5% |
| 平均 DOM 节点 | 1834 | 1553 | -15.3% |

Recalc Style 合计受各场景实际采样时长与持续 CSS 动画影响，单独以该指标判断收益会失真；`/admin/ops` 的 Layout 与设置页冷加载 Style 使用配对样本单独核对。

### 桌面端逐页汇总

每页数据为该页所有默认场景与弹窗场景的汇总；“平均 FPS”为场景均值，“最高 P95”为场景最大值。

| 页面 | 场景数 | 基线/修复后平均 FPS | 基线/修复后最高 P95(ms) | 基线/修复后 Long Task | 基线/修复后最长任务(ms) | 基线/修复后 Layout | 修复后平均 DOM 节点 |
| --- | ---: | --- | --- | --- | --- | --- | ---: |
| /home | 4 | 71.53 / 71.42 | 13.50 / 13.50 | 2 / 2 | 364.00 / 382.00 | 4 / 4 | 483 |
| /login | 4 | 73.16 / 72.86 | 13.50 / 13.40 | 2 / 2 | 179.00 / 185.00 | 10 / 5 | 333 |
| /register | 4 | 73.09 / 72.52 | 13.50 / 13.50 | 2 / 2 | 153.00 / 164.00 | 8 / 9 | 374 |
| /dashboard | 7 | 71.39 / 71.48 | 13.50 / 13.50 | 9 / 9 | 214.00 / 243.00 | 91 / 92 | 1574 |
| /key-usage | 4 | 72.28 / 72.44 | 13.50 / 13.50 | 3 / 2 | 253.00 / 233.00 | 3 / 3 | 283 |
| /usage | 7 | 68.17 / 72.47 | 26.70 / 13.50 | 16 / 11 | 467.00 / 409.00 | 80 / 91 | 4206 |
| /keys | 8 | 71.63 / 72.27 | 13.50 / 13.50 | 9 / 7 | 437.00 / 343.00 | 86 / 85 | 1666 |
| /available-channels | 6 | 73.04 / 73.08 | 13.50 / 13.50 | 4 / 4 | 269.00 / 275.00 | 65 / 68 | 705 |
| /admin/dashboard | 7 | 72.28 / 72.36 | 26.60 / 13.50 | 6 / 6 | 224.00 / 294.00 | 102 / 64 | 996 |
| /admin/ops | 7 | 72.05 / 72.69 | 13.50 / 13.50 | 11 / 9 | 378.00 / 227.00 | 1329 / 77 | 2467 |
| /admin/channels/monitor | 7 | 72.80 / 73.15 | 13.50 / 13.50 | 4 / 5 | 417.00 / 298.00 | 55 / 59 | 1200 |
| /monitor | 7 | 73.63 / 72.84 | 13.50 / 13.50 | 4 / 4 | 245.00 / 373.00 | 79 / 86 | 892 |
| /admin/users | 8 | 71.98 / 72.40 | 26.70 / 13.50 | 10 / 6 | 260.00 / 403.00 | 67 / 87 | 2713 |
| /admin/audit-logs | 8 | 72.59 / 72.71 | 13.50 / 13.50 | 8 / 9 | 242.00 / 300.00 | 65 / 75 | 2313 |
| /admin/channels/pricing | 7 | 73.29 / 72.96 | 13.50 / 13.50 | 5 / 5 | 274.00 / 351.00 | 60 / 63 | 1092 |
| /admin/settings | 6 | 72.02 / 73.24 | 13.50 / 13.50 | 7 / 5 | 580.00 / 314.00 | 55 / 58 | 1033 |

### 移动端整体与逐页汇总

89 条配对记录：83 条默认场景与 6 条弹窗场景；移动端不执行侧边栏场景。

| 指标 | 基线 | 修复后 | 变化 |
| --- | ---: | ---: | ---: |
| 有效记录 | 89 | 89 | — |
| 平均 FPS | 72.00 | 72.32 | +0.32 |
| 平均 P95 | 13.60ms | 13.47ms | -1.0% |
| `>33ms` 帧数 | 115 | 111 | -3.5% |
| `>50ms` 帧数 | 101 | 89 | -11.9% |
| Long Task 合计 | 101 | 90 | -10.9% |
| 最长 Long Task | 549ms | 401ms | -27.0% |
| Layout 合计 | 1391 | 377 | -72.9% |
| 平均脚本执行时间 | 92.70ms | 83.79ms | -9.6% |
| 平均 JS 堆 | 9.59MB | 9.35MB | -2.5% |
| 平均 DOM 节点 | 1948 | 1700 | -12.7% |

移动端逐页汇总：

| 页面 | 基线/修复后平均 FPS | 基线/修复后最高 P95(ms) | 基线/修复后 Long Task | 基线/修复后最长任务(ms) | 基线/修复后 Layout |
| --- | --- | --- | --- | --- | --- |
| /home | 70.99 / 71.44 | 13.50 / 13.50 | 3 / 2 | 384 / 376 | 5 / 4 |
| /login | 72.92 / 72.44 | 13.50 / 13.50 | 2 / 2 | 188 / 183 | 11 / 5 |
| /register | 72.31 / 72.10 | 13.50 / 13.50 | 2 / 2 | 215 / 208 | 4 / 4 |
| /dashboard | 70.94 / 71.22 | 13.50 / 13.50 | 10 / 10 | 207 / 252 | 40 / 48 |
| /key-usage | 71.95 / 71.72 | 13.50 / 13.50 | 4 / 3 | 284 / 232 | 3 / 3 |
| /usage | 70.82 / 71.55 | 13.50 / 13.50 | 17 / 15 | 549 / 401 | 56 / 61 |
| /keys | 70.53 / 71.27 | 26.60 / 13.50 | 9 / 7 | 404 / 328 | 37 / 30 |
| /available-channels | 72.67 / 72.49 | 13.50 / 13.50 | 3 / 4 | 347 / 285 | 10 / 10 |
| /admin/dashboard | 72.93 / 72.25 | 13.50 / 13.50 | 5 / 6 | 358 / 246 | 33 / 17 |
| /admin/ops | 72.09 / 72.00 | 13.50 / 13.50 | 9 / 10 | 316 / 377 | 1034 / 42 |
| /admin/channels/monitor | 72.91 / 73.14 | 13.50 / 13.50 | 3 / 4 | 400 / 293 | 19 / 11 |
| /monitor | 73.02 / 73.40 | 13.50 / 13.50 | 4 / 4 | 238 / 217 | 41 / 39 |
| /admin/users | 72.02 / 73.14 | 13.50 / 13.50 | 9 / 6 | 313 / 228 | 42 / 51 |
| /admin/audit-logs | 71.41 / 72.72 | 13.50 / 13.50 | 9 / 7 | 325 / 264 | 27 / 25 |
| /admin/channels/pricing | 72.42 / 72.89 | 13.50 / 13.50 | 5 / 4 | 324 / 248 | 12 / 12 |
| /admin/settings | 72.65 / 72.89 | 13.50 / 13.50 | 7 / 4 | 236 / 316 | 17 / 15 |

### 重点页面场景明细（桌面端）

表中数值格式为“基线 / 修复后”。完整 101 条逐场景表见 `tools/perf/results/desktop-comparison-final.md`。

| 页面 | 场景 | 平均 FPS | P95(ms) | Long Task | 最长任务(ms) |
| --- | --- | --- | --- | --- | --- |
| /home | idle | 75.00 / 75.00 | 13.40 / 13.40 | 0 / 0 | 0.00 / 0.00 |
| /home | scroll | 74.99 / 75.00 | 13.40 / 13.40 | 0 / 0 | 0.00 / 0.00 |
| /home | cold | 62.10 / 62.11 | 13.50 / 13.50 | 2 / 2 | 364.00 / 382.00 |
| /home | warm | 74.04 / 73.56 | 13.50 / 13.50 | 0 / 0 | 0.00 / 0.00 |
| /login | idle | 75.00 / 75.00 | 13.40 / 13.40 | 0 / 0 | 0.00 / 0.00 |
| /login | scroll | 75.00 / 75.00 | 13.40 / 13.40 | 0 / 0 | 0.00 / 0.00 |
| /login | cold | 68.14 / 66.91 | 13.40 / 13.40 | 2 / 2 | 179.00 / 185.00 |
| /login | warm | 74.52 / 74.52 | 13.50 / 13.40 | 0 / 0 | 0.00 / 0.00 |
| /register | idle | 75.00 / 74.75 | 13.40 / 13.40 | 0 / 0 | 0.00 / 0.00 |
| /register | scroll | 75.00 / 74.25 | 13.50 / 13.50 | 0 / 0 | 0.00 / 0.00 |
| /register | cold | 67.84 / 66.52 | 13.50 / 13.50 | 2 / 2 | 153.00 / 164.00 |
| /register | warm | 74.52 / 74.55 | 13.50 / 13.40 | 0 / 0 | 0.00 / 0.00 |
| /dashboard | idle | 75.00 / 75.00 | 13.40 / 13.50 | 0 / 0 | 0.00 / 0.00 |
| /dashboard | scroll | 75.00 / 75.00 | 13.40 / 13.40 | 0 / 0 | 0.00 / 0.00 |
| /dashboard | sidebar | 69.73 / 73.50 | 13.50 / 13.50 | 1 / 1 | 66.00 / 54.00 |
| /dashboard | dropdown | 75.00 / 75.00 | 13.40 / 13.50 | 0 / 0 | 0.00 / 0.00 |
| /dashboard | route-switch | 67.22 / 64.75 | 13.40 / 13.50 | 4 / 3 | 150.00 / 243.00 |
| /dashboard | cold | 65.56 / 64.11 | 13.50 / 13.50 | 3 / 4 | 214.00 / 205.00 |
| /dashboard | warm | 72.25 / 72.97 | 13.50 / 13.50 | 1 / 1 | 100.00 / 62.00 |
| /key-usage | idle | 74.50 / 75.00 | 13.50 / 13.40 | 0 / 0 | 0.00 / 0.00 |
| /key-usage | scroll | 74.75 / 74.00 | 13.50 / 13.50 | 0 / 0 | 0.00 / 0.00 |
| /key-usage | cold | 65.26 / 66.79 | 13.50 / 13.50 | 3 / 2 | 253.00 / 233.00 |
| /key-usage | warm | 74.59 / 73.98 | 13.50 / 13.50 | 0 / 0 | 0.00 / 0.00 |
| /usage | idle | 75.00 / 75.00 | 13.40 / 13.50 | 0 / 0 | 0.00 / 0.00 |
| /usage | scroll | 75.00 / 75.00 | 13.50 / 13.50 | 0 / 0 | 0.00 / 0.00 |
| /usage | sidebar | 66.47 / 72.74 | 26.60 / 13.50 | 5 / 0 | 91.00 / 0.00 |
| /usage | dropdown | 75.00 / 75.00 | 13.40 / 13.50 | 0 / 0 | 0.00 / 0.00 |
| /usage | route-switch | 66.50 / 68.25 | 13.50 / 13.50 | 4 / 3 | 139.00 / 123.00 |
| /usage | cold | 51.25 / 68.32 | 26.70 / 13.50 | 5 / 6 | 467.00 / 409.00 |
| /usage | warm | 68.00 / 72.97 | 13.50 / 13.50 | 2 / 2 | 153.00 / 126.00 |
| /keys | idle | 75.00 / 75.00 | 13.40 / 13.50 | 0 / 0 | 0.00 / 0.00 |
| /keys | scroll | 75.00 / 75.00 | 13.40 / 13.50 | 0 / 0 | 0.00 / 0.00 |
| /keys | sidebar | 74.50 / 75.00 | 13.40 / 13.50 | 0 / 0 | 0.00 / 0.00 |
| /keys | dropdown | 75.00 / 75.00 | 13.40 / 13.50 | 0 / 0 | 0.00 / 0.00 |
| /keys | modal | 75.00 / 73.50 | 13.40 / 13.50 | 0 / 1 | 0.00 / 88.00 |
| /keys | route-switch | 65.72 / 69.25 | 13.40 / 13.50 | 4 / 2 | 251.00 / 144.00 |
| /keys | cold | 62.24 / 64.81 | 13.50 / 13.50 | 4 / 3 | 437.00 / 343.00 |
| /keys | warm | 70.57 / 70.57 | 13.50 / 13.50 | 1 / 1 | 114.00 / 119.00 |
| /available-channels | idle | 75.00 / 75.00 | 13.50 / 13.50 | 0 / 0 | 0.00 / 0.00 |
| /available-channels | scroll | 75.00 / 75.00 | 13.40 / 13.50 | 0 / 0 | 0.00 / 0.00 |
| /available-channels | sidebar | 74.75 / 75.00 | 13.50 / 13.50 | 0 / 0 | 0.00 / 0.00 |
| /available-channels | dropdown | 75.00 / 74.75 | 13.40 / 13.50 | 0 / 0 | 0.00 / 0.00 |
| /available-channels | cold | 65.94 / 65.96 | 13.50 / 13.50 | 3 / 3 | 269.00 / 275.00 |
| /available-channels | warm | 72.53 / 72.79 | 13.50 / 13.50 | 1 / 1 | 84.00 / 98.00 |
| /admin/dashboard | idle | 75.00 / 75.00 | 13.40 / 13.50 | 0 / 0 | 0.00 / 0.00 |
| /admin/dashboard | scroll | 75.00 / 75.00 | 13.40 / 13.50 | 0 / 0 | 0.00 / 0.00 |
| /admin/dashboard | sidebar | 69.23 / 73.49 | 26.60 / 13.50 | 1 / 0 | 53.00 / 0.00 |
| /admin/dashboard | dropdown | 75.00 / 75.00 | 13.50 / 13.50 | 0 / 0 | 0.00 / 0.00 |
| /admin/dashboard | route-switch | 75.00 / 75.00 | 13.50 / 13.40 | 0 / 0 | 0.00 / 0.00 |
| /admin/dashboard | cold | 64.12 / 60.81 | 13.50 / 13.50 | 3 / 4 | 224.00 / 294.00 |
| /admin/dashboard | warm | 72.63 / 72.22 | 13.50 / 13.50 | 2 / 2 | 69.00 / 102.00 |
| /admin/ops | idle | 75.00 / 75.00 | 13.50 / 13.40 | 0 / 0 | 0.00 / 0.00 |
| /admin/ops | scroll | 75.00 / 75.00 | 13.50 / 13.40 | 0 / 0 | 0.00 / 0.00 |
| /admin/ops | sidebar | 69.98 / 74.25 | 13.50 / 13.50 | 2 / 0 | 60.00 / 0.00 |
| /admin/ops | dropdown | 75.00 / 75.00 | 13.50 / 13.40 | 0 / 0 | 0.00 / 0.00 |
| /admin/ops | route-switch | 71.25 / 71.25 | 13.50 / 13.50 | 3 / 2 | 87.00 / 115.00 |
| /admin/ops | cold | 65.74 / 65.79 | 13.40 / 13.50 | 4 / 5 | 378.00 / 227.00 |
| /admin/ops | warm | 72.41 / 72.53 | 13.40 / 13.40 | 2 / 2 | 89.00 / 104.00 |
| /admin/channels/monitor | idle | 75.00 / 75.00 | 13.40 / 13.50 | 0 / 0 | 0.00 / 0.00 |
| /admin/channels/monitor | scroll | 75.00 / 75.00 | 13.50 / 13.40 | 0 / 0 | 0.00 / 0.00 |
| /admin/channels/monitor | sidebar | 73.75 / 74.75 | 13.50 / 13.40 | 0 / 0 | 0.00 / 0.00 |
| /admin/channels/monitor | dropdown | 75.00 / 75.00 | 13.40 / 13.40 | 0 / 0 | 0.00 / 0.00 |
| /admin/channels/monitor | modal | 75.00 / 75.00 | 13.50 / 13.40 | 0 / 0 | 0.00 / 0.00 |
| /admin/channels/monitor | cold | 64.87 / 65.26 | 13.50 / 13.50 | 3 / 4 | 417.00 / 298.00 |
| /admin/channels/monitor | warm | 71.00 / 72.04 | 13.50 / 13.50 | 1 / 1 | 167.00 / 130.00 |
| /monitor | idle | 75.00 / 75.00 | 13.50 / 13.50 | 0 / 0 | 0.00 / 0.00 |
| /monitor | scroll | 75.00 / 75.00 | 13.40 / 13.50 | 0 / 0 | 0.00 / 0.00 |
| /monitor | sidebar | 74.25 / 74.75 | 13.40 / 13.50 | 0 / 0 | 0.00 / 0.00 |
| /monitor | dropdown | 74.50 / 75.00 | 13.50 / 13.40 | 0 / 0 | 0.00 / 0.00 |
| /monitor | modal | 75.00 / 75.00 | 13.40 / 13.40 | 0 / 0 | 0.00 / 0.00 |
| /monitor | cold | 67.97 / 62.64 | 13.40 / 13.50 | 3 / 3 | 245.00 / 373.00 |
| /monitor | warm | 73.69 / 72.48 | 13.50 / 13.40 | 1 / 1 | 76.00 / 84.00 |
| /admin/users | idle | 75.00 / 75.00 | 13.40 / 13.40 | 0 / 0 | 0.00 / 0.00 |
| /admin/users | scroll | 75.00 / 75.00 | 13.50 / 13.40 | 0 / 0 | 0.00 / 0.00 |
| /admin/users | sidebar | 67.25 / 73.00 | 26.70 / 13.50 | 3 / 0 | 65.00 / 0.00 |
| /admin/users | dropdown | 75.00 / 75.00 | 13.50 / 13.50 | 0 / 0 | 0.00 / 0.00 |
| /admin/users | modal | 74.25 / 73.75 | 13.40 / 13.50 | 0 / 0 | 0.00 / 0.00 |
| /admin/users | route-switch | 71.24 / 72.00 | 13.50 / 13.40 | 2 / 1 | 109.00 / 152.00 |
| /admin/users | cold | 66.80 / 64.18 | 13.50 / 13.50 | 3 / 3 | 260.00 / 403.00 |
| /admin/users | warm | 71.28 / 71.24 | 13.50 / 13.50 | 2 / 2 | 108.00 / 111.00 |
| /admin/audit-logs | idle | 75.00 / 75.00 | 13.40 / 13.40 | 0 / 0 | 0.00 / 0.00 |
| /admin/audit-logs | scroll | 75.00 / 75.00 | 13.50 / 13.40 | 0 / 0 | 0.00 / 0.00 |
| /admin/audit-logs | sidebar | 72.50 / 73.75 | 13.50 / 13.50 | 0 / 0 | 0.00 / 0.00 |
| /admin/audit-logs | dropdown | 74.75 / 75.00 | 13.40 / 13.50 | 0 / 0 | 0.00 / 0.00 |
| /admin/audit-logs | modal | 74.25 / 74.25 | 13.50 / 13.50 | 1 / 1 | 58.00 / 50.00 |
| /admin/audit-logs | route-switch | 70.50 / 69.98 | 13.40 / 13.50 | 2 / 2 | 150.00 / 207.00 |
| /admin/audit-logs | cold | 68.14 / 67.58 | 13.40 / 13.50 | 4 / 4 | 242.00 / 300.00 |
| /admin/audit-logs | warm | 70.57 / 71.11 | 13.50 / 13.50 | 1 / 2 | 159.00 / 114.00 |
| /admin/channels/pricing | idle | 75.00 / 75.00 | 13.50 / 13.40 | 0 / 0 | 0.00 / 0.00 |
| /admin/channels/pricing | scroll | 75.00 / 75.00 | 13.50 / 13.40 | 0 / 0 | 0.00 / 0.00 |
| /admin/channels/pricing | sidebar | 74.75 / 74.50 | 13.40 / 13.40 | 0 / 0 | 0.00 / 0.00 |
| /admin/channels/pricing | dropdown | 75.00 / 75.00 | 13.50 / 13.50 | 0 / 0 | 0.00 / 0.00 |
| /admin/channels/pricing | modal | 72.49 / 72.49 | 13.40 / 13.40 | 1 / 1 | 83.00 / 76.00 |
| /admin/channels/pricing | cold | 67.86 / 66.36 | 13.50 / 13.50 | 3 / 3 | 274.00 / 351.00 |
| /admin/channels/pricing | warm | 72.92 / 72.37 | 13.40 / 13.40 | 1 / 1 | 109.00 / 147.00 |
| /admin/settings | idle | 75.00 / 75.00 | 13.50 / 13.50 | 0 / 0 | 0.00 / 0.00 |
| /admin/settings | scroll | 75.00 / 75.00 | 13.50 / 13.40 | 0 / 0 | 0.00 / 0.00 |
| /admin/settings | sidebar | 74.18 / 75.00 | 13.40 / 13.40 | 0 / 0 | 0.00 / 0.00 |
| /admin/settings | dropdown | 75.00 / 75.00 | 13.40 / 13.50 | 0 / 0 | 0.00 / 0.00 |
| /admin/settings | cold | 60.76 / 65.45 | 13.50 / 13.50 | 5 / 4 | 580.00 / 314.00 |
| /admin/settings | warm | 72.21 / 74.01 | 13.40 / 13.50 | 2 / 1 | 130.00 / 81.00 |

最终桌面端 `/register` 滚动场景为 `74.25 FPS`、Long Task 0；32 条 `idle` 与 `scroll` 记录 Long Task 合计 0，移动端同样为 0。

### 图表数据更新专项

场景在 `/dashboard`、`/usage`、`/admin/dashboard` 连续两次切换图表粒度，实际请求与图表重绘均完成：

| 页面 | 基线/修复后 FPS | 基线/修复后 P95(ms) | 基线/修复后 Long Task | 基线/修复后 Layout |
| --- | --- | --- | --- | --- |
| `/dashboard` | 74.07 / 74.75 | 13.50 / 13.40 | 0 / 0 | 18 / 18 |
| `/usage` | 74.54 / 74.25 | 13.40 / 13.50 | 0 / 0 | 20 / 20 |
| `/admin/dashboard` | 74.30 / 73.75 | 13.40 / 13.40 | 0 / 0 | 28 / 28 |

整体平均 FPS `74.30 → 74.25`，平均 P95 `13.43 → 13.43ms`，Long Task `0 → 0`。该场景基线已处于 75Hz 下限，用于确认图表数据更新与重绘未发生回归。结果文件为 `baseline-chart-update.json`、`after-final-chart-update-2.json`。

### 后台、自动刷新、SSE 与空闲态专项

| 场景 | 基线 | 修复后 | 结果文件 |
| --- | --- | --- | --- |
| `/dashboard` 62 秒后台 | timer 1、interval 1、隐藏态请求 1、`ping` 动画 `currentTime` 约 65 秒 | 隐藏态回调 0、请求 0、隐藏 5/30 秒 `ping: paused`；74.98 FPS / P95 13.4ms / Long Task 0 | `baseline-realtime-desktop.json`、`after-final-background-62s-v2.json` |
| `/monitor` 62 秒后台 | timer 18、interval 18、隐藏态请求 1、`ping`/`pulse`/`spin` 动画 `currentTime` 约 65 秒 | 隐藏态回调 0、请求 0、隐藏 5/30 秒三个动画均为 `paused`；75.02 FPS / P95 13.5ms / Long Task 0 | 同上 |
| `/monitor` 自动刷新 | 75.00 FPS / 13.50ms / Long Task 0 | 75.00 FPS / 13.4ms / Long Task 0，发出 1 次 `/api/v1/channel-monitors` | `final-monitor-auto-refresh-v2.json` |
| `/admin/ops` SSE 6 次更新 | 75.00 FPS / 13.4ms / Long Task 0 / Layout 715 | 75.00 FPS / 13.5ms / Long Task 0 / Layout 0，6 次更新全部应用 | `baseline-sse-desktop.json`、`after-final-sse-key-pages.json` |
| 6 个路由 SSE 6 次更新 | — | `/dashboard`、`/usage`、`/admin/dashboard`、`/admin/users`、`/admin/settings`、`/admin/ops` 均为 75.00 FPS、P95 13.4–13.5ms、Long Task 0、Layout 0，请求数均为 6 | `after-final-sse-key-pages.json` |
| 空闲态 rAF 回调 | — | 桌面端 16 个路由合计 0，移动端 16 个路由合计 0 | `after-final-desktop-v3.json`、`after-final-mobile-v3.json` |

## 质量门禁

执行目录为 `frontend/`，命令统一通过 `pnpm dlx pnpm@10.28.2` 执行。

| 命令 | 结果 | 说明 |
| --- | --- | --- |
| `pnpm lint:check` | 通过 | 0 个 error；存在 1 个既有 warning：`src/features/finance/__tests__/CashRefundDialog.spec.ts` 未使用 `vi` |
| `pnpm typecheck` | 通过 | `vue-tsc --noEmit` 无错误 |
| `pnpm test:run` | 未全部通过 | `3611 passed`，`3 failed`，失败位于未改动的 `GroupsView.duplicate.spec.ts`（2 项）与 `AdminAffiliateRecordsTable.spec.ts`（1 项） |
| `pnpm build` | 通过 | i18n 检查、类型检查与 Vite 生产构建完成，Vite 构建耗时 23.72s；存在既有 chunk 体积提示 |

本轮改动的定向测试：

- `src/views/admin/__tests__/SettingsView.spec.ts`：44 项通过，测试已适配首次访问标签时挂载 DOM 与加载数据。
- `src/utils/__tests__/visibilityTimer.spec.ts`：3 项通过，直接验证 `visibilitychange`、隐藏态调度与停止清理，不使用 Mock。
- `src/utils/__tests__/backgroundAnimationPause.spec.ts`：3 项通过，验证隐藏暂停类、隐藏态启动同步与清理逻辑，不使用 Mock。

门禁日志：`tools/perf/results/final-lint.txt`、`final-typecheck.txt`、`final-test.txt`、`final-build.txt`。

## 验收对照

| 验收项 | 状态 | 数据 |
| --- | --- | --- |
| 至少 6 个重点页面具有修复前后数据 | 满足 | 桌面端 16 个路由、101 条配对记录；移动端 16 个路由、89 条配对记录；另含图表更新、主题切换、后台、SSE、自动刷新专项 |
| 1440x900、4x CPU 下平均 FPS ≥ 55 | 满足 | 桌面端最低为 `/admin/dashboard` cold `60.81 FPS`；移动端最低为 `/home` cold `61.70 FPS`；稳态、滚动、侧边栏、下拉、弹窗、主题切换、图表更新均高于该值 |
| P95 帧时间较基线下降 ≥ 30% | 部分满足 | 存在掉帧尖峰的页面达到目标：`/usage` 侧边栏 `26.6 → 13.5ms`（-49.2%），`/admin/users` 侧边栏 `26.7 → 13.5ms`（-49.4%），主题切换平均 `24.52 → 13.48ms`（-45.0%）；平滑页面已位于 75Hz 下限 `13.4–13.5ms`，整体平均降幅为 3.7% |
| 修复后稳态与连续滚动无超过 100ms Long Task | 满足 | 桌面端 32 条 `idle`、`scroll` 记录 Long Task 合计 0；移动端 32 条记录 Long Task 合计 0 |
| 空闲态无持续每帧脚本 | 满足 | 桌面端与移动端各 16 个空闲记录中 rAF 回调计数均为 0 |
| 后台标签页不运行轮询与动画 | 满足 | 62 秒隐藏态 `/dashboard`、`/monitor` 的 rAF、timer、interval 回调与请求数均为 0；隐藏 5 秒与 30 秒快照中所有 CSS 动画为 `paused`，`currentTime` 完全一致 |
| 交互期间平均 FPS ≥ 55 | 满足 | 侧边栏 `72.74–75.00`，下拉/弹窗 `72.49–75.00`，路由切换 `64.75–75.00`，主题切换 `62.75–74.25` |
| 路由切换期间无超过 100ms Long Task | 未满足 | `/dashboard` `243ms`，`/admin/audit-logs` `207ms`，`/admin/users` `152ms`，`/keys` `144ms`，`/usage` `123ms`，`/admin/ops` `115ms`；`/admin/dashboard` 为 0 |
| 图表展示、刷新行为与修复前一致 | 满足 | 图表更新场景 3 个路由请求数、Layout 与基线一致且无 Long Task；侧边栏场景无 Long Task |
| 暗色模式与移动端无明显视觉差异 | 满足 | 28 张截图中 24 张像素完全一致，4 张 `/admin/ops` 为脉冲线相位差（0.14%–0.43%），无页面异常 |
| 四项质量门禁全部通过 | 部分满足 | `lint:check`、`typecheck`、`build` 通过；`test:run` 有 3 个未改动模块的既有失败 |

## 未解决项与未测量项

- 冷加载 Long Task：修复后桌面端 16 个路由均出现超过 100ms 的 Long Task，最长 `409ms` 位于 `/usage` cold，其次为 `/admin/users` `403ms`、`/home` `382ms`、`/monitor` `373ms`；主要工作为路由模块解析、接口响应处理与首次渲染。移动端最长 `401ms` 位于 `/usage` cold。
- 路由切换 Long Task：`/dashboard` 最长 `243ms`，`/admin/audit-logs` `207ms`，`/admin/users` `152ms`，`/keys` `144ms`，`/usage` `123ms`，`/admin/ops` `115ms`。基线同类场景为 `87–251ms`，本轮未修改路由挂载与接口加载路径。
- P95 降幅指标：Chrome 以 75Hz 输出 rAF，平滑页面 P95 为 `13.4–13.5ms`，数学上无法再下降 30%。本轮将基线存在 `26.6–26.8ms` 波动的侧边栏与主题切换场景降至测量下限。
- 主题切换 Long Task：最终完整专项中 `/usage` 为 4 次（最长 `228ms`），该路由另三轮复测为 2–3 次、最长 `64–66ms`；`/dashboard` 最长 `73ms`，`/admin/ops` 最长 `84ms`。来源为页签内持续动画与大组件在主题快照更新期间的样式同步。
- SSE 复跑波动：`after-final-sse-key-pages.json` 的 6 个路由 SSE 场景 Long Task 均为 0；另一次 `/admin/ops` 单独复跑（`final-sse-ops-desktop-v2.json`）在页面初始加载的 17 个 API 请求与设置更新重叠时出现 2 次 Long Task、最长 `227ms`，帧率为 `72.40 FPS`。
- 图表数据更新场景基线已为 `73.75–74.54 FPS`、P95 `13.4–13.5ms`，无掉帧可优化，该场景作为无回归验证。
- 采样覆盖：最终完整集每个场景单轮；侧边栏另有最终构建两轮复测；主题切换 `/usage` 另有三轮复测；后台与 SSE 使用专项采集；移动端不包含侧边栏场景。
- `pnpm test:run` 中 `GroupsView.duplicate.spec.ts`（2 项）与 `AdminAffiliateRecordsTable.spec.ts`（1 项）失败位于未改动模块，按任务约束未处理。

## 交付文件

测量工具：

- `tools/perf/frame-rate.mjs`
- `tools/perf/capture-visual.mjs`
- `tools/perf/compare-visual.mjs`
- `tools/perf/compare.mjs`
- `tools/perf/serve.mjs`
- `tools/perf/summarize.mjs`
- `tools/perf/README.md`

核心结果文件：

- `tools/perf/results/baseline-desktop-v2.json`、`baseline-mobile-v2.json`
- `tools/perf/results/after-final-desktop-v3.json`、`after-final-desktop-modal-v3.json`
- `tools/perf/results/after-final-mobile-v3.json`、`after-final-mobile-modal-v3.json`
- `tools/perf/results/desktop-comparison-final.md`、`mobile-comparison-final.md`
- `tools/perf/results/baseline-chart-update.json`、`after-final-chart-update-2.json`
- `tools/perf/results/baseline-theme-toggle.json`、`baseline-home-theme-toggle.json`、`after-final-theme-toggle-v2.json`、`after-final-theme-usage-r1.json` 至 `r3.json`
- `tools/perf/results/after-final-sidebar-r1.json`、`after-final-sidebar-r2.json`、`after-p2-sidebar-transform-r1.json` 至 `r3.json`、`probe-sidebar-*.json`
- `tools/perf/results/after-final-route-dashboard-r1.json`、`after-final-route-dashboard-r2.json`
- `tools/perf/results/baseline-trace-cold-desktop.json`、`after-settings-lazy-data-cold-desktop.json`
- `tools/perf/results/baseline-trace-interactions-desktop.json`、`baseline-trace-sse-ops-desktop.json`、`baseline-sse-desktop.json`
- `tools/perf/results/after-theme-toggle-r1.json`、`after-p4-theme-transition.json`
- `tools/perf/results/after-final-background-62s-v2.json`、`probe-background-animation-pause.json`、`final-monitor-auto-refresh-v2.json`、`after-final-sse-key-pages.json`、`final-sse-ops-desktop-v2.json`
- `tools/perf/results/visual-baseline/`、`visual-after-final/`、`visual-diff-final.json`
- `tools/perf/results/final-lint.txt`、`final-typecheck.txt`、`final-test.txt`、`final-build.txt`

前端代码修改：

- `frontend/src/utils/visibilityTimer.ts`
- `frontend/src/utils/themeTransition.ts`
- `frontend/src/utils/backgroundAnimationPause.ts`
- `frontend/src/utils/__tests__/backgroundAnimationPause.spec.ts`
- `frontend/src/utils/__tests__/visibilityTimer.spec.ts`
- `frontend/src/main.ts`
- `frontend/src/composables/useAutoRefresh.ts`
- `frontend/src/stores/auth.ts`
- `frontend/src/stores/subscriptions.ts`
- `frontend/src/style.css`
- `frontend/src/components/layout/AppLayout.vue`
- `frontend/src/components/layout/AppSidebar.vue`
- `frontend/src/views/HomeView.vue`
- `frontend/src/views/KeyUsageView.vue`
- `frontend/src/views/user/KeysView.vue`
- `frontend/src/views/user/ChannelStatusV2View.vue`
- `frontend/src/views/admin/SettingsView.vue`
- `frontend/src/views/admin/__tests__/SettingsView.spec.ts`
- `frontend/src/views/admin/ops/OpsDashboard.vue`
- `frontend/src/views/admin/ops/components/OpsDashboardHeader.vue`
