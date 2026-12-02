// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

package tencentcloudapmexporter

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/collector/component"
	"go.opentelemetry.io/collector/exporter/exportertest"

	"github.com/open-telemetry/opentelemetry-collector-contrib/exporter/tencentcloudapmexporter/internal/metadata"
)

func TestNewFactory(t *testing.T) {
	factory := NewFactory()
	require.Equal(t, component.MustNewType("tencentcloud_apm"), factory.Type())

	cfg := factory.CreateDefaultConfig()
	require.IsType(t, &Config{}, cfg)
	cfg.(*Config).ClientConfig.Endpoint = "http://localhost:4319"
	cfg.(*Config).Token = "test-token"

	set := exportertest.NewNopSettings(metadata.Type)
	_, err := factory.CreateTraces(context.Background(), set, cfg)
	require.NoError(t, err)
	_, err = factory.CreateMetrics(context.Background(), set, cfg)
	require.NoError(t, err)
	_, err = factory.CreateLogs(context.Background(), set, cfg)
	require.NoError(t, err)
}

func TestFactoryRejectsWrongConfigType(t *testing.T) {
	factory := NewFactory()
	set := exportertest.NewNopSettings(metadata.Type)
	_, err := factory.CreateTraces(context.Background(), set, component.Config(nil))
	require.Error(t, err)
}
