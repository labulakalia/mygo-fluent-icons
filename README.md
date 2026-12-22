# mygo-fluent-icons

[Microsoft Fluent UI System Icons](https://github.com/microsoft/fluentui-system-icons) packaged as a Go library for [MyGo](https://github.com/egoist/mygo) (`v1.0.0-beta.14`+).

## Features

- **Dead-Code Elimination (DCE)**: Every icon is declared as a `const`. Unused icons are stripped at compile time, adding zero overhead to your final binary.
- **Lazy Parsing & Caching**: SVGs are parsed via `ui.ParseSVG` on first use and cached globally in a `sync.Map`, avoiding repeated parsing during re-renders.
- **Full Coverage**: Includes all official `regular`, `filled`, `light`, `color`, `_rtl`, and localized variants.
- **Idiomatic MyGo API**: `View()` returns a `ui.Element` directly, supporting custom sizes, colors, original multi-color rendering, and standard chaining (`.Style(...)`, `.OnClick(...)`, etc.).
- **Built-in Icon Gallery Demo**: Includes an interactive browser with search, style filtering, responsive wrapping, and infinite scroll.

![](screenshot/example.png)

## Installation

```bash
go get github.com/labulakalia/mygo-fluent-icons
```

## Quick Start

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
					// 1. Default size (24px), inherits parent text color
					fluenticons.Home24Regular.View()

					// 2. Custom size and color
					fluenticons.Settings24Filled.View(fluenticons.Options{
						Size:  28,
						Color: &blue,
					})

					// 3. Multi-color icon (ends with Color): set OriginalColor to preserve gradients and fills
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

### API Reference

| Method                                  | Description                                                                                     |
| --------------------------------------- | ----------------------------------------------------------------------------------------------- |
| `icon.View(opts ...Options) ui.Element` | Renders the icon (defaults to `Size: 24`) and returns a `ui.Element` for further styling        |
| `icon.SVG() *ui.SVG`                    | Returns the lazily parsed and cached `*ui.SVG` (useful for native menu icons or low-level APIs) |
| `icon.Raw() string`                     | Returns the cleaned raw SVG string                                                              |
| `icon.Bytes() []byte`                   | Returns the cleaned raw SVG as a byte slice                                                     |

### Naming Convention

Constant names are generated from the official SVG filenames by stripping the `ic_fluent_` prefix and converting to `PascalCase`:

- `ic_fluent_home_24_regular.svg` → `fluenticons.Home24Regular`
- `ic_fluent_settings_24_filled.svg` → `fluenticons.Settings24Filled`
- `ic_fluent_heart_24_color.svg` → `fluenticons.Heart24Color`

## Running the Gallery Demo

The repository includes a full icon browser in `./example` (kept separate from the main package to preserve DCE):

```bash
cd example
go run .

```

## Regenerating Icons

To sync with the latest upstream Fluent UI System Icons:

```bash
git clone --depth 1 [https://github.com/microsoft/fluentui-system-icons.git](https://github.com/microsoft/fluentui-system-icons.git)
go generate ./...
rm -rf fluentui-system-icons

```

The generator outputs:

- `icons_<style>_<size>_gen.go` in the root directory (icon constants grouped by style and size)
- `example/catalog_gen.go` (full icon index used exclusively by the gallery demo)

## Credits & License

- Icon assets are from [microsoft/fluentui-system-icons](https://github.com/microsoft/fluentui-system-icons) (MIT License).
- This wrapper and code generator are licensed under the MIT License.
