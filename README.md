# mygo-tailwind

English | [简体中文](./README.zh-CN.md)

Use Tailwind CSS-style utility classes when building native Go UI with MyGo.

It is not a CSS engine. Class names are compiled into native attributes from `github.com/egoist/mygo/style`: no WebView, no CSS parser, with states, transitions, and poses handled by MyGo's native style and animation engine.

```go
import (
    "github.com/egoist/mygo/ui"
    tw "github.com/Lotus0614/mygo-tailwind"
)

ui.Column().
    Style(
        tw.Class("gap-2 p-3 rounded-2xl bg-white border border-pink-100 shadow-sm"),
        tw.Class("transition duration-200 ease-out hover:-translate-y-1 hover:shadow-lg active:scale-95"),
    ).
    OnClick(func() { /* Clickable so the native pressed/active state applies */ }).
    Children(func() {
        ui.Text("Write a cute task card").
            Style(tw.Class("text-sm font-semibold text-ink leading-relaxed"))
    })
```

`tw.Class(...)` returns a single `style.Attr` that can be passed to any `Element.Style(...)` and mixed with native attributes:

```go
ui.Box().Style(
    tw.Class("p-4 rounded-2xl bg-white"),
    tw.Class("hover:bg-pink-50 transition duration-150 ease-out"),
    s.Cursor(s.CursorGrab),
)
```

## Quick Start

Install the module in your app:

```sh
go get github.com/Lotus0614/mygo-tailwind@main
```

To use a local checkout during development, add to your `go.mod`:

```text
require github.com/Lotus0614/mygo-tailwind v0.0.0

replace github.com/Lotus0614/mygo-tailwind => ../mygo-tailwind
```

Or run the examples directly from this repository:

```sh
go run ./examples/board   # static pastel kanban board
go run ./examples/todo    # interactive animated todo app
```

Plugin form:

```go
import (
    "github.com/egoist/mygo"
    tw "github.com/Lotus0614/mygo-tailwind"
)

mygo.Use(tw.Plugin)
```

`tw.Plugin` only lets the package appear in a `mygo.Use` list. `tw.Class` is a plain Go function and works completely fine without registering the plugin.

## API

```go
// Default Engine: default theme, strict mode
func Class(classes ...string) style.Attr
func Attrs(classes ...string) []style.Attr
func Style(el ui.Element, classes ...string) ui.Element
func Group(el ui.Element, classes ...string) ui.Element
func Parse(classes ...string) (style.Attr, error)
func Animate(classes string) style.Attr
func ParseAnimation(classes string) (style.Attr, error)

// Class-string helpers
func Join(classes ...string) string
func If(cond bool, classes string) string
func IfElse(cond bool, whenTrue, whenFalse string) string

// Custom registration
type UtilityHandler func(ctx UtilityContext, args map[string]string) (style.Attr, error)
func (e *Engine) Register(pattern string, fn UtilityHandler) error
func (e *Engine) RegisterClasses(name, classes string) error

// Custom theme / lenient mode
func New(cfg Config) *Engine
type Config struct {
    Theme         Theme
    IgnoreUnknown bool
}

func (e *Engine) Class(classes ...string) style.Attr
func (e *Engine) Attrs(classes ...string) []style.Attr
func (e *Engine) Style(el ui.Element, classes ...string) ui.Element
func (e *Engine) Group(el ui.Element, classes ...string) ui.Element
func (e *Engine) Parse(classes ...string) (style.Attr, error)
func (e *Engine) Animate(classes string) style.Attr
func (e *Engine) ParseAnimation(classes string) (style.Attr, error)
```

