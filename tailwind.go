// Package tailwind lets native Go UI built with MyGo use Tailwind CSS-style
// utility classes.
//
// Class names resolve to attributes from github.com/egoist/mygo/style rather
// than to CSS: colors, spacing, typography, layout, transforms, states,
// transitions and exit timing are applied by MyGo's native layout and
// animation engine. There is no WebView or CSS engine.
//
// Keyframe animations are element-level values rather than cached style
// attributes. Define named animations in Theme.Animations and apply one with
// Animate("animate-name"); it creates native ui.Keyframes values for that
// element and returns a style.Attr carrying ui.LivePose / ui.LiveOpacity.
//
// The package-level Class, Attrs, Style, Group and Parse helpers use a shared
// default Engine with the default theme and strict unknown-class handling.
// Create an Engine with New for a custom theme, lenient unknown classes, or
// custom utilities and class recipes registered with Register and
// RegisterClasses.
package tailwind

import (
	"github.com/Lotus0614/mygo-tailwind/internal/core"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Engine resolves Tailwind-style class strings into native MyGo style attrs.
// An Engine is safe for concurrent use; parsed class strings are cached.
type Engine = core.Engine

// Config controls an Engine. A zero Config uses the default theme and strict
// unknown-class handling.
type Config = core.Config

// Theme holds the tokens utilities resolve against.
type Theme = core.Theme

// UtilityContext is handed to a UtilityHandler together with the Engine
// theme. It resolves values and nested classes.
type UtilityContext = core.UtilityContext

// UtilityHandler resolves a custom utility pattern registered with Register.
// args holds the text each named {placeholder} matched.
type UtilityHandler = core.UtilityHandler

// Property is a paint-time channel an animation can drive.
type Property = core.Property

// Animated channels.
const (
	PropertyX       = core.PropertyX
	PropertyY       = core.PropertyY
	PropertyScale   = core.PropertyScale
	PropertyRotate  = core.PropertyRotate
	PropertyOpacity = core.PropertyOpacity
)

// Keyframe is one stop of an animation track. At is a fraction of the
// animation's Duration in 0..1; Ease shapes the segment arriving at this stop.
type Keyframe = core.Keyframe

// Track is one animated Property and its keyframes.
type Track = core.Track

// Animation describes one named animate-* animation. Define or replace named
// animations with Theme.WithAnimations; Animate creates the stateful MyGo
// animated values per element when it is called.
type Animation = core.Animation

// New creates an Engine. A zero Config uses the default theme.
func New(cfg Config) *Engine {
	return core.New(cfg)
}

// DefaultTheme returns a fresh copy of the built-in theme.
func DefaultTheme() Theme {
	return core.DefaultTheme()
}

// Class resolves classes with the default engine and returns one style attr
// bundle suitable for Element.Style(...). It panics on an invalid class.
func Class(classes ...string) s.Attr {
	return core.Class(classes...)
}

// Attrs resolves classes with the default engine and returns the individual
// style attrs, for composing inside s.Of, s.When and friends. It panics on an
// invalid class.
func Attrs(classes ...string) []s.Attr {
	return core.Attrs(classes...)
}

// Style applies classes to el with the default engine and returns el. It
// panics on an invalid class.
func Style(el ui.Element, classes ...string) ui.Element {
	return core.Style(el, classes...)
}

// Group marks el as a MyGo group and applies classes with the default engine.
func Group(el ui.Element, classes ...string) ui.Element {
	return core.Group(el, classes...)
}

// Parse resolves classes with the default engine and reports invalid classes
// as an error instead of panicking.
func Parse(classes ...string) (s.Attr, error) {
	return core.Parse(classes...)
}

// Animate resolves one animate-* class (or animate-none) with the default
// engine and returns a style attr carrying its live animation values. Call it
// while building the view, once per animated element. It panics on an invalid
// class.
func Animate(classes string) s.Attr {
	return core.Animate(classes)
}

// ParseAnimation is like Animate but reports invalid classes as an error
// instead of panicking. It still creates live animation values, so call it
// while building the view as well.
func ParseAnimation(classes string) (s.Attr, error) {
	return core.ParseAnimation(classes)
}

// Join combines class strings into one normalized class list.
func Join(classes ...string) string {
	return core.Join(classes...)
}

// If returns classes when cond is true, otherwise an empty string.
func If(cond bool, classes string) string {
	return core.If(cond, classes)
}

// IfElse returns whenTrue when cond is true, otherwise whenFalse.
func IfElse(cond bool, whenTrue, whenFalse string) string {
	return core.IfElse(cond, whenTrue, whenFalse)
}

// Plugin exposes the package in MyGo's plugin registry. The class helpers work
// without registering the plugin; mygo.Use(tailwind.Plugin) is available for
// apps that want one declared plugin list.
var Plugin = mygo.Plugin{Name: "tailwind"}
