package main

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/certimate-go/certimate/pkg/core"
	"github.com/go-acme/lego/v5/platform/env"
	upstream "github.com/go-acme/lego/v5/providers/dns/mailinabox"
)

const (
	providerType = "mailinabox-dns"
	accessType   = "mailinabox-dns"
)

type accessConfig struct {
	Email    setting `json:"email"`
	Password setting `json:"password"`
	BaseUrl  setting `json:"baseUrl"`
}

func (c accessConfig) validate() error {
	if c.Email == "" {
		return fmt.Errorf("DNS access config requires %s", "email")
	}
	if c.Password == "" {
		return fmt.Errorf("DNS access config requires %s", "password")
	}
	if c.BaseUrl == "" {
		return fmt.Errorf("DNS access config requires %s", "baseUrl")
	}
	return nil
}

type providerConfig struct {
	dnsSettings
	HttpTimeout setting `json:"httpTimeout"`
}

func newChallenger(access accessConfig, opts providerConfig) (core.ACMEChallenger, error) {
	if err := access.validate(); err != nil {
		return nil, err
	}
	config := upstream.NewDefaultConfig()
	config.BaseURL = string(access.BaseUrl)
	config.Email = string(access.Email)
	config.Password = string(access.Password)
	config.HTTPClient.Timeout = 30 * time.Second
	if timeout, err := env.ParseSecond(string(opts.HttpTimeout)); err == nil {
		config.HTTPClient.Timeout = timeout
	}
	return upstream.NewDNSProviderConfig(config)
}

func (*server) RuntimeConfig(context.Context) (json.RawMessage, error) {
	defaults := upstream.NewDefaultConfig()
	return json.Marshal(map[string]any{
		"propagation_timeout_seconds":          defaults.PropagationTimeout / time.Second,
		"propagation_polling_interval_seconds": defaults.PollingInterval / time.Second,
		"sequential":                           false,
		"sequence_interval_seconds":            0,
	})
}
