# mygo-fluent-icons

适用于 [MyGo](https://github.com/egoist/mygo)（`v1.0.0-beta.14`+）的 [Microsoft Fluent UI System Icons](https://github.com/microsoft/fluentui-system-icons) Go 图标库。

## 特性

- **编译期按需裁剪（DCE）**：所有图标均以 `const` 常量声明，未在代码中引用的图标不会被打包进最终二进制文件，零额外体积负担。
- **懒解析与全局缓存**：首次渲染时通过 `ui.ParseSVG` 解析并缓存在 `sync.Map` 中，高频重绘无重复解析开销。
- **全量覆盖**：包含官方 `regular`、`filled`、`light`、`color`、`_rtl` 及多语言变体。
- **原生 MyGo 链式风格**：`View()` 直接返回 `ui.Element`，支持自定义尺寸、颜色、多色原样渲染，并可继续链式调用 `.Style(...)`、`.OnClick(...)` 等方法。
- **自带图标浏览器 Demo**：内置支持搜索、风格筛选、流式自适应布局与无限滚动的画廊示例。

![](screenshot/example.png)

## 安装

```
go get github.com/labulakalia/mygo-fluent-icons
```

## 快速开始

```go
package main

import (
	"log"

	"[github.com/egoist/mygo](https://github.com/egoist/mygo)"
	s "[github.com/egoist/mygo/style](https://github.com/egoist/mygo/style)"
	"[github.com/egoist/mygo/ui](https://github.com/egoist/mygo/ui)"
	fluenticons "[github.com/labulakalia/mygo-fluent-icons](https://github.com/labulakalia/mygo-fluent-icons)"
)

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:  "Fluent Icons Example",
			Width:  480,
			Height: 320,
			Content: ui.View(func() {
				blue := s.RGB(0x25, 0x63, 0xEB)

				ui.Row().Style(s.Gap(16), s.Padding(24), s.Align(s.Center)).Children(func() {
					// 1. 默认尺寸（24px），自动继承父级文本颜色
					fluenticons.Home24Regular.View()

					// 2. 自定义尺寸与颜色
					fluenticons.Settings24Filled.View(fluenticons.Options{
						Size:  28,
						Color: &blue,
					})

					// 3. 多色图标（Color 结尾），开启 OriginalColor 保留原色与渐变
					fluenticons.Heart24Color.View(fluenticons.Options{
						Size:          28,
						OriginalColor: true,
					})
				})
			}),
		})
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

```

### 常用方法

| 方法                                    | 说明                                                                    |
| --------------------------------------- | ----------------------------------------------------------------------- |
| `icon.View(opts ...Options) ui.Element` | 在视图中渲染图标，默认 `Size: 24`，返回 `ui.Element` 可继续链式设置样式 |
| `icon.SVG() *ui.SVG`                    | 获取懒解析并缓存的 `*ui.SVG`（可用于原生菜单图标等底层接口）            |
| `icon.Raw() string`                     | 获取清洗后的原始 SVG 字符串                                             |
| `icon.Bytes() []byte`                   | 获取清洗后的原始 SVG 字节切片                                           |

### 命名规则

图标常量名由官方 SVG 文件名去除 `ic_fluent_` 前缀并转为大驼峰（PascalCase）生成：

- `ic_fluent_home_24_regular.svg` → `fluenticons.Home24Regular`
- `ic_fluent_settings_24_filled.svg` → `fluenticons.Settings24Filled`
- `ic_fluent_heart_24_color.svg` → `fluenticons.Heart24Color`

## 运行图标浏览器 Demo

仓库内置了全量图标画廊（位于 `./example`，不会影响主包的编译期裁剪）：

```bash
cd example
go run .

```

## 重新生成图标代码

如需同步上游最新的 Fluent UI System Icons：

```bash
git clone --depth 1 [https://github.com/microsoft/fluentui-system-icons.git](https://github.com/microsoft/fluentui-system-icons.git)
go generate ./...
rm -rf fluentui-system-icons

```

生成器会自动输出：

- 根目录下的 `icons_<style>_<size>_gen.go`（按风格与尺寸拆分的图标常量）
- `example/catalog_gen.go`（仅供 Demo 使用的全量图标索引）

## 致谢与协议

- 图标资源来自 [microsoft/fluentui-system-icons](https://github.com/microsoft/fluentui-system-icons)（MIT License）。
- 本仓库封装代码及生成器采用 MIT License。
