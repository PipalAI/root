// Command branding builds the Pipal Root artwork offline. See BRAND.md.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"html"
	"log"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// The display and small contours start at the right lip and end at the left.
// They extend above the tile so the cut stays open.
const display = `M48.3 12.6
C47.8 22.3 49 29 54.2 32.8 C59.8 36.8 66.6 35.8 72.4 38.1
C77.5 40 80.5 44.6 83.4 48.2 C78.7 45.9 75.9 42.9 71.3 42
Q66.2 40.9 67.5 43.7 C68.7 47.2 71.4 51.6 71.1 57.4
C69.3 52.9 65.8 50.1 63.4 46.1 C61.1 42.1 58.4 40.8 55.9 40.3
Q54.1 39.9 54.8 42.3 C57 48.8 55.1 54.9 58.9 58.9
C63 63.3 70.2 65.3 72.5 73 C68.6 68.5 62 66.9 57.6 63.8
Q55.7 62.5 54.4 65.5 C51.3 72.8 44.6 78 43.4 84.8
C42.3 77.7 46.4 71.2 48.6 64.6 C50.9 58 49.6 53.4 47 48.5
Q45.9 46.5 44 48.4 C40.6 51.7 39.3 56.4 35.4 60.6
C30.7 65.8 30.3 72.5 27.7 76.3 C28.2 69.3 27.7 65.7 29.8 60.6
Q30.7 58.5 28.2 59.2 C24.2 60.5 20.4 61.3 16.7 65
C19.3 58.6 24.8 56.5 29.6 53.3 C34.6 49.7 34.5 45.2 39.3 39.7
C42.1 36.3 41.4 34.6 38.9 30.3 C35.3 23.7 34.7 19.6 34.2 12.7`
const small = `M50 -4 C49 9.7 51.3 20.1 59.7 25.2 C68 30.4 77.8 26.6 85.5 33.2
C89.3 35.7 91.1 40.6 92.8 45 C84.9 43.3 76.8 40.6 69.8 39.8
Q64 38.7 65 44.7 C67.5 55.4 61.9 65.8 55.8 73.9
C51.9 82.3 46.9 87.1 43 92 C40.1 83.4 44.3 74.2 48.8 64.3
C51.7 57.7 51.2 52.3 47.9 48.1 Q45.8 45.4 43.3 49
C36.5 62.6 22.9 65.9 10.6 72.7 C13.3 60.5 25 53.1 31.5 45.2
C38.9 34.9 41 29.9 36.5 21.3 C33.4 14.8 31.5 6.5 30.1 -4`

const (
	dx, dy, zoom = -10, -17.8, 1.22
	radius       = 21
)

var palette = [][2]string{
	{"leaf-900", "#24392b"},
	{"leaf-700", "#375641"},
	{"leaf-500", "#5f7f64"},
	{"leaf-300", "#87a989"},
	{"leaf-100", "#e3ede3"},
	{"paper", "#faf7f0"},
	{"ink", "#1e2320"},
	{"ink-soft", "#4b544d"},
	{"earth", "#1b2a20"},
	{"earth-raised", "#233529"},
	{"earth-ink", "#ece7db"},
	{"earth-ink-soft", "#b9c2b4"},
	{"earth-accent", "#a6ccab"},
	{"wood-on-earth", "#a6c5a5"},
	{"leaf-on-earth", "#789b7d"},
}

func color(name string) string {
	for _, p := range palette {
		if p[0] == name {
			return p[1]
		}
	}
	panic("missing color " + name)
}

func number(n float64, precision int) string {
	return strings.TrimRight(strings.TrimRight(strconv.FormatFloat(n, 'f', precision, 64), "0"), ".")
}

func group(body string, x, y, scale float64) string {
	return fmt.Sprintf(`<g transform="translate(%s %s) scale(%s)">%s</g>`, number(x, 4), number(y, 4), number(scale, 4), body)
}

func rectangle(x, y, w, h, r int, fill string) string {
	return fmt.Sprintf(`<rect x="%d" y="%d" width="%d" height="%d" rx="%d" fill="%s"/>`, x, y, w, h, r, color(fill))
}

func filled(path, fill string) string {
	return fmt.Sprintf(`<path fill="%s" d="%s"/>`, color(fill), path)
}

type point struct{ x, y float64 }

func (p point) String() string { return number(p.x, 5) + " " + number(p.y, 5) }

