package config

import (
	"os"
	"testing"
)

func TestConfigServer(t *testing.T) {
	t.Run("Test IsSet", func(t *testing.T) {
		cfg := &ConfigServer{
			HTTPS: ConfigServerHTTPS{
				IP:   "0.0.0.0",
				Port: "443",
				TLS: ConfigTLS{
					UseTLS: false,
				},
			},
		}
		if err := cfg.HTTPS.IsSet(); err != nil {
			t.Errorf("should not see error: %s", err)
		}
		cfg.HTTPS.TLS.UseTLS = true
		if err := cfg.HTTPS.IsSet(); err == nil {
			t.Errorf("should see error, but was nil")
		}
		cfg.HTTPS.TLS.UseTLS = true
		if err := cfg.HTTPS.IsSet(); err == nil {
			t.Errorf("should see error, but was nil")
		}
		// just a file to check for existence
		cfg.HTTPS.TLS.Certificate = os.Args[0]
		cfg.HTTPS.TLS.PrivateKey = os.Args[0]
		if err := cfg.HTTPS.IsSet(); err != nil {
			t.Errorf("should not see error: %s", err)
		}
		cfg.HTTPS.TLS.PrivateKey = "."
		if err := cfg.HTTPS.IsSet(); err == nil {
			t.Errorf("should see error, but was nil")
		}
		cfg.HTTPS.TLS.PrivateKey = os.Args[0]
		cfg.HTTPS.TLS.Certificate = "."
		if err := cfg.HTTPS.IsSet(); err == nil {
			t.Errorf("should see error, but was nil")
		}
	})
}
