package logtracing

import (
	"net/url"
	"slices"
	"strings"
)

const queryValueMask = "MASK"

// maskQuery masks rawQuery:
// the value of every parameter named in Config.SensitiveQueryKeys becomes MASK.
// Names are compared after unescaping and are case-sensitive, as url.Values is.
// The value of a parameter whose name does not unescape is masked too.
// Everything else, including empty values, is returned as received.
func maskQuery(rawQuery string) string {
	keys := config.Load().(*Config).SensitiveQueryKeys
	// Most requests carry no query: return before strings.Split allocates for it.
	if len(keys) == 0 || rawQuery == "" {
		return rawQuery
	}

	params := strings.Split(rawQuery, "&")
	for i, param := range params {
		rawName, value, _ := strings.Cut(param, "=")
		if value == "" {
			continue
		}
		name, err := url.QueryUnescape(rawName)
		if err != nil {
			// A name that does not unescape cannot be told apart from a sensitive one,
			// so its value is masked as well.
			params[i] = rawName + "=" + queryValueMask
			continue
		}
		if slices.Contains(keys, name) {
			params[i] = rawName + "=" + queryValueMask
		}
	}
	return strings.Join(params, "&")
}

// MaskRequestURI masks the query of a request URI, such as http.Request.RequestURI,
// the way HTTPServerKVs masks http.query_string. See Config.SensitiveQueryKeys.
func MaskRequestURI(requestURI string) string {
	keys := config.Load().(*Config).SensitiveQueryKeys
	// With no key named there is nothing to mask:
	// return the URI itself, so that the request costs no more than before.
	if len(keys) == 0 {
		return requestURI
	}

	// Cut at the first "?", as net/url does, instead of parsing the URI:
	// printing a parsed URI re-encodes its path,
	// and a path that does not parse would leave the query unmasked.
	path, rawQuery, found := strings.Cut(requestURI, "?")
	if !found {
		return requestURI
	}
	return path + "?" + maskQuery(rawQuery)
}
