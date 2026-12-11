// Package tw turns Tailwind CSS classes into MyGo style attributes and
// elements.
//
//	card := tw.C("flex flex-col gap-3 p-4 rounded-lg bg-white shadow-md hover:bg-gray-50 dark:bg-gray-900")
//	ui.Column().Style(card)
//
//	tw.E("flex flex-col gap-4 p-4 md:flex-row md:p-8", func() { // a ui.Column, ui.Row or ui.Box
//		tw.E("w-full md:w-1/3", sidebar)
//		tw.E("flex-1 hidden md:block", content)
//	})
//
// # API
//
//	tw.Class, tw.C       classes -> s.Attr, for Element.Style
//	tw.Element, tw.E     classes -> a styled ui.Element (Column, Row or Box), with optional children
//	tw.Apply             style an element you made yourself: tw.Apply(ui.Button("Save"), "px-4")
//	tw.Compile           a class string compiled once, for package variables and hot loops
//	tw.Check             the classes that would be skipped, for tests
//	tw.Configure         everything below in one call
//	tw.Register*         add colors, fonts, font sizes, radii, shadows, spacing, screens and
//	                     component classes for the whole app
//
// # Cost
//
// A class string is parsed once. After that tw.C is one map lookup that
// returns a shared s.Attr bundle (MyGo decodes a bundle once and interns it,
// so a thousand elements using it share one copy): no allocation, no lock.
// Classes without a responsive, dark:, rtl: or ltr: variant never touch the
// window. The ones that do become s.When layers over a single condition
// function per window and layer, so an element costs one binding per layer,
// and a window resize that crosses no breakpoint changes nothing. tw.Compile
// skips even the lookup.
//
// # Variants
//
//	sm: md: lg: xl: 2xl:   min width, mobile first (plus your own, see RegisterScreen)
//	max-sm: ... max-2xl:   below a width; sm:max-lg: is a range
//	dark:                  dark theme
//	rtl: ltr:              layout direction of the window
//	hover: active: focus: focus-visible: focus-within: disabled: checked: invalid:
//	group-hover: group-active: group-focus-within:   (add "group" to the outer element)
//	enter: exit:           the style an element comes from and goes to (s.Enter, s.Exit)
//
// They combine in any order, except two interactive states at once, which MyGo
// does not allow. dark:bg-* on top of a bg-* needs no binding at all: the two
// become one s.LightDark pair.
//
// Responsive, dark: and direction classes bind to a window, so make them inside
// a view; outside one only the always-on classes apply.
//
// # What is element-level
//
// hidden, block, flex (display) and group are not styles in MyGo. tw.E,
// tw.Apply and Compiled apply them with Element.Hidden and Element.Group;
// tw.C ignores them.
package tw

