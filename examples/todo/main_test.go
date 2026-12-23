package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestTodoFlow(t *testing.T) {
	tt := ui.NewTester(view, 1000, 760)
	defer tt.Close()

	for _, s := range []string{
		"今天的小清单",
		"2 / 5 已完成",
		"给窗台的小花浇水",
		"写下三件想完成的小事",
	} {
		if !tt.HasText(s) {
			t.Fatalf("initial view missing %q; texts: %q", s, tt.Texts())
		}
	}

	// Add a task with the input field and Enter.
	if err := tt.Click("新任务"); err != nil {
		t.Fatalf("focus input: %v", err)
	}
	tt.Type("给朋友写一张明信片")
	tt.Key(0, ui.KeyEnter)
	tt.Advance(250 * time.Millisecond)
	if !tt.HasText("给朋友写一张明信片") || !tt.HasText("2 / 6 已完成") {
		t.Fatalf("added task not shown; texts: %q", tt.Texts())
	}

	// Toggle it complete.
	if err := tt.Click("完成 给朋友写一张明信片"); err != nil {
		t.Fatalf("toggle task: %v", err)
	}
	tt.Advance(250 * time.Millisecond)
	if !tt.HasText("3 / 6 已完成") {
		t.Fatalf("task not marked done; texts: %q", tt.Texts())
	}
	if _, ok := tt.Find("取消完成 给朋友写一张明信片"); !ok {
		t.Fatalf("toggled task has no cancel label")
	}

	// Filter to active tasks hides the completed one.
	if err := tt.Click("进行中"); err != nil {
		t.Fatalf("filter active: %v", err)
	}
	tt.Advance(250 * time.Millisecond)
	if tt.HasText("给朋友写一张明信片") {
		t.Fatalf("done task still shown in active filter")
	}
	if !tt.HasText("写下三件想完成的小事") {
		t.Fatalf("active task hidden in active filter")
	}

	// Filter to done tasks shows the completed one and hides active tasks.
	if err := tt.Click("已完成"); err != nil {
		t.Fatalf("filter done: %v", err)
	}
	tt.Advance(250 * time.Millisecond)
	if !tt.HasText("给朋友写一张明信片") {
		t.Fatalf("done task hidden in done filter")
	}
	if tt.HasText("写下三件想完成的小事") {
		t.Fatalf("active task shown in done filter")
	}

	// Delete the added task.
	if err := tt.Click("删除 给朋友写一张明信片"); err != nil {
		t.Fatalf("delete task: %v", err)
	}
	tt.Advance(250 * time.Millisecond)
	if tt.HasText("给朋友写一张明信片") || !tt.HasText("2 / 5 已完成") {
		t.Fatalf("deleted task still shown or count wrong; texts: %q", tt.Texts())
	}

	// Back to all tasks.
	if err := tt.Click("全部"); err != nil {
		t.Fatalf("filter all: %v", err)
	}
	tt.Advance(250 * time.Millisecond)
	if !tt.HasText("给窗台的小花浇水") || !tt.HasText("睡前读十页喜欢的书") {
		t.Fatalf("all filter missing tasks; texts: %q", tt.Texts())
	}
}
