package config

import (
	"strings"

	"github.com/getsentry/sentry-go"
	sentryotel "github.com/getsentry/sentry-go/otel"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/sdk/resource"
	oteltrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
)

func InitTracer(config *Config) func() {
	// Initialize sentry+otel only when the environment in not local
	// As we can debug it using local logs
	if strings.EqualFold(config.DGN, "local") {
		return func() {}
	}
	// Initialize sentry
	err := sentry.Init(sentry.ClientOptions{
		Dsn:              config.SentryDSN,
		Debug:            config.SentryDebug,
		AttachStacktrace: true,
		Environment:      config.DGN,
		Release:          config.Name,
		EnableTracing:    true,
		TracesSampleRate: 1.0,
		BeforeSendTransaction: func(event *sentry.Event, hint *sentry.EventHint) *sentry.Event {
			// OTEL send transaction based on TracesSampleRate.
			// When we set value of TracesSampleRate to low, it does not send transaction associated with error event to sentry.
			// This cause issue on sentry, as we were not able see to any span (DB calls and external service calls).
			return event
		},
	})
	if err != nil {
		panic(err)
	}

	// Initialize OTEL
	// Define name and other required stuff
	r, err := resource.Merge(
		resource.Default(),
		resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceName(config.Name),
		),
	)
	if err != nil {
		panic(err)
	}
	// Initialize trace provider with sentry span processor and defined service resource
	tp := oteltrace.NewTracerProvider(
		oteltrace.WithSpanProcessor(sentryotel.NewSentrySpanProcessor()),
		oteltrace.WithResource(r),
	)
	otel.SetTracerProvider(tp)
	// Set sentry as trace propagator
	otel.SetTextMapPropagator(sentryotel.NewSentryPropagator())
	// Return sentry buffer flusher
	return func() {
		sentry.Flush(config.SentryContextTimeout)
	}
}
