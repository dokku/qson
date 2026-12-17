# qson

Convert URL query strings into JSON so that you can more easily parse them into structs/maps in Go.

This is a fork of [fastfishio/qson](https://github.com/fastfishio/qson) v1.0.1, maintained for use in [dokku](https://github.com/dokku/dokku).

## Usage

You can either turn a URL query param into a JSON byte array, or unmarshal that directly into a Go object.

Transforming the URL query param into a JSON byte array:

```go
import "github.com/dokku/qson"

func main() {
  b, err := qson.ToJSON("bar%5Bone%5D%5Btwo%5D=2&bar[one][red]=112")
  if err != nil {
    panic(err)
  }
  fmt.Println(string(b))
  // Should output: {"bar":{"one":{"red":112,"two":2}}}
}
```

Or unmarshalling directly into a Go object using JSON struct tags:

```go
import "github.com/dokku/qson"

type unmarshalT struct {
  A string     `json:"a"`
  B unmarshalB `json:"b"`
}
type unmarshalB struct {
  C int `json:"c"`
}

func main() {
  var out unmarshalT
  if err := qson.Unmarshal(&out, "a=xyz&b[c]=456"); err != nil {
    panic(err)
  }
  // out is unmarshalT{A: "xyz", B: unmarshalB{C: 456}}
}
```

To get a query string like in the two previous examples you can use the `RawQuery` field on the [net/url.URL](https://golang.org/pkg/net/url/#URL) type.

## Parsing rules

- Each pair is split on its first `=`, and the key and the value are each URL-decoded exactly once. `+` decodes to a space, so a literal `+` is sent as `%2B`. Empty pairs from a leading, trailing or doubled `&` are skipped. A non-empty pair with no `=` is an error.
- A key is a non-empty name followed by up to 32 `[segment]` parts, read after decoding. Every segment is non-empty, except an append `[]`, which must be the last segment.
  - `a[]=v` appends to an array.
  - `a[N][field]=v`, where `N` is `0` or a number with no leading zeros and is followed by a field name, writes element `N` of an array of tables. Indexes start at 0, have no gaps, go up to 1023, and can't be mixed with `[]`. An index can't be followed by `[]` or by another index.
  - Any other segment is a table key, so `a[1]=v` and `a[01][k]=v` write table keys `"1"` and `"01"`.
- Values are literal strings, with no JSON or backslash interpretation, except:
  - a JSON number, `true`, `false` and `null` stay typed. Numbers are read as 64-bit floats;
  - `"text"`, with no `"` or `\` inside, is the string `text`. Use it to send a number or `true` as a string;
  - an exact `{}` or `[]` is an empty table or array. It can't be combined with any other pair for the same key.
- A repeated key, a key given in two shapes (value, table or array), a malformed key and an invalid index are errors. Errors name the key, never the value.

`LegacyToJSON(query, version)` reproduces the output of fastfishio/qson `v1.0.1` or `v1.0.2`, returning an error where that version returned an error or panicked. It is meant for comparing stored queries with `ToJSON` when upgrading. Its expected outputs in `testdata/` are recorded from the real releases by `internal/genfixtures`.
