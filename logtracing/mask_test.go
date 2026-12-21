package logtracing

import (
	"net/http"
	"testing"
)

func TestMaskQueryKeepsQueryByDefault(t *testing.T) {
	const rawQuery = "token=secret&name=w&%zz=1"
	if got := maskQuery(rawQuery); got != rawQuery {
		t.Fatalf("maskQuery(%q) = %q, want it unchanged", rawQuery, got)
	}
	const requestURI = "/test?token=secret&name=w&%zz=1"
	if got := MaskRequestURI(requestURI); got != requestURI {
		t.Fatalf("MaskRequestURI(%q) = %q, want it unchanged", requestURI, got)
	}
}

func TestMaskRequestURIDoesNotAllocateByDefault(t *testing.T) {
	const requestURI = "/test?token=secret&name=w"
	allocs := testing.AllocsPerRun(100, func() {
		_ = MaskRequestURI(requestURI)
	})
	if allocs != 0 {
		t.Fatalf("MaskRequestURI allocated %v times with no key named, want 0", allocs)
	}
}

func TestMaskQuery(t *testing.T) {
	withConfig(t, Config{SensitiveQueryKeys: []string{"token", "api key"}})

	for _, c := range []struct {
		name     string
		rawQuery string
		want     string
	}{
		{
			name:     "empty",
			rawQuery: "",
			want:     "",
		},
		{
			name:     "no sensitive key",
			rawQuery: "name=w&page=2",
			want:     "name=w&page=2",
		},
		{
			name:     "only parameter",
			rawQuery: "token=secret",
			want:     "token=MASK",
		},
		{
			name:     "keeps order and other values",
			rawQuery: "b=2&token=secret&a=%E3%81%82",
			want:     "b=2&token=MASK&a=%E3%81%82",
		},
		{
			name:     "repeated key",
			rawQuery: "token=one&token=two",
			want:     "token=MASK&token=MASK",
		},
		{
			name:     "value containing equals",
			rawQuery: "token=a=b",
			want:     "token=MASK",
		},
		{
			name:     "escaped name keeps its spelling",
			rawQuery: "api%20key=secret&api+key=secret",
			want:     "api%20key=MASK&api+key=MASK",
		},
		{
			name:     "case-sensitive name",
			rawQuery: "Token=visible",
			want:     "Token=visible",
		},
		{
			name:     "name is not a prefix match",
			rawQuery: "token_type=bearer",
			want:     "token_type=bearer",
		},
		{
			name:     "empty value",
			rawQuery: "token=&name=w",
			want:     "token=&name=w",
		},
		{
			name:     "no value",
			rawQuery: "token&name=w",
			want:     "token&name=w",
		},
		{
			name:     "name that does not unescape",
			rawQuery: "tok%zzen=secret&name=w",
			want:     "tok%zzen=MASK&name=w",
		},
		{
			name:     "name that does not unescape, empty value",
			rawQuery: "%zz=&name=w",
			want:     "%zz=&name=w",
		},
		{
			name:     "value that does not unescape",
			rawQuery: "token=%zz",
			want:     "token=MASK",
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := maskQuery(c.rawQuery); got != c.want {
				t.Fatalf("maskQuery(%q) = %q, want %q", c.rawQuery, got, c.want)
			}
		})
	}
}

func TestMaskRequestURI(t *testing.T) {
	withConfig(t, Config{SensitiveQueryKeys: []string{"token"}})

	for _, c := range []struct {
		name       string
		requestURI string
		want       string
	}{
		{
			name:       "no query",
			requestURI: "/token=secret",
			want:       "/token=secret",
		},
		{
			name:       "empty query",
			requestURI: "/test?",
			want:       "/test?",
		},
		{
			name:       "origin form",
			requestURI: "/a%2Fb?token=secret&name=w",
			want:       "/a%2Fb?token=MASK&name=w",
		},
		{
			name:       "absolute form",
			requestURI: "http://example.com/test?token=secret",
			want:       "http://example.com/test?token=MASK",
		},
		{
			name:       "question mark in the query",
			requestURI: "/test?next=/a?b&token=secret",
			want:       "/test?next=/a?b&token=MASK",
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := MaskRequestURI(c.requestURI); got != c.want {
				t.Fatalf("MaskRequestURI(%q) = %q, want %q", c.requestURI, got, c.want)
			}
		})
	}
}

func TestApplyConfigKeepsSensitiveQueryKeysWhenUnset(t *testing.T) {
	withConfig(t, Config{SensitiveQueryKeys: []string{"token"}})

	ApplyConfig(Config{DefaultSampler: AlwaysSample()})

	if got, want := maskQuery("token=secret"), "token=MASK"; got != want {
		t.Fatalf("maskQuery after an unrelated ApplyConfig = %q, want %q", got, want)
	}
}

func TestApplyConfigCopiesSensitiveQueryKeys(t *testing.T) {
	keys := []string{"token"}
	withConfig(t, Config{SensitiveQueryKeys: keys})

	keys[0] = "name"

	if got, want := maskQuery("token=secret&name=w"), "token=MASK&name=w"; got != want {
		t.Fatalf("maskQuery after the caller changed its slice = %q, want %q", got, want)
	}
}

func TestHTTPServerKVsMasksQueryString(t *testing.T) {
	withConfig(t, Config{SensitiveQueryKeys: []string{"token"}})

	req, err := http.NewRequest(http.MethodGet, "http://example.com/test?token=secret&name=w", nil)
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}

	kvs := HTTPServerKVs(req)
	for i := 0; i < len(kvs); i += 2 {
		if kvs[i] != "http.query_string" {
			continue
		}
		if got, want := kvs[i+1], "token=MASK&name=w"; got != want {
			t.Fatalf("http.query_string = %q, want %q", got, want)
		}
		return
	}
	t.Fatal("HTTPServerKVs has no http.query_string")
}
