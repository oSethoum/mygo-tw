package tw

import (
	"cmp"
	"slices"
	"strings"
	"sync"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// layerKey says when a group of classes applies: from screen lo up (1 = the
// smallest breakpoint, 0 = always), below screen hi (0 = no limit), only in a
// dark theme if dark, and only in one layout direction if dir is set.
type layerKey struct {
	lo, hi uint8
	dark   bool
	dir    uint8 // 0 either, dirLTR, dirRTL
}

const (
	dirLTR = 1
	dirRTL = 2
)

type elemKind uint8

const (
	kindBox elemKind = iota
	kindRow
	kindColumn
)

type dynLayer struct {
	key   layerKey
	attrs []s.Attr
}

type dispLayer struct {
	key  layerKey
	hide bool
}

// plan is a class string, compiled once and never changed.
type plan struct {
	base   []s.Attr // the layer that always applies
	static s.Attr   // s.Of(base...)
	dyn    []dynLayer
	disp   []dispLayer
	kind   elemKind

	group       bool
	hasHidden   bool
	unsupported []string
	cached      bool
}

type layer struct {
	root   *bag
	states map[string]*bag
	order  []string
}

func (l *layer) state(name string) *bag {
	b := l.states[name]
	if b == nil {
		b = newBag()
		b.inState = true
		if l.states == nil {
			l.states = map[string]*bag{}
		}
		l.states[name] = b
		l.order = append(l.order, name)
	}
	return b
}

func (l *layer) finish() (attrs []s.Attr, warn []string) {
	attrs = l.root.finish()
	warn = append(warn, l.root.warn...)
	for _, name := range l.order {
		b := l.states[name]
		if inner := b.finish(); len(inner) > 0 {
			attrs = append(attrs, stateFuncs[name](inner))
		}
		warn = append(warn, b.warn...)
	}
	return attrs, warn
}

var stateFuncs = map[string]func([]s.Attr) s.Attr{
	"hover":              func(a []s.Attr) s.Attr { return s.Hover(a...) },
	"active":             func(a []s.Attr) s.Attr { return s.Pressed(a...) },
	"focus":              func(a []s.Attr) s.Attr { return s.Focused(a...) },
	"focus-visible":      func(a []s.Attr) s.Attr { return s.FocusVisible(a...) },
	"focus-within":       func(a []s.Attr) s.Attr { return s.FocusWithin(a...) },
	"disabled":           func(a []s.Attr) s.Attr { return s.Disabled(a...) },
	"checked":            func(a []s.Attr) s.Attr { return s.Checked(a...) },
	"invalid":            func(a []s.Attr) s.Attr { return s.Invalid(a...) },
	"group-hover":        func(a []s.Attr) s.Attr { return s.GroupHover(a...) },
	"group-active":       func(a []s.Attr) s.Attr { return s.GroupPressed(a...) },
	"group-focus-within": func(a []s.Attr) s.Attr { return s.GroupFocusWithin(a...) },
	"enter":              func(a []s.Attr) s.Attr { return s.Enter(a...) },
	"exit":               func(a []s.Attr) s.Attr { return s.Exit(a...) },
}

// classify splits "md:dark:hover:bg-red-500" into its layer, its state and the
// utility. Variants can come in any order.
func classify(cfg *Config, tok string) (key layerKey, stateName, util string, ok bool) {
	variants, util := splitVariants(tok)
	util = strings.TrimSuffix(strings.TrimPrefix(util, "!"), "!") // !important means nothing here
	for _, v := range variants {
		switch {
		case v == "dark":
			if key.dark {
				return key, "", "", false
			}
			key.dark = true
		case v == "rtl" || v == "ltr":
			if key.dir != 0 {
				return key, "", "", false
			}
			key.dir = dirLTR
			if v == "rtl" {
				key.dir = dirRTL
			}
		case cfg.screenIdx[v] > 0:
			if key.lo != 0 {
				return key, "", "", false
			}
			key.lo = cfg.screenIdx[v]
		case strings.HasPrefix(v, "max-") && cfg.screenIdx[v[4:]] > 0:
			if key.hi != 0 {
				return key, "", "", false
			}
			key.hi = cfg.screenIdx[v[4:]]
		case stateFuncs[v] != nil:
			if stateName != "" { // a state inside a state panics in MyGo
				return key, "", "", false
			}
			stateName = v
		default:
			return key, "", "", false
		}
	}
	if key.lo != 0 && key.hi != 0 && key.lo >= key.hi {
		return key, "", "", false
	}
	return key, stateName, util, true
}

// splitVariants splits "hover:bg-red-500" into ["hover"], "bg-red-500",
// ignoring colons inside [...].
func splitVariants(tok string) ([]string, string) {
	var parts []string
	depth, start := 0, 0
	for i := 0; i < len(tok); i++ {
		switch tok[i] {
		case '[':
			depth++
		case ']':
			if depth > 0 {
				depth--
			}
		case ':':
			if depth == 0 {
				parts = append(parts, tok[start:i])
				start = i + 1
			}
		}
	}
	return parts, tok[start:]
}

// expand replaces registered component classes by what they stand for,
// carrying the variants in front of the name to each class.
func expand(cfg *Config, tok string, depth int, out []string) []string {
	if len(cfg.Classes) == 0 || depth > 8 {
		return append(out, tok)
	}
	_, util := splitVariants(tok)
	name := strings.TrimSuffix(strings.TrimPrefix(util, "!"), "!")
	def, ok := cfg.Classes[name]
	if !ok {
		return append(out, tok)
	}
	prefix := tok[:len(tok)-len(util)]
	for _, c := range strings.Fields(def) {
		out = expand(cfg, prefix+c, depth+1, out)
	}
	return out
}

// lightDark makes the pair once: MyGo tracks a limited number of distinct pairs.
var (
	pairMu sync.Mutex
	pairs  = map[[2]s.Color]s.Color{}
)

const maxPairs = 200

func lightDark(light, dark s.Color) (s.Color, bool) {
	pairMu.Lock()
	defer pairMu.Unlock()
	k := [2]s.Color{light, dark}
	if c, ok := pairs[k]; ok {
		return c, true
	}
	if len(pairs) >= maxPairs {
		var zero s.Color
		return zero, false
	}
	c := s.LightDark(light, dark)
	pairs[k] = c
	return c, true
}

func compile(cfg *Config, classes string) *plan {
	layers := map[layerKey]*layer{}
	var keys []layerKey
	var unsupported []string

	var toks []string
	for _, f := range strings.Fields(classes) {
		toks = expand(cfg, f, 0, toks)
	}
	for _, tok := range toks {
		key, stateName, util, ok := classify(cfg, tok)
		if !ok {
			unsupported = append(unsupported, tok)
			continue
		}
		l := layers[key]
		if l == nil {
			l = &layer{root: newBag()}
			layers[key] = l
			keys = append(keys, key)
		}
		target := l.root
		if stateName != "" {
			target = l.state(stateName)
		}
		if !cfg.apply(target, util) {
			unsupported = append(unsupported, tok)
		}
	}

	// dark: colors on top of a color of the same property become one
	// s.LightDark pair, which MyGo resolves at paint time with no binding.
	if base, dk := layers[layerKey{}], layers[layerKey{dark: true}]; base != nil && dk != nil {
		for k, darkCol := range dk.root.colors {
			if light, has := base.root.colors[k]; has {
				if pair, ok := lightDark(light, darkCol); ok {
					base.root.colors[k] = pair
					delete(dk.root.colors, k)
				}
			}
		}
	}

	// CSS order: smaller breakpoints first, wider ranges before narrower ones,
	// light before dark, so that later layers win as in a stylesheet.
	rank := func(k layerKey) (uint8, uint8, bool, uint8) {
		hi := uint8(250)
		if k.hi != 0 {
			hi = k.hi
		}
		return k.lo, 255 - hi, k.dark, k.dir
	}
	slices.SortFunc(keys, func(a, b layerKey) int {
		al, ah, ad, ar := rank(a)
		bl, bh, bd, br := rank(b)
		switch {
		case al != bl:
			return cmp.Compare(al, bl)
		case ah != bh:
			return cmp.Compare(ah, bh)
		case ad != bd:
			if !ad {
				return -1
			}
			return 1
		default:
			return cmp.Compare(ar, br)
		}
	})

	p := &plan{}
	for _, k := range keys {
		l := layers[k]
		attrs, warn := l.finish()
		unsupported = append(unsupported, warn...)
		if k == (layerKey{}) {
			p.base = attrs
		} else if len(attrs) > 0 {
			p.dyn = append(p.dyn, dynLayer{key: k, attrs: attrs})
		}
		if l.root.display != 0 {
			p.disp = append(p.disp, dispLayer{key: k, hide: l.root.display == dispHide})
			if l.root.display == dispHide {
				p.hasHidden = true
			}
		}
	}
	if !p.hasHidden {
		p.disp = nil
	}

	// element kind and group come from the layer that always applies
	if base := layers[layerKey{}]; base != nil {
		p.group = base.root.group
		switch {
		case base.root.dir == flexCol:
			p.kind = kindColumn
		case base.root.dir == flexRow || base.root.flex:
			p.kind = kindRow
			if !base.root.hasAlign {
				// ui.Row centers across; Tailwind's flex stretches
				p.base = append([]s.Attr{s.Align(s.Stretch)}, p.base...)
			}
		}
	}

	p.static = s.Of(p.base...)
	p.unsupported = dedupe(unsupported)
	return p
}

func dedupe(in []string) []string {
	if len(in) < 2 {
		return in
	}
	seen := make(map[string]bool, len(in))
	out := in[:0:0]
	for _, x := range in {
		if !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}
	return out
}

// ---------------------------------------------------------------------------
// accumulator

type edges struct {
	v       [4]float32 // top, right, bottom, left
	auto    [4]bool
	set     bool
	logical bool
}

const (
	flexNone = iota
	flexRow
	flexCol
)

const (
	dispNone = iota
	dispHide
	dispShow
)

type gradient struct {
	set             bool
	angle           float32
	from, via, to   s.Color
	hasFrom, hasVia bool
	hasTo           bool
}

type transition struct {
	set, none bool
	props     uint8 // 1 colors, 2 opacity, 4 shadow, 8 pose
	all       bool
	dur       time.Duration
	delay     time.Duration
	ease      ui.Easing
	easeSet   bool
	spring    *ui.Animation
}

const (
	tpColors = 1 << iota
	tpOpacity
	tpShadow
	tpPose
)

// bag collects what one group of classes sets. Properties made of several
// classes (padding sides, corner radii, border widths, shadows, gradients,
// transitions) are accumulated and emitted once, because a MyGo attribute sets
// a whole property.
type bag struct {
	attrs []s.Attr

	pad, mar, bw edges
	radius       [4]float32 // top-left, top-right, bottom-right, bottom-left
	radiusSet    bool

	shadows   []s.BoxShadow
	ring      float32
	ringSet   bool
	ringInset bool

	colors map[string]s.Color // "bg", "text", "border", "ring", "caret", "decoration"
	grad   gradient
	tr     transition

	decorationSet bool
	decorationTh float32

	pctX, pctY float32 // translate-x-1/2 and friends, as percent of the element
	pctSet     bool

	dir, display   uint8
	flex, hasAlign bool
	group          bool
	inState        bool
	warn           []string
}

func newBag() *bag { return &bag{colors: map[string]s.Color{}} }

func (b *bag) add(a ...s.Attr) { b.attrs = append(b.attrs, a...) }

func (b *bag) finish() []s.Attr {
	out := slices.Clone(b.attrs)

	if b.pad.set {
		p := s.Pad(b.pad.v[0], b.pad.v[1], b.pad.v[2], b.pad.v[3])
		if b.pad.logical {
			p = p.Logical()
		}
		out = append(out, s.Padding(p))
	}
	if b.mar.set {
		out = append(out, b.margin())
	}
	if b.bw.set {
		w := b.bw.v
		if w[0] == w[1] && w[1] == w[2] && w[2] == w[3] {
			out = append(out, s.BorderWidth(w[0]))
		} else {
			out = append(out, s.BorderWidth(w[0], w[1], w[2], w[3]))
		}
	}
	if b.radiusSet {
		r := b.radius
		if r[0] == r[1] && r[1] == r[2] && r[2] == r[3] {
			out = append(out, s.Radius(r[0]))
		} else {
			out = append(out, s.Radius(r[0], r[1], r[2], r[3]))
		}
	}
	if c, ok := b.colors["bg"]; ok {
		out = append(out, s.Background(c))
	}
	if b.grad.set {
		if a, ok := b.gradient(); ok {
			out = append(out, a)
		}
	} else if b.grad.hasFrom || b.grad.hasVia || b.grad.hasTo {
		b.warn = append(b.warn, "from-/via-/to-: needs bg-gradient-to-* in the same variant group")
	}
	if c, ok := b.colors["text"]; ok {
		out = append(out, s.TextColor(c))
	}
	if c, ok := b.colors["border"]; ok {
		out = append(out, s.BorderColor(c))
	}
	if c, ok := b.colors["caret"]; ok {
		out = append(out, s.CaretColor(c))
	}
	if c, ok := b.colors["decoration"]; ok {
		out = append(out, s.DecorationColor(c))
	}
	if b.decorationSet {
		out = append(out, s.DecorationThickness(b.decorationTh))
	}

	// MyGo has no ring: a ring is a shadow with spread and no blur. Tailwind
	// paints the ring over the shadows, and MyGo paints later shadows over
	// earlier ones, so the ring goes last.
	shadows := slices.Clone(b.shadows)
	if b.ringSet {
		col, ok := b.colors["ring"]
		if !ok {
			col = s.RGBA(59, 130, 246, 0.5) // Tailwind's default ring: blue-500/50
		}
		shadows = append(shadows, s.BoxShadow{Spread: b.ring, Color: col, Inset: b.ringInset})
	}
	if len(shadows) > 0 {
		out = append(out, s.Shadow(shadows[0], shadows[1:]...))
	}
	if b.pctSet {
		out = append(out, s.TranslatePercent(b.pctX, b.pctY))
	}
	if b.tr.set && !b.tr.none {
		out = append(out, b.transition())
	}
	return out
}

// gradient builds Tailwind's bg-gradient-to-* with from-, via- and to-.
func (b *bag) gradient() (s.Attr, bool) {
	g := b.grad
	if !g.hasFrom && !g.hasTo {
		return s.Attr{}, false
	}
	if !g.hasFrom {
		g.from = g.to.Alpha(0)
	}
	if !g.hasTo {
		g.to = g.from.Alpha(0)
	}
	stops := []ui.GradientStop{{Color: g.from, At: 0}, {Color: g.to, At: 1}}
	if g.hasVia {
		stops = []ui.GradientStop{{Color: g.from, At: 0}, {Color: g.via, At: 0.5}, {Color: g.to, At: 1}}
	}
	return ui.GradientFill(ui.LinearGradient{Angle: g.angle, Stops: stops}), true
}

var tailwindEase = ui.CubicBezier(0.4, 0, 0.2, 1)

// transition builds Tailwind's transition-*, duration-*, delay-* and ease-*.
func (b *bag) transition() s.Attr {
	t := b.tr
	anim := ui.Animation{Duration: 150 * time.Millisecond, Ease: tailwindEase}
	if t.spring != nil {
		anim = *t.spring
	} else {
		if t.dur > 0 {
			anim.Duration = t.dur
		}
		if t.easeSet {
			anim.Ease = t.ease
		}
	}
	anim.Delay = t.delay
	tr := &ui.Transition{Animation: anim}
	if !t.all {
		props := t.props
		if props == 0 {
			props = tpColors | tpOpacity | tpShadow | tpPose // Tailwind's `transition`
		}
		tr.Colors = props&tpColors != 0
		tr.Opacity = props&tpOpacity != 0
		tr.Shadow = props&tpShadow != 0
		tr.Pose = props&tpPose != 0
	} // all: none of the flags set means every paint property
	return ui.Animate(tr)
}

// margin emits the margin. MyGo writes automatic margins as s.AutoMargin among
// the sides, so each combination of auto sides is spelled out.
func (b *bag) margin() s.Attr {
	mask := 0
	for i, a := range b.mar.auto {
		if a {
			mask |= 1 << i
		}
	}
	if mask == 0 {
		m := s.Pad(b.mar.v[0], b.mar.v[1], b.mar.v[2], b.mar.v[3])
		if b.mar.logical {
			m = m.Logical()
		}
		return s.Margin(m)
	}
	for i := range b.mar.v {
		if !b.mar.auto[i] && b.mar.v[i] != 0 {
			b.warn = append(b.warn, "margin: fixed margins are dropped when an m*-auto class is in the same group")
			break
		}
	}
	A := s.AutoMargin // bits: 1 top, 2 right, 4 bottom, 8 left
	switch mask {
	case 1:
		return s.Margin(A, 0, 0, 0)
	case 2:
		return s.Margin(0, A, 0, 0)
	case 3:
		return s.Margin(A, A, 0, 0)
	case 4:
		return s.Margin(0, 0, A, 0)
	case 5:
		return s.Margin(A, 0, A, 0)
	case 6:
		return s.Margin(0, A, A, 0)
	case 7:
		return s.Margin(A, A, A, 0)
	case 8:
		return s.Margin(0, 0, 0, A)
	case 9:
		return s.Margin(A, 0, 0, A)
	case 10:
		return s.Margin(0, A, 0, A)
	case 11:
		return s.Margin(A, A, 0, A)
	case 12:
		return s.Margin(0, 0, A, A)
	case 13:
		return s.Margin(A, 0, A, A)
	case 14:
		return s.Margin(0, A, A, A)
	default:
		return s.Margin(A, A, A, A)
	}
}
