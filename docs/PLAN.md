# mygo-tailwind 设计计划

用 Go 写 MyGo 原生 UI 时，直接以 Tailwind 风格类名书写样式：

```go
ui.Column().
    Style(
        tw.Class("gap-3 p-4 rounded-3xl bg-white border border-pink-100 shadow-md"),
        tw.Class("transition duration-200 ease-out hover:-translate-y-1 active:scale-95"),
    )
```

`tw.Class` 返回 `style.Attr`，可以像 `s.Padding(16)` 一样直接传给 `Element.Style(...)`，也能和原生 `s.When`、`s.Of` 等组合。

## 目标

- 零 CSS 引擎、零 WebView：类名解析成 `github.com/egoist/mygo/style` 的原生属性。
- 编译式手感：`tw.Class` 的解析结果按完整类名字符串缓存，静态类名实际只解析一次。
- 复用原生状态：`hover:`、`active:`、`focus:`、`disabled:` 等直接变成 `s.Hover`、`s.Pressed` 等样式层。
- 复用原生动画：`transition`、`duration-*`、`ease-*` 直接生成 `ui.Animate(&ui.Transition{...})`，由 MyGo 秒表和 GPU 动画轨道驱动。
- 主题可配置：颜色、间距、圆角、字号、阴影都可以覆盖，默认提供 Tailwind 风格色板和 MyGo 的柔和配色。
- 插件化：暴露 `tailwind.Plugin` 兼容 `mygo.Use`；但核心 API 是纯函数库，不调用 `mygo.Use` 也能直接使用。

## 包与模块

```text
mygo-tailwind/
├── go.mod / go.sum
├── .gitignore
├── README.md / README.zh-CN.md
├── LICENSE
├── tailwind.go            // 公开 API 门面与 Plugin 变量
├── tailwind_test.go       // 公开 API 冒烟测试
├── docs/
│   └── PLAN.md            // 设计计划
├── internal/core/
│   ├── theme.go           // Theme、DefaultTheme、With* 方法
│   ├── engine.go          // Config、Engine、Class/Attrs/Style/Parse、缓存
│   ├── parse.go           // token、变体、分组、dark 配色、样式层组装
│   ├── utilities.go       // 单个 utility → style.Attr 的映射
│   ├── transition.go      // transition/duration/ease/delay/exit-* → ui.Animate
│   ├── animation.go       // 命名关键帧动画、内置预设、animate-* 应用
│   ├── helpers.go         // Join / If / IfElse / Group
│   ├── register.go        // Register / RegisterClasses / UtilityContext / pattern
│   ├── tailwind_test.go   // 单元测试
│   ├── register_test.go   // 自定义注册测试
│   ├── animation_test.go  // 关键帧动画定义、解析与 Tester 动效测试
│   └── render_test.go     // Tester 渲染与状态/过渡测试
└── examples/
    ├── board/             // 静态粉彩看板
    └── todo/              // 可交互、带动效的待办应用
```

模块路径：`github.com/Lotus0614/mygo-tailwind`，包名 `tailwind`，推荐导入别名：

```go
import tw "github.com/Lotus0614/mygo-tailwind"
```

## API

```go
type Config struct {
    Theme         Theme
    IgnoreUnknown bool // false 时未知类名会报错
}

type Engine struct{ /* ... */ }

func New(cfg Config) *Engine
func (e *Engine) Parse(classes ...string) (style.Attr, error)
func (e *Engine) Class(classes ...string) style.Attr
func (e *Engine) Attrs(classes ...string) []style.Attr
func (e *Engine) Style(el ui.Element, classes ...string) ui.Element
func (e *Engine) Group(el ui.Element, classes ...string) ui.Element

// 关键帧动画：必须在构建视图时调用
func Animate(classes string) style.Attr
func ParseAnimation(classes string) (style.Attr, error)
func (e *Engine) Animate(classes string) style.Attr
func (e *Engine) ParseAnimation(classes string) (style.Attr, error)

// 默认 Engine（默认主题、严格模式）
func Class(classes ...string) style.Attr
func Attrs(classes ...string) []style.Attr
func Style(el ui.Element, classes ...string) ui.Element
func Group(el ui.Element, classes ...string) ui.Element
func Parse(classes ...string) (style.Attr, error)

// 类名辅助
func Join(classes ...string) string
func If(cond bool, classes string) string
func IfElse(cond bool, whenTrue, whenFalse string) string

// 自定义注册
type UtilityHandler func(ctx UtilityContext, args map[string]string) (style.Attr, error)
func (e *Engine) Register(pattern string, fn UtilityHandler) error
func (e *Engine) RegisterClasses(name, classes string) error

// 插件形态
var Plugin = mygo.Plugin{Name: "tailwind"}
```

