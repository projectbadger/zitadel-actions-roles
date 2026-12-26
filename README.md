# Zitadel Actions - Roles

![Coverage](https://shields.io/endpoint?url=https://gist.githubusercontent.com/projectbadger/cd6c0068935570cd9fcf297dddedb8ed/raw/56022425da9886846d19180f21f60b02879f7e71/coverage.json)

This program enables custom claim and attribute mapping for Zitadel Actions V2 requests.

## Sources

Sent information request
- https://zitadel.com/docs/guides/integrate/actions/usage#sent-information-request

Response manipulation example
- https://zitadel.com/docs/guides/integrate/actions/testing-response-manipulation

Validating request signatures
- https://zitadel.com/docs/guides/integrate/actions/testing-request-signature

## Build

```sh
# Build binary for the current platform
go tool gobuildtools -build-one -build-path cmd/server/main.go
# Build binary for all supported platforms
go tool gobuildtools -clean -log-level debug -build-all -build-path cmd/server/main.go
```

## Run server

```sh
go run ./cmd/server -config ./scripts/files/config.example.yml
```

## Usage

Run the program with `/path/to/zitadel-actions-roles -config /path/to/config.yml`

Add claims and/or attributes as defined in config.yml.

### Config

Example config:

```yaml
log:
    output: stdout
    format: json
    level: debug
server:
    http:
        ip: 0.0.0.0
        port: "9072"
    https:
        ip: 0.0.0.0
        port: "9073"
        tls:
          use_tls: true
          certificate: /tmp/cert.crt
          private_key: /tmp/cert.key
zitadel:
    signing_key: ""
    actions:
        claims:
            mappings:
                roles:
                    value_selector: "userinfo.org_roles"
                groups:
                    value_selector: "userinfo.org_roles"
                picture:
                    value_selector: "userinfo.picture"
                displayPicture:
                    value_selector: "userinfo.picture"
                testClaim:
                    value: "test value" # Static value
                conditional:
                    value: "conditional value"
                    conditions:
                        - application.client_id: "360598947279994881" # only for a specific client ID
        saml_attributes:
            mappings:
                eduPersonPrincipalName:
                    value_selector: "user.preferred_login_name"
                givenName:
                    value_selector: "user_grants.Example.first_name"
                sn:
                    value_selector: "user_grants.Example.last_name"
                Roles:
                    value_selector: "user_grants.Example.roles"
                schacHomeOrganization:
                    value_selector: "user_grants.Example.org_name"
                picture:
                    value_selector: "user_grants.Example.avatar_url"
```

#### Claims

