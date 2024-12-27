package config

import (
	"fmt"
	"strings"

	"github.com/getsentry/sentry-go"
	sentryotel "github.com/getsentry/sentry-go/otel"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/sdk/resource"
	oteltrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
)

func InitTracer(config *Config) (func(), error) {
	// Initialize Sentry and OTEL only when the environment is not local
	if strings.EqualFold(config.DGN, "local") {
		return func() {}, nil
	}

	// Initialize Sentry
	err := sentry.Init(sentry.ClientOptions{
		Dsn:              config.SentryDSN,
		Debug:            config.SentryDebug,
		AttachStacktrace: true,
		Environment:      config.DGN,
		Release:          config.Name,
		EnableTracing:    true,
		TracesSampleRate: 1.0,
		BeforeSendTransaction: func(event *sentry.Event, hint *sentry.EventHint) *sentry.Event {
			// Ensure spans are sent with error events
			return event
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to initialize Sentry: %w", err)
	}

	// Initialize OTEL
	r, err := resource.Merge(
		resource.Default(),
		resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceNameKey.String(config.Name),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create OTEL resource: %w", err)
	}

	tp := oteltrace.NewTracerProvider(
		oteltrace.WithSpanProcessor(sentryotel.NewSentrySpanProcessor()),
		oteltrace.WithResource(r),
	)
	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(sentryotel.NewSentryPropagator())

	// Return the Sentry flush function
	return func() {
		sentry.Flush(config.SentryContextTimeout)
	}, nil
}
