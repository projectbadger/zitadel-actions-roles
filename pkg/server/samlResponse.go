package server

// // https://zitadel.com/docs/guides/integrate/actions/testing-response-manipulation

// type samlCreateResponseContextResponse struct {
// 	Request  *samlCreateResponseRequestWrapper  `json:"request"`
// 	Response *samlCreateResponseResponseWrapper `json:"response"`
// }

// // samlCreateResponseRequestWrapper necessary to marshal and unmarshal the JSON into the proto message correctly
// type samlCreateResponseRequestWrapper struct {
// 	saml.CreateResponseRequest
// }

// func (r *samlCreateResponseRequestWrapper) MarshalJSON() ([]byte, error) {
// 	data, err := protojson.Marshal(r)
// 	if err != nil {
// 		return nil, err
// 	}
// 	return data, nil
// }

// func (r *samlCreateResponseRequestWrapper) UnmarshalJSON(data []byte) error {
// 	return protojson.Unmarshal(data, r)
// }

// // samlCreateResponseResponseWrapper necessary to marshal and unmarshal the JSON into the proto message correctly
// type samlCreateResponseResponseWrapper struct {
// 	saml.CreateResponseResponse
// }

// func (r *samlCreateResponseResponseWrapper) MarshalJSON() ([]byte, error) {
// 	data, err := protojson.Marshal(r)
// 	if err != nil {
// 		return nil, err
// 	}
// 	return data, nil
// }

// func (r *samlCreateResponseResponseWrapper) UnmarshalJSON(data []byte) error {
// 	return protojson.Unmarshal(data, r)
// }

// // call HandleFunc to read the response body, manipulate the content and return the response
// func (s *Server) handleCallSamlCreateResponse(w http.ResponseWriter, req *http.Request) {
// 	// read the body content
// 	sentBody, err := io.ReadAll(req.Body)
// 	if err != nil {
// 		// if there was an error while reading the body return an error
// 		slog.Error("error reading saml response  request body", "error", err)
// 		http.Error(w, "error", http.StatusInternalServerError)
// 		return
// 	}
// 	defer req.Body.Close()
// 	slog.Debug("saml response request body", "body", string(sentBody))

// 	// read the response into the expected structure
// 	request := new(samlCreateResponseContextResponse)
// 	if err := json.Unmarshal(sentBody, request); err != nil {
// 		slog.Error("error unmarshalling saml response request body", "error", err)
// 		http.Error(w, "error", http.StatusInternalServerError)
// 	}

// 	// build the response from the received response
// 	resp := request.Response
// 	// manipulate the received response to send back as response

// 	if resp == nil {
// 		w.Write(nil)
// 		slog.Error("saml response response is nil, returning")
// 		return
// 	}
// 	samlResponse := resp.CreateResponseResponse.Details
// 	if samlResponse != nil {
// 		// issuer := samlRequest.GetIssuer()
// 		// samlRequest.
// 	}

// 	// marshal the response into json
// 	data, err := json.Marshal(resp)
// 	if err != nil {
// 		// if there was an error while marshalling the json
// 		slog.Error("error marshalling saml response response", "error", err)
// 		http.Error(w, "error", http.StatusInternalServerError)
// 		return
// 	}
// 	slog.Debug("returning saml response response", "response", string(data))

// 	// return the manipulated response
// 	w.Write(data)
// }