- `Class` 出错时 panic，消息包含出错的类名；`Parse` 返回 error 供测试/校验使用。
- `Attrs` 返回拆开的属性切片，便于展开进 `s.Of(...)` 或 `s.When(cond, tw.Attrs(...)...)`。
- `Style(el, ...)` 等价于 `el.Style(e.Class(...))`。
- `Group(el, ...)` 调用原生 `el.Group()` 并应用样式，用于让子元素的 `group-hover:*` / `group-pressed:*` 生效。
- `Animate` 只接受一个 `animate-{name}` 或 `animate-none`；它在视图构建时为该元素创建原生 `ui.Keyframes` 值并返回携带 `ui.LivePose` / `ui.LiveOpacity` 的 `style.Attr`。不能把它放进 `Class` / `Parse` / 配方，也不能缓存返回的属性或跨元素共享；`ParseAnimation` 只把 panic 改成 error，同样必须在视图构建时调用。
- `Join` 归一化空白并跳过空字符串；`If` / `IfElse` 方便在运行时拼静态类名。响应式条件仍用 `s.When` + `tw.Class(...)`。

## 主题

```go
type Theme struct {
    Colors     map[string]style.Color      // "pink-500"、"brand"、"ink"
    Spacing    map[string]float32          // "4" → 16 DIP
    Radius     map[string]float32          // "xl" → 12 DIP
    FontSize   map[string]float32          // "sm" → 14 DIP
    Shadows    map[string]style.BoxShadow  // "" → shadow、"lg" → shadow-lg
    Animations map[string]Animation        // "spin" → animate-spin
}

func DefaultTheme() Theme
func (t Theme) Clone() Theme
func (t Theme) WithColors(overrides map[string]style.Color) Theme
func (t Theme) WithSpacing(overrides map[string]float32) Theme
func (t Theme) WithRadius(overrides map[string]float32) Theme
func (t Theme) WithFontSizes(overrides map[string]float32) Theme
func (t Theme) WithShadows(overrides map[string]style.BoxShadow) Theme
func (t Theme) WithAnimations(overrides map[string]Animation) Theme
```

所有 `With*` 都先克隆，不修改默认主题或原 Theme。`New(Config{})` 和 `Theme{}` 都回落默认主题；非零 Theme 中为 nil 的字段也回落到默认值。`WithAnimations` 深拷贝动画轨道，`"none"` 保留给 `animate-none`。

默认色板包含 Tailwind 常见色阶（slate/gray/pink/rose/purple/violet/blue/sky/cyan/emerald/green/amber/orange/red）以及 MyGo 柔和配色（mint/lilac）和语义色 `white`、`black`、`transparent`、`ink`、`muted`、`paper`、`cream`、`brand`。颜色支持 `/50`、`/[0.35]` 透明度修饰符，也支持 `bg-[#FF7FAE]`、`text-[#4B3A6B]`。

## 自定义注册

两个入口，按返回形式区分：

```go
// 类名配方：静态类名组合，立即校验并原地展开
func (e *Engine) RegisterClasses(name, classes string) error

// 用法规则：Go 函数返回原生 style.Attr，占位符可选
func (e *Engine) Register(pattern string, fn UtilityHandler) error
```

### RegisterClasses：类名配方

```go
e.RegisterClasses("card-base", "p-4 rounded-2xl bg-white border border-pink-100 shadow-sm")
e.RegisterClasses("btn-pink", "px-4 py-2 rounded-xl bg-pink-400 text-white font-bold transition duration-200 ease-out hover:bg-pink-500")
```

- 名称不能含空白、`:`、`[]`、`{}`
- 类名立即按当前规则校验；可引用之前注册的配或模式 token
- 展开成普通 token，保留顺序，过渡参数可与外部类名合并
- 不能在外部加状态变体（`hover:btn-pink` 报错），状态写在配方字符串里
- 不能与另一配方或无占位符 utility 重名

### Register：返回 style.Attr 的自定义语法

```go
e.Register("card-base", func(ctx tw.UtilityContext, args map[string]string) (style.Attr, error) {
    return s.Of(s.Padding(16), s.Radius(20), s.Background(style.Hex("#FFFFFF"))), nil
})

e.Register("tint-{pad}-{color}", func(ctx tw.UtilityContext, args map[string]string) (style.Attr, error) {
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
    base, err := ctx.Class("rounded-2xl bg-white")
    if err != nil {
        return style.Attr{}, err
    }
    return s.Of(base, s.Padding(pad), s.Background(color)), nil
})
```

