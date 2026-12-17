package qson

import (
	"encoding/json"
	"errors"
	"os"
	"testing"
)

// legacyFixture is one result recorded from a real fastfishio/qson release
// by internal/genfixtures.
type legacyFixture struct {
	Query  string  `json:"query"`
	Output *string `json:"output"`
	Error  bool    `json:"error"`
}

// loadLegacyFixtures reads the recorded results for one version.
func loadLegacyFixtures(t *testing.T, version string) []legacyFixture {
	t.Helper()
	data, err := os.ReadFile("testdata/legacy_" + version + ".json")
	if err != nil {
		t.Fatal(err)
	}
	var fixtures []legacyFixture
	if err := json.Unmarshal(data, &fixtures); err != nil {
		t.Fatal(err)
	}
	return fixtures
}

func TestLegacyToJSONMatchesFixtures(t *testing.T) {
	data, err := os.ReadFile("testdata/legacy_inputs.json")
	if err != nil {
		t.Fatal(err)
	}
	var inputs []string
	if err := json.Unmarshal(data, &inputs); err != nil {
		t.Fatal(err)
	}

	for _, version := range []string{LegacyV101, LegacyV102} {
		fixtures := loadLegacyFixtures(t, version)
		if len(fixtures) != len(inputs) {
			t.Fatalf("%s: %d fixtures for %d inputs, regenerate testdata", version, len(fixtures), len(inputs))
		}
		for i, fixture := range fixtures {
			if fixture.Query != inputs[i] {
				t.Fatalf("%s: fixture %d is for %q, input is %q, regenerate testdata", version, i, fixture.Query, inputs[i])
			}
			actual, err := LegacyToJSON(fixture.Query, version)
			if fixture.Error {
				if !errors.Is(err, ErrLegacyParse) {
					t.Errorf("%s %q: expected an error, got %s", version, fixture.Query, actual)
				}
				continue
			}
			if err != nil {
				t.Errorf("%s %q: unexpected error %v", version, fixture.Query, err)
				continue
			}
			if string(actual) != *fixture.Output {
				t.Errorf("%s %q: expected %s, got %s", version, fixture.Query, *fixture.Output, actual)
			}
		}
	}
}

func TestLegacyToJSONPanics(t *testing.T) {
	both := []string{"a[=1", "a[b=1", "a]b=1", "a]=1"}
	onlyV101 := []string{
		"a[x]=1&a=2", "a[]=1&a=2", "a[]=1&a[x]=1", "a[x]=1&a[]=1",
		"a[]=1&a[0][k]=2", "a[0][k]=2&a[]=1",
		"a={}&a=1", "a=[]&a=1", "a={}&a[]=1", "a[]=1&a={}", "a=[]&a[x]=1",
	}

	for _, query := range both {
		for _, version := range []string{LegacyV101, LegacyV102} {
			if _, err := LegacyToJSON(query, version); !errors.Is(err, ErrLegacyParse) {
				t.Errorf("%s %q: expected an error, got %v", version, query, err)
			}
		}
	}
	for _, query := range onlyV101 {
		if _, err := LegacyToJSON(query, LegacyV101); !errors.Is(err, ErrLegacyParse) {
			t.Errorf("v1.0.1 %q: expected an error, got %v", query, err)
		}
		if _, err := LegacyToJSON(query, LegacyV102); err != nil {
			t.Errorf("v1.0.2 %q: unexpected error %v", query, err)
		}
	}

	for _, version := range []string{LegacyV101, LegacyV102} {
		if _, err := LegacyToJSON("a[", version); !errors.Is(err, ErrLegacyParse) {
			t.Errorf("%s: expected an error for a pair with no '='", version)
		}
	}
}

func TestLegacyToJSONUnknownVersion(t *testing.T) {
	if _, err := LegacyToJSON("a=1", "v9.9.9"); err == nil {
		t.Fatal("expected an error for an unknown version")
	}
}
