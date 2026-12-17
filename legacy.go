package qson

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

const (
	// LegacyV101 selects the parsing behaviour of fastfishio/qson v1.0.1.
	LegacyV101 = "v1.0.1"

	// LegacyV102 selects the parsing behaviour of fastfishio/qson v1.0.2.
	LegacyV102 = "v1.0.2"
)

// ErrLegacyParse is returned by LegacyToJSON when the selected version
// returned an error or panicked. The underlying error is not included,
// since it can contain part of a value.
var ErrLegacyParse = errors.New("qson: legacy parser could not parse the query")

var legacyBracketSplitter = regexp.MustCompile("\\[|\\]")

// LegacyToJSON reproduces the output of fastfishio/qson v1.0.1 or v1.0.2
// for query, so callers can compare a stored query's old meaning with
// ToJSON. It returns ErrLegacyParse where the requested version returned
// an error or panicked on that input, and that version's output otherwise.
func LegacyToJSON(query string, version string) (out []byte, err error) {
	var legacy legacyParser
	switch version {
	case LegacyV101:
		legacy = legacyParser{lastEquals: false, reEscapeNested: false, guardedMerge: false}
	case LegacyV102:
		legacy = legacyParser{lastEquals: true, reEscapeNested: true, guardedMerge: true}
	default:
		return nil, fmt.Errorf("qson: unknown legacy version %q", version)
	}

	defer func() {
		if recover() != nil {
			out, err = nil, ErrLegacyParse
		}
	}()

	out, err = legacy.toJSON(query)
	if err != nil {
		return nil, ErrLegacyParse
	}
	return out, nil
}

// legacyParser holds the three behaviours that differ between v1.0.1 and v1.0.2.
type legacyParser struct {
	lastEquals     bool
	reEscapeNested bool
	guardedMerge   bool
}

// toJSON is ToJSON from the legacy versions.
func (p legacyParser) toJSON(query string) ([]byte, error) {
	var (
		builder interface{} = make(map[string]interface{})
	)
	params := strings.Split(query, "&")
	for _, part := range params {
		tempMap, err := p.queryToMap(part)
		if err != nil {
			return nil, err
		}
		builder = p.merge(builder, tempMap)
	}
	return json.Marshal(builder)
}

// queryToMap is queryToMap from the legacy versions.
func (p legacyParser) queryToMap(param string) (map[string]interface{}, error) {
	rawKey, rawValue, err := p.splitKeyAndValue(param)
	if err != nil {
		return nil, err
	}
	rawValue, err = url.QueryUnescape(rawValue)
	if err != nil {
		return nil, err
	}
	rawKey, err = url.QueryUnescape(rawKey)
	if err != nil {
		return nil, err
	}

	pieces := legacyBracketSplitter.Split(rawKey, -1)
	key := pieces[0]

	if len(pieces) == 1 {
		var value interface{}
		err = json.Unmarshal([]byte(rawValue), &value)
		if err != nil {
			err = json.Unmarshal([]byte("\""+rawValue+"\""), &value)
			if err != nil {
				return nil, err
			}
		}
		return map[string]interface{}{
			key: value,
		}, nil
	}

	nestedValue := rawValue
	if p.reEscapeNested {
		nestedValue = url.QueryEscape(rawValue)
	}

	ret := make(map[string]interface{}, 0)
	ret[key], err = p.queryToMap(legacyBuildNewKey(rawKey) + "=" + nestedValue)
	if err != nil {
		return nil, err
	}

	if pieces[1] == "" {
		temp := ret[key].(map[string]interface{})
		ret[key] = []interface{}{temp[""]}
	}
	return ret, nil
}

// legacyBuildNewKey is buildNewKey from the legacy versions.
func legacyBuildNewKey(origKey string) string {
	pieces := legacyBracketSplitter.Split(origKey, -1)
	ret := origKey[len(pieces[0])+1:]
	ret = ret[:len(pieces[1])] + ret[len(pieces[1])+1:]
	return ret
}

// splitKeyAndValue is splitKeyAndValue from the legacy versions: v1.0.1
// splits on the first "=", and v1.0.2 on the last.
func (p legacyParser) splitKeyAndValue(param string) (string, string, error) {
	li := strings.Index(param, "=")
	if p.lastEquals {
		li = strings.LastIndex(param, "=")
	}
	if li == -1 {
		return "", "", ErrInvalidParam
	}
	return param[:li], param[li+1:], nil
}

// merge is merge from the legacy versions: v1.0.2 returns b on a shape
// mismatch, where v1.0.1 panics.
func (p legacyParser) merge(a interface{}, b interface{}) interface{} {
	switch aT := a.(type) {
	case map[string]interface{}:
		if _, ok := b.(map[string]interface{}); !ok && p.guardedMerge {
			return b
		}
		return p.mergeMap(aT, b.(map[string]interface{}))
	case []interface{}:
		if _, ok := b.([]interface{}); !ok && p.guardedMerge {
			return b
		}
		return append(aT, b.([]interface{})...)
	default:
		return b
	}
}

// mergeMap is mergeMap from the legacy versions.
func (p legacyParser) mergeMap(a map[string]interface{}, b map[string]interface{}) map[string]interface{} {
	for bK, bV := range b {
		if _, ok := a[bK]; ok {
			a[bK] = p.merge(a[bK], bV)
		} else {
			a[bK] = bV
		}
	}
	return a
}
