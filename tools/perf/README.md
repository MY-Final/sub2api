# 帧率测量工具

## 运行条件

- 生产构建：`cd frontend && pnpm dlx pnpm@10.28.2 build`
- 静态服务：`node tools/perf/serve.mjs`
- 默认静态服务地址：`http://127.0.0.1:43174`
- 默认后端地址：`http://127.0.0.1:18080`
- 需要认证的路由通过 `PERF_PASSWORD` 提供管理员口令
- 浏览器使用本机 Chrome 或 Edge，可通过 `CHROME_PATH` 覆盖可执行文件路径

## 测量命令

桌面端完整默认场景：

```powershell
$env:PERF_PASSWORD='<口令>'
node tools/perf/frame-rate.mjs `
  --base-url http://127.0.0.1:43174 `
  --routes all `
  --scenarios cold,warm,idle,scroll,sidebar,dropdown,route-switch `
  --viewport 1440x900 `
  --cpu 4 `
  --duration 4000 `
  --output tools/perf/results/final-desktop.json
```

移动端完整默认场景：

```powershell
$env:PERF_PASSWORD='<口令>'
node tools/perf/frame-rate.mjs `
  --base-url http://127.0.0.1:43174 `
  --routes all `
  --scenarios cold,warm,idle,scroll,sidebar,dropdown,route-switch `
  --viewport 390x844 `
  --cpu 4 `
  --duration 4000 `
  --output tools/perf/results/final-mobile.json
```

弹窗场景：

```powershell
$env:PERF_PASSWORD='<口令>'
node tools/perf/frame-rate.mjs `
  --base-url http://127.0.0.1:43174 `
  --routes /keys,/admin/channels/monitor,/monitor,/admin/users,/admin/audit-logs,/admin/channels/pricing `
  --scenarios modal `
  --viewport 1440x900 `
  --cpu 4 `
  --output tools/perf/results/final-desktop-modal.json
```

图表数据更新场景：

```powershell
$env:PERF_PASSWORD='<口令>'
node tools/perf/frame-rate.mjs `
  --base-url http://127.0.0.1:43174 `
  --routes /dashboard,/usage,/admin/dashboard `
  --scenarios chart-update `
  --viewport 1440x900 `
  --cpu 4 `
  --output tools/perf/results/final-chart-update.json
```

## 参数

| 参数 | 含义 |
| --- | --- |
| `--routes` | `all`、`core` 或逗号分隔路由 |
| `--scenarios` | 逗号分隔场景或 `all` |
| `--viewport` | `<宽>x<高>` |
| `--cpu` | CPU 降速倍率 |
| `--duration` | 单个交互场景采样时长，默认 4000ms |
| `--settle` | 导航后稳定等待，默认 1200ms |
| `--background-duration` | 后台场景隐藏时长，默认 32000ms |
| `--trace` | 采集主线程 trace 摘要 |
| `--output` | JSON 输出路径 |
| `--inject-css` | 在采样前注入 CSS，用于瓶颈定位 |
| `--inject-js` | 在采样前执行脚本，用于瓶颈定位 |

## 场景

- `cold`：清空缓存并禁用缓存后首次加载
- `warm`：热缓存重新加载
- `idle`：空闲态
- `scroll`：连续滚动
- `sidebar`：连续折叠和展开侧边栏
- `dropdown`：打开和关闭用户菜单
- `modal`：打开和关闭页面弹窗
- `route-switch`：连续切换路由
- `chart-update`：连续切换图表粒度并等待接口返回与图表重绘
- `theme-toggle`：连续切换浅色与暗色主题
- `auto-refresh`：等待自动刷新
- `background`：切到后台标签页并等待
- `sse`：连续更新设置并触发 SSE 通知

## 汇总

```powershell
node tools/perf/summarize.mjs `
  --input tools/perf/results/final-desktop-full.json `
  --output tools/perf/results/final-desktop-summary.md `
  --title "修复后桌面端帧率汇总"
```

`frame-rate.mjs` 直接输出原始 JSON；`summarize.mjs` 将 JSON 转为逐场景 Markdown 表。

对比基线与修复后 JSON 并生成配对 Markdown 表：

```powershell
node tools/perf/compare.mjs `
  --baseline tools/perf/results/baseline-desktop-v2.json,tools/perf/results/baseline-desktop-modal.json `
  --after tools/perf/results/after-final-desktop.json,tools/perf/results/after-final-desktop-modal.json `
  --output tools/perf/results/desktop-comparison.md `
  --title "桌面端基线与修复后帧率对比"
```

`--baseline` 与 `--after` 支持逗号分隔多个 JSON 文件，用于合并默认场景与独立弹窗场景。

## 视觉对照

采集基线或修复后的浅色、暗色与桌面、移动端截图：

```powershell
$env:PERF_PASSWORD='<口令>'
node tools/perf/capture-visual.mjs `
  --base-url http://127.0.0.1:43174 `
  --label visual-after `
  --output-dir tools/perf/results/visual-after
```

对比两个目录中的同名截图并输出像素差异 JSON：

```powershell
node tools/perf/compare-visual.mjs `
  --baseline tools/perf/results/visual-baseline `
  --after tools/perf/results/visual-after `
  --output tools/perf/results/visual-diff.json `
  --threshold 16
```
