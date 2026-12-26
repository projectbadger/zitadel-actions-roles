package config

import (
	"os"
	"testing"
)

func newTestingConfig(suffix string) *AppConfig {
	if suffix == "" {
		// return default
		return &AppConfig{
			Log: ConfigLog{
				Level:        "error",
				Output:       "",
				Format:       "text",
				outputStdout: true,
			},
			Zitadel: ConfigZitadel{
				Actions: ConfigActions{
					Claims: ConfigAction{
						Mappings: ConfigMappings{},
					},
					SamlAttributes: ConfigAction{
						Mappings: ConfigMappings{},
					},
				},
			},
			Server: ConfigServer{
				HTTP: ConfigServerHTTP{
					IP:   "127.0.0.1",
					Port: "3000",
				},
				HTTPS: ConfigServerHTTPS{
					IP:   "127.0.0.1",
					Port: "3443",
					TLS: ConfigTLS{
						UseTLS:        false,
						Certificate:   "",
						PrivateKey:    "",
						CACertificate: "",
					},
				},
			},
		}
	}
	return &AppConfig{
		Log: ConfigLog{
			Level:        "debug",
			Output:       "./file.log" + suffix,
			Format:       "json",
			outputStdout: false,
		},
		Zitadel: ConfigZitadel{
			Actions: ConfigActions{
				Claims: ConfigAction{
					Mappings: ConfigMappings{
						"key" + suffix: &ConfigMapping{
							ValueSelector: "function",
						},
					},
				},
				SamlAttributes: ConfigAction{
					Mappings: ConfigMappings{
						"attr" + suffix: &ConfigMapping{
							ValueSelector: "function",
						},
					},
				},
			},
			SigningKey: "key",
		},
		Server: ConfigServer{
			HTTP: ConfigServerHTTP{
				IP:   "0.0.0.0",
				Port: "12345",
			},
			HTTPS: ConfigServerHTTPS{
				IP:   "0.0.0.0",
				Port: "12443",
				TLS: ConfigTLS{
					UseTLS:        true,
					Certificate:   "./certificate" + suffix + ".pem",
					PrivateKey:    "./privatekey" + suffix + ".pem",
					CACertificate: "./cacertificate" + suffix + ".pem",
				},
			},
		},
	}
}

