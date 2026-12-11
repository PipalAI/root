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
	c.readTable(values, "", &p)
	if len(p) > 0 {
		return Config{}, p
	}
	return c, nil
}

var fields = map[string][]string{
	"":         {"schema_version", "machine", "shell", "agents", "baseline", "docker"},
	"machine":  {"developer", "create_developer"},
	"shell":    {"path_block"},
	"agents":   {"codex"},
	"baseline": {"ssh", "firewall", "tuning", "tailscale"},
	"docker":   {"rootless"},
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

func (c *Config) readTable(table map[string]any, parent string, p *Problems) {
	for _, k := range slices.Sorted(maps.Keys(table)) {
		path := keyPath(parent, k)
		v := table[k]
		if !slices.Contains(fields[parent], k) {
			unknown(path, v, suggestion(parent, k), p)
			continue
		}
		if _, tableKey := fields[path]; tableKey {
			if child, ok := v.(map[string]any); ok {
				c.readTable(child, path, p)
			} else {
				p.add(path, "expected a TOML table.")
			}
			continue
		}
		c.readValue(path, v, p)
	}
}

func (c *Config) readValue(path string, v any, p *Problems) {
	switch path {
	case "schema_version":
		if n, ok := v.(int64); !ok || n != version.ConfigSchemaVersion {
			p.add(path, fmt.Sprintf("expected integer %d.", version.ConfigSchemaVersion))
		}
	case "machine.developer":
		name, ok := v.(string)
		if !ok {
			p.add(path, "expected a string.")
		} else if err := DeveloperName(name); err != nil {
			*p = append(*p, err.Error())
		} else {
			c.Developer = name
		}
	default:
		b, ok := v.(bool)
		if !ok {
			p.add(path, "expected a boolean.")
			return
		}
		switch path {
		case "machine.create_developer":
			c.CreateDeveloper = b
		case "shell.path_block":
			c.PathBlock = b
		case "agents.codex":
			c.Codex = b
		case "baseline.ssh":
			c.SSH = b
		case "baseline.firewall":
			c.Firewall = b
		case "baseline.tuning":
			c.Tuning = b
		case "baseline.tailscale":
			c.Tailscale = b
		case "docker.rootless":
			c.DockerRootless = b
		}
	}
}

func suggestion(parent, key string) string {
	hint := ""
	best := min(3, (len(key)+1)/2)
	for _, other := range fields[parent] {
		if distance := editDistance(key, other); distance <= best {
			hint = " Did you mean " + keyPath(parent, other) + "?"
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
