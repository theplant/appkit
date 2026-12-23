package logtracing

import (
	"slices"
	"sync"
	"sync/atomic"
)

// Config represents the global tracing configuration.
type Config struct {
	DefaultSampler Sampler
	IDGenerator    IDGenerator

	// TailSampler, if set, is consulted when a span ends and can mark a
	// sampled span as unsampled. nil keeps the head sampling decision.
	TailSampler TailSampler

	// SensitiveQueryKeys names query parameters.
	// Their values are masked in the HTTP server span:
	// http.query_string from HTTPServerKVs, and path from server.LogRequest.
	// A parameter name is unescaped before it is compared,
	// so write each key unescaped: "api key", not "api%20key".
	// Empty, the default, records the query as received.
	// Once a key is named,
	// the value of a parameter whose name does not unescape is masked too,
	// since it cannot be told apart from a sensitive one.
	// A non-nil slice replaces the list applied earlier, it does not add to it:
	// name every key in one ApplyConfig, and pass an empty slice to clear the list.
	SensitiveQueryKeys []string
}

var configWriteMu sync.Mutex

// ApplyConfig applies the non-zero fields of cfg.
func ApplyConfig(cfg Config) {
	configWriteMu.Lock()
	defer configWriteMu.Unlock()
	c := *config.Load().(*Config)
	if cfg.DefaultSampler != nil {
		c.DefaultSampler = cfg.DefaultSampler
	}
	if cfg.IDGenerator != nil {
		c.IDGenerator = cfg.IDGenerator
	}
	if cfg.TailSampler != nil {
		c.TailSampler = cfg.TailSampler
	}
	if cfg.SensitiveQueryKeys != nil {
		c.SensitiveQueryKeys = slices.Clone(cfg.SensitiveQueryKeys)
	}
	config.Store(&c)
}

var config atomic.Value // access atomically

func init() {
	config.Store(&Config{
		DefaultSampler: AlwaysSample(),
		IDGenerator:    defaultIDGenerator(),
	})
}
