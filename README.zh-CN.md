# mygo-tailwind

[English](./README.md) | 简体中文

在写 MyGo 原生 Go UI 时使用 Tailwind CSS 风格类名。

它不是 CSS 引擎，而是把类名解析成 `github.com/egoist/mygo/style` 的原生属性：零 WebView、零 CSS 解析器，状态、过渡和姿态直接交给 MyGo 的样式与动画内核。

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
    OnClick(func() { /* 让 pressed/active 原生状态生效 */ }).
    Children(func() {
        ui.Text("写一个可爱的任务卡片").
            Style(tw.Class("text-sm font-semibold text-ink leading-relaxed"))
    })
```

`tw.Class(...)` 返回单个 `style.Attr`，可以直接放进任何 `Element.Style(...)`，也可以和原生属性混用：

```go
ui.Box().Style(
    tw.Class("p-4 rounded-2xl bg-white"),
    tw.Class("hover:bg-pink-50 transition duration-150 ease-out"),
    s.Cursor(s.CursorGrab),
)
```

## 快速开始

在应用里安装：

```sh
go get github.com/Lotus0614/mygo-tailwind@main
```

开发时如果想用本地目录，在 `go.mod` 里加：

```text
require github.com/Lotus0614/mygo-tailwind v0.0.0

replace github.com/Lotus0614/mygo-tailwind => ../mygo-tailwind
```

也可以直接在本仓库跑示例：

```sh
go run ./examples/board   # 静态粉彩看板
go run ./examples/todo    # 可交互、带动效的待办应用
```

插件形态：

```go
import (
    "github.com/egoist/mygo"
    tw "github.com/Lotus0614/mygo-tailwind"
)

mygo.Use(tw.Plugin)
```

`tw.Plugin` 只是让类库也能出现在 `mygo.Use` 列表里；实际上 `tw.Class` 是纯 Go 函数，不调用 `mygo.Use` 也完全可用。

## API

```go
// 默认 Engine：默认主题、严格模式
func Class(classes ...string) style.Attr
func Attrs(classes ...string) []style.Attr
func Style(el ui.Element, classes ...string) ui.Element
func Group(el ui.Element, classes ...string) ui.Element
func Parse(classes ...string) (style.Attr, error)
func Animate(classes string) style.Attr
func ParseAnimation(classes string) (style.Attr, error)

// 类名辅助
func Join(classes ...string) string
func If(cond bool, classes string) string
func IfElse(cond bool, whenTrue, whenFalse string) string

// 自定义注册
type UtilityHandler func(ctx UtilityContext, args map[string]string) (style.Attr, error)
func (e *Engine) Register(pattern string, fn UtilityHandler) error
func (e *Engine) RegisterClasses(name, classes string) error

// 自定义主题 / 宽松模式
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

