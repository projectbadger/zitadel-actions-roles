package config

import (
	"flag"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

var ()

type AppConfig struct {
	Config       string        `yaml:"-"`
	ConfigCreate string        `yaml:"-"`
	Version      bool          `yaml:"-"`
	versionShort bool          `yaml:"-"`
	Log          ConfigLog     `yaml:"log"`
	Server       ConfigServer  `yaml:"server"`
	Zitadel      ConfigZitadel `yaml:"zitadel"`
}

func NewConfig() (*AppConfig, error) {
	cfg := new(AppConfig)
	flag.StringVar(&cfg.Config, "config", "", "Provide a path to the config file")
	flag.StringVar(&cfg.ConfigCreate, "config-create", "", "Provide a path to create a new YAML config file")
	flag.BoolVar(&cfg.Version, "version", false, "Output version")
	flag.BoolVar(&cfg.versionShort, "v", false, "Output version")

	cfg.Log.setupFlags()
	cfg.Server.setupFlags()
	cfg.Zitadel.setupFlags()

	flag.Parse()

	err := cfg.parse()
	return cfg, err
}

func (c *AppConfig) isVersion() bool {
	return c.versionShort || c.Version
}

func (c *AppConfig) CheckVersion(version string, exit bool) bool {
	if c.isVersion() {
		fmt.Println("Version:", version)
		if exit {
			os.Exit(0)
		}
		return true
	}
	return false
}

func (c AppConfig) FromYAMLFile(path string) (cfg *AppConfig, err error) {
	cfg = &AppConfig{}
	fileContents, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	err = yaml.Unmarshal(fileContents, cfg)
	if err != nil {
		return nil, err
	}
	err = cfg.parse()
	return
}

func (c *AppConfig) parse() error {
	var parsedConfig *AppConfig
	var err error
	if c.Config != "" {
		parsedConfig, err = c.FromYAMLFile(c.Config)

		if err != nil {
			return err
		}
	}
	if parsedConfig != nil {
		c.Server.applyIfEmpty(&parsedConfig.Server)
		c.Log.applyIfEmpty(&parsedConfig.Log)
		c.Zitadel.applyIfEmpty(&parsedConfig.Zitadel)
	}
	c.Log.parse()
	c.Zitadel.parse()

	if c.ConfigCreate != "" {
		err = c.createConfig(c.ConfigCreate)
		if err != nil {
			return err
		}
		os.Exit(0)
	}

	return nil
}

func (c *AppConfig) createConfig(path string) error {
	data, err := yaml.Marshal(c)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0640)
}
