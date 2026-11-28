package redis

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
)

func useInMemoryTracer(t *testing.T) *tracetest.InMemoryExporter {
	t.Helper()
	spans := tracetest.NewInMemoryExporter()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSyncer(spans))
	previous := otel.GetTracerProvider()
	otel.SetTracerProvider(tp)
	t.Cleanup(func() {
		otel.SetTracerProvider(previous)
		_ = tp.Shutdown(context.Background())
	})
	return spans
}

func tracedClient(t *testing.T, cfg Config) *Client {
	t.Helper()
	mr := miniredis.RunT(t)
	cfg.URL = "redis://" + mr.Addr()
	c, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	return c
}

func TestTracing_CommandsBecomeChildSpans(t *testing.T) {
	spans := useInMemoryTracer(t)
	c := tracedClient(t, Config{})
	spans.Reset() // drop the startup PING

	ctx, parent := otel.Tracer("test").Start(context.Background(), "GET /users/:id")
	if err := c.Set(ctx, "user:42", []byte("secret-value"), time.Minute); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Get(ctx, "user:42"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Get(ctx, "missing"); err != nil {
		t.Fatal(err)
	}
	parent.End()

	var names []string
	for _, s := range spans.GetSpans() {
		if s.Name == "GET /users/:id" {
			continue
		}
		names = append(names, s.Name)
		if s.SpanKind != trace.SpanKindClient {
			t.Errorf("%s kind = %v, want client", s.Name, s.SpanKind)
		}
		if s.Parent.SpanID() != parent.SpanContext().SpanID() {
			t.Errorf("%s is not a child of the request span", s.Name)
		}
		if s.Status.Code == codes.Error {
			t.Errorf("%s is Error; a cache miss is not a failure", s.Name)
		}
		var system string
		for _, kv := range s.Attributes {
			if kv.Key == "db.system" {
				system = kv.Value.AsString()
			}
			if v := kv.Value.Emit(); v == "secret-value" || v == "user:42" {
				t.Errorf("%s leaks a key or value in %s", s.Name, kv.Key)
			}
		}
		if system != "redis" {
			t.Errorf("%s db.system = %q, want redis", s.Name, system)
		}
	}
	if len(names) != 3 || names[0] != "SET" || names[1] != "GET" {
		t.Fatalf("command spans = %v, want [SET GET GET]", names)
	}
}

func TestTracing_FailedCommandIsError(t *testing.T) {
	spans := useInMemoryTracer(t)
	c := tracedClient(t, Config{})
	spans.Reset()
	// INCR on a non-integer value fails server-side.
	_ = c.rdb.Set(context.Background(), "n", "abc", 0).Err()
	_ = c.rdb.Incr(context.Background(), "n").Err()

	got := spans.GetSpans()
	last := got[len(got)-1]
	if last.Name != "INCR" || last.Status.Code != codes.Error {
		t.Fatalf("last span = %s %v, want INCR Error", last.Name, last.Status.Code)
	}
}

func TestTracing_PipelineIsOneSpan(t *testing.T) {
	spans := useInMemoryTracer(t)
	c := tracedClient(t, Config{})
	spans.Reset()
	pipe := c.rdb.Pipeline()
	pipe.Set(context.Background(), "a", "1", 0)
	pipe.Set(context.Background(), "b", "2", 0)
	if _, err := pipe.Exec(context.Background()); err != nil {
		t.Fatal(err)
	}
	got := spans.GetSpans()
	if len(got) != 1 || got[0].Name != "pipeline" {
		t.Fatalf("spans = %d, want one \"pipeline\" span", len(got))
	}
	var n int64
	for _, kv := range got[0].Attributes {
		if kv.Key == attribute.Key("db.operation.batch.size") {
			n = kv.Value.AsInt64()
		}
	}
	if n != 2 {
		t.Errorf("db.operation.batch.size = %d, want 2", n)
	}
}

func TestTracing_Disabled(t *testing.T) {
	spans := useInMemoryTracer(t)
	c := tracedClient(t, Config{DisableTracing: true})
	_ = c.Set(context.Background(), "k", []byte("v"), 0)
	if n := len(spans.GetSpans()); n != 0 {
		t.Fatalf("expected no spans, got %d", n)
	}
}

func TestTracing_PingIsNotTraced(t *testing.T) {
	spans := useInMemoryTracer(t)
	c := tracedClient(t, Config{})
	spans.Reset()
	if err := c.rdb.Ping(context.Background()).Err(); err != nil {
		t.Fatal(err)
	}
	if n := len(spans.GetSpans()); n != 0 {
		t.Fatalf("PING produced %d spans, want 0", n)
	}
}
