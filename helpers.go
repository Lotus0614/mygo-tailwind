package tailwind

import (
	"strings"

	"github.com/egoist/mygo/ui"
)

// Join combines class strings into one normalized class list. Empty strings
// are skipped, runs of whitespace become a single space, and later tokens keep
// their order so they still override earlier ones.
func Join(classes ...string) string {
	var b strings.Builder
	for _, part := range classes {
		for _, field := range strings.Fields(part) {
			if b.Len() > 0 {
				b.WriteByte(' ')
			}
			b.WriteString(field)
		}
	}
	return b.String()
}

// If returns classes when cond is true, otherwise an empty string. It is meant
// for runtime class name construction; reactive conditions should keep using
// s.When(cond, tw.Class(...)).
func If(cond bool, classes string) string {
	if cond {
		return classes
	}
	return ""
}

// IfElse returns whenTrue when cond is true, otherwise whenFalse.
func IfElse(cond bool, whenTrue, whenFalse string) string {
	if cond {
		return whenTrue
	}
	return whenFalse
}

// Group marks el as a MyGo group with Element.Group() and applies classes with
// the default engine. Descendants using group-hover:* or group-pressed:* react
// to this element's hover and pressed states.
func Group(el ui.Element, classes ...string) ui.Element {
	return defaultEngine.Group(el, classes...)
}

// Group marks el as a MyGo group with Element.Group() and applies classes with
// this engine.
func (e *Engine) Group(el ui.Element, classes ...string) ui.Element {
	el.Group()
	if len(classes) > 0 {
		el.Style(e.Class(classes...))
	}
	return el
}