- pattern 中 `{name}` 可选；没有占位符就是精确 token（args 为空 map）
- 最后一个占位符贪婪匹配剩余部分（可含 `-`、`/`、`[#hex]`），其余非贪婪
- 占位符名：字母或下划线开头，后可跟字母/数字/下划线
- 非法/重复/相邻占位符、空白、冒号、空 pattern、nil handler、重复 pattern 都返回 error
- 自定义规则优先于内置 utility；多个匹配 pattern 时字面量更多者优先，再按注册顺序
- 每次成功注册清空解析缓存；注册方法并发安全，推荐在创建视图前配置

`UtilityContext` 辅助方法（显式传值，支持多个占位符）：

```go
ctx.Spacing(value)   // 4 / [14px] → DIPs
ctx.Length(value)    // full / auto / 1/2 / [260px] / [50%]
ctx.Color(value)     // pink-500 / pink-500/50 / [#FF00AA]；ok=false 表示未命中
ctx.Number(value)    // 1.5 / [1.5]
ctx.Arbitrary(value) // 返回 [...] 内容
ctx.Class(classes...) (style.Attr, error) // 用同一 Engine 嵌套解析类名
```

`ctx.Class` 说明：

- 错误作为 error 返回而不 panic；不要用 `tw.Class` / `eng.Class` 嵌套（会取锁/panic）
- 嵌套类包含 `hover:`、`enter:`、`exit:` 等状态层时，不要再把这个 pattern 放在外层状态变体中（原生状态层不能嵌套）
- 嵌套类中的 `transition` 配置单独编译，不与外层 transition 选项合并
- 嵌套深度上限 16，递归调用报 `class nesting is too deep` 而不是死循环
- 手动构造的 `UtilityContext` 若没有绑定 Engine，`Class` 返回 error；值解析辅助只依赖 `Theme`

Variant 注册不提供；变体保持内置集合（`hover:`、`active:`、`focus:`、`dark:` 等）。

## 支持的类

### 布局与尺寸

- `flex`（无操作标记）、`flex-row`、`flex-col`、`flex-row-reverse`、`flex-col-reverse`
- `flex-wrap`、`flex-nowrap`、`flex-wrap-reverse`
- `flex-1`、`flex-auto`、`flex-initial`、`flex-none`、`grow`、`grow-0`、`shrink`、`shrink-0`、`basis-*`
  - 原生 `Grow` 没有显式 `Basis` 时从 none（0）开始，因此 `flex-1` 等价于 `flex: 1 1 0%`；`basis-0` 映射到可解析为零长度的 `s.Px(0)`，也工作正常
- `items-start|center|end|stretch|baseline`
- `justify-start|center|end|between|around|evenly`
- `self-start|center|end|stretch|baseline`
- `gap-*`、`gap-x-*`、`gap-y-*`
- `p-*`、`px-*`、`py-*`、`pt/pb/pl/pr-*`
- `m-*`、`mx-*`、`my-*`、`mt/mb/ml/mr-*`、`m-auto` 等、负 margin `-mt-*`
- `w-*`、`h-*`、`size-*`、`min-w-*`、`min-h-*`、`max-w-*`、`max-h-*`，支持 `full`、`auto`、`screen`、`min/max/fit-content`、分数（`w-1/2`）、任意值 `w-[260px]`
- `relative`、`absolute`、`sticky`、`static`
- `inset-*`、`inset-x-*`、`inset-y-*`、`top/right/bottom/left-*`、负值、百分比任意值 `top-[10%]`
- `z-*`、`overflow-visible|hidden|clip|scroll|auto`
- `visible`、`invisible`、`hidden`（`hidden` 映射为不可见，保留布局空间）
- `cursor-*`、`opacity-*`

### 颜色、文字、边框

- `bg-*`、`text-*`（颜色/字号/对齐）、`border-*`（颜色/宽度/线型）、`placeholder-*`、`caret-*`
- `text-xs` 到 `text-7xl`，以及任意字号 `text-[13px]`
- `text-left`、`text-center`、`text-right`
- `font-thin` 到 `font-black`、`italic`、`not-italic`
- `underline`、`no-underline`、`line-through`、`truncate`、`whitespace-nowrap`、`whitespace-normal`
- `leading-none|tight|snug|normal|relaxed|loose`、任意值 `leading-[1.4]`
- `tracking-tighter|tight|normal|wide|wider|widest`
- `border`、`border-0`、`border-2`、`border-4`、`border-8`、`border-[3px]`、`border-solid`、`border-dashed`
- `rounded`、`rounded-none|sm|md|lg|xl|2xl|3xl|full`、`rounded-[18px]`
- `shadow`、`shadow-none|sm|md|lg|xl|2xl`

