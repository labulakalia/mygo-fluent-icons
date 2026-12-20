package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	fluenticons "github.com/labulakalia/mygo-fluent-icons"
)

const (
	pageSize          = 120 // 每次加载数量
	cellWidth         = 140 // 每个图标格子的固定宽度
	cellHeight        = 100 // 每个图标格子的固定高度
	loadMoreThreshold = 150 // 距底部多少像素时触发自动加载
)

var styles = []string{"all", "regular", "filled", "light", "color"}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Fluent Icons Gallery",
			Width:   980,
			Height:  720,
			Content: ui.View(galleryView),
		})
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func galleryView() {
	query := ui.NewSignal("")
	activeStyle := ui.NewSignal("all")
	visibleCount := ui.NewSignal(pageSize)
	selected := ui.NewSignal("")
	scrollState := ui.NewScrollState()

	filtered := ui.NewMemo(func() *[]CatalogItem {
		q := strings.ToLower(strings.TrimSpace(query.Get()))
		st := activeStyle.Get()
		out := make([]CatalogItem, 0, 256)
		for _, it := range AllIcons {
			if st != "all" && it.Style != st {
				continue
			}
			if q != "" && !strings.Contains(strings.ToLower(it.Name), q) {
				continue
			}
			out = append(out, it)
		}
		return &out
	})

	resetList := func() {
		visibleCount.Set(pageSize)
		scrollState.ScrollTo(0, 0)
	}

	loadMore := func() {
		total := len(*filtered.Get())
		cur := visibleCount.Get()
		if cur >= total {
			return
		}
		next := cur + pageSize
		if next > total {
			next = total
		}
		visibleCount.Set(next)
	}

	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		// 顶部工具栏：搜索 + 风格筛选
		ui.Row().Style(s.Gap(8), s.Padding(12), s.Align(s.Center)).Children(func() {
			ui.TextInput(query).
				Placeholder("搜索图标名，如 home / folder / 24...").
				OnChange(func() {
					resetList()
				}).
				Style(s.Grow(1))

			for _, st := range styles {
				st := st
				ui.Button(st).OnClick(func() {
					activeStyle.Set(st)
					resetList()
				})
			}
		})

		// 中间无限滚动图标网格（固定格子大小 + 自动换行）
		ui.ScrollView().
			TrackScroll(scrollState).
			OnScroll(func(_ ui.ScrollEvent) bool {
				if scrollState.MaxY() > 0 && scrollState.Y() >= scrollState.MaxY()-loadMoreThreshold {
					loadMore()
				}
				return false
			}).
			Style(s.Grow(1), s.Width(s.Fill)).
			Children(func() {
				ui.Dynamic(func() {
					all := *filtered.Get()
					end := visibleCount.Get()
					if end > len(all) {
						end = len(all)
					}
					items := all[:end]

					ui.Column().Style(s.Width(s.Fill), s.Padding(12), s.Gap(12)).Children(func() {
						// 使用 s.Wrap(true) 根据窗口宽度自动流式换行
						ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(12)).Children(func() {
							for _, it := range items {
								it := it
								ui.Column().
									Style(
										s.Width(cellWidth),
										s.Height(cellHeight),
										s.Gap(8),
										s.Padding(10),
										s.Align(s.Center),
										s.Justify(s.Center),
									).
									OnClick(func() {
										selected.Set("fluenticons." + it.Name)
									}).
									Children(func() {
										it.Icon.View(fluenticons.Options{
											Size:          28,
											OriginalColor: it.Style == "color",
										})
										ui.Text(wrapName(it.Name, 16)).Style(s.FontSize(12))
									})
							}
						})

						// 底部加载提示
						ui.Row().Style(s.Width(s.Fill), s.Padding(16), s.Justify(s.Center)).Children(func() {
							if end < len(all) {
								ui.Button(fmt.Sprintf("继续加载（已显示 %d / %d）", end, len(all))).
									OnClick(loadMore)
							} else if len(all) > 0 {
								ui.Text("已加载全部图标").Style(s.FontSize(12))
							} else {
								ui.Text("没有匹配的图标").Style(s.FontSize(12))
							}
						})
					})
				})
			})

		// 底部状态栏
		ui.Row().Style(s.Gap(10), s.Padding(12), s.Align(s.Center)).Children(func() {
			ui.Text(func() string {
				total := len(*filtered.Get())
				shown := visibleCount.Get()
				if shown > total {
					shown = total
				}
				msg := fmt.Sprintf("已加载 %d / 共 %d 个", shown, total)
				if sel := selected.Get(); sel != "" {
					msg += " | 已选: " + sel
				}
				return msg
			}).Style(s.FontSize(12), s.Grow(1))

			ui.Button("回到顶部").OnClick(func() {
				scrollState.ScrollTo(0, 0)
			})
		})
	})
}

// wrapName 将长驼峰名称按每行最多 max 个字符折行，优先在大写字母或数字前换行。
func wrapName(name string, max int) string {
	r := []rune(name)
	if len(r) <= max {
		return name
	}

	var lines []string
	for len(r) > max {
		cut := max
		// 在后半段优先找一个大写字母或数字作为自然断点
		for i := max; i > max/2; i-- {
			if (r[i] >= 'A' && r[i] <= 'Z') || (r[i] >= '0' && r[i] <= '9') {
				cut = i
				break
			}
		}
		lines = append(lines, string(r[:cut]))
		r = r[cut:]
	}
	if len(r) > 0 {
		lines = append(lines, string(r))
	}
	return strings.Join(lines, "\n")
}
