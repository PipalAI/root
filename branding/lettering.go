package main

import (
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

//go:embed lettering.json
var frozen []byte

// Each font's axis filename suffix, HarfBuzz settings and pinned WOFF2 digest.
var fonts = map[string][3]string{
	"fraunces":       {"opsz", "wght=550,opsz=26.4", "7234ed860a9cc83045413c4faee63c960a8f2d1917adcf728119307d56e0d783"},
	"inter":          {"standard", "wght=450,opsz=16", "2c295d99e26dcf357d4d01bcf270fd6924b600c9a13dd8c363ef114f4c6976fa"},
	"jetbrains-mono": {"wght", "wght=450", "18be452724bfdc236c074ca94a249a7f41a86752c7d04ab258ce9ed5651f6a7e"},
}

// Keep the frozen outline format, including decimal coordinates and [x,y,path] tuples.
type decimal float64

func (n decimal) MarshalJSON() ([]byte, error) {
	s := strconv.FormatFloat(float64(n), 'f', -1, 64)
	if !strings.Contains(s, ".") {
		s += ".0"
	}
	return []byte(s), nil
}

type glyph struct {
	X, Y float64
	Path string
}

func (g glyph) MarshalJSON() ([]byte, error) {
	return json.Marshal([]any{decimal(g.X), decimal(g.Y), g.Path})
}

func (g *glyph) UnmarshalJSON(data []byte) error {
	fields := []any{&g.X, &g.Y, &g.Path}
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	if len(fields) != 3 || g.Path == "" {
		return fmt.Errorf("invalid glyph")
	}
	return nil
}

type run struct {
	Text     string  `json:"text"`
	Advance  decimal `json:"advance"`
	Tracking float64 `json:"tracking_em"`
	Glyphs   []glyph `json:"glyphs"`
}

type runs struct {
	Name    run `json:"name"`
	Tagline run `json:"tagline"`
	First   run `json:"social-first"`
	Second  run `json:"social-second"`
	Command run `json:"command"`
}

func lettering(dir string) (runs, []byte, error) {
	var doc struct {
		Recipe string `json:"recipe"`
		Runs   runs   `json:"runs"`
	}
	lines := map[string][3]any{}
	for _, line := range []struct {
		key, text, family string
		tracking          float64
		target            *run
	}{
		{"name", "Pipal Root", "fraunces", -.022, &doc.Runs.Name},
		{"tagline", "Your machine. Always on.", "inter", 0, &doc.Runs.Tagline},
		{"social-first", "An open-source tool for your", "inter", 0, &doc.Runs.First},
		{"social-second", "personal Ubuntu development server.", "inter", 0, &doc.Runs.Second},
		{"command", "$ pipal-root doctor", "jetbrains-mono", 0, &doc.Runs.Command},
	} {
		lines[line.key] = [3]any{line.text, line.family, line.tracking}
		if dir == "" {
			continue
		}
		font := fonts[line.family]
		path := filepath.Join(dir, line.family, "files", line.family+"-latin-"+font[0]+"-normal.woff2")
		data, err := os.ReadFile(path)
		if err != nil {
			return runs{}, nil, err
		}
		if fmt.Sprintf("%x", sha256.Sum256(data)) != font[2] {
			return runs{}, nil, fmt.Errorf("unexpected SHA-256 for %s. See BRAND.md", path)
		}
		cmd := exec.Command("hb-view", "--face-loader=ft", "--font-funcs=ft", "--draw", "--logical", "--font-size=1000",
			"--variations="+font[1], "--margin=0", "--background=none", "-O", "svg", path, line.text)
		cmd.Stderr = os.Stderr
		svg, err := cmd.Output()
		if err != nil {
			return runs{}, nil, err
		}
		*line.target, err = outline(svg, line.text, line.tracking)
		if err != nil {
			return runs{}, nil, err
		}
	}
	recipe, err := json.Marshal([]any{fonts, lines})
	if err != nil {
		return runs{}, nil, err
	}
	id := fmt.Sprintf("%x", sha256.Sum256(recipe))
	if dir == "" {
		if err := json.Unmarshal(frozen, &doc); err != nil {
			return runs{}, nil, err
		}
		if doc.Recipe != id {
			return runs{}, nil, fmt.Errorf("lettering recipe changed. Regenerate with --fonts")
		}
	}
	doc.Recipe = id
	data, err := json.MarshalIndent(doc, "", "  ")
	return doc.Runs, append(data, '\n'), err
}

// HarfBuzz emits glyph definitions and a positioned use for every character,
// including spaces. Apply tracking before dropping empty paths.
func outline(svg []byte, text string, tracking float64) (run, error) {
	type element struct {
		XMLName  xml.Name
		ID       string    `xml:"id,attr"`
		Path     string    `xml:"d,attr"`
		X        float64   `xml:"x,attr"`
		Y        float64   `xml:"y,attr"`
		Ref      string    `xml:"href,attr"`
		Children []element `xml:",any"`
	}
	var doc struct {
		Width    decimal   `xml:"width,attr"`
		Children []element `xml:",any"`
	}
	if err := xml.Unmarshal(svg, &doc); err != nil {
		return run{}, err
	}
	decimals := regexp.MustCompile(`-?\d+\.\d+`)
	definitions := map[string]string{}
	var uses []element
	var visit func(string, []element)
	visit = func(parent string, elements []element) {
		for _, e := range elements {
			switch e.XMLName.Local {
			case "path":
				if parent != "" {
					definitions[parent] = decimals.ReplaceAllStringFunc(e.Path, func(value string) string {
						n, _ := strconv.ParseFloat(value, 64)
						return number(n, 1)
					})
				}
			case "use":
				uses = append(uses, e)
			}
			visit(e.ID, e.Children)
		}
	}
	visit("", doc.Children)
	if len(uses) == 0 || doc.Width <= 0 {
		return run{}, fmt.Errorf("missing text in hb-view output")
	}
	result := run{Text: text, Advance: doc.Width, Tracking: float64(len(uses)-1) * tracking}
	for i, u := range uses {
		if path := definitions[strings.TrimPrefix(u.Ref, "#")]; path != "" {
			result.Glyphs = append(result.Glyphs, glyph{u.X + float64(i)*tracking*1000, u.Y - uses[0].Y, path})
		}
	}
	if len(result.Glyphs) == 0 {
		return run{}, fmt.Errorf("missing outlines in hb-view output")
	}
	return result, nil
}
