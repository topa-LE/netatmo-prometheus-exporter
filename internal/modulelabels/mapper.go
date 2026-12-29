package modulelabels

import (
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strings"
	"unicode"
)

// Mode controls the fallback behavior for unmapped module names.
type Mode string

const (
	ModeOriginal  Mode = "original"
	ModeSnakeCase Mode = "snake_case"
)

const maxMappingBytes = 1024 * 1024

var validLabel = regexp.MustCompile(
	`^[a-z0-9]+(?:_[a-z0-9]+)*$`,
)

// Mapper is immutable after construction and safe for concurrent use.
type Mapper struct {
	mode    Mode
	mapping map[string]string
}

// New creates a mapper with optional explicit module name overrides.
// Explicit mappings always take precedence over the selected mode.
func New(mode Mode, mapping map[string]string) (*Mapper, error) {
	if mode == "" {
		mode = ModeOriginal
	}

	switch mode {
	case ModeOriginal, ModeSnakeCase:
	default:
		return nil, fmt.Errorf(
			"unsupported module label mode: %q", mode,
		)
	}

	copied := make(map[string]string, len(mapping))
	targets := make(map[string]string, len(mapping))

	for source, target := range mapping {
		if strings.TrimSpace(source) == "" {
			return nil, fmt.Errorf(
				"empty source module name",
			)
		}

		if !validLabel.MatchString(target) {
			return nil, fmt.Errorf(
				"invalid module label for %q: %q",
				source, target,
			)
		}

		if previous, exists := targets[target]; exists {
			return nil, fmt.Errorf(
				"module label collision: %q and %q map to %q",
				previous, source, target,
			)
		}

		targets[target] = source
		copied[source] = target
	}

	return &Mapper{
		mode:    mode,
		mapping: copied,
	}, nil
}

// Normalize converts a module name to ASCII snake_case.
// Unsupported characters act as separators.
func Normalize(name string) string {
	var result strings.Builder
	separator := false

	for _, r := range name {
		r = unicode.ToLower(r)

		if (r >= 'a' && r <= 'z') ||
			(r >= '0' && r <= '9') {

			if separator && result.Len() > 0 {
				result.WriteByte('_')
			}

			result.WriteRune(r)
			separator = false
			continue
		}

		separator = true
	}

	return result.String()
}

// Resolve returns the configured label for a module name.
func (m *Mapper) Resolve(name string) (string, error) {
	if target, exists := m.mapping[name]; exists {
		return target, nil
	}

	if m.mode == ModeOriginal {
		return name, nil
	}

	target := Normalize(name)

	if target == "" {
		return "", fmt.Errorf(
			"module name %q cannot be normalized", name,
		)
	}

	return target, nil
}

// ResolveAll validates the complete set of module names before use.
// It rejects collisions between explicit and automatic labels.
func (m *Mapper) ResolveAll(names []string) (map[string]string, error) {
	resolved := make(map[string]string, len(names))
	targets := make(map[string]string, len(names))

	for _, name := range names {
		target, err := m.Resolve(name)
		if err != nil {
			return nil, err
		}

		if previous, exists := targets[target]; exists &&
			previous != name {

			return nil, fmt.Errorf(
				"module label collision: %q and %q map to %q",
				previous, name, target,
			)
		}

		targets[target] = name
		resolved[name] = target
	}

	return resolved, nil
}

// DecodeMapping reads a bounded JSON object containing module overrides.
// Duplicate source names and trailing JSON content are rejected.
func DecodeMapping(reader io.Reader) (map[string]string, error) {
	data, err := io.ReadAll(
		io.LimitReader(reader, maxMappingBytes+1),
	)
	if err != nil {
		return nil, err
	}

	if len(data) > maxMappingBytes {
		return nil, fmt.Errorf("module mapping exceeds size limit")
	}

	decoder := json.NewDecoder(strings.NewReader(string(data)))

	start, err := decoder.Token()
	if err != nil {
		return nil, err
	}

	if start != json.Delim('{') {
		return nil, fmt.Errorf("module mapping must be a JSON object")
	}

	mapping := make(map[string]string)

	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			return nil, err
		}

		source, ok := token.(string)
		if !ok {
			return nil, fmt.Errorf("invalid source module name")
		}

		if _, exists := mapping[source]; exists {
			return nil, fmt.Errorf(
				"duplicate source module name: %q", source,
			)
		}

		var target string
		if err := decoder.Decode(&target); err != nil {
			return nil, err
		}

		mapping[source] = target
	}

	end, err := decoder.Token()
	if err != nil {
		return nil, err
	}

	if end != json.Delim('}') {
		return nil, fmt.Errorf("invalid module mapping object")
	}

	var trailing json.RawMessage

	if err := decoder.Decode(&trailing); err != io.EOF {
		return nil, fmt.Errorf("unexpected trailing JSON content")
	}

	if _, err := New(ModeOriginal, mapping); err != nil {
		return nil, err
	}

	return mapping, nil
}
