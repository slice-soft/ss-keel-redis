package redis

import (
	"context"
	"errors"
	"net"
	"strings"

	"github.com/redis/go-redis/v9"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

const tracerName = "github.com/slice-soft/ss-keel-redis"

// tracingHook emits an OpenTelemetry client span per command (and one per
// pipeline) as a child of the span in the command's context. It uses the
// global tracer provider: a no-op until ss-keel-otel installs one. Keys and
// values are never recorded — they often carry identifiers or user data.
type tracingHook struct {
	tracer trace.Tracer
	attrs  []attribute.KeyValue
}

func newTracingHook(opts *redis.Options) *tracingHook {
	attrs := []attribute.KeyValue{attribute.String("db.system", "redis")}
	if host, port, err := net.SplitHostPort(opts.Addr); err == nil {
		attrs = append(attrs, attribute.String("server.address", host), attribute.String("server.port", port))
	}
	return &tracingHook{tracer: otel.Tracer(tracerName), attrs: attrs}
}

func (h *tracingHook) DialHook(next redis.DialHook) redis.DialHook { return next }

func (h *tracingHook) ProcessHook(next redis.ProcessHook) redis.ProcessHook {
	return func(ctx context.Context, cmd redis.Cmder) error {
		op := strings.ToUpper(cmd.Name())
		// Health probes call PING every few seconds; a root trace per probe
		// is noise, so connection checks are not traced.
		if op == "PING" {
			return next(ctx, cmd)
		}
		ctx, span := h.tracer.Start(ctx, op,
			trace.WithSpanKind(trace.SpanKindClient),
			trace.WithAttributes(h.attrs...),
			trace.WithAttributes(attribute.String("db.operation.name", op)),
		)
		defer span.End()
		err := next(ctx, cmd)
		recordError(span, err)
		return err
	}
}

func (h *tracingHook) ProcessPipelineHook(next redis.ProcessPipelineHook) redis.ProcessPipelineHook {
	return func(ctx context.Context, cmds []redis.Cmder) error {
		ctx, span := h.tracer.Start(ctx, "pipeline",
			trace.WithSpanKind(trace.SpanKindClient),
			trace.WithAttributes(h.attrs...),
			trace.WithAttributes(
				attribute.String("db.operation.name", "pipeline"),
				attribute.Int("db.operation.batch.size", len(cmds)),
			),
		)
		defer span.End()
		err := next(ctx, cmds)
		recordError(span, err)
		return err
	}
}

// recordError marks real failures; redis.Nil is a cache miss, not an error.
func recordError(span trace.Span, err error) {
	if err == nil || errors.Is(err, redis.Nil) {
		return
	}
	span.RecordError(err)
	span.SetStatus(codes.Error, err.Error())
}
