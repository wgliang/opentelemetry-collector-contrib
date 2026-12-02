// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

package tencentcloudapmexporter

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/collector/exporter/exportertest"
	"go.opentelemetry.io/collector/pdata/plog"
	"go.opentelemetry.io/collector/pdata/plog/plogotlp"
	"go.opentelemetry.io/collector/pdata/pmetric"
	"go.opentelemetry.io/collector/pdata/pmetric/pmetricotlp"
	"go.opentelemetry.io/collector/pdata/ptrace"
	"go.opentelemetry.io/collector/pdata/ptrace/ptraceotlp"

	"github.com/open-telemetry/opentelemetry-collector-contrib/exporter/tencentcloudapmexporter/internal/metadata"
)

type capturedRequest struct {
	path        string
	contentType string
	body        []byte
}

func newTestExporter(endpoint string, t *testing.T) *apmExporter {
	cfg := createDefaultConfig().(*Config)
	cfg.ClientConfig.Endpoint = endpoint
	cfg.Token = "test-token"
	exp, err := newAPMExporter(cfg, exportertest.NewNopSettings(metadata.Type))
	require.NoError(t, err)
	exp.client = http.DefaultClient
	return exp
}

func captureServer(t *testing.T, status int, captured *capturedRequest) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		captured.path = r.URL.Path
		captured.contentType = r.Header.Get("Content-Type")
		captured.body = body
		w.WriteHeader(status)
	}))
}

func TestPushTracesInjectsToken(t *testing.T) {
	captured := &capturedRequest{}
	server := captureServer(t, http.StatusOK, captured)
	defer server.Close()

	exp := newTestExporter(server.URL+"/", t)
	td := ptrace.NewTraces()
	td.ResourceSpans().AppendEmpty().Resource().Attributes().PutStr("service.name", "svc")

	require.NoError(t, exp.pushTraces(context.Background(), td))
	require.Equal(t, tracesPath, captured.path)
	require.Equal(t, "application/x-protobuf", captured.contentType)

	req := ptraceotlp.NewExportRequest()
	require.NoError(t, req.UnmarshalProto(captured.body))
	attrs := req.Traces().ResourceSpans().At(0).Resource().Attributes()
	token, ok := attrs.Get(defaultTokenAttributeKey)
	require.True(t, ok)
	require.Equal(t, "test-token", token.Str())
	serviceName, ok := attrs.Get("service.name")
	require.True(t, ok)
	require.Equal(t, "svc", serviceName.Str())
}

func TestPushMetricsInjectsToken(t *testing.T) {
	captured := &capturedRequest{}
	server := captureServer(t, http.StatusOK, captured)
	defer server.Close()

	exp := newTestExporter(server.URL, t)
	md := pmetric.NewMetrics()
	md.ResourceMetrics().AppendEmpty()

	require.NoError(t, exp.pushMetrics(context.Background(), md))
	require.Equal(t, metricsPath, captured.path)

	req := pmetricotlp.NewExportRequest()
	require.NoError(t, req.UnmarshalProto(captured.body))
	token, ok := req.Metrics().ResourceMetrics().At(0).Resource().Attributes().Get(defaultTokenAttributeKey)
	require.True(t, ok)
	require.Equal(t, "test-token", token.Str())
}

func TestPushLogsInjectsToken(t *testing.T) {
	captured := &capturedRequest{}
	server := captureServer(t, http.StatusOK, captured)
	defer server.Close()

	exp := newTestExporter(server.URL, t)
	ld := plog.NewLogs()
	ld.ResourceLogs().AppendEmpty()

	require.NoError(t, exp.pushLogs(context.Background(), ld))
	require.Equal(t, logsPath, captured.path)

	req := plogotlp.NewExportRequest()
	require.NoError(t, req.UnmarshalProto(captured.body))
	token, ok := req.Logs().ResourceLogs().At(0).Resource().Attributes().Get(defaultTokenAttributeKey)
	require.True(t, ok)
	require.Equal(t, "test-token", token.Str())
}