func TestAppConfig(t *testing.T) {
	t.Run("Test Default", func(t *testing.T) {
		cfg, err := NewConfig()
		if err != nil {
			t.Errorf("error getting new config: %s", err)
			return
		}
		if !cfg.Log.outputStdout {
			t.Errorf("log not to stdout")
			return
		}
		if cfg.CheckVersion("version", false) {
			t.Errorf("should not have version")
			return
		}
		cfg.versionShort = true
		if !cfg.CheckVersion("version", false) {
			t.Errorf("should have version")
			return
		}
		cfg.versionShort = false
		cfg.Server.HTTP.IP = "0.0.0.0"
		cfg.Server.HTTP.Port = "23456"
		newCfg, _ := os.CreateTemp(".", "testcfg*.yml")
		defer os.Remove(newCfg.Name())
		newCfg.Close()
		cfg.ConfigCreate = newCfg.Name()
		cfg.createConfig(cfg.ConfigCreate)
		cfg.ConfigCreate = ""
		cfg.Config = newCfg.Name()
		cfg2, _ := cfg.FromYAMLFile(newCfg.Name())
		if cfg2.Server.HTTP.IP != "0.0.0.0" {
			t.Errorf("ip does not match. expected 0.0.0.0, got %s", cfg2.Server.HTTP.IP)
			return
		}
		if cfg2.Server.HTTP.Port != "23456" {
			t.Errorf("port does not match. expected 23456, got %s", cfg2.Server.HTTP.IP)
			return
		}
	})
	t.Run("Test applyIfEmpty", func(t *testing.T) {
		tests := map[string]*struct {
			Config           *AppConfig
			OverridingConfig *AppConfig
			ExpectedConfig   *AppConfig
		}{
			"empty overridden": {
				Config:           &AppConfig{},
				OverridingConfig: newTestingConfig("1"),
				ExpectedConfig:   newTestingConfig("1"),
			},
			"filled overridden": {
				Config:           newTestingConfig(""),
				OverridingConfig: newTestingConfig("1"),
				ExpectedConfig:   newTestingConfig("1"),
			},
			"filled not overridden": {
				Config:           newTestingConfig("1"),
				OverridingConfig: newTestingConfig("2"),
				ExpectedConfig: &AppConfig{
					Log: ConfigLog{
						Level:        "debug",
						Output:       "./file.log1",
						Format:       "json",
						outputStdout: false,
					},
					Zitadel: ConfigZitadel{
						Actions: ConfigActions{
							Claims: ConfigAction{
								Mappings: ConfigMappings{
									"key1": &ConfigMapping{
										ValueSelector: "function",
									},
								},
							},
							SamlAttributes: ConfigAction{
								Mappings: ConfigMappings{
									"attr1": &ConfigMapping{
										ValueSelector: "function",
									},
								},
							},
						},
						SigningKey: "key",
					},
					Server: ConfigServer{
						HTTP: ConfigServerHTTP{
							IP:   "0.0.0.0",
							Port: "12345",
						},
						HTTPS: ConfigServerHTTPS{
							IP:   "0.0.0.0",
							Port: "12443",
							TLS: ConfigTLS{
								UseTLS: true,
								// Not available in CLI, will override:
								Certificate:   "./certificate2.pem",
								PrivateKey:    "./privatekey2.pem",
								CACertificate: "./cacertificate2.pem",
							},
						},
					},
				},
			},
		}

		for testName, test := range tests {
			t.Run(testName, func(t *testing.T) {

				// override all possible values
				test.Config.Server.applyIfEmpty(&test.OverridingConfig.Server)
				test.Config.Log.applyIfEmpty(&test.OverridingConfig.Log)
				test.Config.Zitadel.applyIfEmpty(&test.OverridingConfig.Zitadel)
				// additional parsing
				test.Config.Log.parse()
				test.Config.Zitadel.parse()
				test.ExpectedConfig.Log.parse()
				test.ExpectedConfig.Zitadel.parse()
				// test
				t.Run("ConfigServer", func(t *testing.T) {
					if test.Config.Server.HTTP.IP != test.ExpectedConfig.Server.HTTP.IP {
						t.Errorf("HTTP IP doesn't match, expected '%s', got '%s'", test.ExpectedConfig.Server.HTTP.IP, test.Config.Server.HTTP.IP)
					}
					if test.Config.Server.HTTP.Port != test.ExpectedConfig.Server.HTTP.Port {
						t.Errorf("HTTP Port doesn't match, expected '%s', got '%s'", test.ExpectedConfig.Server.HTTP.Port, test.Config.Server.HTTP.Port)
					}
					if test.Config.Server.HTTPS.IP != test.ExpectedConfig.Server.HTTPS.IP {
						t.Errorf("HTTPS IP doesn't match, expected '%s', got '%s'", test.ExpectedConfig.Server.HTTPS.IP, test.Config.Server.HTTPS.IP)
					}
					if test.Config.Server.HTTPS.Port != test.ExpectedConfig.Server.HTTPS.Port {
						t.Errorf("HTTPS Port doesn't match, expected '%s', got '%s'", test.ExpectedConfig.Server.HTTPS.Port, test.Config.Server.HTTPS.Port)
					}
					if test.Config.Server.HTTPS.TLS.CACertificate != test.ExpectedConfig.Server.HTTPS.TLS.CACertificate {
						t.Errorf("HTTPS TLS CACertificate doesn't match, expected '%s', got '%s'", test.ExpectedConfig.Server.HTTPS.TLS.CACertificate, test.Config.Server.HTTPS.TLS.CACertificate)
					}
					if test.Config.Server.HTTPS.TLS.Certificate != test.ExpectedConfig.Server.HTTPS.TLS.Certificate {
						t.Errorf("HTTPS TLS Certificate doesn't match, expected '%s', got '%s'", test.ExpectedConfig.Server.HTTPS.TLS.Certificate, test.Config.Server.HTTPS.TLS.Certificate)
					}
					if test.Config.Server.HTTPS.TLS.PrivateKey != test.ExpectedConfig.Server.HTTPS.TLS.PrivateKey {
						t.Errorf("HTTPS TLS PrivateKey doesn't match, expected '%s', got '%s'", test.ExpectedConfig.Server.HTTPS.TLS.PrivateKey, test.Config.Server.HTTPS.TLS.PrivateKey)
					}
				})
				t.Run("ConfigLog", func(t *testing.T) {
					if test.Config.Log.Format != test.ExpectedConfig.Log.Format {
						t.Errorf("Format doesn't match, expected '%s', got '%s'", test.ExpectedConfig.Log.Format, test.Config.Log.Format)
					}
					if test.Config.Log.Output != test.ExpectedConfig.Log.Output {
						t.Errorf("Output doesn't match, expected '%s', got '%s'", test.ExpectedConfig.Log.Output, test.Config.Log.Output)
					}
					if test.Config.Log.Level != test.ExpectedConfig.Log.Level {
						t.Errorf("Level doesn't match, expected '%s', got '%s'", test.ExpectedConfig.Log.Level, test.Config.Log.Level)
					}
				})
				t.Run("ConfigZitadel", func(t *testing.T) {
					for key, mapping := range test.ExpectedConfig.Zitadel.Actions.Claims.Mappings {
						if _, ok := test.Config.Zitadel.Actions.Claims.Mappings[key]; !ok {
							t.Errorf("expected claim '%s': '%#v', got nil", key, mapping)
						}
					}
					for key, mapping := range test.ExpectedConfig.Zitadel.Actions.SamlAttributes.Mappings {
						if _, ok := test.Config.Zitadel.Actions.SamlAttributes.Mappings[key]; !ok {
							t.Errorf("expected claim '%s': '%#v', got nil", key, mapping)
						}
					}
				})

			})
		}

		// t.Run("Test NewConfigApp", func(t *testing.T) {
		// 	flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError)
		// 	newConfig, err := NewConfig()
		// 	if err != nil {
		// 		t.Errorf("unexpected error getting new config: %s", err)
		// 		return
		// 	}
		// 	if newConfig.Version || newConfig.Config != "" || newConfig.ConfigCreate != "" {
		// 		t.Error("invalid default config value")
		// 		return
		// 	}
		// })

		t.Run("Test isVersion", func(t *testing.T) {
			newConfig := newTestingConfig("1")
			if newConfig.isVersion() {
				t.Error("invalid isVersion")
				return
			}
		})

		t.Run("Test from file", func(t *testing.T) {
			return
			cfgData := `
log:
    output: stdout
    format: json
    level: debug
server:
    http:
        ip: "0.0.0.0"
        port: "12345"
    https:
        ip: "0.0.0.0"
        port: "12443"
        tls:
            use_tls: false
            certificate: ""
            ca_certificate: ""
            private_key: ""
zitadel:
    signing_key: "testkey"
    actions:
#        claims:
#			mappings:
#				claim1:
#					value_selector: "userinfo.org_roles"
#				claim2:
#					value: "claim2value"
        saml_attributes:
			mappings:
				Mail:
					value_selector: "userinfo.email"`
			tmpFile, err := os.CreateTemp(".", "temp-*.yml")
			if err != nil {
				t.Error("error creating temp file in the CWD")
			}
			tmpFile2, err := os.CreateTemp(".", "temp-*.yml")
			if err != nil {
				t.Error("error creating temp file in the CWD")
			}
			tmpFile.Close()
			tmpFile2.Close()
			os.WriteFile(tmpFile.Name(), []byte(cfgData), os.ModePerm)

			newConfig := newTestingConfig("1")
			newConfig.Config = tmpFile.Name()
			newConfig.ConfigCreate = tmpFile2.Name()
			if newConfig.isVersion() {
				t.Error("invalid isVersion")
				os.Remove(tmpFile.Name())
				os.Remove(tmpFile2.Name())
				return
			}
			err = newConfig.parse()
			if err != nil {
				t.Errorf("error parsing config: %s", err)
				os.Remove(tmpFile.Name())
				os.Remove(tmpFile2.Name())
				return
			}
		})
	})
}
