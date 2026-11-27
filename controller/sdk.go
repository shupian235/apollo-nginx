package main

import (
	"github.com/apolloconfig/agollo/v4"
	"github.com/apolloconfig/agollo/v4/env/config"
	"github.com/apolloconfig/agollo/v4/storage"
	"os"
	"strings"
)

type listener struct{ wake chan struct{} }

func (l listener) signal() {
	select {
	case l.wake <- struct{}{}:
	default:
	}
}
func (l listener) OnChange(*storage.ChangeEvent)           { l.signal() }
func (l listener) OnNewestChange(*storage.FullChangeEvent) { l.signal() }
func subscribe(c Config, w chan struct{}) (agollo.Client, error) {
	cfg := &config.AppConfig{AppID: c.AppId, Cluster: c.Cluster, NamespaceName: c.Namespace, IP: c.ConfigService, MustStart: true}
	if c.AccessKeyFile != "" {
		b, e := os.ReadFile(c.AccessKeyFile)
		if e != nil {
			return nil, e
		}
		cfg.Secret = strings.TrimSpace(string(b))
	}
	client, e := agollo.StartWithConfig(func() (*config.AppConfig, error) { return cfg, nil })
	if e == nil {
		client.AddChangeListener(listener{w})
	}
	return client, e
}
