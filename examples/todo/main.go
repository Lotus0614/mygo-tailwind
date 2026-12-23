package main

import (
	"fmt"
	"log"
	"slices"
	"strings"
	"time"

	tw "github.com/Lotus0614/mygo-tailwind"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type Task struct {
	ID    int
	Title string
	Done  bool
}

type Model struct {
	Tasks  []Task
	Filter string // "all", "active", "done"
}

func seedTasks() []Task {
	return []Task{
		{ID: 1, Title: "给窗台的小花浇水", Done: true},
		{ID: 2, Title: "写下三件想完成的小事", Done: false},
		{ID: 3, Title: "整理桌面，泡一杯热茶", Done: false},
		{ID: 4, Title: "睡前读十页喜欢的书", Done: false},
		{ID: 5, Title: "对自己说一声辛苦啦", Done: true},
	}
}

func view() {
	draft := ui.NewSignal("")
	st := ui.NewStore(Model{Tasks: seedTasks(), Filter: "all"})
	nextID := 100

	filtered := st.SelectFunc(func(m *Model) []Task {
		var out []Task
		for _, t := range m.Tasks {
			switch m.Filter {
			case "active":
				if !t.Done {
					out = append(out, t)
				}
			case "done":
				if t.Done {
					out = append(out, t)
				}
			default:
				out = append(out, t)
			}
		}
		return out
	}, func(a, b []Task) bool { return slices.Equal(a, b) })

	total := st.Select(func(m *Model) int { return len(m.Tasks) })
	doneCount := st.Select(func(m *Model) int {
		n := 0
		for _, t := range m.Tasks {
			if t.Done {
				n++
			}
		}
		return n
	})
	remaining := st.Select(func(m *Model) int {
		n := 0
		for _, t := range m.Tasks {
			if !t.Done {
				n++
			}
		}
		return n
	})
	progress := st.Select(func(m *Model) float32 {
		if len(m.Tasks) == 0 {
			return 0
		}
		done := 0
		for _, t := range m.Tasks {
			if t.Done {
				done++
			}
		}
		return float32(done) / float32(len(m.Tasks)) * 100
	})
	empty := st.Select(func(m *Model) bool {
		switch m.Filter {
		case "active":
			for _, t := range m.Tasks {
				if !t.Done {
					return false
				}
			}
			return true
		case "done":
			for _, t := range m.Tasks {
				if t.Done {
					return false
				}
			}
			return true
		default:
			return len(m.Tasks) == 0
		}
	})
	emptyText := st.Select(func(m *Model) string {
		switch m.Filter {
		case "active":
			return "待办都完成啦，去喝口水休息一下吧 ♡"
		case "done":
			return "还没有完成的任务，挑一件容易的开始吧"
		default:
			return "清单空空的，写下第一件想做的事吧"
		}
	})

	isAll := st.Select(func(m *Model) bool { return m.Filter == "all" })
	isActive := st.Select(func(m *Model) bool { return m.Filter == "active" })
	isDone := st.Select(func(m *Model) bool { return m.Filter == "done" })

	commit := func() {
		title := strings.TrimSpace(draft.Peek())
		if title == "" {
			return
		}
		nextID++
		id := nextID
		st.Update(func(m *Model) {
			m.Tasks = append(m.Tasks, Task{ID: id, Title: title})
			if m.Filter == "done" {
				m.Filter = "all"
			}
		})
		draft.Set("")
	}

	toggle := func(id int) {
		st.Update(func(m *Model) {
			for i := range m.Tasks {
				if m.Tasks[i].ID == id {
					m.Tasks[i].Done = !m.Tasks[i].Done
					break
				}
			}
		})
	}

	remove := func(id int) {
		st.Update(func(m *Model) {
			next := make([]Task, 0, len(m.Tasks))
			for _, t := range m.Tasks {
				if t.ID != id {
					next = append(next, t)
				}
			}
			m.Tasks = next
		})
	}

	setFilter := func(f string) {
		st.Update(func(m *Model) { m.Filter = f })
	}

	beat := ui.Keyframes([]ui.Keyframe{
		{At: 0, Value: 1},
		{At: 320 * time.Millisecond, Value: 1.28, Ease: ui.EaseOut},
		{At: 660 * time.Millisecond, Value: 1, Ease: ui.EaseInOut},
	}, ui.KeyframeOptions{Repeat: ui.RepeatForever})

	filterTab := func(label, id string, selected *ui.Memo[bool]) ui.Element {
		return ui.Button(label).Style(
			tw.Class(
				"px-3.5 py-1.5 rounded-full text-xs font-bold text-muted",
				"transition duration-200 ease-out hover:bg-pink-50 hover:text-pink-500 active:scale-95",
			),
			s.When(selected, tw.Class("bg-pink-400 text-white shadow-sm hover:bg-pink-400 hover:text-white")),
		).OnClick(func() { setFilter(id) })
	}

	ui.Row().Style(tw.Class("w-full h-full justify-center bg-cream p-5")).Children(func() {
		ui.Column().Style(tw.Class("w-full max-w-[800px] h-full gap-3")).Children(func() {
			// Header
			ui.Row().Style(tw.Class("w-full items-center gap-3 px-1")).Children(func() {
				ui.Box().Style(tw.Class(
					"w-12 h-12 rounded-2xl bg-pink-100 border-2 border-white shadow-sm",
					"items-center justify-center",
				)).Children(func() {
					ui.Text("✿").Style(tw.Class("text-2xl font-bold text-pink-500"))
				})

				ui.Column().Style(tw.Class("gap-0.5")).Children(func() {
					ui.Text("今天的小清单").Style(tw.Class("text-2xl font-black text-ink tracking-tight"))
					ui.Text("把想做的事写下来，慢慢完成就好 ♡").Style(tw.Class("text-sm text-muted"))
				})

				ui.Spacer()

				ui.Row().Style(tw.Class(
					"items-center gap-1.5 px-4 py-2 rounded-full bg-white",
					"border border-pink-100 shadow-sm",
				)).Children(func() {
					ui.Text("♥").Style(tw.Class("text-sm text-pink-500")).
						Style(ui.LivePose(ui.AnimatedPose{Scale: beat}))
					ui.Text(func() string {
						return fmt.Sprintf("%d / %d 已完成", doneCount.Get(), total.Get())
					}).Style(tw.Class("text-xs font-bold text-ink"))
				})
			})

			// Add bar
			ui.Row().Style(tw.Class(
				"w-full items-center gap-2 p-2 rounded-3xl bg-white",
				"border border-pink-100 shadow-md",
			)).Children(func() {
				ui.Box().Style(tw.Class(
					"w-9 h-9 rounded-2xl bg-pink-50 items-center justify-center",
				)).Children(func() {
					ui.Text("✎").Style(tw.Class("text-pink-400"))
				})

				input := ui.TextInput(draft)
				input.Placeholder("写下想做的事，按回车添加…")
				input.Label("新任务")
				input.MaxLength(80)
				input.OnSubmit(commit)
				input.Style(tw.Class(
					"grow h-11 px-4 rounded-2xl bg-pink-50/50 border-2 border-transparent",
					"text-sm text-ink caret-pink-500 placeholder-pink-300",
					"transition duration-200 ease-out focus:bg-white focus:border-pink-200",
				))

				ui.Button("添加").
					Style(tw.Class(
						"px-5 py-2.5 rounded-2xl bg-pink-400 text-white text-sm font-bold shadow-md",
						"transition duration-200 ease-out",
						"hover:bg-pink-500 hover:-translate-y-0.5 hover:shadow-lg",
						"active:scale-95",
						"disabled:opacity-40 disabled:shadow-none",
					)).
					Disabled(func() bool { return strings.TrimSpace(draft.Get()) == "" }).
					OnClick(commit)
			})

			// Filters
			ui.Row().Style(tw.Class("w-full items-center gap-1.5 px-1")).Children(func() {
				filterTab("全部", "all", isAll)
				filterTab("进行中", "active", isActive)
				filterTab("已完成", "done", isDone)
				ui.Spacer()
				ui.Text(func() string {
					if remaining.Get() == 0 && total.Get() > 0 {
						return "全部完成啦，真棒 ✨"
					}
					return fmt.Sprintf("还有 %d 件待完成", remaining.Get())
				}).Style(tw.Class("text-xs font-semibold text-muted"))
			})

			// Progress bar
			ui.Box().Style(tw.Class(
				"w-full h-2.5 rounded-full bg-pink-100 overflow-hidden",
			)).Children(func() {
				ui.Box().
					Style(tw.Class("h-full rounded-full bg-pink-400 transition-width duration-300 ease-out")).
					Style(s.Width(func() s.Length { return s.Percent(progress.Get()) }))
			})

			// Task list
			ui.ScrollView().Style(tw.Class("grow w-full")).Children(func() {
				ui.Column().Style(tw.Class("w-full gap-2.5 p-2 pb-5")).Children(func() {
					ui.For(filtered, func(t Task) string {
						return fmt.Sprintf("%d-%t", t.ID, t.Done)
					}, func(t Task) {
						done := t.Done
						rowClass := tw.Join(
							"w-full items-center gap-3 p-3 pl-3.5 rounded-2xl border shadow-sm",
							"transition-all duration-200 ease-out",
							"enter:opacity-0 enter:translate-y-3 exit:opacity-0 exit:scale-95",
							tw.IfElse(done,
								"bg-mint-50 border-mint-200 hover:-translate-y-0.5 hover:shadow-md",
								"bg-white border-pink-100 hover:-translate-y-0.5 hover:border-pink-200 hover:shadow-md",
							),
						)
						checkClass := tw.Join(
							"w-7 h-7 rounded-full items-center justify-center border-2",
							"transition duration-200 ease-out hover:scale-105 active:scale-90",
							tw.IfElse(done,
								"bg-mint-500 border-mint-500 shadow-sm",
								"bg-white border-pink-200 hover:border-pink-400",
							),
						)
						titleClass := tw.Join(
							"grow text-sm leading-relaxed transition duration-200",
							tw.IfElse(done, "text-muted line-through", "font-semibold text-ink"),
						)

						checkLabel := "完成 " + t.Title
						if done {
							checkLabel = "取消完成 " + t.Title
						}

						ui.Row().Style(tw.Class(rowClass)).Children(func() {
							ui.Box().
								Style(tw.Class(checkClass)).
								OnClick(func() { toggle(t.ID) }).
								Focusable().
								Label(checkLabel).
								Children(func() {
									if done {
										ui.Text("✓").Style(tw.Class("text-sm font-bold text-white"))
									}
								})

							ui.Text(t.Title).Style(tw.Class(titleClass))

							ui.Button("×").
								Style(tw.Class(
									"w-7 h-7 p-0 rounded-full bg-pink-50 text-pink-500 text-sm font-bold",
									"transition duration-150 ease-out",
									"hover:bg-pink-100 hover:text-pink-600 hover:scale-105 active:scale-90",
								)).
								Label("删除 " + t.Title).
								OnClick(func() { remove(t.ID) })
						})
					})

					ui.Show(empty, func() {
						ui.Column().Style(tw.Class(
							"w-full items-center gap-2 p-8 rounded-3xl",
							"bg-white border-2 border-dashed border-pink-200",
						)).Children(func() {
							ui.Box().Style(tw.Class(
								"w-10 h-10 rounded-full bg-pink-50 items-center justify-center",
							)).Children(func() {
								ui.Text("✦").Style(tw.Class("text-pink-400"))
							})
							ui.Text(emptyText).Style(tw.Class("text-sm text-muted text-center"))
						})
					})
				})
			})

			// Footer hint
			ui.Text("小提示：点左边的圆圈可以完成或取消完成，点 × 删除任务").
				Style(tw.Class("w-full text-center text-xs text-muted"))
		})
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:     "今天的小清单 · MyGo Tailwind",
			Width:     1000,
			Height:    760,
			MinWidth:  780,
			MinHeight: 600,
			Content:   ui.View(view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