### 变换

- `translate-x-*`、`translate-y-*`（支持负值和任意值）
- `rotate-*`（支持负值、常见角度、任意值 `rotate-[15deg]`）
- `scale-*`、`scale-x-*`、`scale-y-*`
- `origin-center|top|top-right|...`、`blur-*`

### 过渡动画

- `transition`：颜色、透明度、圆角、阴影、姿态
- `transition-colors|opacity|shadow|transform|all`、`transition-layout`（Position + Size）
- 更细的原生开关：`transition-width`、`transition-height`、`transition-size`、`transition-position`
- 多个 `transition-*` 会累加属性，例如 `transition-colors transition-width` 同时动画颜色和宽度
- `duration-*`、`delay-*`（毫秒或 `[0.25s]`、`[250ms]`）
- `ease-linear|in|out|in-out`
- 弹簧预设：`ease-smooth|snappy|bouncy`（别名 `spring-smooth|snappy|bouncy`），可与 `duration-*` 组合设置弹簧周期
- 离场单独计时：`exit-duration-*`、`exit-delay-*`、`exit-ease-linear|in|out|in-out`，对应原生 `Transition.ExitDuration / ExitDelay / ExitEase`；`exit-duration-0` 立即离场
- 默认 `transition` 为 150ms `ease-out`

过渡类需要和 `transition*` 写在同一次 `Class(...)` 调用里，例如：
`tw.Class("transition duration-200 ease-out exit-duration-120 exit-ease-in hover:bg-pink-100")`。

### 关键帧动画

命名动画定义在 `Theme.Animations`，类名是 `animate-{name}`；默认主题提供 `spin`、`ping`、`pulse`、`bounce`、`float`、`wiggle`、`heartbeat`，另有保留类 `animate-none`。自定义动画用 `Theme.WithAnimations` 添加或覆盖，模型与 Tailwind 的 `--animate-*` + `@keyframes` 对应：

```go
type Animation struct {
    Duration    time.Duration
    Tracks      []Track
    Repeat      int // 0 = 一次；ui.RepeatForever = 循环
    Alternate   bool
    Delay       time.Duration
    RepeatDelay time.Duration
}

type Track struct {
    Property  Property // X / Y / Scale / Rotate / Opacity
    Keyframes []Keyframe
}

type Keyframe struct {
    At    float32    // 0..1，占一个周期
    Value float32
    Ease  ui.Easing // 到达此帧这一段的曲线，nil = 线性
}
```

- 每个元素最多一个 `animate-*` 类；多属性动效写进同一个 `Animation` 的多条 track，不做多个动画的通道合并。
- 不支持可调参数类名、`WithPeriod` 之类的选项、`animate-[...]` 或动画模式注册；要调整周期/振幅，就在 Theme 中定义新名字或覆盖已有名字。
- `animate-*` 不能出现在 `Class` / `Attrs` / `Style` / `Parse` / `RegisterClasses` 配方中；`animate-` 前缀保留，`Register` 模式不能使用。
- `Animate` 必须在构建视图时、作为 `Element.Style(...)` 的直接参数、每个元素调用一次；返回的属性包含有状态动画值，不能缓存或共享。`ParseAnimation` 只是改为返回 error，也必须在视图构建期间调用。
- 每条 track 生成一个 `ui.Keyframes`；姿态通道合并成一个 `ui.AnimatedPose` 交给 `ui.LivePose`，透明度交给 `ui.LiveOpacity`，叠加在样式自身姿态/透明度之上。
- 透明度 track 设置 `KeyframeOptions.NonMotion`，减少动效时继续淡入淡出；运动 track 停在最后一帧，因此内置和自定义运动轨道最后一帧回到中性值（`0`，缩放为 `1`），`ping` 的 scale 在不可见时回到 `1`。
- 播放/暂停、时间线、进度控制等直接使用原生 `ui.Keyframes` / `ui.Timeline`。

### 状态与变体

- `hover:`、`active:` / `pressed:`、`focus:`、`focus-visible:`、`focus-within:`
- `disabled:`、`checked:`、`invalid:`
- `group-hover:`、`group-active:` / `group-pressed:`（父元素用 `tw.Group(el, ...)` 或原生 `el.Group()` 标记）
- `dark:`：只支持颜色类，需与同组浅色颜色类配对，生成 `style.LightDark(light, dark)`
- MyGo 扩展：`enter:`、`exit:` 生成 `s.Enter(...)` / `s.Exit(...)`

