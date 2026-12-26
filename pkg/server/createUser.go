package server

// // https://zitadel.com/docs/guides/integrate/actions/testing-response-manipulation

// type retrieveIdentityProviderIntentContextResponse struct {
// 	Request  *retrieveIdentityProviderIntentRequestWrapper  `json:"request"`
// 	Response *retrieveIdentityProviderIntentResponseWrapper `json:"response"`
// }

// // RetrieveIdentityProviderIntentRequestWrapper necessary to marshal and unmarshal the JSON into the proto message correctly
// type retrieveIdentityProviderIntentRequestWrapper struct {
// 	user.RetrieveIdentityProviderIntentRequest
// }

// func (r *retrieveIdentityProviderIntentRequestWrapper) MarshalJSON() ([]byte, error) {
// 	data, err := protojson.Marshal(r)
// 	if err != nil {
// 		return nil, err
// 	}
// 	return data, nil
// }

// func (r *retrieveIdentityProviderIntentRequestWrapper) UnmarshalJSON(data []byte) error {
// 	return protojson.Unmarshal(data, r)
// }

// // RetrieveIdentityProviderIntentResponseWrapper necessary to marshal and unmarshal the JSON into the proto message correctly
// type retrieveIdentityProviderIntentResponseWrapper struct {
// 	user.RetrieveIdentityProviderIntentResponse
// }

// func (r *retrieveIdentityProviderIntentResponseWrapper) MarshalJSON() ([]byte, error) {
// 	data, err := protojson.Marshal(r)
// 	if err != nil {
// 		return nil, err
// 	}
// 	return data, nil
// }

// func (r *retrieveIdentityProviderIntentResponseWrapper) UnmarshalJSON(data []byte) error {
// 	return protojson.Unmarshal(data, r)
// }

// // call HandleFunc to read the response body, manipulate the content and return the response
// func callRetrieveIdentityProviderIntent(w http.ResponseWriter, req *http.Request) {
// 	// read the body content
// 	sentBody, err := io.ReadAll(req.Body)
// 	if err != nil {
// 		// if there was an error while reading the body return an error
// 		slog.Error("error reading request body", "error", err)
// 		http.Error(w, "error", http.StatusInternalServerError)
// 		return
// 	}
// 	defer req.Body.Close()
// 	slog.Debug("request body", "body", string(sentBody))

// 	// read the response into the expected structure
// 	request := new(retrieveIdentityProviderIntentContextResponse)
// 	if err := json.Unmarshal(sentBody, request); err != nil {
// 		slog.Error("error unmarshalling request body", "error", err)
// 		http.Error(w, "error", http.StatusInternalServerError)
// 	}

// 	// build the response from the received response
// 	resp := request.Response
// 	// manipulate the received response to send back as response

// 	if resp == nil {
// 		w.Write(nil)
// 		slog.Error("response is nil, returning")
// 		return
// 	}
// 	if resp.AddHumanUser != nil {
// 		// manipulate the response
// 		resp.AddHumanUser.Metadata = append(resp.AddHumanUser.Metadata, &user.SetMetadataEntry{Key: "organization", Value: []byte("company")})
// 	}

// 	// marshal the response into json
// 	data, err := json.Marshal(resp)
// 	if err != nil {
// 		// if there was an error while marshalling the json
// 		slog.Error("error marshalling response", "error", err)
// 		http.Error(w, "error", http.StatusInternalServerError)
// 		return
// 	}
// 	slog.Debug("returning response", "response", string(data))

// 	// return the manipulated response
// 	w.Write(data)
// }
