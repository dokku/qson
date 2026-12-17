package qson

import (
	"encoding/json"
	"testing"
)

// fuzzSeeds are the starting inputs for both fuzz targets.
var fuzzSeeds = []string{
	"a=1", "a[b]=c", "a[]=1&a[]=2", "a[0][k]=1&a[1][k]=2", "a[=1", "a]b=1",
	"a[x]=1&a=2", "a=1&a=2", "labels={}&labels[x]=y", "a[x%5Dy]=1", "a=%zz",
	"a[b]=x%2Bc", "token=abc=", "a=\"x\"", "a={\"a\":1}", "&&", "",
	"encoding[codec]=json&path=/var/log/dokku/apps/app/cron-{{ dokku_cron_id }}.log",
	"uri=https%3A//loggerservice.com%3A1234/%3Ftoken%3Dabc1234%26type%3Dvector",
}

func FuzzToJSON(f *testing.F) {
	for _, seed := range fuzzSeeds {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, query string) {
		out, err := ToJSON(query)
		if err == nil && !json.Valid(out) {
			t.Fatalf("invalid JSON for %q: %s", query, out)
		}
	})
}

func FuzzLegacyToJSON(f *testing.F) {
	for _, seed := range fuzzSeeds {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, query string) {
		for _, version := range []string{LegacyV101, LegacyV102} {
			out, err := LegacyToJSON(query, version)
			if err == nil && !json.Valid(out) {
				t.Fatalf("%s: invalid JSON for %q: %s", version, query, out)
			}
		}
	})
}