// Clip the first curve at y=0 by de Casteljau subdivision.
func atRim(curve []point) []point {
	right := func(t float64) []point {
		q := slices.Clone(curve)
		for n := len(q) - 1; n > 0; n-- {
			for i := range n {
				a, b := q[i], q[i+1]
				q[i] = point{a.x + (b.x-a.x)*t, a.y + (b.y-a.y)*t}
			}
		}
		return q
	}
	lo, hi := 0.0, 1.0
	for range 48 {
		mid := (lo + hi) / 2
		if right(mid)[0].y >= 0 {
			hi = mid
		} else {
			lo = mid
		}
	}
	return right(hi)
}

func cutAtRim(tiny bool) string {
	path := display
	if tiny {
		path = small
	}
	tokens := regexp.MustCompile(`[MCQL]|-?\d+(?:\.\d+)?`).FindAllString(path, -1)
	next := func() point {
		x, errX := strconv.ParseFloat(tokens[0], 64)
		y, errY := strconv.ParseFloat(tokens[1], 64)
		if errX != nil || errY != nil {
			panic("invalid contour")
		}
		tokens = tokens[2:]
		if tiny {
			return point{x, y}
		}
		return point{zoom*x + dx, zoom*y + dy}
	}
	if tokens[0] != "M" {
		panic("contour must begin with M")
	}
	tokens = tokens[1:]
	start := next()
	var result strings.Builder
	for len(tokens) > 0 {
		command := tokens[0]
		tokens = tokens[1:]
		curve := []point{start}
		for range map[string]int{"L": 1, "Q": 2, "C": 3}[command] {
			curve = append(curve, next())
		}
		if result.Len() == 0 {
			curve = atRim(curve)
			result.WriteString("M" + curve[0].String())
		}
		if len(tokens) == 0 {
			slices.Reverse(curve)
			curve = atRim(curve)
			slices.Reverse(curve)
		}
		result.WriteString(command)
		for i, p := range curve[1:] {
			if i > 0 {
				result.WriteByte(' ')
			}
			result.WriteString(p.String())
		}
		start = curve[len(curve)-1]
	}
	return result.String()
}

func core(ink string, tiny bool, tile string) string {
	if tile != "" {
		channel := filled(cutAtRim(tiny)+"Z", ink)
		if !tiny {
			// Preserve the original display curve transform inside the tile.
			path := filled(strings.Join(strings.Fields(display), " ")+"Z", ink)
			channel = `<svg width="100" height="100" viewBox="0 0 100 100" overflow="hidden">` + group(path, dx, dy, zoom) + "</svg>"
		}
		return rectangle(0, 0, 100, 100, radius, tile) + channel
	}
	perimeter := fmt.Sprintf("H%[1]dA%[1]d %[1]d 0 0 0 0 %[1]dV%[2]dA%[1]d %[1]d 0 0 0 %[1]d 100"+
		"H%[2]dA%[1]d %[1]d 0 0 0 100 %[2]dV%[1]dA%[1]d %[1]d 0 0 0 %[2]d 0Z", radius, 100-radius)
	return group(filled(cutAtRim(tiny)+perimeter, ink), 5, 5, .9)
}

func (r run) line(x, y, size float64, ink string, center bool) string {
	scale := size / 1000
	if center {
		x -= (float64(r.Advance)*scale + r.Tracking*size) / 2
	}
	var paths strings.Builder
	for _, g := range r.Glyphs {
		fmt.Fprintf(&paths, `<path transform="translate(%s %s)" d="%s"/>`, number(g.X, 4), number(g.Y, 4), g.Path)
	}
	return group(`<g fill="`+color(ink)+`">`+paths.String()+"</g>", x, y, scale)
}

func (r runs) lockup(dark, stacked bool) string {
	wood, ink, sub := "leaf-700", "ink", "ink-soft"
	if dark {
		wood, ink, sub = "wood-on-earth", "earth-ink", "earth-ink-soft"
	}
	sign := core(wood, false, "")
	if stacked {
		return group(sign, 62, 25, 1.16) + r.Name.line(120, 187, 37.5, ink, true) + r.Tagline.line(120, 211, 12.1, sub, true)
	}
	return group(sign, 2, 4, .97) + r.Name.line(110, 61, 60, ink, false) + r.Tagline.line(113.2, 95, 18.5, sub, false)
}

type art struct {
	name                  string
	width, height, pixels int
	title, body           string
}

