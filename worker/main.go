package main

import (
	"fmt"
	"log"
	"logverse/activities"
	"logverse/config"
	"logverse/workflow"

	"github.com/getsentry/sentry-go"
	"github.com/uber-go/tally/v4/prometheus"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/contrib/opentelemetry"
	sdktally "go.temporal.io/sdk/contrib/tally"
	"go.temporal.io/sdk/interceptor"
	"go.temporal.io/sdk/worker"
)

// release is set by the build command
var release string = "unreleased"

func RegisterWorkflowAndActivity(w worker.Worker, logger *config.StandardLogger) {
	logger.Info("Registering all workflows and activities...")

	// Register Manage S3 Keys Workflow
	w.RegisterWorkflow(workflow.SyncLogsS3ToCHWorkflow)
	logger.Info("Registered workflow: SyncLogsS3ToCHWorkflow")

	// Register Fetch S3 Keys Activity
	w.RegisterActivity(activities.FetchS3KeysActivity)
	logger.Info("Registered activity: FetchS3KeysActivity")

	// Register Insert ClickHouse Activity
	w.RegisterActivity(activities.InsertClickhouseActivity)
	logger.Info("Registered activity: InsertClickhouseActivity")

	logger.Info("Successfully registered all workflows and activities.")
}

func main() {
	cfg := config.GetConfig()
	cfg.Release = release
	logger := config.GetLogger()

	clientInterceptors := []interceptor.ClientInterceptor{}
	workerInterceptors := []interceptor.WorkerInterceptor{}

	if cfg.SentryDSN != "" {
		tracerProvider, err := config.InitTracer(cfg)
		if err != nil {
			logger.Fatalf("Failed to initialize tracer: %v", err)
		}
		defer tracerProvider()
		tracingInterceptor, err := opentelemetry.NewTracingInterceptor(opentelemetry.TracerOptions{})
		if err != nil {
			log.Fatalf("failed to create tracing interceptor: %v", err)
		}
		// panic recovery
		panicked := true
		defer func() {
			if r := recover(); r != nil || panicked {
				err := fmt.Errorf("panic: %v", r)
				sentry.CaptureException(err)
				panic(err)
			}
		}()
		clientInterceptors = []interceptor.ClientInterceptor{
			tracingInterceptor,
		}
		workerInterceptors = []interceptor.WorkerInterceptor{
			tracingInterceptor,
		}
		panicked = false
	}
	// The client and worker are heavyweight objects that should be created once per process.
	c, err := client.Dial(client.Options{
		HostPort:  cfg.TemporalAddress,
		Namespace: cfg.TemporalNamespace,
		MetricsHandler: sdktally.NewMetricsHandler(config.NewPrometheusScope(logger, prometheus.Configuration{
			ListenAddress: "0.0.0.0:9090",
			TimerType:     "histogram",
		})),
		Interceptors: clientInterceptors})
	if err != nil {
		logger.Fatal("Unable to create client:", err)
	}
	defer c.Close()

	taskQueue := "logverse-queue"

	w := worker.New(c, taskQueue, worker.Options{
		Interceptors: workerInterceptors})

	RegisterWorkflowAndActivity(w, logger)

	err = w.Run(worker.InterruptCh())
	if err != nil {
		logger.Fatal("Unable to start worker:", err)
	}
}
