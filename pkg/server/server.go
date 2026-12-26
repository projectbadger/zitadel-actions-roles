package server

import (
	"context"
	"crypto/tls"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/projectbadger/zitadel-actions-roles/pkg/config"
)

type Server struct {
	config *config.AppConfig
	mux    *http.ServeMux
	http   *http.Server
	https  *http.Server
	run    bool
}

func NewServer(cfg *config.AppConfig) (*Server, error) {
	server := &Server{
		config: cfg,
		mux:    http.NewServeMux(),
	}
	mwSigningKey := getMiddlewareSigningKey(cfg.Zitadel.SigningKey)
	// Setup handlers
	// server.mux.Handle("GET /call", mwSigningKey(http.HandlerFunc(callRetrieveIdentityProviderIntent)))
	server.mux.Handle("/call-claims", mwSigningKey(http.HandlerFunc(server.handleCallClaims)))
	server.mux.Handle("/call-saml-attributes", mwSigningKey(http.HandlerFunc(server.handleCallSamlAttributes)))
	// server.mux.Handle("/call-saml-create-response", mwSigningKey(http.HandlerFunc(server.handleCallSamlCreateResponse)))
	// server.mux.Handle("/call-saml-get-saml-request", mwSigningKey(http.HandlerFunc(server.handleCallSamlGetSAMLRequest)))

	server.http = &http.Server{
		Addr:     cfg.Server.HTTP.IP + ":" + cfg.Server.HTTP.Port,
		Handler:  server.mux,
		ErrorLog: slog.NewLogLogger(slog.Default().Handler(), slog.LevelError),
	}
	if cfg.Server.HTTPS.TLS.UseTLS {
		if err := cfg.Server.HTTPS.IsSet(); err != nil {
			slog.Error("error setting up https server",
				"error", err)
			return server, err
		}
		cert, err := tls.LoadX509KeyPair(cfg.Server.HTTPS.TLS.Certificate, cfg.Server.HTTPS.TLS.PrivateKey)
		if err != nil {
			slog.Error("error parsing tls key pair",
				"error", err)
			return server, err
		}
		server.https = &http.Server{
			Addr:     cfg.Server.HTTPS.IP + ":" + cfg.Server.HTTPS.Port,
			Handler:  server.mux,
			ErrorLog: slog.NewLogLogger(slog.Default().Handler(), slog.LevelError),
			TLSConfig: &tls.Config{
				Certificates: []tls.Certificate{cert},
			},
		}
	}

	return server, nil
}

func (s *Server) runHTTP() {
	go func() {
		slog.Info("starting http server",
			"addr", s.config.Server.HTTP.IP+":"+s.config.Server.HTTP.Port)
		err := s.http.ListenAndServe()
		if err != nil {
			if !errors.Is(err, http.ErrServerClosed) {
				slog.Error("error in http server",
					"error", err)
			}
			slog.Info("shut down http server")
		}
	}()
}

func (s *Server) runHTTPS() {
	go func() {
		slog.Info("starting https server",
			"addr", s.https.Addr)
		err := s.https.ListenAndServeTLS(s.config.Server.HTTPS.TLS.Certificate, s.config.Server.HTTPS.TLS.PrivateKey)
		if err != nil {
			if !errors.Is(err, http.ErrServerClosed) {
				slog.Error("error in https server",
					"error", err)
			}
			slog.Info("shut down https server")
		}
	}()
}

func (s *Server) Run() error {
	s.run = true
	if s.http != nil {
		slog.Debug("starting server",
			"proto", "http")
		s.runHTTP()
	}
	if s.https != nil {
		slog.Debug("starting server",
			"proto", "https")
		s.runHTTPS()
	}

	return nil
}

func (s *Server) Shutdown(ctx context.Context) error {
	if s.http != nil {
		ctx, cancel := context.WithTimeout(ctx, time.Second*30)
		defer cancel()
		err := s.http.Shutdown(ctx)
		if err != nil {
			slog.Error("error shutting down http server",
				"error", err)
			return err
		}
	}

	if s.https != nil {
		ctx, cancel := context.WithTimeout(ctx, time.Second*30)
		defer cancel()
		err := s.https.Shutdown(ctx)
		if err != nil {
			slog.Error("error shutting down https server",
				"error", err)
			return err
		}
	}

	s.run = false
	return nil
}
