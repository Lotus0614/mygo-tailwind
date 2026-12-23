// Package tailwind lets native Go UI built with MyGo use Tailwind CSS-style
// utility classes.
//
// Class names resolve to attributes from github.com/egoist/mygo/style rather
// than to CSS: colors, spacing, typography, layout, transforms, states,
// transitions and exit timing are applied by MyGo's native layout and
// animation engine. There is no WebView or CSS engine.
//
// The package-level Class, Attrs, Style, Group and Parse helpers use a shared
// default Engine with the default theme and strict unknown-class handling.
// Create an Engine with New for a custom theme, lenient unknown classes, or
// custom utilities and class recipes registered with Register and
// RegisterClasses.
package tailwind
