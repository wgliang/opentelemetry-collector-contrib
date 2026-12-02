// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

package tencentcloudapmexporter // import "github.com/open-telemetry/opentelemetry-collector-contrib/exporter/tencentcloudapmexporter"

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"

	"go.opentelemetry.io/collector/component"
	"go.opentelemetry.io/collector/consumer/consumererror"
	"go.opentelemetry.io/collector/exporter"
	"go.opentelemetry.io/collector/pdata/plog"
	"go.opentelemetry.io/collector/pdata/plog/plogotlp"
	"go.opentelemetry.io/collector/pdata/pmetric"
	"go.opentelemetry.io/collector/pdata/pmetric/pmetricotlp"
	"go.opentelemetry.io/collector/pdata/ptrace"
	"go.opentelemetry.io/collector/pdata/ptrace/ptraceotlp"
	"go.uber.org/zap"
)

const (
	tracesPath  = "/v1/traces"
	metricsPath = "/v1/metrics"
	logsPath    = "/v1/logs"
)

type responseParser func([]byte) error

type apmExporter struct {
	cfg    *Config
	set    exporter.Settings
	client *http.Client
}

func newAPMExporter(cfg *Config, set exporter.Settings) (*apmExporter, error) {
	return &apmExporter{cfg: cfg, set: set}, nil
}

func (e *apmExporter) start(ctx context.Context, host component.Host) error {
	client, err := e.cfg.ClientConfig.ToClient(ctx, host.GetExtensions(), e.set.TelemetrySettings)
	if err != nil {
		return err
	}
	e.client = client
	return nil
}

func (e *apmExporter) shutdown(context.Context) error {
	e.client = nil
	return nil
}

func (e *apmExporter) pushTraces(ctx context.Context, td ptrace.Traces) error {
	injectTraceToken(td, e.cfg)
	body, err := ptraceotlp.NewExportRequestFromTraces(td).MarshalProto()
	if err != nil {
		return consumererror.NewPermanent(fmt.Errorf("marshal OTLP traces: %w", err))
	}
	return e.post(ctx, tracesPath, body, func(data []byte) error {
		if len(data) == 0 {
			return nil
		}
		resp := ptraceotlp.NewExportResponse()
		if err := resp.UnmarshalProto(data); err != nil {
			e.set.Logger.Debug("cannot decode APM traces response", zap.Error(err))
			return nil
		}
		partial := resp.PartialSuccess()
		if rejected := partial.RejectedSpans(); rejected > 0 {
			return fmt.Errorf("tencentcloudapm rejected %d spans: %s", rejected, partial.ErrorMessage())
		}
		return nil
	})
}

func (e *apmExporter) pushMetrics(ctx context.Context, md pmetric.Metrics) error {
	injectMetricToken(md, e.cfg)
	body, err := pmetricotlp.NewExportRequestFromMetrics(md).MarshalProto()
	if err != nil {
		return consumererror.NewPermanent(fmt.Errorf("marshal OTLP metrics: %w", err))
	}
	return e.post(ctx, metricsPath, body, func(data []byte) error {
		if len(data) == 0 {
			return nil
		}
		resp := pmetricotlp.NewExportResponse()
		if err := resp.UnmarshalProto(data); err != nil {
			e.set.Logger.Debug("cannot decode APM metrics response", zap.Error(err))
			return nil
		}
		partial := resp.PartialSuccess()
		if rejected := partial.RejectedDataPoints(); rejected > 0 {
			return fmt.Errorf("tencentcloudapm rejected %d data points: %s", rejected, partial.ErrorMessage())
		}
		return nil
	})
}

func (e *apmExporter) pushLogs(ctx context.Context, ld plog.Logs) error {
	injectLogToken(ld, e.cfg)
	body, err := plogotlp.NewExportRequestFromLogs(ld).MarshalProto()
	if err != nil {
		return consumererror.NewPermanent(fmt.Errorf("marshal OTLP logs: %w", err))
	}
	return e.post(ctx, logsPath, body, func(data []byte) error {
		if len(data) == 0 {
			return nil
		}
		resp := plogotlp.NewExportResponse()
		if err := resp.UnmarshalProto(data); err != nil {
			e.set.Logger.Debug("cannot decode APM logs response", zap.Error(err))
			return nil
		}
		partial := resp.PartialSuccess()
		if rejected := partial.RejectedLogRecords(); rejected > 0 {
			return fmt.Errorf("tencentcloudapm rejected %d log records: %s", rejected, partial.ErrorMessage())
		}
		return nil
	})
}

func (e *apmExporter) post(ctx context.Context, path string, body []byte, parse responseParser) error {
	endpoint := strings.TrimRight(e.cfg.ClientConfig.Endpoint, "/") + path
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return consumererror.NewPermanent(err)
	}
	req.Header.Set("Content-Type", "application/x-protobuf")

	resp, err := e.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return consumererror.NewOTLPHTTPError(
			fmt.Errorf("tencentcloudapm OTLP export failed: %s: %s", resp.Status, strings.TrimSpace(string(data))),
			resp.StatusCode,
		)
	}
	return parse(data)
}

func injectTraceToken(td ptrace.Traces, cfg *Config) {
	for i := 0; i < td.ResourceSpans().Len(); i++ {
		td.ResourceSpans().At(i).Resource().Attributes().PutStr(cfg.TokenAttributeKey, string(cfg.Token))
	}
}

func injectMetricToken(md pmetric.Metrics, cfg *Config) {
	for i := 0; i < md.ResourceMetrics().Len(); i++ {
		md.ResourceMetrics().At(i).Resource().Attributes().PutStr(cfg.TokenAttributeKey, string(cfg.Token))
	}
}

func injectLogToken(ld plog.Logs, cfg *Config) {
	for i := 0; i < ld.ResourceLogs().Len(); i++ {
		ld.ResourceLogs().At(i).Resource().Attributes().PutStr(cfg.TokenAttributeKey, string(cfg.Token))
	}
}
