// Package qson implements decoding of URL query params
// into JSON and Go values (using JSON struct tags).
//
// See https://golang.org/pkg/encoding/json/ for more
// details on JSON struct tags.
package qson

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

const (
	// MaxKeyDepth is the largest number of bracketed segments a key may have.
	MaxKeyDepth = 32

	// MaxArrayIndex is the largest index accepted in an indexed array key such as a[N][field].
	MaxArrayIndex = 1023
)

var (
	// ErrInvalidParam is returned when invalid data is provided to the ToJSON or Unmarshal function.
	// Specifically, this will be returned when there is no equals sign present in the URL query parameter.
	ErrInvalidParam error = errors.New("qson: invalid url query param provided")

	// ErrInvalidKey is returned when a key does not follow the name[segment]... grammar.
	ErrInvalidKey error = errors.New("qson: invalid key")

	// ErrConflict is returned when the same key is given twice, or in two different shapes.
	ErrConflict error = errors.New("qson: conflicting values")

	// ErrInvalidEscape is returned when a key or value has an invalid percent escape.
	ErrInvalidEscape error = errors.New("qson: invalid escape")

	canonicalIndex = regexp.MustCompile(`^(0|[1-9][0-9]*)$`)
	jsonNumber     = regexp.MustCompile(`^-?(0|[1-9][0-9]*)(\.[0-9]+)?([eE][+-]?[0-9]+)?$`)
	forcedString   = regexp.MustCompile(`^"[^"\\]*"$`)
)

// Unmarshal will take a dest along with URL
// query params and attempt to first turn the query params
// into JSON and then unmarshal those into the dest variable
func Unmarshal(dst interface{}, query string) error {
	b, err := ToJSON(query)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, dst)
}

// ToJSON will turn a query string like:
//
//	cat=1&bar%5Bone%5D%5Btwo%5D=2&bar[one][red]=112
//
// Into a JSON object with all the data merged. Eg the example above would output:
//
//	{"bar":{"one":{"red":112,"two":2}}}
//
// Each pair is split on its first "=", and the key and value are each
// URL-decoded exactly once. Keys follow the grammar name[segment]...,
// where a[]=v appends to an array, a[N][field]=v writes element N of an
// array of tables, and any other segment is a table key. Values are
// literal strings, except for a JSON number, true, false, null, a
// "quoted" string with no quote or backslash inside, and an exact {} or [].
//
// Repeated keys, keys given in two shapes, malformed keys and invalid
// indexes return an error. Errors name the key but never the value.
func ToJSON(query string) ([]byte, error) {
	root := newTable()
	for _, part := range strings.Split(query, "&") {
		if part == "" {
			continue
		}
		if err := addPair(root, part); err != nil {
			return nil, err
		}
	}

	out, err := root.build("")
	if err != nil {
		return nil, err
	}
	return json.Marshal(out)
}

// nodeKind is the shape of a value in the tree that ToJSON builds.
type nodeKind int

const (
	leafNode nodeKind = iota
	tableNode
	appendNode
	indexedNode
)

// node is one value in the tree that ToJSON builds before marshalling.
type node struct {
	kind    nodeKind
	value   interface{}
	table   map[string]*node
	items   []interface{}
	indexed map[int]*node
}

// newTable returns an empty table node.
func newTable() *node {
	return &node{kind: tableNode, table: map[string]*node{}}
}

// addPair parses one key=value pair and inserts it into root.
func addPair(root *node, part string) error {
	idx := strings.Index(part, "=")
	if idx == -1 {
		key, err := url.QueryUnescape(part)
		if err != nil {
			return fmt.Errorf("%w: missing '=' in pair", ErrInvalidParam)
		}
		return fmt.Errorf("%w: missing '=' for key %q", ErrInvalidParam, key)
	}

	key, err := url.QueryUnescape(part[:idx])
	if err != nil {
		return fmt.Errorf("%w in key", ErrInvalidEscape)
	}
	rawValue, err := url.QueryUnescape(part[idx+1:])
	if err != nil {
		return fmt.Errorf("%w in value for key %q", ErrInvalidEscape, key)
	}

	path, err := parseKey(key)
	if err != nil {
		return err
	}

	return insert(root, path, typedValue(rawValue), key)
}

