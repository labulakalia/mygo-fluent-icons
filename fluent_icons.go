//go:generate go run ./cmd/gen -src ./fluentui-system-icons/assets -out .

package fluenticons

import (
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type Icon string

type Options struct {
	Size          float32  // 图标宽高（默认 24）
	Color         *s.Color // 可选：自定义颜色；nil 时继承父级文本颜色
	OriginalColor bool     // 多色图标（Color 结尾）设为 true 以保留原色
}

var svgCache sync.Map // map[Icon]*ui.SVG

func (i Icon) SVG() *ui.SVG {
	if v, ok := svgCache.Load(i); ok {
		return v.(*ui.SVG)
	}
	parsed, err := ui.ParseSVG([]byte(i))
	if err != nil {
		panic("fluenticons: invalid svg: " + err.Error())
	}
	actual, _ := svgCache.LoadOrStore(i, parsed)
	return actual.(*ui.SVG)
}

func (i Icon) Raw() string   { return string(i) }
func (i Icon) Bytes() []byte { return []byte(i) }

// View 在当前视图中渲染图标，无需传 *ui.Context。
func (i Icon) View(opts ...Options) ui.Element {
	var opt Options
	if len(opts) > 0 {
		opt = opts[0]
	}
	size := opt.Size
	if size <= 0 {
		size = 24
	}

	attrs := []s.Attr{s.Width(size), s.Height(size)}
	if opt.OriginalColor {
		return ui.Image(i.SVG()).Style(attrs...)
	}
	if opt.Color != nil {
		attrs = append(attrs, s.TextColor(*opt.Color))
	}
	return ui.Icon(i.SVG()).Style(attrs...)
}
