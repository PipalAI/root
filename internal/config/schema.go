package config

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/PipalAI/pipal-root/internal/version"
)

// Problems lists the diagnostics for a configuration in reporting order.
type Problems []string

// Error returns one diagnostic per line.
func (p Problems) Error() string {
	return strings.Join(p, "\n")
}

// Validate checks a decoded TOML document against the supported schema.
// It returns a zero Config and all detected problems if validation fails.
func Validate(values map[string]any) (Config, error) {
	var c Config
	var p Problems
	if _, ok := values["schema_version"]; !ok {
		p.add("schema_version", "required key is missing.")
	}
	m, exists := values["machine"]
	if t, ok := m.(map[string]any); ok || !exists {
		if _, ok := t["developer"]; !ok {
			p.add("machine.developer", "required key is missing.")
		}
	}
	c.readTable(values, "", c.fields(), &p)
	if len(p) > 0 {
		return Config{}, p
	}
	return c, nil
}

type field struct {
	name     string
	flag     *bool
	children []field
}

// Field order breaks ties between equally close spelling suggestions.
func (c *Config) fields() []field {
	return []field{
		{name: "schema_version"},
		{name: "machine", children: []field{
			{name: "developer"},
			{name: "create_developer", flag: &c.CreateDeveloper},
		}},
		{name: "shell", children: []field{{name: "path_block", flag: &c.PathBlock}}},
		{name: "agents", children: []field{{name: "codex", flag: &c.Codex}}},
		{name: "baseline", children: []field{
			{name: "ssh", flag: &c.SSH},
			{name: "firewall", flag: &c.Firewall},
			{name: "tuning", flag: &c.Tuning},
			{name: "tailscale", flag: &c.Tailscale},
		}},
		{name: "docker", children: []field{{name: "rootless", flag: &c.DockerRootless}}},
	}
}

var bareKey = regexp.MustCompile("^[A-Za-z0-9_-]+$")

func keyPath(prefix, key string) string {
	if !bareKey.MatchString(key) {
		key = strconv.Quote(key)
	}
	if prefix == "" {
		return key
	}
	return prefix + "." + key
}

func (p *Problems) add(path, message string) {
	*p = append(*p, path+": "+message)
}

func (c *Config) readTable(table map[string]any, parent string, fields []field, p *Problems) {
	for _, k := range slices.Sorted(maps.Keys(table)) {
		path, v := keyPath(parent, k), table[k]
		i := slices.IndexFunc(fields, func(f field) bool { return f.name == k })
		if i < 0 {
			unknown(path, v, suggestion(fields, parent, k), p)
			continue
		}
		f := fields[i]
		switch {
		case f.children != nil:
			if child, ok := v.(map[string]any); ok {
				c.readTable(child, path, f.children, p)
			} else {
				p.add(path, "expected a TOML table.")
			}
		case f.flag != nil:
			if b, ok := v.(bool); ok {
				*f.flag = b
			} else {
				p.add(path, "expected a boolean.")
			}
		case path == "schema_version":
			if n, ok := v.(int64); !ok || n != version.ConfigSchemaVersion {
				p.add(path, fmt.Sprintf("expected integer %d.", version.ConfigSchemaVersion))
			}
		case path == "machine.developer":
			name, ok := v.(string)
			if !ok {
				p.add(path, "expected a string.")
			} else if err := DeveloperName(name); err != nil {
				*p = append(*p, err.Error())
			} else {
				c.Developer = name
			}
		}
	}
}

func suggestion(fields []field, parent, key string) string {
	hint := ""
	best := min(3, (len(key)+1)/2)
	for _, other := range fields {
		if distance := editDistance(key, other.name); distance <= best {
			hint = " Did you mean " + keyPath(parent, other.name) + "?"
			best = distance - 1
		}
	}
	return hint
}

// Report every unknown leaf, or the table's own path when it is empty.
func unknown(path string, value any, hint string, problems *Problems) {
	if table, ok := value.(map[string]any); ok && len(table) > 0 {
		for _, key := range slices.Sorted(maps.Keys(table)) {
			unknown(keyPath(path, key), table[key], hint, problems)
		}
		return
	}
	problems.add(path, "unknown key."+hint)
}

func editDistance(a, b string) int {
	if len(a) > 2*len(b)+3 {
		return len(a)
	}
	row := make([]int, len(b)+1)
	for j := range row {
		row[j] = j
	}
	for i := 0; i < len(a); i++ {
		prev := row[0]
		row[0] = i + 1
		for j := 0; j < len(b); j++ {
			cost := 0
			if a[i] != b[j] {
				cost = 1
			}
			old := row[j+1]
			row[j+1] = min(old+1, row[j]+1, prev+cost)
			prev = old
		}
	}
	return row[len(b)]
}
