// Package observability 提供 OpenTelemetry 链路追踪初始化。
package observability

import (
	"context"
	"os"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

const tracerName = "tianji"

// InitTracer 初始化全局 TracerProvider。设置环境变量 TJ_OTEL=stdout 时输出到控制台，
// 否则使用 no-op（不产生开销）。返回 Shutdown 供进程退出时调用。
func InitTracer(serviceName string) (func(context.Context) error, error) {
	if os.Getenv("TJ_OTEL") == "" {
		return func(context.Context) error { return nil }, nil
	}
	exp, err := stdouttrace.New(stdouttrace.WithPrettyPrint())
	if err != nil {
		return nil, err
	}
	_ = serviceName
	tp := sdktrace.NewTracerProvider(sdktrace.WithBatcher(exp))
	otel.SetTracerProvider(tp)
	return tp.Shutdown, nil
}

// Tracer 获取全局 tracer
func Tracer() trace.Tracer {
	return otel.Tracer(tracerName)
}
