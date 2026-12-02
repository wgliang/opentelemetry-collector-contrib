// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

package tencentcloudapmexporter // import "github.com/open-telemetry/opentelemetry-collector-contrib/exporter/tencentcloudapmexporter"

import (
	"errors"
	"fmt"
	"net/url"

	"go.opentelemetry.io/collector/component"
	"go.opentelemetry.io/collector/config/confighttp"
	"go.opentelemetry.io/collector/config/configopaque"
	"go.opentelemetry.io/collector/config/configoptional"
	"go.opentelemetry.io/collector/config/configretry"
	"go.opentelemetry.io/collector/exporter/exporterhelper"
)

const defaultTokenAttributeKey = "token"

// Config defines configuration for the TencentCloud APM exporter.
type Config struct {
	// ClientConfig holds the OTLP/HTTP endpoint and HTTP client settings.
	// Set endpoint to the access point shown in the APM console, for example
	// http://pl-demo.ap-guangzhou.apm.tencentcs.com:4319.
	ClientConfig confighttp.ClientConfig `mapstructure:",squash"`

	// Token is the access token obtained from the TencentCloud APM console.
	// It is sent as a resource attribute so that APM can identify the business system.
	Token configopaque.String `mapstructure:"token"`

	// TokenAttributeKey is the resource attribute key used to carry the token.
	TokenAttributeKey string `mapstructure:"token_attribute_key"`

	// QueueConfig configures the sending queue.
	QueueConfig configoptional.Optional[exporterhelper.QueueBatchConfig] `mapstructure:"sending_queue"`

	// RetryConfig configures retry behavior on export failures.
	RetryConfig configretry.BackOffConfig `mapstructure:"retry_on_failure"`
}

var _ component.Config = (*Config)(nil)

// Validate checks whether the exporter configuration is valid.
func (cfg *Config) Validate() error {
	if cfg.ClientConfig.Endpoint == "" {
		return errors.New("'endpoint' must be configured")
	}
	u, err := url.Parse(cfg.ClientConfig.Endpoint)
	if err != nil {
		return fmt.Errorf("invalid 'endpoint': %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("'endpoint' must use http or https scheme, got %q", u.Scheme)
	}
	if cfg.Token == "" {
		return errors.New("'token' must be configured")
	}
	if cfg.TokenAttributeKey == "" {
		return errors.New("'token_attribute_key' must not be empty")
	}
	return nil
}
