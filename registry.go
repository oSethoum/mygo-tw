package tw

import (
	"maps"
	"slices"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FontSize is a text-<name> size: Size in DIPs and LineHeight as a multiple of
// it, as MyGo's s.LineHeight takes it.
type FontSize struct{ Size, LineHeight float32 }

// Config is the app-wide setup. The zero value is valid. Set it with
// Configure, or add to it piece by piece with the Register functions; either
// way it is global, shared by every window, and clears the caches.
type Config struct {
	// Spacing is the size in DIPs of one Tailwind spacing unit (p-1, gap-1,
	// w-1, ...). Default 4, the same as MyGo's Theme.Spacing.
	Spacing float32
	// Rem is the size in DIPs of 1rem, used by arbitrary values. Default 16.
	Rem float32

	// Colors adds colors by name, without the utility prefix: "brand-500"
	// makes bg-brand-500, text-brand-500, border-brand-500, ring-brand-500,
	// from-brand-500 ... A color can be a theme token or an s.LightDark pair.
	Colors map[string]s.Color
	// Fonts maps font-<name> to a font family: {"sans": "Inter"} makes
	// font-sans use s.Font("Inter"). Families come from the system or from
	// ui.RegisterFont (see RegisterFontFile). "mono" is "monospace" unless set.
	Fonts map[string]string
	// FontSizes adds text-<name> sizes: {"display": {48, 1.1}}.
	FontSizes map[string]FontSize
	// Radii adds rounded-<name>: {"card": 12}.
	Radii map[string]float32
	// Shadows adds shadow-<name>: {"card": {{Y: 1, Blur: 3, Color: ...}}}.
	Shadows map[string][]s.BoxShadow
	// Space adds named sizes for every spacing utility (p-, m-, gap-, w-, h-,
	// inset-, ...): {"gutter": 24} makes p-gutter.
	Space map[string]float32
	// Screens adds or moves breakpoints, by name and minimum width in DIPs:
	// {"tablet": 900} makes tablet: and max-tablet:. The defaults are sm 640,
	// md 768, lg 1024, xl 1280 and 2xl 1536.
	Screens map[string]float32
	// Classes defines component classes, as Tailwind's @apply does:
	// {"btn": "px-4 py-2 rounded-md bg-accent text-accent-text"}. A variant in
	// front of the name goes to each class: hover:btn.
	Classes map[string]string

	// MaxCached bounds the number of distinct class strings kept. Classes
	// built from changing values (fmt.Sprintf) would otherwise grow the cache
	// without end. Default 4096; past it, strings are parsed on every call.
	MaxCached int
	// OnUnsupported, if set, is called once for each class string that has
	// classes tw cannot express. Use it in development to log them.
	OnUnsupported func(classes string, unsupported []string)

	// filled in by normalize
	screenIdx map[string]uint8
	screenW   []float32 // ascending
}

var defaultScreens = map[string]float32{"sm": 640, "md": 768, "lg": 1024, "xl": 1280, "2xl": 1536}

func (c Config) normalize() Config {
	if c.Spacing <= 0 {
		c.Spacing = 4
	}
	if c.Rem <= 0 {
		c.Rem = 16
	}
	if c.MaxCached <= 0 {
		c.MaxCached = 4096
	}
	type sc struct {
		name string
		w    float32
	}
	var list []sc
	merged := map[string]float32{}
	for k, v := range defaultScreens {
		merged[k] = v
	}
	for k, v := range c.Screens {
		if v > 0 {
			merged[k] = v
		}
	}
	for k, v := range merged {
		list = append(list, sc{k, v})
	}
	slices.SortFunc(list, func(a, b sc) int {
		if a.w < b.w {
			return -1
		}
		if a.w > b.w {
			return 1
		}
		if a.name < b.name {
			return -1
		}
		if a.name > b.name {
			return 1
		}
		return 0
	})
	c.screenIdx = make(map[string]uint8, len(list))
	c.screenW = make([]float32, len(list))
	for i, e := range list {
		c.screenIdx[e.name] = uint8(i + 1)
		c.screenW[i] = e.w
	}
	return c
}

func (c Config) clone() Config {
	c.Colors = maps.Clone(c.Colors)
	c.Fonts = maps.Clone(c.Fonts)
	c.FontSizes = maps.Clone(c.FontSizes)
	c.Classes = maps.Clone(c.Classes)
	c.Radii = maps.Clone(c.Radii)
	c.Space = maps.Clone(c.Space)
	c.Screens = maps.Clone(c.Screens)
	if c.Shadows != nil {
		m := make(map[string][]s.BoxShadow, len(c.Shadows))
		for k, v := range c.Shadows {
			m[k] = slices.Clone(v)
		}
		c.Shadows = m
	}
	return c
}

var (
	regMu sync.Mutex
	base  Config // what was configured, before normalize
)

// Configure replaces the whole setup and clears every cache. Call it once at
// startup, before the first window opens; to add to what is there, use the
// Register functions.
func Configure(c Config) {
	regMu.Lock()
	defer regMu.Unlock()
	base = c.clone()
	cur.Store(&state{cfg: base.clone().normalize()})
}

func update(f func(*Config)) {
	regMu.Lock()
	defer regMu.Unlock()
	c := base.clone()
	f(&c)
	base = c
	cur.Store(&state{cfg: c.clone().normalize()})
}

// RegisterColor makes name usable in bg-, text-, border-, ring-, from-, via-
// and to-: RegisterColor("brand-500", s.Hex("#7c3aed")).
func RegisterColor(name string, c s.Color) {
	update(func(cfg *Config) {
		if cfg.Colors == nil {
			cfg.Colors = map[string]s.Color{}
		}
		cfg.Colors[name] = c
	})
}

// RegisterColors is RegisterColor for many at once.
func RegisterColors(colors map[string]s.Color) {
	update(func(cfg *Config) {
		if cfg.Colors == nil {
			cfg.Colors = map[string]s.Color{}
		}
		for k, v := range colors {
			cfg.Colors[k] = v
		}
	})
}

// RegisterFont makes font-<name> use s.Font(family).
func RegisterFont(name, family string) {
	update(func(cfg *Config) {
		if cfg.Fonts == nil {
			cfg.Fonts = map[string]string{}
		}
		cfg.Fonts[name] = family
	})
}

// RegisterFontFile registers the font's bytes with MyGo (ui.RegisterFont) as
// family and makes font-<name> use it.
//
//	//go:embed Inter.ttf
//	var inter []byte
//	tw.RegisterFontFile("sans", "Inter", inter)
func RegisterFontFile(name, family string, data []byte) error {
	if err := ui.RegisterFont(data, family); err != nil {
		return err
	}
	RegisterFont(name, family)
	return nil
}

// RegisterFontSize adds text-<name>.
func RegisterFontSize(name string, size, lineHeight float32) {
	update(func(cfg *Config) {
		if cfg.FontSizes == nil {
			cfg.FontSizes = map[string]FontSize{}
		}
		cfg.FontSizes[name] = FontSize{size, lineHeight}
	})
}

// RegisterRadius adds rounded-<name>.
func RegisterRadius(name string, dips float32) {
	update(func(cfg *Config) {
		if cfg.Radii == nil {
			cfg.Radii = map[string]float32{}
		}
		cfg.Radii[name] = dips
	})
}

// RegisterShadow adds shadow-<name>.
func RegisterShadow(name string, shadows ...s.BoxShadow) {
	update(func(cfg *Config) {
		if cfg.Shadows == nil {
			cfg.Shadows = map[string][]s.BoxShadow{}
		}
		cfg.Shadows[name] = shadows
	})
}

// RegisterSpace adds a named size for p-, m-, gap-, w-, h-, inset- and the rest.
func RegisterSpace(name string, dips float32) {
	update(func(cfg *Config) {
		if cfg.Space == nil {
			cfg.Space = map[string]float32{}
		}
		cfg.Space[name] = dips
	})
}

// RegisterScreen adds a breakpoint: RegisterScreen("tablet", 900) makes
// tablet: and max-tablet:.
func RegisterScreen(name string, minWidth float32) {
	update(func(cfg *Config) {
		if cfg.Screens == nil {
			cfg.Screens = map[string]float32{}
		}
		cfg.Screens[name] = minWidth
	})
}

// RegisterClass defines a component class: RegisterClass("btn", "px-4 py-2
// rounded-md bg-accent"). It may use variants and other registered classes.
func RegisterClass(name, classes string) {
	update(func(cfg *Config) {
		if cfg.Classes == nil {
			cfg.Classes = map[string]string{}
		}
		cfg.Classes[name] = classes
	})
}
