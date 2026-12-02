// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

package tencentcloudapmexporter

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/collector/component/componenttest"
)

func TestCreateDefaultConfig(t *testing.T) {
	cfg := createDefaultConfig().(*Config)
	require.NoError(t, componenttest.CheckConfigStruct(cfg))
	require.Equal(t, defaultTokenAttributeKey, cfg.TokenAttributeKey)
	require.Equal(t, 30*time.Second, cfg.ClientConfig.Timeout)
	require.True(t, cfg.RetryConfig.Enabled)
}

func TestConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*Config)
		wantErr string
	}{
		{
			name:    "missing endpoint",
			mutate:  func(*Config) {},
			wantErr: "'endpoint' must be configured",
		},
		{
			name: "bad scheme",
			mutate: func(cfg *Config) {
				cfg.ClientConfig.Endpoint = "ftp://localhost:4319"
			},
			wantErr: "http or https",
		},
		{
			name: "missing token",
			mutate: func(cfg *Config) {
				cfg.ClientConfig.Endpoint = "http://localhost:4319"
			},
			wantErr: "'token' must be configured",
		},
		{
			name: "empty attribute key",
			mutate: func(cfg *Config) {
				cfg.ClientConfig.Endpoint = "http://localhost:4319"
				cfg.Token = "test-token"
				cfg.TokenAttributeKey = ""
			},
			wantErr: "'token_attribute_key' must not be empty",
		},
		{
			name: "valid",
			mutate: func(cfg *Config) {
				cfg.ClientConfig.Endpoint = "http://localhost:4319"
				cfg.Token = "test-token"
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := createDefaultConfig().(*Config)
			tt.mutate(cfg)
			err := cfg.Validate()
			if tt.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorContains(t, err, tt.wantErr)
		})
	}
}
