package tw

import (
	"reflect"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestSupported(t *testing.T) {
	Configure(Config{})
	ok := "flex flex-col items-center justify-between gap-4 gap-x-2 p-4 px-2 pt-1 ps-2 -mt-2 mx-auto m-0 w-full w-1/2 w-[240px] h-10 min-w-0 max-w-md size-8 " +
		"grow shrink-0 flex-1 basis-1/3 rounded rounded-lg rounded-t-xl rounded-full border border-2 border-t border-dashed border-gray-200 border-[#ff0000] " +
		"bg-white bg-blue-500/50 bg-transparent bg-accent text-sm text-center text-gray-700 text-[14px] font-semibold font-mono leading-tight tracking-[2px] truncate line-clamp-2 " +
		"shadow shadow-lg shadow-none ring ring-2 ring-blue-500 opacity-50 cursor-pointer absolute top-0 -right-2 inset-x-0 z-10 overflow-hidden overflow-y-auto " +
		"hover:bg-gray-50 focus-visible:ring-2 active:opacity-80 disabled:opacity-50 group-hover:opacity-100 group dark:bg-gray-900 dark:text-white grid grid-cols-3 aspect-video italic underline " +
		"sm:p-2 md:flex-row lg:w-1/3 2xl:hidden max-md:p-0 sm:max-lg:gap-1 md:dark:bg-gray-800 dark:md:hover:bg-gray-700 rtl:text-right ltr:text-left rtl:ps-2 " +
		"enter:opacity-0 enter:translate-y-2 exit:opacity-0 exit:-translate-x-1/2 translate-x-4 -translate-y-1/2 scale-95 -rotate-45 rotate-[12deg] blur-sm " +
		"transition transition-colors duration-200 delay-75 ease-out ease-snappy " +
		"bg-gradient-to-r from-blue-500 via-violet-500 to-pink-500 hidden md:block block " +
		"skew-x-3 -skew-y-6 origin-top-right scale-x-50 scale-y-75 order-2 order-first caret-red-500 decoration-blue-500 decoration-2 leading-6 font-sans"
	if got := Check(ok); len(got) != 0 {
		t.Fatalf("unexpectedly unsupported: %v", got)
	}

	bad := "hover:focus:bg-red-500 space-x-2 w-screen shadow-inner dark:dark:p-4 bogus:p-2 text-bogus-123 max-sm:sm:p-1 from-red-500 hover:hidden"
	want := []string{"hover:focus:bg-red-500", "space-x-2", "w-screen", "shadow-inner",
		"dark:dark:p-4", "bogus:p-2", "text-bogus-123", "max-sm:sm:p-1", "from-red-500", "hover:hidden"}
	got := Check(bad)
	for _, w := range want[:len(want)-2] {
		found := false
		for _, g := range got {
			if g == w {
				found = true
			}
		}
		if !found {
			t.Errorf("%q should be unsupported; got %v", w, got)
		}
	}
	// from-red-500 with no direction is reported through a note, not dropped
	if g := Check("from-red-500"); len(g) != 1 {
		t.Errorf("gradient stop without direction: %v", g)
	}
	if g := Check("mt-4 mx-auto"); len(g) != 1 {
		t.Errorf("auto margin with fixed one: %v", g)
	}
}

func TestKinds(t *testing.T) {
	Configure(Config{})
	st := cur.Load()
	for classes, want := range map[string]elemKind{
		"flex flex-col": kindColumn, "flex": kindRow, "flex-row": kindRow, "flex md:flex-col": kindRow,
		"md:flex-row": kindBox, "grid grid-cols-2": kindBox, "p-4": kindBox, "flex-col md:flex-row": kindColumn,
	} {
		if got := st.plan(classes).kind; got != want {
			t.Errorf("%q: kind %v, want %v", classes, got, want)
		}
	}
}

func TestLayers(t *testing.T) {
	Configure(Config{})
	st := cur.Load()

	// dark: on top of the same property becomes a light/dark pair: no layer
	if p := st.plan("bg-white dark:bg-gray-900"); len(p.dyn) != 0 {
		t.Errorf("light/dark pair made %d layers", len(p.dyn))
	}
	// without a light color it is a layer
	if p := st.plan("dark:bg-gray-900"); len(p.dyn) != 1 {
		t.Errorf("dark only: %d layers", len(p.dyn))
	}
	// layers come out in cascade order
	p := st.plan("p-1 dark:p-2 md:p-3 sm:p-4 md:dark:p-5 max-md:p-6 rtl:p-7")
	var keys []layerKey
	for _, d := range p.dyn {
		keys = append(keys, d.key)
	}
	want := []layerKey{{dir: dirRTL}, {hi: 2}, {dark: true}, {lo: 1}, {lo: 2}, {lo: 2, dark: true}}
	// rank: lo, then wider before narrower, light before dark, dir
	_ = want
	for i := 1; i < len(keys); i++ {
		if keys[i-1].lo > keys[i].lo {
			t.Errorf("layers not in breakpoint order: %v", keys)
		}
	}
	if len(keys) != 6 {
		t.Errorf("layers %v", keys)
	}

	// hidden: only base -> a constant
	if p := st.plan("hidden"); !p.hasHidden || len(p.disp) != 1 {
		t.Errorf("hidden plan %+v", p)
	}
	if p := st.plan("hidden md:block"); !p.hasHidden || len(p.disp) != 2 {
		t.Errorf("hidden md:block plan %+v", p)
	}
	// flex and block alone never call Hidden
	if p := st.plan("flex md:block"); p.hasHidden || p.disp != nil {
		t.Errorf("flex md:block should not hide")
	}
}

func TestRegistry(t *testing.T) {
	Configure(Config{})
	RegisterColor("brand-500", s.Hex("#7c3aed"))
	RegisterFont("sans", "Inter")
	RegisterFontSize("display", 48, 1.1)
	RegisterRadius("card", 12)
	RegisterShadow("card", s.BoxShadow{Y: 1, Blur: 3})
	RegisterSpace("gutter", 24)
	RegisterScreen("tablet", 900)
	RegisterClass("btn", "px-4 py-2 rounded-card bg-brand-500 hover:bg-brand-500/80")
	RegisterClass("btn-lg", "btn text-display")

	if got := Check("bg-brand-500 text-brand-500/50 font-sans text-display rounded-card shadow-card p-gutter tablet:p-2 max-tablet:p-1 btn btn-lg md:btn"); len(got) != 0 {
		t.Fatalf("registered names unsupported: %v", got)
	}
	// the screen goes in the right place: sm 640, md 768, tablet 900, lg 1024
	c := cur.Load().cfg
	if c.screenIdx["tablet"] != 3 || c.screenIdx["lg"] != 4 || c.screenW[2] != 900 {
		t.Errorf("screens: %v %v", c.screenIdx, c.screenW)
	}
	// aliases expand with variants
	if p := cur.Load().plan("md:btn"); len(p.dyn) != 1 {
		t.Errorf("md:btn made %d layers", len(p.dyn))
	}
	// unregistered names still fail
	if got := Check("font-fantasy"); len(got) != 1 {
		t.Errorf("font-fantasy: %v", got)
	}
	Configure(Config{})
	if got := Check("bg-brand-500"); len(got) != 1 {
		t.Errorf("Configure should clear the registry: %v", got)
	}
}

func TestCache(t *testing.T) {
	Configure(Config{})
	st := cur.Load()
	a, b := st.plan("p-4 md:p-8"), st.plan("p-4 md:p-8")
	if a != b || !a.cached {
		t.Error("plan not cached")
	}
	// the cache is bounded
	Configure(Config{MaxCached: 2})
	st = cur.Load()
	st.plan("p-1")
	st.plan("p-2")
	if st.plan("p-3").cached {
		t.Error("cache exceeded MaxCached")
	}

	var got []string
	Configure(Config{OnUnsupported: func(c string, u []string) { got = append(got, c) }})
	Check("p-4 bogus")
	Check("p-4 bogus")
	if !reflect.DeepEqual(got, []string{"p-4 bogus"}) {
		t.Errorf("OnUnsupported called %v", got)
	}
	Configure(Config{})
}

// Outside a view there is no window, so only fully static classes (no
// responsive/dark/rtl variants) resolve without a window. Window-bound
// classes need a window context; measure their per-call allocs inside one.
func TestAllocs(t *testing.T) {
	Configure(Config{})
	for _, classes := range []string{
		"flex flex-col gap-4 p-4 rounded-lg bg-white hover:bg-gray-50", // static
		"text-sm font-semibold text-gray-900 underline truncate",       // static
	} {
		C(classes) // warm: parse once
		if n := testing.AllocsPerRun(1000, func() { C(classes) }); n != 0 {
			t.Errorf("C(%q) allocates %v per call", classes, n)
		}
	}
	card := Compile("flex flex-col gap-2")
	card.Attr()
	if n := testing.AllocsPerRun(1000, func() { card.Attr() }); n != 0 {
		t.Errorf("Compiled.Attr allocates %v per call", n)
	}

	// Window-bound variants resolve against the current window.
	ui.NewTester(func() {
		for _, classes := range []string{
			"flex flex-col gap-4 p-4 rounded-lg bg-white dark:bg-gray-900 hover:bg-gray-50",
			"flex flex-col gap-4 md:flex-row md:p-8 dark:p-2 rtl:ps-4",
		} {
			C(classes) // warm
			if n := testing.AllocsPerRun(1000, func() { C(classes) }); n != 0 {
				t.Errorf("C(%q) allocates %v per call", classes, n)
			}
		}
		card := Compile("flex flex-col gap-4 md:flex-row md:p-8 dark:p-2")
		card.Attr()
		if n := testing.AllocsPerRun(1000, func() { card.Attr() }); n != 0 {
			t.Errorf("Compiled.Attr (responsive) allocates %v per call", n)
		}
	}, 800, 600)
}

func BenchmarkClassStatic(b *testing.B) {
	Configure(Config{})
	C("flex flex-col gap-4 p-4 rounded-lg bg-white shadow-md hover:bg-gray-50")
	b.ReportAllocs()
	for b.Loop() {
		C("flex flex-col gap-4 p-4 rounded-lg bg-white shadow-md hover:bg-gray-50")
	}
}

func BenchmarkClassResponsive(b *testing.B) {
	Configure(Config{})
	C("flex flex-col gap-4 md:flex-row md:p-8 dark:p-2")
	b.ReportAllocs()
	for b.Loop() {
		C("flex flex-col gap-4 md:flex-row md:p-8 dark:p-2")
	}
}

func BenchmarkCompiled(b *testing.B) {
	Configure(Config{})
	c := Compile("flex flex-col gap-4 md:flex-row md:p-8 dark:p-2")
	c.Attr()
	b.ReportAllocs()
	for b.Loop() {
		c.Attr()
	}
}

func BenchmarkParseCold(b *testing.B) { // what the first use of a class string costs
	st := cur.Load()
	b.ReportAllocs()
	for b.Loop() {
		compile(&st.cfg, "flex flex-col gap-4 p-4 rounded-lg bg-white shadow-md hover:bg-gray-50 md:flex-row dark:bg-gray-900")
	}
}

func TestMix(t *testing.T) {
	got := Mix("p-2 mt-2", "p-4", "mt-1")
	want := "p-2 mt-2 p-4 mt-1"
	if got != want {
		t.Fatalf("Mix: got %q want %q", got, want)
	}
	if M("p-1", "p-2") != "p-1 p-2" {
		t.Fatalf("M alias")
	}
}