- `Class`, `Attrs`, `Style`, and `Group` panic on an invalid class; the message includes the offending token.
- `Parse` returns an error, useful for tests, config validation, or dynamic class names.
- `Animate` applies one named keyframe animation and creates live MyGo animated values; see [Keyframe Animations](#keyframe-animations).
- `Attrs` returns the individual attrs so they can be composed with `s.Of`, `s.When`, `s.Dynamic`, etc.
- `Group` calls native `el.Group()` and applies classes, for descendants using `group-hover:*` / `group-pressed:*`.
- `Join` normalizes whitespace and skips empty strings; `If` and `IfElse` help build static class names conditionally at runtime. Reactive conditions still use `s.When` with `tw.Class`.
- Each full class string is parsed once per Engine; both results and errors are cached.
- With `IgnoreUnknown: true`, completely unknown class names are skipped. Invalid values for known prefixes (such as an unknown color) still report an error.

### Building Class Names at Runtime

```go
rowClass := tw.Join(
    "w-full p-3 rounded-2xl border transition duration-200 ease-out",
    tw.IfElse(done,
        "bg-mint-50 border-mint-200",
        "bg-white border-pink-100",
    ),
)
ui.Row().Style(tw.Class(rowClass))
```

### Conditional Classes

Because `tw.Class` returns a native `style.Attr`, conditional styles use MyGo's existing reactive attributes directly:

```go
active := ui.NewSignal(false)

ui.Box().Style(
    tw.Class("w-full p-3 rounded-2xl bg-white"),
    s.When(active.Get, tw.Class("bg-pink-100 scale-[1.02]")),
)
```

Or spread with `Attrs`:

```go
s.When(active.Get, tw.Attrs("bg-pink-100", "scale-[1.02]")...)
```

## Custom Registration

There are two Engine-scoped registration methods. Configure them before creating views; every successful registration clears the parse cache.

### `RegisterClasses(name, classes string) error`

Registers a named recipe that expands to ordinary class tokens:

```go
eng.RegisterClasses("card-base", "p-4 rounded-2xl bg-white border border-pink-100 shadow-sm")
eng.RegisterClasses("btn-pink", "px-4 py-2 rounded-xl bg-pink-400 text-white font-bold transition duration-200 ease-out hover:bg-pink-500")
```

```go
ui.Column().Style(eng.Class("card-base p-2"))
```

- The name cannot contain whitespace, `:`, `[]` or `{}`.
- Classes are validated at registration time and may reference earlier recipes and registered patterns.
- Recipes expand in place as ordinary tokens, so order and transition options compose with surrounding classes.
- Recipes cannot be wrapped by an outer state variant (`hover:card-base` reports an error); put state variants inside the recipe string.
- Names must not collide with another recipe or a placeholder-free registered utility.

### `Register(pattern string, fn UtilityHandler) error`

Registers a Go handler that returns native `style.Attr`. Placeholders are optional: without `{name}` it is an exact custom token; with placeholders it is a parameterized utility.

```go
// Exact utility (no placeholders); args is an empty map.
eng.Register("card-base", func(ctx tw.UtilityContext, args map[string]string) (style.Attr, error) {
    return s.Of(s.Padding(16), s.Radius(20), s.Background(style.Hex("#FFFFFF"))), nil
})

// Parameterized utility: tint-4-pink-500
eng.Register("tint-{pad}-{color}", func(ctx tw.UtilityContext, args map[string]string) (style.Attr, error) {
    pad, err := ctx.Spacing(args["pad"])
    if err != nil {
        return style.Attr{}, err
    }
    color, ok, err := ctx.Color(args["color"])
    if err != nil {
        return style.Attr{}, err
    }
    if !ok {
        return style.Attr{}, fmt.Errorf("unknown color %q", args["color"])
    }
    return s.Of(s.Padding(pad), s.Background(color)), nil
})
```

`UtilityContext` helpers accept the value explicitly (one handler may have several placeholders):

```go
ctx.Spacing(value)   // "4" → 16, supports [14px]
ctx.Length(value)    // full / auto / 1/2 / [260px] / [50%]
ctx.Color(value)     // pink-500 / pink-500/50 / [#FF00AA]; ok is false when no base color matches
ctx.Number(value)    // 1.5 / [1.5]
ctx.Arbitrary(value) // contents of [...] and whether present
ctx.Class(classes...) (style.Attr, error) // nested classes through the same Engine
```

Pattern matching rules:

- Placeholder syntax is `{name}` in the pattern; class names do not use `[]` for placeholders because `[...]` is reserved for arbitrary values.
- Names start with a letter or `_`, followed by letters, digits or `_`.
- Non-last placeholders match as few characters as possible; the last placeholder takes the remainder, so hyphenated values such as `pink-500`, `pink-500/50` or `[#FF00AA]` belong there.
- Invalid, duplicate or adjacent placeholders, whitespace, `:`, empty patterns, nil handlers and duplicate patterns report an error.
- Custom rules take precedence over built-in utilities, so a registered pattern can override a built-in token. Among matching patterns, the one with more literal characters wins; ties go to the earlier registration.
- A zero `style.Attr` from a handler is treated as a no-op.

Nesting classes inside a handler:

```go
eng.Register("nest-{pad}", func(ctx tw.UtilityContext, args map[string]string) (style.Attr, error) {
    pad, err := ctx.Spacing(args["pad"])
    if err != nil {
        return style.Attr{}, err
    }
    base, err := ctx.Class("card-base", "rounded-2xl")
    if err != nil {
        return style.Attr{}, err
    }
    return s.Of(base, s.Padding(pad)), nil
})
```

- Use `ctx.Class` rather than `tw.Class` or `eng.Class` inside a handler: it uses the same Engine and returns errors instead of panicking or taking locks.
- Transition tokens inside nested classes compile separately and do not merge with transition options outside them.
- A nested bundle containing state layers (`hover:`, `enter:`, `exit:`, ...) should not be wrapped by an outer state variant, since native MyGo state layers cannot nest.
- Nesting has a depth limit of 16; recursive handlers report `class nesting is too deep` instead of looping forever.
- A manually constructed `UtilityContext` without an Engine returns an error from `Class`; value helpers only need `Theme`.

Custom variant registration is intentionally not provided; variant names stay with the built-in set.

## Theme

```go
theme := tw.DefaultTheme().
    WithColors(map[string]style.Color{
        "brand": style.Hex("#FF7FAE"),
        "ink":   style.Hex("#4B3A6B"),
    }).
    WithSpacing(map[string]float32{"4": 18}).
    WithRadius(map[string]float32{"xl": 14}).
    WithFontSizes(map[string]float32{"sm": 15}).
    WithShadows(map[string]style.BoxShadow{
        "md": {Y: 6, Blur: 16, Color: style.RGBA(120, 100, 150, 0.18)},
    })

tw2 := tw.New(tw.Config{Theme: theme})

ui.Box().Style(tw2.Class("bg-brand rounded-xl p-4 shadow-md"))
```

- Every `With*` method clones the theme first; neither the default theme nor the original Theme is mutated.
- `New(Config{})` uses the default theme. In a manually constructed non-zero Theme, nil maps fall back to the corresponding defaults.
- The default palette includes Tailwind-style scales (`slate/gray/pink/rose/purple/violet/blue/sky/cyan/emerald/green/amber/orange/red`, shades 50–900), plus `mint`, `lilac`, and semantic colors `white`, `black`, `transparent`, `ink`, `muted`, `paper`, `cream`, `brand`, `brand-soft`.
- Opacity modifiers: `bg-pink-500/50`, `text-white/75`, `bg-pink-500/[0.35]`.
- Arbitrary colors: `bg-[#FF00AA]`.
- Spacing defaults to `1 = 4 DIP`, so `p-4` is 16 DIP; arbitrary values use `p-[14px]`.
- Radius defaults: `rounded=4`, `rounded-lg=8`, `rounded-xl=12`, `rounded-2xl=16`, `rounded-3xl=24`, `rounded-full=9999`; arbitrary values use `rounded-[18px]`.
- Font sizes default from `text-xs=12` through `text-7xl=72`; arbitrary values use `text-[13px]`.

## Common Classes

### Layout

```text
flex flex-col flex-row flex-wrap flex-1 flex-none grow shrink basis-*
items-start|center|end|stretch|baseline
justify-start|center|end|between|around|evenly
self-start|center|end|stretch|baseline
gap-* gap-x-* gap-y-*
```

### Spacing and Sizing

```text
p-* px-* py-* pt/pr/pb/pl-*
m-* mx-* my-* mt/mr/mb/ml-*  mx-auto my-auto mt-auto ...  -mt-*
w-* h-* size-* min-w-* min-h-* max-w-* max-h-*
w-full h-full w-1/2 w-[260px] basis-[1%]
```

### Position and Stacking

```text
relative absolute sticky static
inset-* inset-x-* inset-y-* top-* right-* bottom-* left-*
z-* overflow-visible|hidden|clip|scroll|auto visible invisible hidden
```

> `hidden` maps to `s.Invisible(true)` (hidden but keeps layout space); MyGo styles have no direct equivalent of CSS `display:none`.

### Colors and Borders

```text
bg-* text-* border-* placeholder-* caret-*
border border-0 border-2 border-4 border-8 border-[3px]
border-solid border-dashed
rounded rounded-none rounded-sm|md|lg|xl|2xl|3xl|full rounded-[18px]
shadow shadow-none shadow-sm|md|lg|xl|2xl
```

### Typography

```text
text-xs ... text-7xl text-[13px] text-left|center|right
font-thin ... font-black font-[600]
italic not-italic underline no-underline line-through truncate
whitespace-nowrap whitespace-normal no-wrap
leading-none|tight|snug|normal|relaxed|loose leading-[1.4]
tracking-tight|normal|wide|... tracking-[0.5px]
```

### Transforms and Effects

```text
translate-x-* translate-y-* -translate-y-1
rotate-* -rotate-6 rotate-[15deg]
scale-* scale-x-* scale-y-* scale-[1.02]
origin-center|top|top-right|bottom-left|...
blur blur-sm|md|lg|xl|2xl|3xl blur-[10px]
cursor-pointer|grab|grabbing|move|text|not-allowed|crosshair|default
opacity-0 ... opacity-100 opacity-[0.35]
```

### State Variants

```text
hover:*  active:*  pressed:*  focus:*  focus-visible:*  focus-within:*
disabled:*  checked:*  invalid:*
group-hover:*  group-active:*  group-pressed:*
enter:*  exit:*
dark:<color utilities>
```

- `active:*` / `pressed:*` map to native `s.Pressed`; the element must be interactive (for example, have `OnClick` or `Focusable`) for the state to trigger.
- `group-hover:*` requires the parent to be marked as a MyGo group. Use `tw.Group(el, classes...)` or call `el.Group()` on the parent.
- `dark:bg-slate-900` must be paired with a light color utility, e.g. `bg-white dark:bg-slate-900`; it compiles to `s.LightDark(light, dark)`. `dark:` supports color utilities only.
- Each class supports at most one state variant; MyGo state layers cannot nest, so `hover:focus:*` reports an error.
- `enter:opacity-0` and `exit:opacity-0` are MyGo-specific extensions that pair with `transition` and `s.Show`/`s.For` for enter and exit animations.

```go
tw.Group(ui.Row(), "p-3 rounded-2xl bg-white").Children(func() {
    ui.Text("Title").Style(tw.Class(
        "text-muted transition duration-200 group-hover:text-pink-500",
    ))
})
```

### Transitions and Animation

```text
transition
transition-colors|opacity|shadow|transform|all
transition-layout                     (Position + Size)
transition-width|height|size|position
duration-* delay-*                    (e.g. duration-200, duration-[250ms], delay-[0.2s])
ease-linear|in|out|in-out
ease-smooth|snappy|bouncy             (spring presets)
spring-smooth|snappy|bouncy           (aliases)
exit-duration-* exit-delay-*          (e.g. exit-duration-120, exit-delay-[30ms])
exit-ease-linear|in|out|in-out
```

`transition*` and `duration`/`ease`/`delay`/`exit-*` must appear in the same `Class(...)` call:

```go
tw.Class("transition duration-200 ease-out exit-duration-120 exit-ease-in hover:bg-pink-100 hover:-translate-y-1")
```

- Default `transition` is `150ms`, `EaseOut`, animating colors, opacity, radius, shadow, and pose.
- Multiple `transition-*` tokens accumulate flags, e.g. `transition-colors transition-width` animates both colors and width.
- `transition-width` and `transition-height` map to native `Transition.Width` / `Height`, which animate one axis without a full size layout pass. `transition-size` maps to `Size`; `transition-position` maps to `Position`; `transition-layout` is `Position + Size`.
- `transition-all` animates colors, opacity, radius, shadow, pose, position, and size; use only when needed.
- `exit-duration-*`, `exit-delay-*`, and `exit-ease-*` override exit timing via native `ExitDuration` / `ExitDelay` / `ExitEase`; `exit-duration-0` leaves immediately.
- Spring presets keep native `ui.Smooth` / `ui.Snappy` / `ui.Bouncy`. If `duration-*` is also given, it sets the spring period. Spring tokens ignore curve tokens like `ease-in/out/linear`.
- These utilities compile to `ui.Animate(&ui.Transition{...})`, so MyGo's Reduce Motion setting automatically applies.

## Keyframe Animations

Named keyframe animations live in `Theme.Animations`, mirroring Tailwind's `--animate-*` theme tokens. Define a custom animation and apply it with `Animate`:

```go
theme := tw.DefaultTheme().WithAnimations(map[string]tw.Animation{
    "wave": {
        Duration: 900 * time.Millisecond,
        Repeat:   ui.RepeatForever,
        Tracks: []tw.Track{{
            Property: tw.PropertyRotate,
            Keyframes: []tw.Keyframe{
                {At: 0, Value: 0},
                {At: 0.25, Value: 12, Ease: ui.EaseOut},
                {At: 0.5, Value: -10, Ease: ui.EaseInOut},
                {At: 1, Value: 0, Ease: ui.EaseInOut},
            },
        }},
    },
})
eng := tw.New(tw.Config{Theme: theme})

ui.Box().Style(
    tw.Class("w-12 h-12 rounded-full bg-pink-300"),
    eng.Animate("animate-wave"),
)
```

The default theme ships these animations:

```text
animate-spin       1s    Rotate 0 -> 360
animate-ping       1s    Scale 1 -> 2 -> 1, Opacity 1 -> 0
animate-pulse      2s    Opacity 1 -> 0.5 -> 1
animate-bounce     1s    Y 0 -> -10 -> 0 -> -5 -> 0 DIP
animate-float      2.6s  Y 0 -> -4 -> 0 -> 4 -> 0 DIP
animate-wiggle     1.2s  Rotate 0 -> 3 -> 0 -> -3 -> 0
animate-heartbeat  1.2s  Scale 1 -> 1.25 -> 1 -> 1.18 -> 1
animate-none       no animation
```

```go
type Animation struct {
    Duration    time.Duration
    Tracks      []Track
    Repeat      int // 0 plays once; ui.RepeatForever loops
    Alternate   bool
    Delay       time.Duration
    RepeatDelay time.Duration
}

type Track struct {
    Property  Property
    Keyframes []Keyframe
}

type Keyframe struct {
    At    float32    // fraction of Duration, 0..1
    Value float32    // DIP for X/Y, multiplier for Scale, degrees for Rotate, 0..1 for Opacity
    Ease  ui.Easing // shapes the segment arriving at this keyframe; nil is linear
}

// Property is PropertyX, PropertyY, PropertyScale, PropertyRotate, or PropertyOpacity.
```

- One `animate-{name}` class per element. `tw.Join("animate-float", tw.If(ok, "animate-wiggle"))` would be two and is rejected; put multiple properties in one `Animation` with multiple tracks instead.
- `Animate("")` and `Animate("animate-none")` return a no-op attr. `Animate("p-4")`, `hover:animate-spin`, and unknown names are errors.
- `animate-*` is not a style utility: `Class`, `Attrs`, `Style`, `Parse`, and `RegisterClasses` recipes reject it with a hint to use `Animate`. The `animate-` prefix is reserved; `Register` patterns may not use it.
- Call `Animate` while building the view, directly as an argument to `Element.Style(...)`, once per animated element. The returned attr owns stateful `*ui.Animated` values: do not cache it, share it between elements, or put it inside `s.When` / `s.Dynamic`. `ParseAnimation` returns an error instead of panicking but still creates live values and must also be called during the view build.
- There are no parameterized animation classes, options, or variants. To tune duration or amplitude, define or replace a named animation in `Theme.Animations` (for example `"spin-slow"` or override `"spin"`). `Theme.WithAnimations` deep-copies definitions.
- Each track becomes one native `ui.Keyframes`. `X/Y/Scale/Rotate` tracks become one `ui.AnimatedPose` applied with `ui.LivePose`; opacity becomes `ui.LiveOpacity`. Style pose and opacity still compose underneath, so static transforms, `Enter`/`Exit`, and `transition-*` can coexist.
- Opacity tracks set `KeyframeOptions.NonMotion`, so they keep fading under Reduce Motion; position, rotation, and scale tracks snap to their last keyframe. End motion tracks at their neutral value (`0`, or `1` for scale) so the reduced-motion state looks normal.
- For play/pause, seeking, timelines, or one-off fully custom motion, use MyGo's native `ui.Keyframes`, `ui.Timeline`, `ui.LivePose`, and `ui.LiveOpacity` directly.

## Not Supported

- Responsive breakpoints: `sm:`, `md:`, `lg:`, `xl:`, `2xl:`
- Nested states: `hover:focus:*`
- Child/sibling selectors: `space-x-*`, `divide-*`, `first:`, `last:`, `odd:`
- Pseudo-elements: `before:`, `after:`, `placeholder:`, `file:`
- Multiple `animate-*` classes on one element; combine properties into one named `Animation`
- Parameterized animation classes like `animate-float-5-2600`, arbitrary CSS animation shorthand `animate-[...]`, and animation pattern registration
- State variants on animations, e.g. `hover:animate-spin`, `motion-reduce:animate-none`
- CSS Grid, gradients, advanced filters, `ring-*`, `outline-*`, `backdrop-*`
- `hover:` and friends only map to states MyGo natively supports; they cannot be triggered arbitrarily on every element as in browser CSS

## Repository Layout

```text
.
├── .gitignore
├── go.mod / go.sum
├── LICENSE
├── README.md              # English README
├── README.zh-CN.md        # Chinese README
├── tailwind.go            # Public API facade (package tailwind)
├── tailwind_test.go       # Public API smoke test
├── docs/
│   └── PLAN.md            # Full design plan and trade-offs (Chinese)
├── internal/core/
│   ├── engine.go          # Config / Engine / default API / cache
│   ├── theme.go           # Theme, default palette, With* methods
│   ├── parse.go           # Variants, grouping, dark pairing, transition assembly
│   ├── utilities.go       # Utility to style.Attr mappings
│   ├── transition.go      # transition/duration/ease/delay/exit-*
│   ├── animation.go       # Named keyframe animations, animate-* application
│   ├── helpers.go         # Join / If / IfElse / Group
│   ├── register.go        # Register / RegisterClasses / UtilityContext / patterns
│   └── *_test.go          # Unit, registration, and Tester rendering tests
└── examples/
    ├── board/             # Static pastel kanban board using this plugin
    └── todo/              # Interactive animated todo app (add/toggle/filter/delete)
```

## Testing

```sh
go test ./...
go build ./...
```

## License

MIT

