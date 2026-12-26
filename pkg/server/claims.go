package server

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"

	"github.com/projectbadger/zitadel-actions-roles/pkg/models"
	"github.com/zitadel/zitadel-go/v3/pkg/actions"
)

const (
	functionNamePreUserInfo = "function/preuserinfo"
)

type ctxKey string

// call HandleFunc to respond with static data
func (s *Server) handleCallClaims(w http.ResponseWriter, req *http.Request) {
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

	if actionContext.Function != functionNamePreUserInfo {
		slog.Error("invalid function", "expected", functionNamePreUserInfo, "received", actionContext.Function)
		http.Error(w, "error", http.StatusInternalServerError)
		return
	}

	appendedClaimsResponse := appendClaimsFromConfig(actionContext, s.config.Zitadel.Actions.Claims.Mappings)

	// appendedClaims := []*models.AppendClaim{
	// 	{
	// 		Key:   "groups",
	// 		Value: appendedGroups,
	// 	},
	// 	{
	// 		Key:   "roles",
	// 		Value: appendedGroups,
	// 	},
	// }
	// appendedClaimsResponse.AppendClaims = append(appendedClaimsResponse.AppendClaims, appendedClaims...)

	// create the response with the correct structure
	data, err := json.Marshal(appendedClaimsResponse)
	if err != nil {
		// if there was an error while marshalling the json
		http.Error(w, "error", http.StatusInternalServerError)
		return
	}
	slog.Debug("returning claims response", "response", string(data))
	w.Write(data)
}
