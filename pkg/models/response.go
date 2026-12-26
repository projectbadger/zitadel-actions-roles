package models

type ResponseClaims struct {
	SetUserMetadata []*Metadata    `json:"set_user_metadata,omitempty"`
	AppendClaims    []*AppendClaim `json:"append_claims,omitempty"`
	AppendLogClaims []string       `json:"append_log_claims,omitempty"`
}

type Metadata struct {
	Key   string `json:"key"`
	Value []byte `json:"value"`
}

type AppendClaim struct {
	Key   string `json:"key"`
	Value any    `json:"value"`
}

type ResponseSamlAppendAttribute struct {
	Name       string   `json:"name" yaml:"name"`
	NameFormat string   `json:"name_format" yaml:"name_format"`
	Value      []string `json:"value" yaml:"value"`
}

type ResponseSamlAppendAttributes struct {
	AppendAttribute []ResponseSamlAppendAttribute `json:"append_attribute" yaml:"append_attribute"`
}