- `Class` / `Attrs` / `Style` / `Group` 遇到非法类名会 panic，消息里带出错的 token。
- `Parse` 返回 error，适合测试、配置校验或动态类名。
- `Animate` 应用一个命名关键帧动画，并为元素创建原生 MyGo 动画值，见[关键帧动画](#关键帧动画)。
- `Attrs` 返回拆开的属性切片，适合交给 `s.Of`、`s.When`、`s.Dynamic` 等组合。
- `Group` 调用原生 `el.Group()` 并应用样式，用于让子元素的 `group-hover:*` / `group-pressed:*` 生效。
- `Join` 归一化空白并跳过空字符串；`If` / `IfElse` 方便在运行时拼静态类名。响应式条件仍用 `s.When` + `tw.Class`。
- 同一个完整类名字符串在 Engine 内只会解析一次，结果和错误都会缓存。
- `IgnoreUnknown: true` 时忽略完全不认识的类名；已知前缀的值错误（比如不存在的颜色）仍会报错。

### 运行时拼接类名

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

### 条件类名

因为返回的就是原生 `style.Attr`，所以条件样式直接用 MyGo 已有的响应式属性：

```go
active := ui.NewSignal(false)

ui.Box().Style(
    tw.Class("w-full p-3 rounded-2xl bg-white"),
    s.When(active.Get, tw.Class("bg-pink-100 scale-[1.02]")),
)
```

或者使用 `Attrs` 展开：

```go
s.When(active.Get, tw.Attrs("bg-pink-100", "scale-[1.02]")...)
```

## 自定义注册

提供两个 Engine 级别的注册方法，建议在创建视图前配置；每次成功注册都会清空解析缓存。

### `RegisterClasses(name, classes string) error`

注册类名配方，把一组普通类名展开成别名：

```go
eng.RegisterClasses("card-base", "p-4 rounded-2xl bg-white border border-pink-100 shadow-sm")
eng.RegisterClasses("btn-pink", "px-4 py-2 rounded-xl bg-pink-400 text-white font-bold transition duration-200 ease-out hover:bg-pink-500")
```

```go
ui.Column().Style(eng.Class("card-base p-2"))
```

- 名称不能含空白、`:`、`[]`、`{}`。
- 注册时立即校验；可引用之前注册的配方和模式 token。
- 原地展开为普通 token，因此覆盖顺序和过渡参数能和外部类名合并。
- 不能在配方外加状态变体（`hover:card-base` 会报错），状态写在配方字符串里。
- 名称不能和已有配方或无占位符自定义 utility 重名。

### `Register(pattern string, fn UtilityHandler) error`

注册返回原生 `style.Attr` 的 Go 函数。占位符可选：没有 `{name}` 时是精确 token；有占位符时是参数化语法。

```go
// 精确 utility（无占位符）；args 是空 map。
eng.Register("card-base", func(ctx tw.UtilityContext, args map[string]string) (style.Attr, error) {
    return s.Of(s.Padding(16), s.Radius(20), s.Background(style.Hex("#FFFFFF"))), nil
})

// 参数化 utility：tint-4-pink-500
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

`UtilityContext` 辅助方法显式接收值（一个 handler 可以有多个占位符）：

```go
ctx.Spacing(value)   // "4" → 16，支持 [14px]
ctx.Length(value)    // full / auto / 1/2 / [260px] / [50%]
ctx.Color(value)     // pink-500 / pink-500/50 / [#FF00AA]；未命中时 ok=false
ctx.Number(value)    // 1.5 / [1.5]
ctx.Arbitrary(value) // 返回 [...] 内容以及是否存在
ctx.Class(classes...) (style.Attr, error) // 用同一 Engine 嵌套解析类名
```

模式匹配规则：

- 模式里用 `{name}` 占位；类名里不要把 `[]` 当占位符，`[...]` 保留给任意值语法。
- 占位符名以字母或 `_` 开头，后面可跟字母、数字或 `_`。
- 除最后一个外，占位符尽量少匹配；最后一个占位符吃掉剩余部分，所以 `pink-500`、`pink-500/50`、`[#FF00AA]` 这类带连字符的值放最后。
- 非法、重复、相邻占位符，空白、冒号、空模式、nil handler、重复模式都会在注册时返回 error。
- 自定义规则优先于内置 utility，因此可以覆盖内置 token。多个 pattern 匹配时，字面量字符更多者优先；相同则按注册先后。
- handler 返回零值 `style.Attr{}` 被视为无操作。

在 handler 里嵌套类名：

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

- handler 内用 `ctx.Class`，不要用 `tw.Class` 或 `eng.Class`：它使用同一 Engine，并以 error 返回而不是 panic 或递归取锁。
- 嵌套类里的 `transition` 单独编译，不会和外层过渡参数合并。
- 嵌套 bundle 如果包含 `hover:`、`enter:`、`exit:` 等状态层，不要再把这个 token 放到外层状态变体下（MyGo 原生状态层不能嵌套）。
- 嵌套深度上限 16，递归 handler 会得到 `class nesting is too deep` 错误，不会死循环。
- 手动构造且没有绑定 Engine 的 `UtilityContext`，`Class` 返回 error；值解析辅助只依赖 `Theme`。

不提供自定义变体注册；变体保持内置集合。

## 主题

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

- 所有 `With*` 都先克隆主题，不修改默认主题或原 Theme。
- `New(Config{})` 使用默认主题；手动构造的非空 Theme 中，为 nil 的 map 会回落到默认值。
- 默认色彩包含 Tailwind 风格色阶（`slate/gray/pink/rose/purple/violet/blue/sky/cyan/emerald/green/amber/orange/red`，50–900）以及 `mint`、`lilac` 和语义色 `white`、`black`、`transparent`、`ink`、`muted`、`paper`、`cream`、`brand`、`brand-soft`。
- 颜色支持透明度写法：`bg-pink-500/50`、`text-white/75`、`bg-pink-500/[0.35]`。
- 任意颜色：`bg-[#FF00AA]`。
- 间距尺默认 `1 = 4 DIP`，例如 `p-4` 是 16 DIP；任意值写作 `p-[14px]`。
- 圆角默认 `rounded=4`、`rounded-lg=8`、`rounded-xl=12`、`rounded-2xl=16`、`rounded-3xl=24`、`rounded-full=9999`；可写 `rounded-[18px]`。
- 字体默认 `text-xs=12` 到 `text-7xl=72`；可写 `text-[13px]`。

## 常用类

### 布局

```text
flex flex-col flex-row flex-wrap flex-1 flex-none grow shrink basis-*
items-start|center|end|stretch|baseline
justify-start|center|end|between|around|evenly
self-start|center|end|stretch|baseline
gap-* gap-x-* gap-y-*
```

### 间距与尺寸

```text
p-* px-* py-* pt/pr/pb/pl-*
m-* mx-* my-* mt/mr/mb/ml-*  mx-auto my-auto mt-auto ...  -mt-*
w-* h-* size-* min-w-* min-h-* max-w-* max-h-*
w-full h-full w-1/2 w-[260px] basis-[1%]
```

### 位置与层级

```text
relative absolute sticky static
inset-* inset-x-* inset-y-* top-* right-* bottom-* left-*
z-* overflow-visible|hidden|clip|scroll|auto visible invisible hidden
```

> `hidden` 映射为 `s.Invisible(true)`（隐藏但保留布局空间）；MyGo 样式没有直接等价于 CSS `display:none` 的属性。

### 颜色与边框

```text
bg-* text-* border-* placeholder-* caret-*
border border-0 border-2 border-4 border-8 border-[3px]
border-solid border-dashed
rounded rounded-none rounded-sm|md|lg|xl|2xl|3xl|full rounded-[18px]
shadow shadow-none shadow-sm|md|lg|xl|2xl
```

### 文字

```text
text-xs ... text-7xl text-[13px] text-left|center|right
font-thin ... font-black font-[600]
italic not-italic underline no-underline line-through truncate
whitespace-nowrap whitespace-normal no-wrap
leading-none|tight|snug|normal|relaxed|loose leading-[1.4]
tracking-tight|normal|wide|... tracking-[0.5px]
```

### 变换与效果

```text
translate-x-* translate-y-* -translate-y-1
rotate-* -rotate-6 rotate-[15deg]
scale-* scale-x-* scale-y-* scale-[1.02]
origin-center|top|top-right|bottom-left|...
blur blur-sm|md|lg|xl|2xl|3xl blur-[10px]
cursor-pointer|grab|grabbing|move|text|not-allowed|crosshair|default
opacity-0 ... opacity-100 opacity-[0.35]
```

### 状态变体

```text
hover:*  active:*  pressed:*  focus:*  focus-visible:*  focus-within:*
disabled:*  checked:*  invalid:*
group-hover:*  group-active:*  group-pressed:*
enter:*  exit:*
dark:<颜色类>
```

- `active:` / `pressed:` 映射到原生 `s.Pressed`，需要元素可交互（如挂了 `OnClick` 或 `Focusable`）才会触发。
- `group-hover:*` 需要父元素设置了 MyGo 的 group 标记，可用 `tw.Group(el, classes...)` 或直接调用 `el.Group()`。
- `dark:bg-slate-900` 需要与浅色对应类成对出现，例如 `bg-white dark:bg-slate-900`；解析成 `s.LightDark(light, dark)`。`dark:` 只支持颜色类。
- 每个类最多一个状态变体；MyGo 原生状态层不能嵌套，所以 `hover:focus:*` 会报错。
- `enter:opacity-0`、`exit:opacity-0` 是 MyGo 语义扩展，配合 `transition` 及 `s.Show`/`s.For` 做入场离场动画。

```go
tw.Group(ui.Row(), "p-3 rounded-2xl bg-white").Children(func() {
    ui.Text("标题").Style(tw.Class(
        "text-muted transition duration-200 group-hover:text-pink-500",
    ))
})
```

### 过渡与动画

```text
transition
transition-colors|opacity|shadow|transform|all
transition-layout                     (Position + Size)
transition-width|height|size|position
duration-* delay-*                    (例如 duration-200、duration-[250ms]、delay-[0.2s])
ease-linear|in|out|in-out
ease-smooth|snappy|bouncy             (弹簧预设)
spring-smooth|snappy|bouncy           (同义写法)
exit-duration-* exit-delay-*          (例如 exit-duration-120、exit-delay-[30ms])
exit-ease-linear|in|out|in-out
```

`transition*` 和 `duration`/`ease`/`delay`/`exit-*` 需要写在同一次 `Class(...)` 调用里：

```go
tw.Class("transition duration-200 ease-out exit-duration-120 exit-ease-in hover:bg-pink-100 hover:-translate-y-1")
```

- 默认 `transition` 为 `150ms`、`EaseOut`，动画颜色、透明度、圆角、阴影和姿态。
- 多个 `transition-*` 会累加属性，例如 `transition-colors transition-width` 同时动画颜色和宽度。
- `transition-width`、`transition-height` 映射到原生 `Transition.Width` / `Height`，只动画单轴，不触发整次尺寸布局；`transition-size` 对应 `Size`，`transition-position` 对应 `Position`，`transition-layout` 是 `Position + Size`。
- `transition-all` 动画颜色、透明度、圆角、阴影、姿态、位置和尺寸，开销更大，只在需要时使用。
- `exit-duration-*`、`exit-delay-*`、`exit-ease-*` 通过原生 `ExitDuration` / `ExitDelay` / `ExitEase` 单独控制离场；`exit-duration-0` 立即离场。
- 弹簧预设保持原生 `ui.Smooth` / `ui.Snappy` / `ui.Bouncy`；同时给 `duration-*` 时，用它设置弹簧周期。弹簧类忽略 `ease-in/out/linear` 等曲线。
- 这些类最终都变成 `ui.Animate(&ui.Transition{...})`，是否播放由 MyGo 的“减少动效”设置自动处理。

## 关键帧动画

命名关键帧动画放在 `Theme.Animations` 里，对应 Tailwind 的 `--animate-*` 主题变量。定义自定义动画后用 `Animate` 应用：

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

默认主题自带这些动画：

```text
animate-spin       1s    Rotate 0 -> 360
animate-ping       1s    Scale 1 -> 2 -> 1，Opacity 1 -> 0
animate-pulse      2s    Opacity 1 -> 0.5 -> 1
animate-bounce     1s    Y 0 -> -10 -> 0 -> -5 -> 0 DIP
animate-float      2.6s  Y 0 -> -4 -> 0 -> 4 -> 0 DIP
animate-wiggle     1.2s  Rotate 0 -> 3 -> 0 -> -3 -> 0
animate-heartbeat  1.2s  Scale 1 -> 1.25 -> 1 -> 1.18 -> 1
animate-none       无动画
```

```go
type Animation struct {
    Duration    time.Duration
    Tracks      []Track
    Repeat      int // 0 播放一次；ui.RepeatForever 循环
    Alternate   bool
    Delay       time.Duration
    RepeatDelay time.Duration
}

type Track struct {
    Property  Property
    Keyframes []Keyframe
}

type Keyframe struct {
    At    float32    // 占 Duration 的比例，0..1
    Value float32    // X/Y 为 DIP，Scale 为倍率，Rotate 为角度，Opacity 为 0..1
    Ease  ui.Easing // 到达这一帧这一段的曲线；nil 为线性
}

// Property 可取 PropertyX、PropertyY、PropertyScale、PropertyRotate、PropertyOpacity。
```

- 一个元素只能有一个 `animate-{name}` 类。`tw.Join("animate-float", tw.If(ok, "animate-wiggle"))` 会产生两个并被拒绝；多个属性请写进同一个 `Animation` 的多条 track。
- `Animate("")` 和 `Animate("animate-none")` 返回空属性；`Animate("p-4")`、`hover:animate-spin`、未知动画名都会报错。
- `animate-*` 不是普通样式工具类：`Class`、`Attrs`、`Style`、`Parse` 和 `RegisterClasses` 配方都会拒绝，并提示改用 `Animate`。`animate-` 前缀保留，`Register` 模式不能使用它。
- `Animate` 必须在构建视图时直接写进 `Element.Style(...)`，每个带动画的元素调用一次。返回的属性包含有状态的 `*ui.Animated` 值：不要缓存、不要跨元素共享，也不要放进 `s.When` / `s.Dynamic`。`ParseAnimation` 只是把 panic 换成 error，同样会创建动画值，也必须在视图构建期间调用。
- 不支持参数化动画类、选项对象或状态变体。要调整周期或振幅，就在 `Theme.Animations` 里定义或覆盖一个有名字的动画（例如 `"spin-slow"`，或覆盖 `"spin"`）。`Theme.WithAnimations` 会深拷贝定义。
- 每条 track 生成一个原生 `ui.Keyframes`；`X/Y/Scale/Rotate` 合并进一个 `ui.AnimatedPose` 交给 `ui.LivePose`，透明度交给 `ui.LiveOpacity`。它们叠在样式自身的姿态和透明度之上，因此可和静态变换、`Enter`/`Exit`、`transition-*` 共存。
- 透明度 track 会设置 `KeyframeOptions.NonMotion`，减少动效时继续淡入淡出；位置、旋转、缩放 track 会停在最后一帧。运动类 track 的最后一帧应回到中性值（位置/旋转为 `0`，缩放为 `1`），这样减少动效时停在正常外观。
- 需要播放/暂停、拖动进度、时间线或一次性完全自定义动效时，直接使用 MyGo 原生的 `ui.Keyframes`、`ui.Timeline`、`ui.LivePose`、`ui.LiveOpacity`。

## 暂不支持

- 响应式断点：`sm:`、`md:`、`lg:`、`xl:`、`2xl:`
- 嵌套状态：`hover:focus:*`
- 子元素/兄弟选择器：`space-x-*`、`divide-*`、`first:`、`last:`、`odd:`
- 伪元素：`before:`、`after:`、`placeholder:`、`file:`
- 同一个元素写多个 `animate-*` 类；多属性动效请合并进一个命名 `Animation`
- 参数化动画类（如 `animate-float-5-2600`）、任意 CSS animation shorthand（`animate-[...]`）以及动画模式注册
- 动画上的状态变体，例如 `hover:animate-spin`、`motion-reduce:animate-none`
- CSS Grid、渐变、滤镜高级类、`ring-*`、`outline-*`、`backdrop-*`
- 伪类 `hover:` 等只映射原生支持的状态，不能像浏览器 CSS 一样对所有元素任意触发

## 目录

```text
.
├── .gitignore
├── go.mod / go.sum
├── LICENSE
├── README.md              # 英文 README
├── README.zh-CN.md        # 中文 README
├── tailwind.go            # 公开 API 入口（package tailwind）
├── tailwind_test.go       # 公开 API 冒烟测试
├── docs/
│   └── PLAN.md            # 完整设计计划和取舍
├── internal/core/
│   ├── engine.go          # Config / Engine / 默认 API / 缓存
│   ├── theme.go           # Theme、默认色板、With* 方法
│   ├── parse.go           # 变体解析、分组、dark 配对、过渡组装
│   ├── utilities.go       # 各 utility 到 style.Attr 的映射
│   ├── transition.go      # transition/duration/ease/delay/exit-*
│   ├── animation.go       # 命名关键帧动画与 animate-* 应用
│   ├── helpers.go         # Join / If / IfElse / Group
│   ├── register.go        # Register / RegisterClasses / UtilityContext / pattern
│   └── *_test.go          # 单元、注册和 Tester 渲染测试
└── examples/
    ├── board/             # 静态粉彩看板示例
    └── todo/              # 可交互、带动效的待办应用（添加/勾选/筛选/删除）
```

## 测试

```sh
go test ./...
go build ./...
```

## 许可证

MIT

