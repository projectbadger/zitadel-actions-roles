package server

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"

	"github.com/projectbadger/zitadel-actions-roles/pkg/config"
	"github.com/projectbadger/zitadel-actions-roles/pkg/models"
	"github.com/zitadel/zitadel-go/v3/pkg/actions"
)

const (
	functionNamePreSamlResponse = "function/presamlresponse"
)

// call HandleFunc to respond with static data
func (s *Server) handleCallSamlAttributes(w http.ResponseWriter, req *http.Request) {
	// read the body content
	requestBody, err := io.ReadAll(req.Body)
	if err != nil {
		// if there was an error while reading the body return an error
		slog.Error("error reading request body", "error", err)
		http.Error(w, "error", http.StatusInternalServerError)
		return
	}
	defer req.Body.Close()
	slog.Debug("request body", "body", string(requestBody))

	signingKey, _ := getSigningKeyFromContext(req.Context())

	if signingKey != "" {
		if err := actions.ValidateRequestPayload(requestBody, &req.Header, signingKey); err != nil {
			// if the signed content is not equal the sent content return an error
			http.Error(w, "error", http.StatusInternalServerError)
			return
		}
	}

	actionContext := &models.ActionContext{}
	if err := json.Unmarshal(requestBody, actionContext); err != nil {
		slog.Error("error unmarshalling request body", "error", err)
		http.Error(w, "error", http.StatusInternalServerError)
		return
	}

	slog.Debug("unmarshaled request", "request", actionContext)

	if actionContext.Function != functionNamePreSamlResponse {
		slog.Error("invalid function", "expected", functionNamePreSamlResponse, "received", actionContext.Function)
		http.Error(w, "error", http.StatusInternalServerError)
		return
	}

	slog.Debug("appending attributes from mapping config", "mappings", s.config.Zitadel.Actions.SamlAttributes)
	appendedAttributesResponse := appendAttributesFromConfig(actionContext, s.config.Zitadel.Actions.SamlAttributes.Mappings)

	// create the response with the correct structure
	data, err := json.Marshal(appendedAttributesResponse)
	if err != nil {
		// if there was an error while marshalling the json
		http.Error(w, "error", http.StatusInternalServerError)
		return
	}
	slog.Debug("returning saml attributes response", "response", string(data))
	w.Write(data)
}

func appendAttributesFromConfig(actionContext *models.ActionContext, cfgMappings config.ConfigMappings) models.ResponseSamlAppendAttributes {
	appendedAttrsMap := cfgMappings.GetAppendedAttributes(actionContext)
	appendedAttributes := make([]models.ResponseSamlAppendAttribute, 0)
	for name, value := range appendedAttrsMap {
		appendedAttributes = append(appendedAttributes, models.ResponseSamlAppendAttribute{
			Name:  name,
			Value: value,
		})
	}

	return models.ResponseSamlAppendAttributes{
		AppendAttribute: appendedAttributes,
	}
}

type ResponseAppendClaims struct {
	SetUserMetadata []*models.Metadata    `json:"set_user_metadata,omitempty"`
	AppendClaims    []*models.AppendClaim `json:"append_claims,omitempty"`
	AppendLogClaims []string              `json:"append_log_claims,omitempty"`
}

func appendClaimsFromConfig(actionContext *models.ActionContext, cfgMappings config.ConfigMappings) ResponseAppendClaims {
	appendedClaimsMap := cfgMappings.GetAppendedClaims(actionContext)
	appendedClaims := make([]*models.AppendClaim, 0)
	for name, value := range appendedClaimsMap {
		if value == nil {
			continue
		}
		appendedClaims = append(appendedClaims, &models.AppendClaim{
			Key:   name,
			Value: value,
		})
	}

	return ResponseAppendClaims{
		SetUserMetadata: []*models.Metadata{},
		AppendClaims:    appendedClaims,
		AppendLogClaims: []string{},
	}
}
