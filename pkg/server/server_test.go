package server

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/projectbadger/zitadel-actions-roles/pkg/config"
)

func TestNewServer(t *testing.T) {
	testIP := "127.0.0.1"
	testPort := "12345"
	appConfig := &config.AppConfig{
		Log: config.ConfigLog{
			Level: "debug",
		},
		Server: config.ConfigServer{
			HTTP: config.ConfigServerHTTP{
				IP:   testIP,
				Port: testPort,
			},
		},
		Zitadel: config.ConfigZitadel{
			Actions: config.ConfigActions{},
		},
	}
	t.Run("TestNewServer", func(t *testing.T) {
		newServer, err := NewServer(appConfig)
		if err != nil {
			t.Errorf("NewServer failed: '%s'", err)
			return
		}
		if newServer.https != nil {
			t.Error("https server not empty")
			return
		}
		if newServer.http == nil {
			t.Error("http server empty")
			return
		}
		if newServer.http.Addr != testIP+":"+testPort {
			t.Errorf("http server invalid addr; expected: '%s', got '%s'", testIP+":"+testPort, newServer.http.Addr)
			return
		}
		if newServer.mux == nil {
			t.Error("http mux empty")
			return
		}
		if newServer.run != false {
			t.Error("already running")
			return
		}
		t.Run("test empty shutdown", func(t *testing.T) {
			newServer.https = &http.Server{
				Addr: "127.0.0.1:23456",
			}
			newServer.http = &http.Server{
				Addr: "127.0.0.1:23457",
			}
			if err := newServer.Run(); err != nil {
				t.Errorf("error running server: %s", err)
				return
			}
			if !newServer.run {
				t.Errorf("server not running")
				newServer.Shutdown(context.TODO())
				return
			}
			err := newServer.Shutdown(context.TODO())
			if err != nil {
				t.Errorf("error shutting down: %s", err)
				return
			}
			if newServer.run {
				t.Errorf("server still running")
				return
			}
		})
		// testhttp := httptest.NewServer(newServer.mux)
		appConfig.Server.HTTPS.TLS.UseTLS = true
		newServer, err = NewServer(appConfig)
		if err == nil {
			t.Errorf("shold have errored on empty tls config")
		}
		appConfig.Server.HTTPS.IP = "127.0.0.1"
		appConfig.Server.HTTPS.Port = "34567"
		appConfig.Server.HTTPS.TLS.Certificate = "./file"
		appConfig.Server.HTTPS.TLS.PrivateKey = "./file"
		newServer, err = NewServer(appConfig)
		if err == nil {
			t.Errorf("shold have errored on invalid cert and key files")
		}
	})

	t.Run("TestNewServerHTTPS", func(t *testing.T) {
		priv, err := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
		if err != nil {
			t.Errorf("error creating key: %s", err)
			return
		}

		keyUsage := x509.KeyUsageDigitalSignature
		notBefore := time.Now()
		notAfter := notBefore.Add(time.Hour * 24 * 31 * 12)

		serialNumberLimit := new(big.Int).Lsh(big.NewInt(1), 128)
		serialNumber, err := rand.Int(rand.Reader, serialNumberLimit)
		if err != nil {
			t.Errorf("Failed to generate serial number: %v", err)
			return
		}

		template := x509.Certificate{
			SerialNumber: serialNumber,
			Subject: pkix.Name{
				Organization: []string{"Acme Co"},
			},
			NotBefore: notBefore,
			NotAfter:  notAfter,

			KeyUsage:              keyUsage,
			ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
			BasicConstraintsValid: true,
		}
		template.DNSNames = append(template.DNSNames, "localhost")

		derBytes, err := x509.CreateCertificate(rand.Reader, &template, &template, priv.Public(), priv)
		if err != nil {
			t.Errorf("Failed to create certificate: %v", err)
			return
		}

		certFile, err := os.CreateTemp(".", "testcert*.pem")
		if err != nil {
			t.Errorf("error creating temp file: %s", err)
			return
		}
		if err := pem.Encode(certFile, &pem.Block{Type: "CERTIFICATE", Bytes: derBytes}); err != nil {
			t.Errorf("Failed to write data to cert.pem: %v", err)
			return
		}
		certFile.Close()
		keyFile, err := os.CreateTemp(".", "testcert*.pem")
		if err != nil {
			t.Errorf("error creating temp file: %s", err)
			return
		}
		privBytes, err := x509.MarshalPKCS8PrivateKey(priv)
		if err != nil {
			t.Errorf("Unable to marshal private key: %v", err)
			return
		}
		if err := pem.Encode(keyFile, &pem.Block{Type: "PRIVATE KEY", Bytes: privBytes}); err != nil {
			t.Errorf("Failed to write data to key.pem: %v", err)
			return
		}

		keyFile.Close()

		appConfig := &config.AppConfig{
			Log: config.ConfigLog{
				Level: "debug",
			},
			Server: config.ConfigServer{
				HTTP: config.ConfigServerHTTP{
					IP:   testIP,
					Port: testPort,
				},
				HTTPS: config.ConfigServerHTTPS{
					IP:   testIP,
					Port: testPort,
					TLS: config.ConfigTLS{
						UseTLS: true,
						// CACertificate: "./cacert.pem",
						Certificate: certFile.Name(),
						PrivateKey:  keyFile.Name(),
					},
				},
			},
			Zitadel: config.ConfigZitadel{
				Actions: config.ConfigActions{},
			},
		}
		newServer, err := NewServer(appConfig)
		os.Remove(certFile.Name())
		os.Remove(keyFile.Name())
		if err != nil {
			t.Errorf("NewServer failed: '%s'", err)
			return
		}
		if newServer.https == nil {
			t.Error("https server empty")
			return
		}
		if newServer.http == nil {
			t.Error("http server empty")
			return
		}
		if newServer.https.Addr != testIP+":"+testPort {
			t.Errorf("https server invalid addr; expected: '%s', got '%s'", testIP+":"+testPort, newServer.https.Addr)
			return
		}
		if newServer.mux == nil {
			t.Error("http mux empty")
			return
		}
		if newServer.run != false {
			t.Error("already running")
			return
		}
		t.Run("test empty shutdown", func(t *testing.T) {
			// newServer.https = &http.Server{
			// 	Addr: "127.0.0.1:23456",
			// }
			newServer.http = &http.Server{
				Addr: "127.0.0.1:23457",
			}
			if err := newServer.Run(); err != nil {
				t.Errorf("error running server: %s", err)
				return
			}
			if !newServer.run {
				t.Errorf("server not running")
				newServer.Shutdown(context.TODO())
				return
			}
			err := newServer.Shutdown(context.TODO())
			if err != nil {
				t.Errorf("error shutting down: %s", err)
				return
			}
			if newServer.run {
				t.Errorf("server still running")
				return
			}
		})
		// testhttp := httptest.NewServer(newServer.mux)
		appConfig.Server.HTTPS.TLS.UseTLS = true
		newServer, err = NewServer(appConfig)
		if err == nil {
			t.Errorf("shold have errored on empty tls config")
		}
		appConfig.Server.HTTPS.IP = "127.0.0.1"
		appConfig.Server.HTTPS.Port = "34569"

		// certFile2, _ := os.CreateTemp(".", "testfile*.pem")
		// certFile2.Close()
		keyFile2, _ := os.CreateTemp(".", "testfile*.pem")
		keyFile2.Close()
		appConfig.Server.HTTPS.TLS.Certificate = certFile.Name()
		appConfig.Server.HTTPS.TLS.PrivateKey = keyFile2.Name()
		appConfig.Server.HTTPS.TLS.UseTLS = true
		// os.Remove(certFile2.Name())
		os.Remove(keyFile2.Name())

		newServer, err = NewServer(appConfig)
		if err == nil {
			t.Errorf("shold have errored on invalid cert and key files")
		}
	})

}
