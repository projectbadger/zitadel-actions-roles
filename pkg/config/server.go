package config

import (
	"errors"
	"flag"
	"os"
)

var (
	errMissingPrivateKeyFile  = errors.New("private key file missing")
	errMissingData            = errors.New("missing data")
	errMissingCertificateFile = errors.New("certificate file missing")
)

type ConfigServer struct {
	HTTP  ConfigServerHTTP  `yaml:"http"`
	HTTPS ConfigServerHTTPS `yaml:"https"`
}

type ConfigServerHTTP struct {
	IP   string `yaml:"ip"`
	Port string `yaml:"port"`
}

type ConfigTLS struct {
	UseTLS        bool   `yaml:"use_tls"`
	Certificate   string `yaml:"certificate"`
	CACertificate string `yaml:"ca_certificate"`
	PrivateKey    string `yaml:"private_key"`
}

type ConfigServerHTTPS struct {
	IP   string    `yaml:"ip"`
	Port string    `yaml:"port"`
	TLS  ConfigTLS `yaml:"tls"`
}

func (c *ConfigServerHTTPS) IsSet() error {
	if !c.TLS.UseTLS {
		return nil
	}
	if c.IP == "" ||
		c.Port == "" ||
		c.TLS.Certificate == "" ||
		c.TLS.PrivateKey == "" {
		return errMissingData
	}
	if stat, err := os.Stat(c.TLS.Certificate); err != nil || stat.IsDir() {
		return errMissingCertificateFile
	}
	if stat, err := os.Stat(c.TLS.PrivateKey); err != nil || stat.IsDir() {
		return errMissingPrivateKeyFile
	}
	return nil
}

func (c *ConfigServer) applyIfEmpty(cfg *ConfigServer) {
	if (c.HTTP.IP == "127.0.0.1" || c.HTTP.IP == "") && cfg.HTTP.IP != "" {
		c.HTTP.IP = cfg.HTTP.IP
	}
	if (c.HTTPS.IP == "127.0.0.1" || c.HTTPS.IP == "") && cfg.HTTPS.IP != "" {
		c.HTTPS.IP = cfg.HTTPS.IP
	}
	if (c.HTTP.Port == "3000" || c.HTTP.Port == "") && cfg.HTTP.Port != "" {
		c.HTTP.Port = cfg.HTTP.Port
	}
	if (c.HTTPS.Port == "3443" || c.HTTPS.Port == "") && cfg.HTTPS.Port != "" {
		c.HTTPS.Port = cfg.HTTPS.Port
	}
	c.HTTPS.TLS = cfg.HTTPS.TLS
}

func (c *ConfigServer) setupFlags() {
	flag.StringVar(&c.HTTP.IP, "http-ip", "127.0.0.1", "HTTP Listen IP")
	flag.StringVar(&c.HTTP.Port, "http-port", "3000", "HTTP Listen Port")
	flag.StringVar(&c.HTTPS.IP, "https-ip", "127.0.0.1", "HTTPS Listen IP")
	flag.StringVar(&c.HTTPS.Port, "https-port", "3443", "HTTPS Listen Port")
}