// parseKey splits a decoded key into its name and segments, and checks it
// against the key grammar.
func parseKey(key string) ([]string, error) {
	name, rest := key, ""
	if i := strings.IndexByte(key, '['); i >= 0 {
		name, rest = key[:i], key[i:]
	}
	if name == "" {
		return nil, fmt.Errorf("%w %q: empty name", ErrInvalidKey, key)
	}
	if strings.ContainsRune(name, ']') {
		return nil, fmt.Errorf("%w %q: unbalanced brackets", ErrInvalidKey, key)
	}

	segments := []string{}
	for rest != "" {
		if rest[0] != '[' {
			return nil, fmt.Errorf("%w %q: unbalanced brackets", ErrInvalidKey, key)
		}
		end := strings.IndexByte(rest, ']')
		if end == -1 {
			return nil, fmt.Errorf("%w %q: unbalanced brackets", ErrInvalidKey, key)
		}
		segment := rest[1:end]
		if strings.ContainsRune(segment, '[') {
			return nil, fmt.Errorf("%w %q: unbalanced brackets", ErrInvalidKey, key)
		}
		segments = append(segments, segment)
		if len(segments) > MaxKeyDepth {
			return nil, fmt.Errorf("%w %q: more than %d segments", ErrInvalidKey, key, MaxKeyDepth)
		}
		rest = rest[end+1:]
	}

	for i, segment := range segments {
		last := i == len(segments)-1
		if segment == "" && !last {
			return nil, fmt.Errorf("%w %q: [] must be the last segment", ErrInvalidKey, key)
		}
		if last || !isCanonicalIndex(segment) {
			continue
		}
		next := segments[i+1]
		if next == "" || isCanonicalIndex(next) {
			return nil, fmt.Errorf("%w %q: an array index must be followed by a field name", ErrInvalidKey, key)
		}
		if _, err := arrayIndex(segment); err != nil {
			return nil, fmt.Errorf("%w %q: %s", ErrInvalidKey, key, err.Error())
		}
	}

	return append([]string{name}, segments...), nil
}

// isCanonicalIndex reports whether a segment is a decimal index with no leading zeros.
func isCanonicalIndex(segment string) bool {
	return canonicalIndex.MatchString(segment)
}

// arrayIndex converts a canonical index segment to an int, refusing values above MaxArrayIndex.
func arrayIndex(segment string) (int, error) {
	if len(segment) > len(strconv.Itoa(MaxArrayIndex)) {
		return 0, fmt.Errorf("array index above %d", MaxArrayIndex)
	}
	n, err := strconv.Atoi(segment)
	if err != nil || n > MaxArrayIndex {
		return 0, fmt.Errorf("array index above %d", MaxArrayIndex)
	}
	return n, nil
}

// typedValue converts a decoded value to its JSON value.
func typedValue(raw string) interface{} {
	switch raw {
	case "true":
		return true
	case "false":
		return false
	case "null":
		return nil
	case "{}":
		return map[string]interface{}{}
	case "[]":
		return []interface{}{}
	}

	if jsonNumber.MatchString(raw) {
		var f float64
		if err := json.Unmarshal([]byte(raw), &f); err == nil {
			return f
		}
		return raw
	}

	if forcedString.MatchString(raw) {
		return raw[1 : len(raw)-1]
	}

	return raw
}

// insert places value at path inside table, refusing conflicts.
func insert(table *node, path []string, value interface{}, key string) error {
	name, rest := path[0], path[1:]
	existing := table.table[name]

	switch {
	case len(rest) == 0:
		if existing != nil {
			return fmt.Errorf("%w for key %q", ErrConflict, key)
		}
		table.table[name] = &node{kind: leafNode, value: value}
		return nil

	case rest[0] == "":
		if existing == nil {
			existing = &node{kind: appendNode}
			table.table[name] = existing
		}
		if existing.kind != appendNode {
			return fmt.Errorf("%w for key %q", ErrConflict, key)
		}
		existing.items = append(existing.items, value)
		return nil

	case len(rest) > 1 && isCanonicalIndex(rest[0]):
		index, err := arrayIndex(rest[0])
		if err != nil {
			return fmt.Errorf("%w %q: %s", ErrInvalidKey, key, err.Error())
		}
		if existing == nil {
			existing = &node{kind: indexedNode, indexed: map[int]*node{}}
			table.table[name] = existing
		}
		if existing.kind != indexedNode {
			return fmt.Errorf("%w for key %q", ErrConflict, key)
		}
		element := existing.indexed[index]
		if element == nil {
			element = newTable()
			existing.indexed[index] = element
		}
		return insert(element, rest[1:], value, key)

	default:
		if existing == nil {
			existing = newTable()
			table.table[name] = existing
		}
		if existing.kind != tableNode {
			return fmt.Errorf("%w for key %q", ErrConflict, key)
		}
		return insert(existing, rest, value, key)
	}
}

// build converts a node into plain Go values for json.Marshal, checking
// that indexed arrays have no gaps. prefix is the key path, used in errors.
func (n *node) build(prefix string) (interface{}, error) {
	switch n.kind {
	case leafNode:
		return n.value, nil

	case appendNode:
		return n.items, nil

	case indexedNode:
		out := make([]interface{}, len(n.indexed))
		for i := range out {
			element, ok := n.indexed[i]
			if !ok {
				return nil, fmt.Errorf("%w %q: array indexes must start at 0 with no gaps", ErrInvalidKey, prefix)
			}
			value, err := element.build(fmt.Sprintf("%s[%d]", prefix, i))
			if err != nil {
				return nil, err
			}
			out[i] = value
		}
		return out, nil

	default:
		out := make(map[string]interface{}, len(n.table))
		for name, child := range n.table {
			childPrefix := name
			if prefix != "" {
				childPrefix = prefix + "[" + name + "]"
			}
			value, err := child.build(childPrefix)
			if err != nil {
				return nil, err
			}
			out[name] = value
		}
		return out, nil
	}
}