func TestPushTracesServerError(t *testing.T) {
	captured := &capturedRequest{}
	server := captureServer(t, http.StatusInternalServerError, captured)
	defer server.Close()

	exp := newTestExporter(server.URL, t)
	td := ptrace.NewTraces()
	td.ResourceSpans().AppendEmpty()

	err := exp.pushTraces(context.Background(), td)
	require.ErrorContains(t, err, "500")
}

func TestCustomTokenAttributeKey(t *testing.T) {
	captured := &capturedRequest{}
	server := captureServer(t, http.StatusOK, captured)
	defer server.Close()

	exp := newTestExporter(server.URL, t)
	exp.cfg.TokenAttributeKey = "apm_token"
	td := ptrace.NewTraces()
	td.ResourceSpans().AppendEmpty()

	require.NoError(t, exp.pushTraces(context.Background(), td))
	req := ptraceotlp.NewExportRequest()
	require.NoError(t, req.UnmarshalProto(captured.body))
	attrs := req.Traces().ResourceSpans().At(0).Resource().Attributes()
	_, foundDefault := attrs.Get(defaultTokenAttributeKey)
	require.False(t, foundDefault)
	token, foundCustom := attrs.Get("apm_token")
	require.True(t, foundCustom)
	require.Equal(t, "test-token", token.Str())
}

func responseServer(body []byte) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(body)
	}))
}

func TestPartialSuccessIsReported(t *testing.T) {
	tracesResp := ptraceotlp.NewExportResponse()
	tracesResp.PartialSuccess().SetRejectedSpans(1)
	tracesResp.PartialSuccess().SetErrorMessage("invalid span")
	tracesBody, err := tracesResp.MarshalProto()
	require.NoError(t, err)

	metricsResp := pmetricotlp.NewExportResponse()
	metricsResp.PartialSuccess().SetRejectedDataPoints(2)
	metricsResp.PartialSuccess().SetErrorMessage("invalid point")
	metricsBody, err := metricsResp.MarshalProto()
	require.NoError(t, err)

	logsResp := plogotlp.NewExportResponse()
	logsResp.PartialSuccess().SetRejectedLogRecords(3)
	logsResp.PartialSuccess().SetErrorMessage("invalid record")
	logsBody, err := logsResp.MarshalProto()
	require.NoError(t, err)

	tests := []struct {
		name     string
		body     []byte
		push     func(*apmExporter) error
		wantText string
	}{
		{
			name: "traces",
			body: tracesBody,
			push: func(exp *apmExporter) error {
				td := ptrace.NewTraces()
				td.ResourceSpans().AppendEmpty()
				return exp.pushTraces(context.Background(), td)
			},
			wantText: "rejected 1 spans",
		},
		{
			name: "metrics",
			body: metricsBody,
			push: func(exp *apmExporter) error {
				md := pmetric.NewMetrics()
				md.ResourceMetrics().AppendEmpty()
				return exp.pushMetrics(context.Background(), md)
			},
			wantText: "rejected 2 data points",
		},
		{
			name: "logs",
			body: logsBody,
			push: func(exp *apmExporter) error {
				ld := plog.NewLogs()
				ld.ResourceLogs().AppendEmpty()
				return exp.pushLogs(context.Background(), ld)
			},
			wantText: "rejected 3 log records",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := responseServer(tt.body)
			defer server.Close()
			exp := newTestExporter(server.URL, t)
			require.ErrorContains(t, tt.push(exp), tt.wantText)
		})
	}
}

func TestShutdownClearsClient(t *testing.T) {
	exp := newTestExporter("http://localhost:4319", t)
	require.NotNil(t, exp.client)
	require.NoError(t, exp.shutdown(context.Background()))
	require.Nil(t, exp.client)
}
