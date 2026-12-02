package otel

import (
	"context"
	"testing"

	apiotel "go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/sdk/log"
)

func TestNewRegistersLoggerProvider(t *testing.T) {
	logger := apiotel.GetLoggerProvider()
	tracer := apiotel.GetTracerProvider()
	meter := apiotel.GetMeterProvider()
	propagator := apiotel.GetTextMapPropagator()
	t.Cleanup(func() {
		apiotel.SetLoggerProvider(logger)
		apiotel.SetTracerProvider(tracer)
		apiotel.SetMeterProvider(meter)
		apiotel.SetTextMapPropagator(propagator)
	})
	// Explicitly disable exporters so initialization requires no external service.
	for _, name := range []string{"OTEL_TRACES_EXPORTER", "OTEL_METRICS_EXPORTER", "OTEL_LOGS_EXPORTER"} {
		t.Setenv(name, "none")
	}
	pipeline, err := New(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := pipeline.Shutdown(context.Background()); err != nil {
			t.Errorf("shutdown: %v", err)
		}
	})
	if _, ok := apiotel.GetLoggerProvider().(*log.LoggerProvider); !ok {
		t.Fatal("SDK logger provider was not registered with the stable global API")
	}
}
