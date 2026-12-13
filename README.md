# mygo-tw

`mygo-tw` is a Go package that translates Tailwind-style utility class strings into [MyGo](https://github.com/egoist/mygo) style attributes/elements.

It keeps the Tailwind-like authoring style, but it targets MyGo's native UI primitives (not CSS/DOM). That means it covers the subset of Tailwind utilities that can be expressed honestly with MyGo's style/element API.

## Install

```bash
go get github.com/oSethoum/mygo-tw
```

## Quick start

```go
import tw "github.com/oSethoum/mygo-tw"

card := tw.C("flex flex-col gap-3 p-4 rounded-lg bg-white shadow-md hover:bg-gray-50 dark:bg-gray-900")
ui.Column().Style(card)

tw.E("flex flex-col gap-4 p-4 md:flex-row md:p-8", func() { // ui.Column / ui.Row / ui.Box
    tw.E("w-full md:w-1/3", sidebar)
    tw.E("flex-1 hidden md:block", content)
})

tw.Apply(ui.Button("Save"), "px-4 py-2 rounded-md bg-accent text-accent-text")
```

## API

| API | Purpose |
|---|---|
| `tw.C` / `tw.Class` | Compile classes into a style bundle (`s.Attr`) for `Element.Style(...)`. |
| `tw.E` / `tw.Element` | Create a styled `ui.Column`, `ui.Row`, or `ui.Box` and run children inside it. |
| `tw.Apply` | Apply classes to an existing element (buttons/inputs/text etc.). |
| `tw.Compile` | Compile once and reuse (`Attr()`, `Element(...)`, `Apply(...)`). |
| `tw.Check` | Return unsupported/invalid tokens for a class string (for tests/debugging). |
| `tw.Mix` / `tw.M` | Join class strings into one string (handy for reuse/autocomplete). |
| `tw.Configure` | Replace global config (clears caches). |
| `RegisterColor/Font/FontFile/FontSize/Radius/Shadow/Space/Screen/Class` | Extend global config (clears caches). |

## How it behaves

| Behavior | Details |
|---|---|
| Parsing/caching | Class strings are parsed/compiled once and cached (bounded by `Config.MaxCached`, default `4096`). Warm static `C(...)` calls are map lookups returning a shared bundle. |
| Window-bound classes | `sm:`/`max-*:`/custom screens, `dark:`, `rtl:`/`ltr:` depend on the current window. Use them inside a view/window context. Outside a window, only always-on/static classes apply. |
| Element-level classes | `hidden`, `block`, `flex` (display) and `group` are applied by `tw.E`/`tw.Apply` via element APIs. `tw.C` ignores element-level behavior. |
| Unknown/invalid classes | Unsupported tokens are ignored; inspect with `Check()` or `Config.OnUnsupported`. |
| `!important` | `!` prefix is parsed/ignored (no `!important` semantics in MyGo styles). |

## Supported classes

> Notes: `[...]` means arbitrary values are supported in that form (where noted). Numeric spacing uses `Config.Spacing` (default `4`). Colors accept default palette, registered colors, `transparent`, `current`/`inherit` (mapped to transparent), opacity slash (`/50`), and arbitrary colors (`[#ff0000]`).

### Layout / flex / grid

| Category | Supported classes / forms | Notes |
|---|---|---|
| Display (element-level) | `hidden`, `block`, `inline`, `inline-block`, `grid`, `flex`, `inline-flex` | Applied by `tw.E`/`tw.Apply` (not by `tw.C`). |
| Flex direction | `flex-row`, `flex-col`, `flex-row-reverse`, `flex-col-reverse` | |
| Flex wrap | `flex-wrap`, `flex-wrap-reverse`, `flex-nowrap` | |
| Flex sizing | `flex-1`, `flex-auto`, `flex-initial`, `flex-none`, `grow`, `grow-0`, `grow-[n]`, `shrink`, `shrink-0`, `shrink-[n]`, `basis-*` | `basis-*` supports spacing/fractions/content/auto/arbitrary length forms. |
| Gap | `gap-*`, `gap-x-*`, `gap-y-*` | Numeric spacing/arbitrary. |
| Justify / align | `justify-start|center|end|between|around|evenly`, `items-start|center|end|stretch|baseline`, `self-start|center|end|stretch|baseline`, `content-start|center|end|stretch|between|around|evenly` | |
| Order | `order-*`, `order-first`, `order-last`, `order-none` | Numeric/arbitrary integer values supported. |
| Grid (limited) | `grid-cols-*`, `grid-rows-*` | Numeric count or arbitrary (e.g. `grid-cols-[3]`). No span/flow/placement utilities. |

### Spacing

| Category | Supported classes / forms | Notes |
|---|---|---|
| Padding | `p-*`, `px-*`, `py-*`, `pt-*`, `pr-*`, `pb-*`, `pl-*`, `ps-*`, `pe-*` | Numeric scale, named spacing (`RegisterSpace`), arbitrary lengths. |
| Margin | `m-*`, `mx-*`, `my-*`, `mt-*`, `mr-*`, `mb-*`, `ml-*`, `ms-*`, `me-*`, `m-auto`, `mx-auto`, etc. | Supports negative values and `auto`. |
| Space scale | `0`, `0.5`, `1`, `1.5`, `2`, ..., `96` (and numeric values via spacing scale) | Also custom named spacing keys. |

### Sizing / position / layout

| Category | Supported classes / forms | Notes |
|---|---|---|
| Width / height | `w-*`, `h-*`, `min-w-*`, `min-h-*`, `max-h-*`, `size-*` | Numeric scale, fractions (`1/2`...), `px`, `full`, `auto` (where applicable), `min`/`max`/`fit` content, arbitrary (`[240px]`, `[10rem]`, `[50%]`). |
| Max width | `max-w-*` | Includes named sizes (`sm..7xl`), `full`, `min/max/fit`, `prose` (named), arbitrary. No `screen-*` keywords. |
| Position | `relative`, `static`, `absolute`, `sticky` | `fixed` is not supported. |
| Inset | `inset-*`, `inset-x-*`, `inset-y-*`, `top-*`, `right-*`, `bottom-*`, `left-*` | Negative/fraction/arbitrary supported where parseable. |
| Z-index | `z-*` | Numeric/arbitrary integer. |
| Overflow | `overflow-visible|hidden|clip|auto|scroll`, `overflow-x-visible|hidden|clip|auto|scroll`, `overflow-y-visible|hidden|clip|auto|scroll` | |
| Aspect ratio | `aspect-square`, `aspect-video`, `aspect-[4/3]` | Arbitrary ratio form `aspect-[w/h]`. |
| Visibility | `visible`, `invisible` | |

### Typography

| Category | Supported classes / forms | Notes |
|---|---|---|
| Font size | `text-xs|sm|base|lg|xl|2xl|3xl|4xl|5xl|6xl|7xl|8xl|9xl`, `text-[14px]`, custom (`RegisterFontSize`) | |
| Text align | `text-left`, `text-center`, `text-right`, `text-start`, `text-end` | |
| Text color | `text-{color}`, `text-{color}/{opacity}`, `text-[#hex]`, `text-transparent` | `current`/`inherit` map to transparent. |
| Font weight | `font-thin|extralight|light|normal|medium|semibold|bold|extrabold|black` | |
| Font family | `font-mono`, `font-sans`, `font-serif`, registered families (`font-{name}`) | Register custom families for precise control. |
| Style / decoration | `italic`, `not-italic`, `underline`, `no-underline`, `line-through` | |
| Decoration color/thickness | `decoration-{color}`, `decoration-{number}`, `decoration-[3px]` | Uses MyGo decoration color/thickness. |
| Whitespace / overflow text | `truncate`, `whitespace-nowrap`, `whitespace-normal`, `line-clamp-*` | |
| Line height | `leading-none|tight|snug|normal|relaxed|loose`, `leading-{number}`, `leading-[1.4]`, `leading-[24px]`, `leading-[1.5rem]` | Numeric `leading-*` maps to fixed line-height (DIPs, spacing-based). Arbitrary bare number = multiplier; `px/rem` = fixed. |
| Letter spacing | `tracking-normal`, `tracking-[2px]`, `tracking-[0.1rem]` | Named em-based Tailwind tracking values (e.g. `tracking-wide`) are not mapped. |

### Backgrounds / borders / effects

| Category | Supported classes / forms | Notes |
|---|---|---|
| Background color | `bg-{color}`, `bg-{color}/{opacity}`, `bg-[#hex]`, `bg-transparent` | |
| Linear gradients | `bg-gradient-to-t|tr|r|br|b|bl|l|tl`, `from-*`, `via-*`, `to-*` | `from/via/to` need a gradient direction in the same variant group. |
| Border width | `border`, `border-0|2|4|8|[n]`, `border-t|r|b|l|x|y`, `border-t-*` etc. | |
| Border style | `border-solid`, `border-dashed` | |
| Border color | `border-{color}`, `border-{color}/{opacity}`, `border-[#hex]` | |
| Radius | `rounded`, `rounded-none|sm|md|lg|xl|2xl|3xl|full`, `rounded-t|r|b|l|tl|tr|br|bl-*` | Supports registered radius names and arbitrary values. |
| Shadow | `shadow`, `shadow-sm|md|lg|xl|2xl|none` | Registered named shadows supported. |
| Ring (emulated) | `ring`, `ring-0|1|2|4|8|[n]`, `ring-inset`, `ring-{color}` | Implemented as shadow spread (MyGo has no native ring). |
| Blur | `blur`, `blur-none|sm|md|lg|xl|2xl|3xl` | |
| Opacity | `opacity-*` | `0..100`. |

### Transforms / motion

| Category | Supported classes / forms | Notes |
|---|---|---|
| Translate | `translate-x-*`, `translate-y-*` | Numeric scale, fractions/`full` (%), arbitrary, negative. |
| Scale | `scale-*`, `scale-x-*`, `scale-y-*` | Percent form (`scale-95` => 0.95). |
| Rotate | `rotate-*`, `rotate-[12deg]` | Degrees; negative supported. |
| Skew | `skew-x-*`, `skew-y-*` | Degrees; negative supported. |
| Transform origin | `origin-center|top|top-right|right|bottom-right|bottom|bottom-left|left|top-left` | |
| Transition property | `transition`, `transition-colors`, `transition-opacity`, `transition-shadow`, `transition-transform`, `transition-all`, `transition-none` | |
| Duration / delay | `duration-*`, `delay-*`, `duration-[150ms]`, `delay-[75ms]` | Milliseconds. |
| Easing | `ease-linear|in|out|in-out` (+ configured names in code: `ease-smooth`, `ease-snappy`, `ease-bouncy`) | |

### Interactivity / misc

| Category | Supported classes / forms | Notes |
|---|---|---|
| Cursor | `cursor-pointer|text|grab|grabbing|move|default|none|progress|wait|help|crosshair|cell|zoom-in|zoom-out|all-scroll|no-drop|not-allowed|col-resize|row-resize|ew-resize|ns-resize|e-resize|w-resize|n-resize|s-resize` | |
| Caret | `caret-{color}` | |
| Group marker | `group` | Element-level marker for `group-*` variants. |

## Supported variants

| Variant type | Supported syntax | Notes |
|---|---|---|
| Responsive (min-width) | `sm:`, `md:`, `lg:`, `xl:`, `2xl:`, custom (`tablet:` etc.) | Uses configured screen breakpoints. |
| Responsive (max-width) | `max-sm:`, `max-md:`, `max-lg:`, `max-xl:`, `max-2xl:`, custom `max-*` | |
| Range | `sm:max-lg:` (min + max) | |
| Theme | `dark:` | |
| Direction | `rtl:`, `ltr:` | |
| Interaction/state | `hover:`, `active:`, `focus:`, `focus-visible:`, `focus-within:`, `disabled:`, `checked:`, `invalid:` | Two interactive states on the same utility are rejected (MyGo limitation). |
| Group state | `group-hover:`, `group-active:`, `group-focus-within:` | Requires `group` on parent. |
| Enter/exit | `enter:`, `exit:` | Maps to `s.Enter` / `s.Exit`. |

## Not supported (or partial)

### Not supported (no direct MyGo mapping / different model)

| Category | Examples (not supported) | Reason |
|---|---|---|
| Selector/DOM behavior | `space-x/y-*`, `divide-*`, `peer-*`, `has-*`, container queries, arbitrary selectors | CSS selector/tree behavior, not per-element MyGo style attrs. |
| Position/layout | `fixed`, `container`, `columns-*`, `float`, `clear`, `object-*` | No direct mapping in this package / different layout model. |
| Grid (advanced) | `col-span-*`, `row-span-*`, `grid-flow-*`, `auto-cols-*`, `auto-rows-*`, `place-*`, `justify-items`, `justify-self` | Only basic `grid-cols/rows` count is mapped. |
| Typography/utilities | `uppercase/lowercase/capitalize`, `list-*`, `text-wrap-*`, `font-sans/serif` custom defaults beyond built-ins, em-named tracking (`tracking-wide` etc.) | No mapped primitive / not representable as fixed DIPs. |
| Interactivity | `pointer-events-*`, `select-*`, `resize`, `scroll-*`, `snap-*`, `overscroll-*` | Not wired/mapped to MyGo style APIs in this package. |
| Effects/borders | `outline-*`, `ring-offset-*`, `shadow-inner`, `backdrop-*` (filters), filters beyond `blur` | No direct MyGo mapping / not implemented. |
| Animation/misc | `animate-*` keyframes, `content-*`, `fill-*`, `stroke-*`, `table-*`, `sr-only` | Different model or no MyGo primitive. |
| Viewport keywords | `w-screen`, `h-screen`, `min-h-screen`, `max-w-screen-*` | No Tailwind viewport keyword mapping (window-bound sizing is handled differently). |

### Partial / caveats

| Case | Behavior |
|---|---|
| `from-*` / `via-*` / `to-*` alone | Supported as gradient stops, but `Check()` reports a warning if no `bg-gradient-to-*` direction is present in the same variant group. |
| `font-sans` / `font-serif` / `font-mono` | Built-in defaults are provided; register project fonts for exact family control. |
| `leading-{number}` | Interpreted as fixed line-height (DIPs, spacing-based), not Tailwind's CSS `line-height: <rem>` literal; arbitrary multiplier/fixed forms are also supported. |
| `hidden/block/flex/group` | Element-level behavior (use `tw.E` / `tw.Apply`). |
| State combinations | `hover:focus:*` (two interactive states) is rejected. |

## Validation / debugging

Use `Check()` in tests to keep class strings honest:

```go
if bad := tw.Check("p-4 bogus hover:focus:bg-red-500"); len(bad) > 0 {
    t.Fatalf("unsupported classes: %v", bad)
}
```

You can also set `Config.OnUnsupported` in development to log unsupported class strings.

## Tailwind color palette

The full Tailwind CSS v4 palette is exported as `const` hex strings, so you can use them directly:

```go
bg := tw.Blue500      // "#2b7fff" (v4)
text := tw.Slate900
border := tw.Gray200

ui.Box().Style(s.Background(s.Hex(bg)), s.TextColor(s.Hex(text)), s.BorderColor(s.Hex(border)))
```

Available families/shades follow Tailwind naming: `Red*`, `Orange*`, `Amber*`, `Yellow*`, `Lime*`, `Green*`, `Emerald*`, `Teal*`, `Cyan*`, `Sky*`, `Blue*`, `Indigo*`, `Violet*`, `Purple*`, `Fuchsia*`, `Pink*`, `Rose*`, `Slate*`, `Gray*`, `Zinc*`, `Neutral*`, `Stone*`, `Mauve*`, `Olive*`, `Mist*`, `Taupe*` with shades `50,100,200,300,400,500,600,700,800,900,950`.

Common extras: `tw.White`, `tw.Black`.

## Compatibility

Targets the MyGo API version in `go.mod` (`github.com/egoist/mygo v1.0.0-beta.11`). MyGo is evolving, so API mismatches may require updates when upgrading MyGo.
