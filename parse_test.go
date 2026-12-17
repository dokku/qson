package qson

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

// toJSONCase is one ToJSON input with its expected output or error.
type toJSONCase struct {
	query    string
	expected string
	err      error
}

// runToJSONCases checks each case's exact output, or that it returns the expected error.
func runToJSONCases(t *testing.T, cases []toJSONCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.query, func(t *testing.T) {
			actual, err := ToJSON(tc.query)
			if tc.err != nil {
				if !errors.Is(err, tc.err) {
					t.Fatalf("expected error %v, got %v (output %s)", tc.err, err, actual)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if string(actual) != tc.expected {
				t.Fatalf("expected %s, got %s", tc.expected, actual)
			}
		})
	}
}

func TestSingleDecode(t *testing.T) {
	runToJSONCases(t, []toJSONCase{
		{query: "a[b]=x%2Bc", expected: `{"a":{"b":"x+c"}}`},
		{query: "a[b]=%2525", expected: `{"a":{"b":"%25"}}`},
		{query: "a[b]=%253D", expected: `{"a":{"b":"%3D"}}`},
		{query: "a[b]=%252B", expected: `{"a":{"b":"%2B"}}`},
		{query: "a=x%2Bc", expected: `{"a":"x+c"}`},
		{query: "a=x+c&b[c]=x+c", expected: `{"a":"x c","b":{"c":"x c"}}`},
		{query: "a=x%2Bc&b[c]=x%2Bc", expected: `{"a":"x+c","b":{"c":"x+c"}}`},
		{query: "a[x%3Dy]=v", expected: `{"a":{"x=y":"v"}}`},
		{query: "a%5Bb%5D=v", expected: `{"a":{"b":"v"}}`},
	})
}

func TestPanicsReturnErrors(t *testing.T) {
	runToJSONCases(t, []toJSONCase{
		{query: "a[=1", err: ErrInvalidKey},
		{query: "a[b=1", err: ErrInvalidKey},
		{query: "a]b=1", err: ErrInvalidKey},
		{query: "a]=1", err: ErrInvalidKey},
		{query: "a[x]=1&a=2", err: ErrConflict},
		{query: "a[]=1&a=2", err: ErrConflict},
		{query: "a[]=1&a[x]=1", err: ErrConflict},
		{query: "a[x]=1&a[]=1", err: ErrConflict},
		{query: "a[]=1&a[0][k]=2", err: ErrConflict},
		{query: "a[0][k]=2&a[]=1", err: ErrConflict},
	})
}

func TestKeyGrammarErrors(t *testing.T) {
	deep := "a" + strings.Repeat("[b]", MaxKeyDepth+1) + "=1"
	runToJSONCases(t, []toJSONCase{
		{query: "[a]=1", err: ErrInvalidKey},
		{query: "=1", err: ErrInvalidKey},
		{query: "a[]b=1", err: ErrInvalidKey},
		{query: "a[][b]=1", err: ErrInvalidKey},
		{query: "a[0][]=1", err: ErrInvalidKey},
		{query: "a[0][1]=x", err: ErrInvalidKey},
		{query: "a[0][1][k]=1", err: ErrInvalidKey},
		{query: "a[x%5Dy]=1", err: ErrInvalidKey},
		{query: deep, err: ErrInvalidKey},
		{query: "a", err: ErrInvalidParam},
		{query: "flag", err: ErrInvalidParam},
		{query: "a[", err: ErrInvalidParam},
		{query: "a[b", err: ErrInvalidParam},
	})
}

func TestConflicts(t *testing.T) {
	runToJSONCases(t, []toJSONCase{
		{query: "a=2&a[x]=1", err: ErrConflict},
		{query: "a=1&a[]=2", err: ErrConflict},
		{query: "a[x]=1&a=2", err: ErrConflict},
		{query: "a[]=1&a=2", err: ErrConflict},
		{query: "a[0]=x&a[0][k]=y", err: ErrConflict},
		{query: "tags[2024]=x&tags[0][k]=y", err: ErrConflict},
		{query: "a=1&a=2", err: ErrConflict},
		{query: "a[b]=1&a[b]=2", err: ErrConflict},
		{query: "a[0][k]=1&a[0][k]=2", err: ErrConflict},
		{query: "a[b]=1&a%5Bb%5D=2", err: ErrConflict},
		{query: "labels={}&labels[x]=y", err: ErrConflict},
		{query: "labels[x]=y&labels={}", err: ErrConflict},
		{query: "a={}&a={}", err: ErrConflict},
		{query: "a=[]&a[]=1", err: ErrConflict},
		{query: "a={}&a=1", err: ErrConflict},
		{query: "a=[]&a=1", err: ErrConflict},
		{query: "a={}&a[]=1", err: ErrConflict},
		{query: "a=1&a={}", err: ErrConflict},
		{query: "a[]=1&a=[]", err: ErrConflict},
		{query: "a=1&a=[]", err: ErrConflict},
		{query: "a[]=1&a={}", err: ErrConflict},
		{query: "a=[]&a[x]=1", err: ErrConflict},
	})
}

