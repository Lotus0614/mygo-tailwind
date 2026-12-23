package main

import (
	"fmt"
	"log"

	tw "github.com/Lotus0614/mygo-tailwind"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type columnData struct {
	title, hint, symbol string
	bgClass             string
	chipClass           string
	symbolClass         string
	tasks               []string
}

var columns = []columnData{
	{
		title: "待办", hint: "还没开始", symbol: "☁",
		bgClass: "bg-sky-50 border-sky-200", chipClass: "bg-sky-100", symbolClass: "text-sky-600",
		tasks: []string{"按住卡片，拖到另一列改变状态", "添加一张自己的任务卡片", "点击卡片右下角的 × 删除任务"},
	},
	{
		title: "进行中", hint: "正在推进", symbol: "✦",
		bgClass: "bg-pink-50 border-pink-200", chipClass: "bg-pink-100", symbolClass: "text-pink-600",
		tasks: []string{"把任务拆成三列，每张卡片放一个任务"},
	},
	{
		title: "已完成", hint: "已经搞定", symbol: "✓",
		bgClass: "bg-mint-50 border-mint-200", chipClass: "bg-mint-100", symbolClass: "text-mint-600",
		tasks: []string{"创建第一个 MyGo Tailwind 项目"},
	},
}

func card(title string) ui.Element {
	return ui.Column().Style(tw.Class(
		"gap-2 p-3 rounded-2xl bg-white border border-pink-100 shadow-sm",
		"transition duration-200 ease-out hover:-translate-y-1 hover:border-pink-300 hover:shadow-lg active:scale-95",
	)).OnClick(func() {
		// Clickable so the native pressed/active style applies.
	}).Children(func() {
		ui.Row().Style(tw.Class("w-full items-start gap-2")).Children(func() {
			ui.Box().Style(tw.Class("w-6 h-6 rounded-full bg-pink-100 items-center justify-center")).Children(func() {
				ui.Text("✦").Style(tw.Class("text-xs font-bold text-pink-500"))
			})
			ui.Text(title).Style(tw.Class("grow text-sm font-semibold text-ink leading-relaxed"))
		})
		ui.Row().Style(tw.Class("w-full items-center gap-2")).Children(func() {
			ui.Text("# · 按住拖动").Style(tw.Class("text-xs text-muted"))
			ui.Spacer()
			ui.Button("×").Style(tw.Class(
				"w-7 h-7 p-0 rounded-full bg-pink-50 text-pink-500 text-sm font-bold",
				"transition duration-150 ease-out hover:bg-pink-100 hover:scale-105 active:scale-90",
			)).OnClick(func() {})
		})
	})
}

func boardColumn(c columnData) ui.Element {
	return ui.Column().Style(tw.Class("flex-1 gap-2.5 p-3 rounded-3xl border-2 " + c.bgClass)).Children(func() {
		ui.Row().Style(tw.Class("w-full items-center gap-2 px-1")).Children(func() {
			ui.Box().Style(tw.Class("w-8 h-8 rounded-full items-center justify-center " + c.chipClass)).Children(func() {
				ui.Text(c.symbol).Style(tw.Class("text-sm font-bold " + c.symbolClass))
			})
			ui.Column().Style(tw.Class("gap-px")).Children(func() {
				ui.Text(c.title).Style(tw.Class("text-base font-bold text-ink"))
				ui.Text(c.hint).Style(tw.Class("text-xs text-muted"))
			})
			ui.Spacer()
			ui.Box().Style(tw.Class("px-2 py-1 rounded-full " + c.chipClass)).Children(func() {
				ui.Text(fmt.Sprintf("%d", len(c.tasks))).Style(tw.Class("text-xs font-bold " + c.symbolClass))
			})
		})

		for _, t := range c.tasks {
			card(t)
		}
	})
}

func view() {
	ui.Column().Style(tw.Class("w-full h-full gap-3 p-4 bg-cream")).Children(func() {
		// Header
		ui.Row().Style(tw.Class(
			"w-full items-center gap-3 p-3 px-4 rounded-3xl bg-white",
			"border border-pink-100 shadow-sm",
		)).Children(func() {
			ui.Box().Style(tw.Class("w-11 h-11 rounded-full bg-pink-100 border-2 border-pink-300 items-center justify-center")).Children(func() {
				ui.Text("✿").Style(tw.Class("text-2xl font-bold text-pink-500"))
			})
			ui.Column().Style(tw.Class("gap-0.5")).Children(func() {
				ui.Text("MyGo Tailwind 看板").Style(tw.Class("text-2xl font-black text-ink tracking-tight"))
				ui.Text("用 class 写原生 UI，过渡和状态交给 MyGo 内核").Style(tw.Class("text-sm text-muted"))
			})
			ui.Spacer()
			ui.Row().Style(tw.Class("items-center gap-1.5 px-3 py-2 rounded-full bg-amber-50 border border-amber-200")).Children(func() {
				ui.Text("♥").Style(tw.Class("text-sm text-pink-500"))
				ui.Text("1 / 5 已完成").Style(tw.Class("text-sm font-semibold text-amber-700"))
			})
		})

		// Add bar
		ui.Row().Style(tw.Class(
			"w-full items-center gap-2.5 p-2.5 px-3 rounded-2xl bg-white",
			"border border-pink-100 shadow-sm",
		)).Children(func() {
			ui.Box().Style(tw.Class("w-8 h-8 rounded-xl bg-pink-50 items-center justify-center")).Children(func() {
				ui.Text("✎").Style(tw.Class("text-pink-500"))
			})
			ui.Text("写下想做的事，回车添加…").Style(tw.Class("grow text-sm text-muted px-2"))
			ui.Button("添加").Style(tw.Class(
				"px-5 py-2 rounded-xl bg-pink-400 text-white text-sm font-bold shadow-md",
				"transition duration-200 ease-out hover:bg-pink-500 hover:-translate-y-0.5 active:scale-95",
			)).OnClick(func() {})
		})

		// Columns
		ui.Row().Style(tw.Class("grow w-full gap-4 items-stretch")).Children(func() {
			for _, c := range columns {
				boardColumn(c)
			}
		})
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:     "MyGo Tailwind 看板",
			Width:     1100,
			Height:    720,
			MinWidth:  860,
			MinHeight: 560,
			Content:   ui.View(view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
