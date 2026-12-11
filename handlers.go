package tw

import (
	"slices"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type handler func(c *Config, b *bag, v string, neg bool) bool
type exactHandler func(c *Config, b *bag) bool

var (
	exact    map[string]exactHandler
	valued   map[string]handler
	prefixes []string // keys of valued, longest first
)

// apply runs one utility (no variants) against a bag.
func (c *Config) apply(b *bag, u string) bool {
	neg := false
	if rest, ok := strings.CutPrefix(u, "-"); ok {
		neg = true
		u = rest
	}
	if h, ok := exact[u]; ok && !neg {
		return h(c, b)
	}
	for _, p := range prefixes {
		if len(u) > len(p) && u[:len(p)] == p && u[len(p)] == '-' {
			if valued[p](c, b, u[len(p)+1:], neg) {
				return true
			}
		}
	}
	return false
}

func add(a ...s.Attr) exactHandler {
	return func(_ *Config, b *bag) bool { b.add(a...); return true }
}

func nop(*Config, *bag) bool { return true }

// display is not a style in MyGo: tw.E and tw.Apply turn it into Element.Hidden.
func display(mode uint8, flex bool) exactHandler {
	return func(_ *Config, b *bag) bool {
		if b.inState { // hover:hidden has no equivalent
			return false
		}
		b.display = mode
		if flex {
			b.flex = true
		}
		return true
	}
}

func direction(dir uint8, attrs ...s.Attr) exactHandler {
	return func(_ *Config, b *bag) bool {
		b.dir, b.flex = dir, true
		b.add(attrs...)
		return true
	}
}

func trans(props uint8, all, none bool) exactHandler {
	return func(_ *Config, b *bag) bool {
		b.tr.set = true
		b.tr.props |= props
		b.tr.all = b.tr.all || all
		b.tr.none = none
		return true
	}
}

// ---------------------------------------------------------------------------
// values

// num reads a Tailwind spacing value ("4", "0.5", "px", a registered name,
// "[12px]") as DIPs.
func (c *Config) num(v string) (float32, bool) {
	if f, ok := c.Space[v]; ok {
		return f, true
	}
	if v == "px" {
		return 1, true
	}
	if strings.HasPrefix(v, "[") {
		return c.arbitrary(v)
	}
	f, err := strconv.ParseFloat(v, 32)
	if err != nil || f < 0 {
		return 0, false
	}
	return float32(f) * c.Spacing, true
}

// arbitrary reads [12px], [1.5rem] or [12] as DIPs.
func (c *Config) arbitrary(v string) (float32, bool) {
	if !strings.HasPrefix(v, "[") || !strings.HasSuffix(v, "]") {
		return 0, false
	}
	in := v[1 : len(v)-1]
	mult := float32(1)
	switch {
	case strings.HasSuffix(in, "px"):
		in = strings.TrimSuffix(in, "px")
	case strings.HasSuffix(in, "rem"):
		in, mult = strings.TrimSuffix(in, "rem"), c.Rem
	case strings.HasSuffix(in, "em"):
		in, mult = strings.TrimSuffix(in, "em"), c.Rem
	}
	f, err := strconv.ParseFloat(in, 32)
	if err != nil {
		return 0, false
	}
	return float32(f) * mult, true
}

// length reads a size: "full", "auto", "1/2", "[40%]", or a spacing value.
func (c *Config) length(v string) (s.Length, bool) {
	var zero s.Length
	switch v {
	case "full":
		return s.Fill, true
	case "auto", "fit": // fit-content is what MyGo's Auto does
		return s.Auto, true
	}
	if strings.HasPrefix(v, "[") && strings.HasSuffix(v, "%]") {
		f, err := strconv.ParseFloat(v[1:len(v)-2], 32)
		if err != nil {
			return zero, false
		}
		return s.Percent(float32(f)), true
	}
	if i := strings.IndexByte(v, '/'); i > 0 && !strings.HasPrefix(v, "[") {
		n, e1 := strconv.ParseFloat(v[:i], 32)
		d, e2 := strconv.ParseFloat(v[i+1:], 32)
		if e1 != nil || e2 != nil || d == 0 {
			return zero, false
		}
		return s.Percent(float32(n / d * 100)), true
	}
	if f, ok := c.num(v); ok {
		return s.Px(f), true
	}
	return zero, false
}

func atof(v string) (float32, bool) {
	f, err := strconv.ParseFloat(v, 32)
	return float32(f), err == nil
}

// fraction reads "1/2" as 0.5.
func fraction(v string) (float32, bool) {
	i := strings.IndexByte(v, '/')
	if i <= 0 {
		return 0, false
	}
	n, e1 := strconv.ParseFloat(v[:i], 32)
	d, e2 := strconv.ParseFloat(v[i+1:], 32)
	if e1 != nil || e2 != nil || d == 0 {
		return 0, false
	}
	return float32(n / d), true
}

// ---------------------------------------------------------------------------
// tables

func init() {
	exact = map[string]exactHandler{
		// display is not a style in MyGo: tw.E and tw.Apply turn it into
		// Element.Hidden
		"hidden":       display(dispHide, false),
		"block":        display(dispShow, false),
		"inline":       display(dispShow, false),
		"inline-block": display(dispShow, false),
		"grid":         display(dispShow, false),
		"flex":         display(dispShow, true),
		"inline-flex":  display(dispShow, true),
		"relative":     nop, // offsets already move an element in the flow
		"static":       nop,
		"transform":    nop,
		"group": func(_ *Config, b *bag) bool { // Element.Group, for group-hover: and friends
			if b.inState {
				return false
			}
			b.group = true
			return true
		},

		"invisible": add(s.Invisible(true)),
		"visible":   add(s.Invisible(false)),

		// direction and wrapping
		"flex-row":          direction(flexRow, s.Direction(s.Horizontal)),
		"flex-col":          direction(flexCol, s.Direction(s.Vertical)),
		"flex-row-reverse":  direction(flexRow, s.Direction(s.Horizontal), s.Reverse(true)),
		"flex-col-reverse":  direction(flexCol, s.Direction(s.Vertical), s.Reverse(true)),
		"flex-wrap":         add(s.Wrap(true)),
		"flex-wrap-reverse": add(s.Wrap(true), s.WrapReverse(true)),
		"flex-nowrap":       add(s.Wrap(false)),

		// flex sizing
		"flex-1":       add(s.Grow(1), s.Shrink(1), s.Basis(s.Px(0))),
		"flex-auto":    add(s.Grow(1), s.Shrink(1)),
		"flex-initial": add(s.Grow(0), s.Shrink(1)),
		"flex-none":    add(s.Grow(0), s.Shrink(0)),
		"grow":         add(s.Grow(1)),
		"shrink":       add(s.Shrink(1)),

		// position
		"absolute": add(s.Position(s.Absolute)),
		"sticky":   add(s.Position(s.Sticky)),

		// overflow
		"overflow-visible":  add(s.Overflow(s.Visible)),
		"overflow-hidden":   add(s.Overflow(s.Clip)),
		"overflow-clip":     add(s.Overflow(s.Clip)),
		"overflow-auto":     add(s.Overflow(s.Scroll)),
		"overflow-scroll":   add(s.Overflow(s.Scroll)),
		"overflow-x-auto":   add(s.Overflow(s.ScrollX)),
		"overflow-x-scroll": add(s.Overflow(s.ScrollX)),
		"overflow-y-auto":   add(s.Overflow(s.Scroll)),
		"overflow-y-scroll": add(s.Overflow(s.Scroll)),
		"overflow-x-hidden": add(s.Overflow(s.ClipX)),
		"overflow-y-hidden": add(s.Overflow(s.ClipY)),

		// aspect ratio
		"aspect-square": add(s.AspectRatio(1)),
		"aspect-video":  add(s.AspectRatio(16.0 / 9)),

		// text
		"truncate":          add(s.SingleLine(true)),
		"italic":            add(s.Italic(true)),
		"not-italic":        add(s.Italic(false)),
		"underline":         add(s.Underline(true)),
		"no-underline":      add(s.Underline(false)),
		"line-through":      add(s.Strikethrough(true)),
		"whitespace-nowrap": add(s.NoWrap(true)),
		"whitespace-normal": add(s.NoWrap(false)),
		"text-left":         add(s.TextAlign(s.Start)), // Start and End follow the direction, as CSS's start and end
		"text-start":        add(s.TextAlign(s.Start)),
		"text-center":       add(s.TextAlign(s.Center)),
		"text-right":        add(s.TextAlign(s.End)),
		"text-end":          add(s.TextAlign(s.End)),

		// borders, radius, shadow, ring and blur: one handler each, empty value
		"border":        func(c *Config, b *bag) bool { return borderH(c, b, "", false) },
		"border-solid":  add(s.BorderStyle(s.Solid)),
		"border-dashed": add(s.BorderStyle(s.Dashed)),
		"rounded":       func(c *Config, b *bag) bool { return radiusH(c, b, "", false) },
		"shadow":        func(c *Config, b *bag) bool { return shadowH(c, b, "", false) },
		"ring":          func(c *Config, b *bag) bool { return ringH(c, b, "", false) },
		"ring-inset":    func(_ *Config, b *bag) bool { b.ringInset = true; return true },
		"blur":          add(s.Blur(8)),

		// transitions (ui.Animate)
		"transition":           trans(0, false, false),
		"transition-colors":    trans(tpColors, false, false),
		"transition-opacity":   trans(tpOpacity, false, false),
		"transition-shadow":    trans(tpShadow, false, false),
		"transition-transform": trans(tpPose, false, false),
		"transition-all":       trans(0, true, false),
		"transition-none":      trans(0, false, true),
	}

	valued = map[string]handler{
		// sizes
		"w":     lengthH(func(l s.Length) s.Attr { return s.Width(l) }),
		"h":     lengthH(func(l s.Length) s.Attr { return s.Height(l) }),
		"min-w": lengthH(func(l s.Length) s.Attr { return s.MinWidth(l) }),
		"min-h": lengthH(func(l s.Length) s.Attr { return s.MinHeight(l) }),
		"max-h": lengthH(func(l s.Length) s.Attr { return s.MaxHeight(l) }),
		"max-w": maxWidthH,
		"size": lengthH(func(l s.Length) s.Attr { return s.Width(l) },
			func(l s.Length) s.Attr { return s.Height(l) }),
		"basis": lengthH(func(l s.Length) s.Attr { return s.Basis(l) }),

		// gap
		"gap":   floatH(func(f float32) s.Attr { return s.Gap(f) }),
		"gap-x": floatH(func(f float32) s.Attr { return s.GapX(f) }),
		"gap-y": floatH(func(f float32) s.Attr { return s.GapY(f) }),

		// flex factors
		"grow":   plainNumH(func(f float32) s.Attr { return s.Grow(f) }),
		"shrink": plainNumH(func(f float32) s.Attr { return s.Shrink(f) }),

		// alignment
		"justify": alignH(justifyAttr),
		"items":   itemsH,
		"self":    alignH(selfAttr),
		"content": alignH(contentAttr),

		// positioning
		"inset":   insetH(0, 1, 2, 3),
		"inset-x": insetH(1, 3),
		"inset-y": insetH(0, 2),
		"top":     insetH(0),
		"right":   insetH(1),
		"bottom":  insetH(2),
		"left":    insetH(3),
		"z":       zH,

		"rounded": radiusH,
		"border":  borderH,
		"shadow":  shadowH,
		"ring":    ringH,
		"blur":    blurH,

		"bg":   bgH,
		"from": gradStopH(func(g *gradient, c s.Color) { g.from, g.hasFrom = c, true }),
		"via":  gradStopH(func(g *gradient, c s.Color) { g.via, g.hasVia = c, true }),
		"to":   gradStopH(func(g *gradient, c s.Color) { g.to, g.hasTo = c, true }),

		"text":       textH,
		"font":       fontH,
		"leading":    leadingH,
		"tracking":   trackingH,
		"line-clamp": lineClampH,
		"opacity":    opacityH,
		"cursor":     cursorH,
		"aspect":     aspectH,

		"grid-cols": gridH(true),
		"grid-rows": gridH(false),

		// transforms and motion
		"translate-x": translateH(true),
		"translate-y": translateH(false),
		"scale":       scaleH,
		"scale-x":     scaleAxisH(true),
		"scale-y":     scaleAxisH(false),
		"skew-x":      skewH(true),
		"skew-y":      skewH(false),
		"rotate":      rotateH,
		"order":       orderH,
		"origin":      originH,
		"caret":       colorH("caret"),
		"decoration":  decorationH,
		"duration":    durationH,
		"delay":       delayH,
		"ease":        easeH,
	}

	// padding and margin
	for _, t := range []struct {
		pre    string
		target func(*bag) *edges
		auto   bool
	}{
		{"p", func(b *bag) *edges { return &b.pad }, false},
		{"m", func(b *bag) *edges { return &b.mar }, true},
	} {
		valued[t.pre] = spaceH(t.target, false, t.auto, 0, 1, 2, 3)
		valued[t.pre+"x"] = spaceH(t.target, false, t.auto, 1, 3)
		valued[t.pre+"y"] = spaceH(t.target, false, t.auto, 0, 2)
		valued[t.pre+"t"] = spaceH(t.target, false, t.auto, 0)
		valued[t.pre+"r"] = spaceH(t.target, false, t.auto, 1)
		valued[t.pre+"b"] = spaceH(t.target, false, t.auto, 2)
		valued[t.pre+"l"] = spaceH(t.target, false, t.auto, 3)
		valued[t.pre+"s"] = spaceH(t.target, true, t.auto, 3) // start: the right in a right-to-left window
		valued[t.pre+"e"] = spaceH(t.target, true, t.auto, 1) // end
	}

	for p := range valued {
		prefixes = append(prefixes, p)
	}
	slices.SortFunc(prefixes, func(a, b string) int {
		if len(a) != len(b) {
			if len(a) > len(b) {
				return -1
			}
			return 1
		}
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
}

// ---------------------------------------------------------------------------
// handlers

func lengthH(setters ...func(s.Length) s.Attr) handler {
	return func(c *Config, b *bag, v string, neg bool) bool {
		if neg {
			return false
		}
		l, ok := c.length(v)
		if !ok {
			return false
		}
		for _, set := range setters {
			b.add(set(l))
		}
		return true
	}
}

var maxWidths = map[string]float32{
	"xs": 320, "sm": 384, "md": 448, "lg": 512, "xl": 576, "2xl": 672,
	"3xl": 768, "4xl": 896, "5xl": 1024, "6xl": 1152, "7xl": 1280,
}

func maxWidthH(c *Config, b *bag, v string, neg bool) bool {
	if neg {
		return false
	}
	if w, ok := maxWidths[v]; ok {
		b.add(s.MaxWidth(s.Px(w)))
		return true
	}
	return lengthH(func(l s.Length) s.Attr { return s.MaxWidth(l) })(c, b, v, neg)
}

func floatH(set func(float32) s.Attr) handler {
	return func(c *Config, b *bag, v string, neg bool) bool {
		f, ok := c.num(v)
		if !ok || neg {
			return false
		}
		b.add(set(f))
		return true
	}
}

func plainNumH(set func(float32) s.Attr) handler {
	return func(_ *Config, b *bag, v string, neg bool) bool {
		f, ok := atof(v)
		if !ok || neg || f < 0 {
			return false
		}
		b.add(set(f))
		return true
	}
}

func spaceH(target func(*bag) *edges, logical, allowAuto bool, sides ...int) handler {
	return func(c *Config, b *bag, v string, neg bool) bool {
		e := target(b)
		if v == "auto" {
			if !allowAuto || neg {
				return false
			}
			for _, i := range sides {
				e.auto[i] = true
				e.v[i] = 0
			}
			e.set = true
			return true
		}
		f, ok := c.num(v)
		if !ok {
			return false
		}
		if neg {
			if !allowAuto { // negative padding does not exist
				return false
			}
			f = -f
		}
		for _, i := range sides {
			e.v[i] = f
			e.auto[i] = false
		}
		e.set = true
		e.logical = e.logical || logical
		return true
	}
}

func insetH(sides ...int) handler {
	return func(c *Config, b *bag, v string, neg bool) bool {
		var l s.Length
		if neg {
			f, ok := c.num(v)
			if !ok {
				return false
			}
			l = s.Px(-f)
		} else {
			var ok bool
			if l, ok = c.length(v); !ok {
				return false
			}
		}
		for _, i := range sides {
			switch i {
			case 0:
				b.add(s.Top(l))
			case 1:
				b.add(s.Right(l))
			case 2:
				b.add(s.Bottom(l))
			case 3:
				b.add(s.Left(l))
			}
		}
		return true
	}
}

func zH(_ *Config, b *bag, v string, neg bool) bool {
	f, err := strconv.Atoi(v)
	if err != nil {
		return false
	}
	if neg {
		f = -f
	}
	b.add(s.ZIndex(int16(f)))
	return true
}

// alignment ----------------------------------------------------------------

func alignH(pick func(string) (s.Attr, bool)) handler {
	return func(_ *Config, b *bag, v string, neg bool) bool {
		a, ok := pick(v)
		if !ok || neg {
			return false
		}
		b.add(a)
		return true
	}
}

func itemsH(_ *Config, b *bag, v string, neg bool) bool {
	a, ok := itemsAttr(v)
	if !ok || neg {
		return false
	}
	b.hasAlign = true
	b.add(a)
	return true
}

func justifyAttr(v string) (s.Attr, bool) {
	switch v {
	case "start":
		return s.Justify(s.Start), true
	case "center":
		return s.Justify(s.Center), true
	case "end":
		return s.Justify(s.End), true
	case "between":
		return s.Justify(s.SpaceBetween), true
	case "around":
		return s.Justify(s.SpaceAround), true
	case "evenly":
		return s.Justify(s.SpaceEvenly), true
	}
	return s.Attr{}, false
}

func itemsAttr(v string) (s.Attr, bool) {
	switch v {
	case "start":
		return s.Align(s.Start), true
	case "center":
		return s.Align(s.Center), true
	case "end":
		return s.Align(s.End), true
	case "stretch":
		return s.Align(s.Stretch), true
	case "baseline":
		return s.Align(s.Baseline), true
	}
	return s.Attr{}, false
}

func selfAttr(v string) (s.Attr, bool) {
	switch v {
	case "start":
		return s.AlignSelf(s.Start), true
	case "center":
		return s.AlignSelf(s.Center), true
	case "end":
		return s.AlignSelf(s.End), true
	case "stretch":
		return s.AlignSelf(s.Stretch), true
	case "baseline":
		return s.AlignSelf(s.Baseline), true
	}
	return s.Attr{}, false
}

func contentAttr(v string) (s.Attr, bool) {
	switch v {
	case "start":
		return s.AlignContent(s.Start), true
	case "center":
		return s.AlignContent(s.Center), true
	case "end":
		return s.AlignContent(s.End), true
	case "stretch":
		return s.AlignContent(s.Stretch), true
	case "between":
		return s.AlignContent(s.SpaceBetween), true
	case "around":
		return s.AlignContent(s.SpaceAround), true
	case "evenly":
		return s.AlignContent(s.SpaceEvenly), true
	}
	return s.Attr{}, false
}

// radius -------------------------------------------------------------------

var radii = map[string]float32{
	"none": 0, "sm": 2, "": 4, "md": 6, "lg": 8, "xl": 12, "2xl": 16, "3xl": 24, "full": 9999,
}

// corners: top-left, top-right, bottom-right, bottom-left
var cornerSets = map[string][4]bool{
	"t": {true, true, false, false}, "r": {false, true, true, false},
	"b": {false, false, true, true}, "l": {true, false, false, true},
	"tl": {true, false, false, false}, "tr": {false, true, false, false},
	"br": {false, false, true, false}, "bl": {false, false, false, true},
}

func radiusH(c *Config, b *bag, v string, neg bool) bool {
	if neg {
		return false
	}
	corners := [4]bool{true, true, true, true}
	size := v
	seg, rest := v, ""
	if i := strings.IndexByte(v, '-'); i >= 0 {
		seg, rest = v[:i], v[i+1:]
	}
	if cs, ok := cornerSets[seg]; ok {
		corners, size = cs, rest
	}
	r, ok := c.Radii[size]
	if !ok {
		if r, ok = radii[size]; !ok {
			if r, ok = c.arbitrary(size); !ok {
				return false
			}
		}
	}
	for i, on := range corners {
		if on {
			b.radius[i] = r
		}
	}
	b.radiusSet = true
	return true
}

// border -------------------------------------------------------------------

func borderH(c *Config, b *bag, v string, neg bool) bool {
	if neg {
		return false
	}
	sides := []int{0, 1, 2, 3}
	rest, seg, tail := v, v, ""
	if i := strings.IndexByte(v, '-'); i >= 0 {
		seg, tail = v[:i], v[i+1:]
	}
	switch seg {
	case "x":
		sides, rest = []int{1, 3}, tail
	case "y":
		sides, rest = []int{0, 2}, tail
	case "t":
		sides, rest = []int{0}, tail
	case "r":
		sides, rest = []int{1}, tail
	case "b":
		sides, rest = []int{2}, tail
	case "l":
		sides, rest = []int{3}, tail
	}
	if len(sides) < 4 || seg == "" {
		// a side prefix only takes a width
		w := float32(1)
		if rest != "" {
			f, ok := atof(rest)
			if !ok {
				if f, ok = c.arbitrary(rest); !ok {
					return false
				}
			}
			w = f
		}
		for _, i := range sides {
			b.bw.v[i] = w
		}
		b.bw.set = true
		return true
	}
	setAll := func(w float32) bool {
		for i := range b.bw.v {
			b.bw.v[i] = w
		}
		b.bw.set = true
		return true
	}
	switch v {
	case "solid":
		b.add(s.BorderStyle(s.Solid))
		return true
	case "dashed":
		b.add(s.BorderStyle(s.Dashed))
		return true
	case "none":
		return setAll(0)
	}
	if f, ok := atof(v); ok { // border-2
		return setAll(f)
	}
	if f, ok := c.arbitrary(v); ok { // border-[3px]
		return setAll(f)
	}
	col, ok := c.color(v)
	if !ok {
		return false
	}
	b.colors["border"] = col
	return true
}

// shadow and ring ----------------------------------------------------------

func shadowH(c *Config, b *bag, v string, neg bool) bool {
	if neg {
		return false
	}
	if list, ok := c.Shadows[v]; ok {
		b.shadows = list
		return true
	}
	k := func(a float32) s.Color { return s.RGBA(0, 0, 0, a) }
	var list []s.BoxShadow
	switch v {
	case "sm":
		list = []s.BoxShadow{{Y: 1, Blur: 2, Color: k(0.05)}}
	case "":
		list = []s.BoxShadow{{Y: 1, Blur: 3, Color: k(0.1)}, {Y: 1, Blur: 2, Spread: -1, Color: k(0.1)}}
	case "md":
		list = []s.BoxShadow{{Y: 4, Blur: 6, Spread: -1, Color: k(0.1)}, {Y: 2, Blur: 4, Spread: -2, Color: k(0.1)}}
	case "lg":
		list = []s.BoxShadow{{Y: 10, Blur: 15, Spread: -3, Color: k(0.1)}, {Y: 4, Blur: 6, Spread: -4, Color: k(0.1)}}
	case "xl":
		list = []s.BoxShadow{{Y: 20, Blur: 25, Spread: -5, Color: k(0.1)}, {Y: 8, Blur: 10, Spread: -6, Color: k(0.1)}}
	case "2xl":
		list = []s.BoxShadow{{Y: 25, Blur: 50, Spread: -12, Color: k(0.25)}}
	case "none":
		b.shadows = nil
		return true
	default:
		return false // shadow-inner and shadow-<color> have no equivalent
	}
	b.shadows = list
	return true
}

func ringH(c *Config, b *bag, v string, neg bool) bool {
	if neg {
		return false
	}
	if v == "" {
		b.ring, b.ringSet = 3, true
		return true
	}
	if f, ok := atof(v); ok {
		b.ring, b.ringSet = f, true
		return true
	}
	if col, ok := c.color(v); ok {
		b.colors["ring"] = col
		return true
	}
	return false
}

var blurs = map[string]float32{"none": 0, "sm": 4, "md": 12, "lg": 16, "xl": 24, "2xl": 40, "3xl": 64}

func blurH(_ *Config, b *bag, v string, neg bool) bool {
	f, ok := blurs[v]
	if !ok || neg {
		return false
	}
	b.add(s.Blur(f))
	return true
}

// colors, gradients and text -----------------------------------------------

func colorH(key string) handler {
	return func(c *Config, b *bag, v string, neg bool) bool {
		col, ok := c.color(v)
		if !ok || neg {
			return false
		}
		b.colors[key] = col
		return true
	}
}

// css angles: 0 points up, 90 to the right
var gradAngles = map[string]float32{"t": 0, "tr": 45, "r": 90, "br": 135, "b": 180, "bl": 225, "l": 270, "tl": 315}

func bgH(c *Config, b *bag, v string, neg bool) bool {
	if neg {
		return false
	}
	for _, p := range [...]string{"gradient-to-", "linear-to-"} {
		if strings.HasPrefix(v, p) {
			ang, ok := gradAngles[v[len(p):]]
			if !ok {
				return false
			}
			b.grad.set, b.grad.angle = true, ang
			return true
		}
	}
	return colorH("bg")(c, b, v, neg)
}

func gradStopH(set func(*gradient, s.Color)) handler {
	return func(c *Config, b *bag, v string, neg bool) bool {
		col, ok := c.color(v)
		if !ok || neg {
			return false
		}
		set(&b.grad, col)
		return true
	}
}

var textSizes = map[string]FontSize{ // size in DIPs, line height as a multiple of it
	"xs": {12, 16.0 / 12}, "sm": {14, 20.0 / 14}, "base": {16, 24.0 / 16}, "lg": {18, 28.0 / 18},
	"xl": {20, 28.0 / 20}, "2xl": {24, 32.0 / 24}, "3xl": {30, 36.0 / 30}, "4xl": {36, 40.0 / 36},
	"5xl": {48, 1}, "6xl": {60, 1}, "7xl": {72, 1}, "8xl": {96, 1}, "9xl": {128, 1},
}

func textH(c *Config, b *bag, v string, neg bool) bool {
	if neg {
		return false
	}
	sz, ok := c.FontSizes[v]
	if !ok {
		sz, ok = textSizes[v]
	}
	if ok {
		b.add(s.FontSize(sz.Size), s.LineHeight(sz.LineHeight))
		return true
	}
	if strings.HasPrefix(v, "[") && !strings.HasPrefix(v, "[#") {
		if f, ok := c.arbitrary(v); ok {
			b.add(s.FontSize(f))
			return true
		}
	}
	return colorH("text")(c, b, v, neg)
}

func fontH(c *Config, b *bag, v string, neg bool) bool {
	if neg {
		return false
	}
	switch v {
	case "thin":
		b.add(s.FontWeight(s.Thin))
	case "extralight":
		b.add(s.FontWeight(200))
	case "light":
		b.add(s.FontWeight(s.Light))
	case "normal":
		b.add(s.FontWeight(s.Regular))
	case "medium":
		b.add(s.FontWeight(s.Medium))
	case "semibold":
		b.add(s.FontWeight(s.Semibold))
	case "bold":
		b.add(s.FontWeight(s.Bold))
	case "extrabold":
		b.add(s.FontWeight(800))
	case "black":
		b.add(s.FontWeight(s.Black))
	default:
		if fam, ok := c.Fonts[v]; ok {
			b.add(s.Font(fam))
			return true
		}
		if v == "mono" {
			b.add(s.Font("monospace"))
			return true
		}
		if v == "sans" {
			b.add(s.Font("sans-serif"))
			return true
		}
		if v == "serif" {
			b.add(s.Font("serif"))
			return true
		}
		return false // register the family: tw.RegisterFont("display", "Inter")
	}
	return true
}

var leadings = map[string]float32{
	"none": 1, "tight": 1.25, "snug": 1.375, "normal": 1.5, "relaxed": 1.625, "loose": 2,
}

func leadingH(c *Config, b *bag, v string, neg bool) bool {
	if neg {
		return false
	}
	if f, ok := leadings[v]; ok {
		b.add(s.LineHeight(f))
		return true
	}
	if strings.HasPrefix(v, "[") && strings.HasSuffix(v, "]") {
		inner := v[1 : len(v)-1]
		if strings.HasSuffix(inner, "px") || strings.HasSuffix(inner, "rem") {
			if f, ok := c.arbitrary(v); ok {
				b.add(s.FixedLineHeight(f))
				return true
			}
		}
		if f, ok := atof(inner); ok { // leading-[1.4] (multiplier)
			b.add(s.LineHeight(f))
			return true
		}
	}
	// Numeric Tailwind scale (leading-6 = 1.5rem = 24px at rem=16): fixed DIPs.
	if n, err := strconv.Atoi(v); err == nil && n >= 0 {
		b.add(s.FixedLineHeight(float32(n) * c.Spacing))
		return true
	}
	return false
}

func trackingH(c *Config, b *bag, v string, neg bool) bool {
	if v == "normal" && !neg {
		b.add(s.LetterSpacing(0))
		return true
	}
	f, ok := c.arbitrary(v) // tracking-[2px]; em-based named values (wide/tight) are not a fixed DIPs value
	if !ok {
		return false
	}
	if neg {
		f = -f
	}
	b.add(s.LetterSpacing(f))
	return true
}

func lineClampH(_ *Config, b *bag, v string, neg bool) bool {
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 || neg {
		return false
	}
	b.add(s.MaxLines(n))
	return true
}

func opacityH(_ *Config, b *bag, v string, neg bool) bool {
	f, ok := atof(v)
	if !ok || neg || f < 0 || f > 100 {
		return false
	}
	b.add(s.Opacity(f / 100))
	return true
}


func orderH(_ *Config, b *bag, v string, neg bool) bool {
	if neg {
		return false
	}
	switch v {
	case "first":
		b.add(s.Order(-9999))
		return true
	case "last":
		b.add(s.Order(9999))
		return true
	case "none":
		b.add(s.Order(0))
		return true
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return false
	}
	b.add(s.Order(n))
	return true
}

func originH(_ *Config, b *bag, v string, neg bool) bool {
	if neg {
		return false
	}
	var x, y float32
	switch v {
	case "center":
		x, y = 0.5, 0.5
	case "top":
		x, y = 0.5, 0
	case "top-right":
		x, y = 1, 0
	case "right":
		x, y = 1, 0.5
	case "bottom-right":
		x, y = 1, 1
	case "bottom":
		x, y = 0.5, 1
	case "bottom-left":
		x, y = 0, 1
	case "left":
		x, y = 0, 0.5
	case "top-left":
		x, y = 0, 0
	default:
		return false
	}
	b.add(s.Origin(x, y))
	return true
}

func decorationH(c *Config, b *bag, v string, neg bool) bool {
	if neg {
		return false
	}
	if n, err := strconv.Atoi(v); err == nil && n >= 0 {
		b.decorationSet = true
		b.decorationTh = float32(n)
		return true
	}
	if strings.HasPrefix(v, "[") && strings.HasSuffix(v, "]") {
		inner := v[1 : len(v)-1]
		if f, ok := atof(strings.TrimSuffix(inner, "px")); ok {
			b.decorationSet = true
			b.decorationTh = f
			return true
		}
	}
	if col, ok := c.color(v); ok {
		b.colors["decoration"] = col
		return true
	}
	return false
}
func cursorH(_ *Config, b *bag, v string, neg bool) bool {
	if neg {
		return false
	}
	var k s.CursorShape
	switch v {
	case "pointer":
		k = s.CursorPointer
	case "text":
		k = s.CursorText
	case "grab":
		k = s.CursorGrab
	case "grabbing":
		k = s.CursorGrabbing
	case "move":
		k = s.CursorMove
	case "ew-resize", "e-resize", "w-resize":
		k = s.CursorResizeEW
	case "ns-resize", "n-resize", "s-resize":
		k = s.CursorResizeNS
	case "col-resize":
		k = s.CursorResizeColumn
	case "row-resize":
		k = s.CursorResizeRow
	case "not-allowed":
		k = s.CursorNotAllowed
	case "crosshair":
		k = s.CursorCrosshair
	case "none":
		k = s.CursorNone
	case "progress":
		k = s.CursorProgress
	case "wait":
		k = s.CursorWait
	case "help":
		k = s.CursorHelp
	case "cell":
		k = s.CursorCell
	case "zoom-in":
		k = s.CursorZoomIn
	case "zoom-out":
		k = s.CursorZoomOut
	case "all-scroll":
		k = s.CursorAllScroll
	case "no-drop":
		k = s.CursorNoDrop
	default:
		return false
	}
	b.add(s.Cursor(k))
	return true
}

func aspectH(_ *Config, b *bag, v string, neg bool) bool {
	if neg || !strings.HasPrefix(v, "[") || !strings.HasSuffix(v, "]") {
		return false
	}
	in := v[1 : len(v)-1] // aspect-[4/3]
	if f, ok := fraction(in); ok {
		b.add(s.AspectRatio(f))
		return true
	}
	if f, ok := atof(in); ok {
		b.add(s.AspectRatio(f))
		return true
	}
	return false
}

func gridH(cols bool) handler {
	return func(_ *Config, b *bag, v string, neg bool) bool {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || neg {
			return false
		}
		if cols {
			b.add(s.Columns(s.Repeat(n, s.Fr(1))))
		} else {
			b.add(s.Rows(s.Repeat(n, s.Fr(1))))
		}
		return true
	}
}

// transforms and motion ----------------------------------------------------

func translateH(x bool) handler {
	return func(c *Config, b *bag, v string, neg bool) bool {
		if f, ok := fraction(v); ok || v == "full" { // percent of the element's own size
			if v == "full" {
				f = 1
			}
			f *= 100
			if neg {
				f = -f
			}
			if x {
				b.pctX = f
			} else {
				b.pctY = f
			}
			b.pctSet = true
			return true
		}
		f, ok := c.num(v)
		if !ok {
			return false
		}
		if neg {
			f = -f
		}
		if x {
			b.add(s.X(f))
		} else {
			b.add(s.Y(f))
		}
		return true
	}
}

func scaleH(_ *Config, b *bag, v string, neg bool) bool {
	f, ok := atof(v)
	if !ok || neg || f < 0 {
		return false
	}
	b.add(s.Scale(f / 100))
	return true
}

func scaleAxisH(x bool) handler {
	return func(_ *Config, b *bag, v string, neg bool) bool {
		f, ok := atof(v)
		if !ok || neg || f < 0 {
			return false
		}
		vv := f / 100
		if x {
			b.add(s.ScaleX(vv))
		} else {
			b.add(s.ScaleY(vv))
		}
		return true
	}
}

func rotateH(_ *Config, b *bag, v string, neg bool) bool {
	in := strings.TrimSuffix(strings.TrimSuffix(strings.TrimPrefix(v, "["), "]"), "deg")
	f, ok := atof(in)
	if !ok {
		return false
	}
	if neg {
		f = -f
	}
	b.add(s.Rotate(f)) // degrees
	return true
}

func skewH(x bool) handler {
	return func(_ *Config, b *bag, v string, neg bool) bool {
		in := strings.TrimSuffix(strings.TrimSuffix(strings.TrimPrefix(v, "["), "]"), "deg")
		f, ok := atof(in)
		if !ok {
			return false
		}
		if neg {
			f = -f
		}
		if x {
			b.add(s.Skew(f, 0))
		} else {
			b.add(s.Skew(0, f))
		}
		return true
	}
}

func millis(v string) (time.Duration, bool) {
	in := strings.TrimSuffix(strings.TrimSuffix(strings.TrimPrefix(v, "["), "]"), "ms")
	f, ok := atof(in)
	if !ok || f < 0 {
		return 0, false
	}
	return time.Duration(f) * time.Millisecond, true
}

func durationH(_ *Config, b *bag, v string, neg bool) bool {
	d, ok := millis(v)
	if !ok || neg {
		return false
	}
	b.tr.dur = d
	return true
}

func delayH(_ *Config, b *bag, v string, neg bool) bool {
	d, ok := millis(v)
	if !ok || neg {
		return false
	}
	b.tr.delay = d
	return true
}

func easeH(_ *Config, b *bag, v string, neg bool) bool {
	if neg {
		return false
	}
	switch v {
	case "linear":
		b.tr.ease, b.tr.easeSet = ui.Linear, true
	case "in":
		b.tr.ease, b.tr.easeSet = ui.EaseIn, true
	case "out":
		b.tr.ease, b.tr.easeSet = ui.EaseOut, true
	case "in-out":
		b.tr.ease, b.tr.easeSet = ui.EaseInOut, true
	case "smooth", "snappy", "bouncy": // MyGo's springs
		a := ui.Smooth
		switch v {
		case "snappy":
			a = ui.Snappy
		case "bouncy":
			a = ui.Bouncy
		}
		b.tr.spring = &a
	default:
		return false
	}
	return true
}