func artwork(r runs) []art {
	title := r.Name.Text + ". " + r.Tagline.Text
	var all []art
	for _, dark := range []bool{false, true} {
		theme, mark, ink, tile := "light", "mark-light", "leaf-700", "leaf-100"
		if dark {
			theme, mark, ink, tile = "dark", "mark", "earth-accent", "earth-raised"
		}
		for _, tiny := range []bool{false, true} {
			suffix, width := "", 512
			if tiny {
				suffix, width = "-small", 24
			}
			all = append(all, art{mark + suffix, 100, 100, width, "Pipal Root mark", core(ink, tiny, "")},
				art{"icon-" + theme + suffix, 100, 100, width, "Pipal Root icon", core(ink, tiny, tile)})
		}
		all = append(all, art{"lockup-" + theme, 405, 107, 810, title, r.lockup(dark, false)},
			art{"lockup-" + theme + "-stacked", 240, 240, 480, title, r.lockup(dark, true)})
	}
	social := rectangle(0, 0, 1200, 630, 0, "paper") + rectangle(704, 0, 496, 630, 0, "earth") +
		group(core("earth-accent", false, ""), 748, 111, 4.08) + r.Name.line(57, 276, 119, "ink", false) +
		r.Tagline.line(62.5, 355, 37, "ink-soft", false) + r.First.line(66, 508, 26, "ink-soft", false) +
		r.Second.line(66, 546, 26, "ink-soft", false)
	banner := rectangle(0, 0, 960, 240, 0, "earth") + rectangle(580, 0, 380, 240, 0, "earth-raised") +
		group(r.lockup(true, false), 41, 54, 1.23) + r.Command.line(626, 128, 23, "earth-accent", false)
	return append(all, art{"favicon", 100, 100, 32, "Pipal Root", core("leaf-700", true, "leaf-100")},
		art{"social-card", 1200, 630, 1200, title + " " + r.First.Text + " " + r.Second.Text, social},
		art{"terminal-banner", 960, 240, 960, title + " Example command: " + strings.TrimPrefix(r.Command.Text, "$ ") + ".", banner})
}

func generate(out, fonts, renderer string, check bool) error {
	letters, data, err := lettering(fonts)
	if err != nil {
		return err
	}
	var css strings.Builder
	css.WriteString(":root {\n")
	for _, p := range palette {
		fmt.Fprintf(&css, "  --pipal-root-%s: %s;\n", p[0], p[1])
	}
	css.WriteString("}\n")
	files := map[string][]byte{"lettering.json": data, "palette.css": []byte(css.String())}
	for _, a := range artwork(letters) {
		svg := fmt.Appendf(nil, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-labelledby="title">
<title id="title">%s</title>
%s
</svg>
`, a.width, a.height, a.width, a.height, html.EscapeString(a.title), a.body)
		files["svg/"+a.name+".svg"] = svg
		if renderer != "" {
			cmd := exec.Command(renderer, "--width", strconv.Itoa(a.pixels))
			cmd.Stdin = bytes.NewReader(svg)
			cmd.Stderr = os.Stderr
			png, err := cmd.Output()
			if err != nil {
				return err
			}
			files["png/"+a.name+".png"] = png
		}
	}
	var mismatches []string
	for _, name := range slices.Sorted(maps.Keys(files)) {
		path := filepath.Join(out, name)
		existing, err := os.ReadFile(path)
		if err == nil && bytes.Equal(existing, files[name]) {
			continue
		}
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		if check {
			mismatches = append(mismatches, name)
			continue
		}
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return err
		}
		if err := os.WriteFile(path, files[name], 0644); err != nil {
			return err
		}
	}
	if len(mismatches) > 0 {
		return fmt.Errorf("missing or different outputs: %s", strings.Join(mismatches, ", "))
	}
	return nil
}

func main() {
	log.SetFlags(0)
	out := flag.String("out", "branding", "generated output directory")
	fonts := flag.String("fonts", "", "regenerate outlines from a local @fontsource-variable directory")
	renderer := flag.String("renderer", "rsvg-convert", "path to the librsvg PNG renderer")
	svgOnly := flag.Bool("svg-only", false, "omit PNG rendering")
	check := flag.Bool("check", false, "compare outputs without writing")
	flag.Parse()
	if flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	if !*svgOnly && *renderer == "" {
		log.Fatal("Brand build failed: empty renderer path")
	}
	if *svgOnly {
		*renderer = ""
	}
	if err := generate(*out, *fonts, *renderer, *check); err != nil {
		log.Fatal("Brand build failed: ", err)
	}
}
