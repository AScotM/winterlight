package main

import (
	"bufio"
	"flag"
	"fmt"
	"math"
	"math/rand"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

type Color struct{ r, g, b float64 }

func clamp(x float64) float64 { return math.Max(0, math.Min(1, x)) }
func mix(a, b Color, t float64) Color {
	t = clamp(t)
	return Color{a.r + (b.r-a.r)*t, a.g + (b.g-a.g)*t, a.b + (b.b-a.b)*t}
}
func add(a, b Color, t float64) Color {
	return Color{clamp(a.r + b.r*t), clamp(a.g + b.g*t), clamp(a.b + b.b*t)}
}
func rgb(c Color) int         { return int(clamp(c.r)*255)<<16 | int(clamp(c.g)*255)<<8 | int(clamp(c.b)*255) }
func gauss(x float64) float64 { return math.Exp(-x * x) }
func wrap(x float64) float64  { return x - math.Floor(x) }
func hash(x int) float64      { v := math.Sin(float64(x)*127.1+311.7) * 43758.5453; return wrap(v) }
func noise(x float64) float64 {
	i := int(math.Floor(x))
	f := wrap(x)
	f = f * f * (3 - 2*f)
	return hash(i)*(1-f) + hash(i+1)*f
}

type Palette struct {
	sky, horizon, aurora, accent, ice Color
	glow                              float64
}

var palettes = map[string]Palette{
	"polar":    {Color{.012, .025, .075}, Color{.10, .28, .39}, Color{.12, .95, .62}, Color{.38, .22, .85}, Color{.76, .91, 1}, 1},
	"dawn":     {Color{.055, .045, .15}, Color{.85, .35, .30}, Color{.35, .65, .95}, Color{.85, .24, .55}, Color{1, .85, .85}, .65},
	"moon":     {Color{.015, .025, .085}, Color{.18, .27, .46}, Color{.35, .55, .95}, Color{.52, .40, .85}, Color{.85, .94, 1}, .5},
	"whiteout": {Color{.22, .31, .43}, Color{.64, .75, .83}, Color{.52, .76, .85}, Color{.45, .58, .75}, Color{.95, .98, 1}, .25},
	"violet":   {Color{.045, .012, .09}, Color{.38, .15, .44}, Color{.65, .24, .95}, Color{.16, .65, .95}, Color{.89, .83, 1}, 1},
}

type Particle struct{ x, y, z, phase float64 }
type World struct {
	w, h           int
	t, wind, phase float64
	p              Palette
	snow, stars    []Particle
	pixels         []Color
	rng            *rand.Rand
	ridges         [4][]float64
	trees          []float64
}

func NewWorld(w, h, n int, seed int64, p Palette, wind float64) *World {
	r := rand.New(rand.NewSource(seed))
	a := &World{p: p, wind: wind, rng: r, phase: r.Float64() * 100}
	for i := 0; i < n; i++ {
		a.snow = append(a.snow, Particle{r.Float64(), r.Float64(), .15 + .85*r.Float64(), r.Float64() * 6.28})
	}
	for i := 0; i < 350; i++ {
		a.stars = append(a.stars, Particle{r.Float64(), r.Float64() * .62, r.Float64(), r.Float64() * 6.28})
	}
	a.resize(w, h)
	return a
}
func (a *World) resize(w, h int) {
	a.w = w
	a.h = h
	a.pixels = make([]Color, w*h*2)
	a.trees = make([]float64, w)
	for l := 0; l < 4; l++ {
		a.ridges[l] = make([]float64, w)
		for x := 0; x < w; x++ {
			u := float64(x) / float64(w)
			q := u*(7+float64(l)*2) + a.phase + float64(l)*31
			a.ridges[l][x] = .49 + float64(l)*.115 + .19*(noise(q)-.5) + .07*(noise(q*3)-.5) + .025*(noise(q*11)-.5)
		}
	}
	for x := 0; x < w; x++ {
		a.trees[x] = hash(x + int(a.phase*100))
	}
}
func (a *World) step(dt float64) {
	a.t += dt
	for i := range a.snow {
		s := &a.snow[i]
		s.x = wrap(s.x + dt*(a.wind*(.012+.045*s.z)+.018*math.Sin(a.t*.5+s.phase+s.y*7)))
		s.y += dt * (.012 + .09*s.z*s.z)
		if s.y >= 1 {
			s.y = wrap(s.y)
			s.x = a.rng.Float64()
		}
	}
}
func (a *World) light(x, y int, c Color, k float64) {
	if x >= 0 && x < a.w && y >= 0 && y < a.h*2 {
		i := y*a.w + x
		a.pixels[i] = mix(a.pixels[i], c, k)
	}
}
func (a *World) render() {
	p := a.p
	h := a.h * 2
	aspect := float64(a.w) / float64(h)
	for x := 0; x < a.w; x++ {
		u := float64(x) / float64(a.w-1)
		var ribbons [4]float64
		var folds [4]float64
		for j := 0; j < 4; j++ {
			f := float64(j)
			ribbons[j] = .18 + f*.065 + .085*math.Sin(u*8+a.t*.07+f*.7) + .035*math.Sin(u*21-a.t*.12+f)
			folds[j] = .3 + .7*math.Pow(.5+.5*math.Sin(u*53+math.Sin(u*12+a.t*.1)*3+f*2), 2)
		}
		for y := 0; y < h; y++ {
			v := float64(y) / float64(h-1)
			c := mix(p.sky, p.horizon, math.Pow(v, 2.4))
			dx := (u - .76) * aspect
			dy := v - .19
			d := math.Sqrt(dx*dx + dy*dy)
			c = add(c, p.ice, .16*gauss(d/.15))
			if d < .047 {
				c = mix(c, p.ice, .95-.12*noise(u*240+v*130))
			}
			for j := 0; j < 4; j++ {
				delta := v - ribbons[j]
				k := gauss(delta/.016)*.48 + gauss((delta+.055)/.075)*.20
				if delta > .02 {
					k *= .25
				}
				c = add(c, mix(p.aurora, p.accent, float64(j)/4), k*folds[j]*p.glow)
			}
			cloud := noise(u*9+a.t*.025+v*7) * noise(u*19-v*11-a.t*.018)
			c = mix(c, p.horizon, cloud*.22*gauss((v-.43)/.16))
			for l := 0; l < 4; l++ {
				r := a.ridges[l][x]
				if v >= r {
					depth := v - r
					base := mix(p.sky, p.horizon, .33-float64(l)*.065)
					slope := noise(u*42 + float64(l)*27 + depth*18)
					snow := gauss(depth/.045) * (.35 + .5*slope)
					c = mix(base, p.ice, snow*(.55-float64(l)*.075))
					c = mix(c, p.horizon, .28*gauss((v-.69-float64(l)*.05)/.045))
					if l == 3 {
						c = mix(c, p.ice, .15+.17*noise(u*23+v*13))
					}
				}
			}
			mist := gauss((v-.81-.025*math.Sin(u*13+a.t*.09))/.055) * (.35 + .25*noise(u*12-a.t*.035))
			c = mix(c, p.horizon, mist*.5)
			a.pixels[y*a.w+x] = c
		}
	}
	for _, s := range a.stars {
		x := int(s.x * float64(a.w-1))
		if s.y < a.ridges[0][x] {
			a.light(x, int(s.y*float64(h-1)), p.ice, (.2+.65*s.z)*(.75+.25*math.Sin(a.t*.6+s.phase)))
		}
	}
	for x := 0; x < a.w; x++ {
		if a.trees[x] > .78 {
			base := int(a.ridges[3][x]*float64(h)) + int(hash(x+73)*float64(h)*.09)
			size := int(float64(h) * (.055 + .11*hash(x+19)))
			for dy := 0; dy < size; dy++ {
				width := int(float64(dy) * .25)
				if dy%4 == 0 {
					width /= 2
				}
				for dx := -width; dx <= width; dx++ {
					a.light(x+dx, base-size+dy, mix(p.sky, p.horizon, .08), .94)
					if dy%4 == 1 && dx == -width {
						a.light(x+dx, base-size+dy, p.ice, .32)
					}
				}
			}
		}
	}
	for _, s := range a.snow {
		x := int(s.x * float64(a.w-1))
		y := int(s.y * float64(h-1))
		a.light(x, y, p.ice, .25+.7*s.z)
		if s.z > .87 {
			a.light(x, y+1, p.ice, .42)
			a.light(x-1, y, p.ice, .22)
		}
	}
}
func color(b *strings.Builder, n int, bg bool) {
	if bg {
		b.WriteString("\x1b[48;2;")
	} else {
		b.WriteString("\x1b[38;2;")
	}
	b.WriteString(strconv.Itoa(n >> 16))
	b.WriteByte(';')
	b.WriteString(strconv.Itoa(n >> 8 & 255))
	b.WriteByte(';')
	b.WriteString(strconv.Itoa(n & 255))
	b.WriteByte('m')
}
func (a *World) frame(plain bool) string {
	var b strings.Builder
	b.Grow(a.w * a.h * 38)
	if !plain {
		b.WriteString("\x1b[H")
	}
	fg, bg := -1, -1
	shades := []rune(" .:-=+*#%@")
	for y := 0; y < a.h; y++ {
		if y > 0 {
			if plain {
				b.WriteByte('\n')
			} else {
				b.WriteString("\r\n")
			}
		}
		for x := 0; x < a.w; x++ {
			c := a.pixels[y*2*a.w+x]
			d := a.pixels[(y*2+1)*a.w+x]
			if plain {
				b.WriteRune(shades[int(clamp((c.r+c.g+c.b+d.r+d.g+d.b)/6)*9)])
				continue
			}
			f, g := rgb(c), rgb(d)
			if f != fg {
				color(&b, f, false)
				fg = f
			}
			if g != bg {
				color(&b, g, true)
				bg = g
			}
			b.WriteRune('▀')
		}
	}
	if plain {
		b.WriteByte('\n')
	} else {
		b.WriteString("\x1b[0m")
	}
	return b.String()
}
func dimensions() (int, int) {
	var s struct{ rows, cols, x, y uint16 }
	_, _, e := syscall.Syscall(syscall.SYS_IOCTL, os.Stdout.Fd(), uintptr(syscall.TIOCGWINSZ), uintptr(unsafe.Pointer(&s)))
	if e == 0 && s.cols > 0 && s.rows > 0 {
		return int(s.cols), int(s.rows)
	}
	return 100, 30
}
func main() {
	w := flag.Int("width", 0, "columns, zero auto")
	h := flag.Int("height", 0, "rows, zero auto")
	fps := flag.Int("fps", 8, "frame rate")
	n := flag.Int("snow", 350, "snow particles")
	seed := flag.Int64("seed", time.Now().UnixNano(), "seed")
	preset := flag.String("preset", "polar", "polar, dawn, moon, whiteout, violet")
	speed := flag.Float64("speed", .65, "simulation speed")
	wind := flag.Float64("wind", .6, "wind")
	frames := flag.Int("frames", 0, "frame limit")
	plain := flag.Bool("plain", false, "ASCII output")
	flag.Parse()
	p, ok := palettes[*preset]
	if !ok || *w < 0 || *w > 500 || *h < 0 || *h > 200 || *fps < 1 || *fps > 60 || *n < 0 || *n > 20000 || *speed <= 0 || *speed > 10 || math.IsNaN(*speed) || math.IsNaN(*wind) || math.Abs(*wind) > 10 || *frames < 0 {
		fmt.Fprintln(os.Stderr, "Invalid configuration")
		os.Exit(2)
	}
	size := func() (int, int) {
		x, y := dimensions()
		if *w > 0 {
			x = *w
		}
		if *h > 0 {
			y = *h
		}
		return max(2, min(x, 500)), max(2, min(y, 200))
	}
	x, y := size()
	a := NewWorld(x, y, *n, *seed, p, *wind)
	out := bufio.NewWriterSize(os.Stdout, 65536)
	if *plain && *frames == 0 {
		*frames = 1
	}
	if !*plain {
		fmt.Fprint(out, "\x1b[?1049h\x1b[?25l\x1b[?7l\x1b[2J")
		out.Flush()
		defer func() { fmt.Fprint(out, "\x1b[0m\x1b[?7h\x1b[?25h\x1b[?1049l"); out.Flush() }()
	}
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sig)
	tick := time.NewTicker(time.Second / time.Duration(*fps))
	defer tick.Stop()
	for i := 0; ; i++ {
		x, y = size()
		if x != a.w || y != a.h {
			a.resize(x, y)
			if !*plain {
				fmt.Fprint(out, "\x1b[2J")
			}
		}
		a.render()
		if _, e := out.WriteString(a.frame(*plain)); e != nil {
			return
		}
		if out.Flush() != nil {
			return
		}
		if *frames > 0 && i+1 >= *frames {
			return
		}
		select {
		case <-sig:
			return
		case <-tick.C:
			a.step(*speed / float64(*fps))
		}
	}
}
