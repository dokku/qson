package qson

import "testing"

// Merging now happens while ToJSON builds its tree, so these cover what
// TestMergeSlice and TestMergeMap used to check through ToJSON.

func TestMergeSlice(t *testing.T) {
	runToJSONCases(t, []toJSONCase{
		{query: "a[]=a&a[]=b", expected: `{"a":["a","b"]}`},
	})
}

func TestMergeMap(t *testing.T) {
	runToJSONCases(t, []toJSONCase{
		{query: "m[a]=b&m[b]=c", expected: `{"m":{"a":"b","b":"c"}}`},
		{query: "m[x][a]=b&m[x][b]=c&m[y]=d", expected: `{"m":{"x":{"a":"b","b":"c"},"y":"d"}}`},
	})
}

func TestMergeShapeConflicts(t *testing.T) {
	runToJSONCases(t, []toJSONCase{
		{query: "m[a]=b&m[]=c", err: ErrConflict},
		{query: "m[]=c&m[a]=b", err: ErrConflict},
		{query: "m[x][a]=b&m[x]=c", err: ErrConflict},
		{query: "m[x]=c&m[x][a]=b", err: ErrConflict},
	})
}

// Ported from v1.0.2, which kept the last value. Both are now errors.
func TestPanicWhenParamsArentOfTheSameTypeMap(t *testing.T) {
	runToJSONCases(t, []toJSONCase{
		{query: "a[b]=1&a=2", err: ErrConflict},
	})
}

func TestPanicWhenParamsArentOfTheSameTypeList(t *testing.T) {
	runToJSONCases(t, []toJSONCase{
		{query: "a[]=1&a=2", err: ErrConflict},
	})
}
