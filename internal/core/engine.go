package core

import (
	"strings"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Config controls an Engine.
type Config struct {
	// Theme holds the tokens utilities resolve against. The zero Theme uses
	// DefaultTheme.
	Theme Theme
	// IgnoreUnknown silently skips class names that are not recognized.
	// Classes with a recognized prefix but an invalid value (for example an
	// unknown color) still report an error.
	IgnoreUnknown bool
}

// Engine resolves Tailwind-style class strings into native MyGo style attrs.
// An Engine is safe for concurrent use; parsed class strings are cached.
type Engine struct {
	theme         Theme
	ignoreUnknown bool
	cache         sync.Map // map[string]parseResult

	mu       sync.RWMutex
	patterns []patternRule
	recipes  map[string][]string
}

type parseResult struct {
	attrs  []s.Attr
	bundle s.Attr
	err    error
}

// New creates an Engine. A zero Config uses the default theme.
func New(cfg Config) *Engine {
	th := cfg.Theme
	if th.isZero() {
		th = DefaultTheme()
	} else {
		th = th.complete()
	}
	return &Engine{
		theme:         th,
		ignoreUnknown: cfg.IgnoreUnknown,
		recipes:       map[string][]string{},
	}
}

var defaultEngine = New(Config{})

// Class resolves classes with the default engine and returns one style attr
// bundle suitable for Element.Style(...). It panics on an invalid class.
func Class(classes ...string) s.Attr {
	return defaultEngine.Class(classes...)
}

// Attrs resolves classes with the default engine and returns the individual
// style attrs, for composing inside s.Of, s.When and friends. It panics on an
// invalid class.
func Attrs(classes ...string) []s.Attr {
	return defaultEngine.Attrs(classes...)
}

// Style applies classes to el with the default engine and returns el. It
// panics on an invalid class.
func Style(el ui.Element, classes ...string) ui.Element {
	return defaultEngine.Style(el, classes...)
}

// Parse resolves classes with the default engine and reports invalid classes
// as an error instead of panicking.
func Parse(classes ...string) (s.Attr, error) {
	return defaultEngine.Parse(classes...)
}

// Animate resolves one animate-* class (or animate-none) with the default
// engine and returns a style attr carrying its live animation values. Call it
// while building the view, once per animated element. It panics on an invalid
// class.
func Animate(classes string) s.Attr {
	return defaultEngine.Animate(classes)
}

// ParseAnimation is like Animate but reports invalid classes as an error
// instead of panicking. It still creates live animation values, so call it
// while building the view as well.
func ParseAnimation(classes string) (s.Attr, error) {
	return defaultEngine.ParseAnimation(classes)
}

// Class resolves classes into one style attr bundle. It panics on an invalid
// class, with the offending token in the panic message.
func (e *Engine) Class(classes ...string) s.Attr {
	r := e.result(strings.Join(classes, " "))
	if r.err != nil {
		panic("tailwind: " + r.err.Error())
	}
	return r.bundle
}

// Attrs resolves classes into individual style attrs. It panics on an invalid
// class.
func (e *Engine) Attrs(classes ...string) []s.Attr {
	r := e.result(strings.Join(classes, " "))
	if r.err != nil {
		panic("tailwind: " + r.err.Error())
	}
	out := make([]s.Attr, len(r.attrs))
	copy(out, r.attrs)
	return out
}

// Style applies classes to el and returns el. It panics on an invalid class.
func (e *Engine) Style(el ui.Element, classes ...string) ui.Element {
	r := e.result(strings.Join(classes, " "))
	if r.err != nil {
		panic("tailwind: " + r.err.Error())
	}
	return el.Style(r.bundle)
}

// Parse resolves classes and reports an error for unknown or invalid classes.
func (e *Engine) Parse(classes ...string) (s.Attr, error) {
	r := e.result(strings.Join(classes, " "))
	if r.err != nil {
		return s.Attr{}, r.err
	}
	return r.bundle, nil
}

// Animate resolves one animate-* class (or animate-none) and returns a style
// attr carrying live animation values for the element. The values are created
// per call and are not cached; call Animate while building the view, directly
// in Element.Style(...), once per animated element. It panics on an invalid
// class.
func (e *Engine) Animate(classes string) s.Attr {
	attr, err := e.ParseAnimation(classes)
	if err != nil {
		panic("tailwind: " + err.Error())
	}
	return attr
}

// ParseAnimation is like Animate but returns an error instead of panicking.
// It still creates live animation values, so call it while building the view
// as well.
func (e *Engine) ParseAnimation(classes string) (s.Attr, error) {
	return e.animationAttr(classes)
}

func (e *Engine) result(key string) parseResult {
	if v, ok := e.cache.Load(key); ok {
		return v.(parseResult)
	}
	e.mu.RLock()
	defer e.mu.RUnlock()
	if v, ok := e.cache.Load(key); ok {
		return v.(parseResult)
	}
	r := e.parse(key)
	e.cache.Store(key, r)
	return r
}

func (e *Engine) clearCache() {
	e.cache.Range(func(key, _ any) bool {
		e.cache.Delete(key)
		return true
	})
}