func TestSizeLimits(t *testing.T) {
	deepest := "a" + strings.Repeat("[b]", MaxKeyDepth) + "=1"
	expected := strings.Repeat(`{"b":`, MaxKeyDepth) + "1" + strings.Repeat("}", MaxKeyDepth)
	runToJSONCases(t, []toJSONCase{
		{query: deepest, expected: `{"a":` + expected + "}"},
		{query: "a[99999999999][k]=1", err: ErrInvalidKey},
		{query: "a[1024][k]=1", err: ErrInvalidKey},
	})

	long := strings.Repeat("x", 1<<20)
	actual, err := ToJSON("a=" + long)
	if err != nil {
		t.Fatalf("unexpected error for a 1 MB value: %v", err)
	}
	if string(actual) != `{"a":"`+long+`"}` {
		t.Fatalf("1 MB value was not kept intact")
	}
}

func TestErrorsNeverIncludeValues(t *testing.T) {
	const sentinel = "SENTINEL"
	queries := []string{
		"a[=SENTINEL",
		"a[b=SENTINEL",
		"a]b=SENTINEL",
		"a]=SENTINEL",
		"[a]=SENTINEL",
		"=SENTINEL",
		"a[]b=SENTINEL",
		"a[0][1]=SENTINEL",
		"a[x%5Dy]=SENTINEL",
		"a[1024][k]=SENTINEL",
		"a[x]=SENTINEL&a=SENTINEL",
		"a[]=SENTINEL&a=SENTINEL",
		"a=SENTINEL&a=SENTINEL",
		"a[0][k]=SENTINEL&a[2][k]=SENTINEL",
		"labels={}&labels[x]=SENTINEL",
		"a=SENTINEL%zz",
		"a[b]=SENTINEL%G1",
		"%zz=SENTINEL",
	}
	for _, query := range queries {
		_, err := ToJSON(query)
		if err == nil {
			t.Errorf("expected an error for %s", query)
			continue
		}
		if strings.Contains(err.Error(), sentinel) {
			t.Errorf("error for %s includes the value: %v", query, err)
		}
	}
}

func TestValues(t *testing.T) {
	runToJSONCases(t, []toJSONCase{
		{query: "a=1", expected: `{"a":1}`},
		{query: "a=-1.5", expected: `{"a":-1.5}`},
		{query: "a=1.0", expected: `{"a":1}`},
		{query: "a=1e3", expected: `{"a":1000}`},
		{query: "a=1e999", expected: `{"a":"1e999"}`},
		{query: "a=true&b=false&c=null", expected: `{"a":true,"b":false,"c":null}`},
		{query: "a=12345678901234567890", expected: `{"a":12345678901234567000}`},
		{query: "a=%2212345678901234567890%22", expected: `{"a":"12345678901234567890"}`},
		{query: "a=+1", expected: `{"a":" 1"}`},
		{query: "a=01", expected: `{"a":"01"}`},
		{query: "a=.5", expected: `{"a":".5"}`},
		{query: "a=NaN", expected: `{"a":"NaN"}`},
		{query: `a="123"`, expected: `{"a":"123"}`},
		{query: `a="true"`, expected: `{"a":"true"}`},
		{query: `a="a\b"`, expected: `{"a":"\"a\\b\""}`},
		{query: `a="a"b"`, expected: `{"a":"\"a\"b\""}`},
		{query: `a={"a":1}`, expected: `{"a":"{\"a\":1}"}`},
		{query: "a=[1,2]", expected: `{"a":"[1,2]"}`},
		{query: `a=\n`, expected: `{"a":"\\n"}`},
		{query: "a=%5Cu0026", expected: `{"a":"\\u0026"}`},
		{query: `a=a"b`, expected: `{"a":"a\"b"}`},
		{query: `a=\d`, expected: `{"a":"\\d"}`},
		{query: "a=%7B%22data%22%3A", expected: `{"a":"{\"data\":"}`},
		{query: "a=%09", expected: `{"a":"\t"}`},
		{query: "a={}", expected: `{"a":{}}`},
		{query: "a=[]", expected: `{"a":[]}`},
		{query: "a[]={}", expected: `{"a":[{}]}`},
		{query: "a=", expected: `{"a":""}`},
	})
}