每个类最多带一个状态变体（MyGo 原生状态层不能嵌套，`hover:focus:*` 会报错）。`dark:` 可以和一个状态变体组合：`dark:hover:bg-slate-900` 会生成 hover 状态下的 `LightDark`。

### 暂不支持

- 响应式断点：`sm:`、`md:`、`lg:`、`xl:`、`2xl:`
- 子元素/兄弟选择器：`space-x-*`、`divide-*`、`first:`、`last:`、`odd:` 等
- 嵌套状态变体：`hover:focus:bg-pink-100`（原生 `s.Hover` 里只能放属性，不能放另一个状态）
- 伪元素：`before:`、`after:`、`placeholder:`、`file:`
- 同一元素多个 `animate-*` 类、参数化动画类（如 `animate-float-5-2600`）、`animate-[...]` 任意 CSS animation shorthand、动画模式注册
- 状态变体上的动画：`hover:animate-*`、`motion-reduce:animate-*`
- CSS 网格、渐变、滤镜高级类、`ring-*`、`outline-*`、`backdrop-*`、`will-change-*`

这些在原生 UI 里要么没有直接对应属性，要么应该由原生动效 API（`ui.Keyframes` / `ui.Timeline`）或自定义 `Theme.Animations` 承担。

## 解析与组合规则

1. 按空白拆分 token；类名中 `[...]` 内的冒号不拆变体。
2. 变体前缀规范化：`active` → `pressed`；`group-active` → `group-pressed`；`dark` 单独提取。
3. 每个变体路径维护一个有序属性组；同组内按 token 出现顺序输出属性，后写覆盖先写（如 `p-4 px-2` 的横向内边距为 8）。
4. 状态组在基础组之后输出，并包在对应状态属性里；每个组最多一个状态变体。
5. `dark:` 颜色在该组末尾以 `style.LightDark(base, dark)` 覆盖对应颜色属性。
6. 过渡类先收集，多个 `transition-*` 的属性取并集，全部 token 解析完后在基础组末尾生成一个 `ui.Animate(...)`；`exit-duration-*`、`exit-delay-*`、`exit-ease-*` 写入 `ExitDuration / ExitDelay / ExitEase`，`exit-duration-0` 用负时长表示立即离场。
7. 解析 token 时先展开 `RegisterClasses` 配方（原地插入普通 token，检测环），再查自定义 pattern（无占位符字面量也属于 pattern，优先于内置 utility，按字面量长度和注册顺序取最优），最后解析内置 utility；pattern handler 可通过 `ctx.Class` 嵌套解析同一 Engine 的类名。
8. `animate-*` 走独立的 `Animate` 通道：只接受一个 `animate-{name}` 或 `animate-none`，查 `Theme.Animations` 并校验定义，再为当前调用创建动画值；它不进入样式解析缓存。`Class` / `Parse` 遇到 `animate-*` 直接报错并提示改用 `Animate`。
9. 整个类名字符串的解析结果缓存在 `Engine` 内；解析错误也会缓存。`IgnoreUnknown` 仅忽略完全不认识的类名，已知前缀的非法值仍然报错。每次成功注册自定义规则都会清空缓存。动画值不缓存。

## 测试计划

- 单元测试：静态工具类、负值/任意值/分数、状态层数量、嵌套变体、`dark` 配对、过渡生成、离场计时与细粒度过渡开关、`flex-1` / `basis-*`、类名辅助函数 `Join / If / IfElse`、自定义主题、`Register / RegisterClasses`（占位符、优先级、重名/非法校验、缓存清理、嵌套 `ctx.Class`、错误传播、递归深度）、未知/非法类名错误、`IgnoreUnknown`、缓存行为。
- 动画测试：默认预设定义合法且运动轨道末帧中性、`animate-*` 与 `animate-none` 解析、单动画限制、Theme 自定义与覆盖、深拷贝、非法定义校验、`Class`/配方拒绝动画类、Tester 中旋转/呼吸/减少动效/一次性动画与静态变换组合。
- Tester 集成测试：用 `ui.NewTester` 渲染一个使用 `tw.Class` 的小界面，断言文本与像素颜色；验证 `hover:bg-*`、`pressed:`、`focus:`、`group-hover:`、`transition-width` 与 `transition duration-200` 在 `tt.Advance` 后的效果，以及 `flex-1` 等宽布局。
- 示例：`examples/board` 静态看板、`examples/todo` 可交互待办应用；后者带 `main_test.go` 覆盖添加、勾选、筛选、删除流程。
- 截图检查：临时 Tester 截图查看默认界面与示例样式，不把临时截图测试提交进项目。