import (
	"maps"
	"sync"
	"sync/atomic"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// state is everything Configure and Register* replace at once.
type state struct {
	cfg Config

	plans atomic.Pointer[map[string]*plan] // copy on write: reads take no lock and allocate nothing
	wmu   sync.Mutex                       // serializes writes of plans

	vps  sync.Map                 // *ui.Context -> *viewport
	last atomic.Pointer[viewport] // the window used last: most apps have one
}

var cur atomic.Pointer[state]

func init() { Configure(Config{}) }

// Class converts Tailwind classes to a style bundle for Element.Style.
func Class(classes string) s.Attr {
	st := cur.Load()
	return st.plan(classes).attr(st)
}

// C is short for Class.
func C(classes string) s.Attr { return Class(classes) }

// Element makes an element from Tailwind classes, running children inside it.
// It is a ui.Column for flex-col, a ui.Row for flex and flex-row, and a ui.Box
// otherwise. As in Tailwind, a flex container's children stretch across it
// unless items-* says otherwise.
func Element(classes string, children ...func()) ui.Element {
	st := cur.Load()
	return st.plan(classes).element(st, children)
}

// E is short for Element.
func E(classes string, children ...func()) ui.Element { return Element(classes, children...) }

// Apply styles an element made elsewhere (a button, an input, a text) with
// Tailwind classes, hidden and group included.
func Apply(el ui.Element, classes string) ui.Element {
	st := cur.Load()
	return st.plan(classes).apply(st, el)
}

// Check returns the classes in classes that tw cannot express, without
// building anything. Use it in tests to keep class strings honest.
func Check(classes string) []string {
	return append([]string(nil), cur.Load().plan(classes).unsupported...)
}

// Compiled is a class string compiled once. Keep it in a package variable (it
// does not need a window to be made) and use it where the string would be:
//
//	var card = tw.Compile("flex flex-col gap-3 p-4 md:p-8 dark:bg-gray-900")
//	ui.Column().Style(card.Attr())
//	card.Element(children)
type Compiled struct {
	classes string
	st      *state
	p       *plan
}

// Compile compiles classes now.
func Compile(classes string) *Compiled {
	st := cur.Load()
	return &Compiled{classes: classes, st: st, p: st.plan(classes)}
}

func (c *Compiled) fresh() (*state, *plan) {
	if st := cur.Load(); st != c.st { // Configure or Register* ran since
		c.st, c.p = st, st.plan(c.classes)
	}
	return c.st, c.p
}

// Attr is tw.C of the classes.
func (c *Compiled) Attr() s.Attr { st, p := c.fresh(); return p.attr(st) }

// Element is tw.E of the classes.
func (c *Compiled) Element(children ...func()) ui.Element {
	st, p := c.fresh()
	return p.element(st, children)
}

// Apply is tw.Apply of the classes.
func (c *Compiled) Apply(el ui.Element) ui.Element { st, p := c.fresh(); return p.apply(st, el) }

// ---------------------------------------------------------------------------
// cache

func (st *state) plan(classes string) *plan {
	if m := st.plans.Load(); m != nil {
		if p, ok := (*m)[classes]; ok {
			return p
		}
	}
	return st.compileNew(classes)
}

func (st *state) compileNew(classes string) *plan {
	p := compile(&st.cfg, classes)

	st.wmu.Lock()
	old := st.plans.Load()
	if old != nil {
		if q, ok := (*old)[classes]; ok { // another goroutine got here first
			st.wmu.Unlock()
			return q
		}
	}
	n := 0
	if old != nil {
		n = len(*old)
	}
	if n < st.cfg.MaxCached {
		next := make(map[string]*plan, n+1)
		if old != nil {
			maps.Copy(next, *old)
		}
		p.cached = true
		next[classes] = p
		st.plans.Store(&next)
	}
	st.wmu.Unlock()

	if len(p.unsupported) > 0 && st.cfg.OnUnsupported != nil {
		st.cfg.OnUnsupported(classes, p.unsupported)
	}
	return p
}

// attr returns the bundle: a shared constant when nothing in it depends on
// the window, else one built per window and kept there.
func (p *plan) attr(st *state) s.Attr {
	if len(p.dyn) == 0 {
		return p.static
	}
	c := tryCurrent()
	if c == nil { // outside a view, e.g. a package variable
		return p.static
	}
	return st.viewportOf(c).bundle(p)
}

func tryCurrent() (c *ui.Context) {
	defer func() { _ = recover() }()
	return ui.Current()
}

func (p *plan) element(st *state, children []func()) ui.Element {
	var el ui.Element
	switch p.kind {
	case kindColumn:
		el = ui.Column()
	case kindRow:
		el = ui.Row()
	default:
		el = ui.Box()
	}
	el = p.apply(st, el)
	for _, fn := range children {
		el = el.Children(fn)
	}
	return el
}

func (p *plan) apply(st *state, el ui.Element) ui.Element {
	el = el.Style(p.attr(st))
	if p.group {
		el = el.Group()
	}
	if !p.hasHidden {
		return el
	}
	if len(p.disp) == 1 && p.disp[0].key == (layerKey{}) {
		return el.Hidden(true) // a constant
	}
	c := ui.Current()
	if c == nil {
		return el
	}
	return el.Hidden(st.viewportOf(c).hiddenFunc(p))
}

// ---------------------------------------------------------------------------
// per-window state

// viewport holds what is shared by everything built in one window. Views and
// handlers run on the main thread, so it takes no lock.
type viewport struct {
	c       *ui.Context
	screens []float32
	conds   map[layerKey]func() bool
	bundles map[*plan]s.Attr
	hiddens map[*plan]func() bool
}

func (st *state) viewportOf(c *ui.Context) *viewport {
	if v := st.last.Load(); v != nil && v.c == c {
		return v
	}
	v, ok := st.vps.Load(c)
	if !ok {
		v, _ = st.vps.LoadOrStore(c, &viewport{
			c: c, screens: st.cfg.screenW,
			conds:   map[layerKey]func() bool{},
			bundles: map[*plan]s.Attr{},
			hiddens: map[*plan]func() bool{},
		})
	}
	vp := v.(*viewport)
	st.last.Store(vp)
	return vp
}

func (v *viewport) bundle(p *plan) s.Attr {
	if a, ok := v.bundles[p]; ok {
		return a
	}
	attrs := make([]s.Attr, 0, len(p.base)+len(p.dyn))
	attrs = append(attrs, p.base...)
	for _, d := range p.dyn {
		attrs = append(attrs, s.When(v.cond(d.key), d.attrs...))
	}
	a := s.Of(attrs...)
	if p.cached {
		v.bundles[p] = a
	}
	return a
}

// cond is the condition of a layer: one function per window and layer, shared
// by every element. The window's size, theme and direction are read inside it,
// so MyGo reruns it, and only the bindings that use it, when they change.
func (v *viewport) cond(k layerKey) func() bool {
	if f, ok := v.conds[k]; ok {
		return f
	}
	c := v.c
	lo, hi := float32(0), float32(1<<30)
	if k.lo > 0 {
		lo = v.screens[k.lo-1]
	}
	if k.hi > 0 {
		hi = v.screens[k.hi-1]
	}
	sized := k.lo > 0 || k.hi > 0
	want := ui.LeftToRight
	if k.dir == dirRTL {
		want = ui.RightToLeft
	}

	var f func() bool
	switch {
	case sized && !k.dark && k.dir == 0:
		f = func() bool { w := c.Size().Get().Width; return w >= lo && w < hi }
	case !sized && k.dark && k.dir == 0:
		f = func() bool { return c.Theme().Dark }
	case !sized && !k.dark && k.dir != 0:
		f = func() bool { return c.Direction() == want }
	default:
		f = func() bool {
			if sized {
				if w := c.Size().Get().Width; w < lo || w >= hi {
					return false
				}
			}
			if k.dark && !c.Theme().Dark {
				return false
			}
			return k.dir == 0 || c.Direction() == want
		}
	}
	v.conds[k] = f
	return f
}

// hiddenFunc resolves hidden/block/flex across layers: the last layer that
// applies and sets a display wins, as in the CSS cascade.
func (v *viewport) hiddenFunc(p *plan) func() bool {
	if f, ok := v.hiddens[p]; ok {
		return f
	}
	type step struct {
		f    func() bool
		hide bool
	}
	steps := make([]step, len(p.disp))
	for i, d := range p.disp {
		if d.key != (layerKey{}) {
			steps[i].f = v.cond(d.key)
		}
		steps[i].hide = d.hide
	}
	f := func() bool {
		hidden := false
		for _, st := range steps {
			if st.f == nil || st.f() {
				hidden = st.hide
			}
		}
		return hidden
	}
	if p.cached {
		v.hiddens[p] = f
	}
	return f
}