func TestArrays(t *testing.T) {
	runToJSONCases(t, []toJSONCase{
		{query: "a[]=1&a[]=2", expected: `{"a":[1,2]}`},
		{query: "a[0][k]=1&a[1][k]=2", expected: `{"a":[{"k":1},{"k":2}]}`},
		{query: "a[1][k]=2&a[0][k]=1", expected: `{"a":[{"k":1},{"k":2}]}`},
		{query: "a[0][k]=1&a[0][j]=2", expected: `{"a":[{"j":2,"k":1}]}`},
		{query: "a[x][]=1", expected: `{"a":{"x":[1]}}`},
		{query: "a[0][k][j]=1", expected: `{"a":[{"k":{"j":1}}]}`},
		{query: "buffer[0][type]=memory&buffer[1][type]=disk", expected: `{"buffer":[{"type":"memory"},{"type":"disk"}]}`},
		{query: "a[0][k]=1&a[2][k]=1", err: ErrInvalidKey},
		{query: "a[1][k]=1", err: ErrInvalidKey},
		{query: "a[]=1&a[0][k]=2", err: ErrConflict},
		{query: "a[1024][k]=1", err: ErrInvalidKey},
		{query: "tags[2024][x]=y", err: ErrInvalidKey},
		{query: "a[1]=x", expected: `{"a":{"1":"x"}}`},
		{query: "a[2024]=x", expected: `{"a":{"2024":"x"}}`},
		{query: "a[01][k]=1", expected: `{"a":{"01":{"k":1}}}`},
	})
}

func TestEmptyPairs(t *testing.T) {
	runToJSONCases(t, []toJSONCase{
		{query: "&a=1", expected: `{"a":1}`},
		{query: "a=1&", expected: `{"a":1}`},
		{query: "a=1&&b=2", expected: `{"a":1,"b":2}`},
		{query: "", expected: `{}`},
	})
}

func TestRegressions(t *testing.T) {
	runToJSONCases(t, []toJSONCase{
		{query: "uri=https://x/?a=b", expected: `{"uri":"https://x/?a=b"}`},
		{query: "auth[token]=foobar%3D", expected: `{"auth":{"token":"foobar="}}`},
		{query: "token=abc=", expected: `{"token":"abc="}`},
		{query: "a=x+y&b=x%2By&c[d]=x+y&c[e]=x%2By", expected: `{"a":"x y","b":"x+y","c":{"d":"x y","e":"x+y"}}`},
		{query: "librdkafka_options[queue.buffering.max.ms]=5000", expected: `{"librdkafka_options":{"queue.buffering.max.ms":5000}}`},
		{query: "a%C3%A9[b]=%C3%A9", expected: `{"aé":{"b":"é"}}`},
		{query: "a+b[c%20d]=1", expected: `{"a b":{"c d":1}}`},
	})
}

// TestDokkuExamples checks every sink DSN query used in the dokku docs and tests.
func TestDokkuExamples(t *testing.T) {
	runToJSONCases(t, []toJSONCase{
		{query: "encoding[codec]=json", expected: `{"encoding":{"codec":"json"}}`},
		{query: "api_key=abc123", expected: `{"api_key":"abc123"}`},
		{
			query:    "uri=https%3A//loggerservice.com%3A1234/%3Ftoken%3Dabc1234%26type%3Dvector",
			expected: `{"uri":"https://loggerservice.com:1234/?token=abc1234\u0026type=vector"}`,
		},
		{
			query:    "uri=https%3A//loggerservice.com%3A1234/%3Ftoken%3Dabc1234%26type%3Dvector%26key%3Dvalue%2Bvalue2",
			expected: `{"uri":"https://loggerservice.com:1234/?token=abc1234\u0026type=vector\u0026key=value+value2"}`,
		},
		{
			query:    "process=base64enc%3Ae3sgcHJpbnQgInt7IHBvZCB9fSIgfX0K",
			expected: `{"process":"base64enc:e3sgcHJpbnQgInt7IHBvZCB9fSIgfX0K"}`,
		},
		{
			query:    "path=/var/log/dokku/apps/node-js-app/cron-{{ dokku_cron_id }}.log&encoding[codec]=text",
			expected: `{"encoding":{"codec":"text"},"path":"/var/log/dokku/apps/node-js-app/cron-{{ dokku_cron_id }}.log"}`,
		},
		{
			query:    "path=/var/log/dokku/apps/node-js-app/cron.log&encoding[codec]=text&idle_timeout_secs=5",
			expected: `{"encoding":{"codec":"text"},"idle_timeout_secs":5,"path":"/var/log/dokku/apps/node-js-app/cron.log"}`,
		},
		{
			query:    "endpoint=https://host&encoding[codec]=text&auth[token]=foobar%3D&auth[strategy]=bearer",
			expected: `{"auth":{"strategy":"bearer","token":"foobar="},"encoding":{"codec":"text"},"endpoint":"https://host"}`,
		},
		{
			query:    "create_missing_group=true&create_missing_stream=true&group_name=groupname&encoding[codec]=json&region=sa-east-1&stream_name={{ host }}&auth[access_key_id]=KSDSIDJSAJD&auth[secret_access_key]=2932JSDJ%2BKSDSDJ",
			expected: `{"auth":{"access_key_id":"KSDSIDJSAJD","secret_access_key":"2932JSDJ+KSDSDJ"},"create_missing_group":true,"create_missing_stream":true,"encoding":{"codec":"json"},"group_name":"groupname","region":"sa-east-1","stream_name":"{{ host }}"}`,
		},
	})
}

func TestOutputIsValidJSON(t *testing.T) {
	actual, err := ToJSON("a[0][k]=1&a[1][k]=2&b[]=x&c={}")
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]interface{}
	if err := json.Unmarshal(actual, &out); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
}
