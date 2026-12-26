package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/projectbadger/zitadel-actions-roles/pkg/config"
	"github.com/projectbadger/zitadel-actions-roles/pkg/log"
	"github.com/projectbadger/zitadel-actions-roles/pkg/models"
)

func TestHandleCallSamlAttributes(t *testing.T) {
	cfgLog := config.ConfigLog{
		Level: "debug",
	}
	log.Setup(cfgLog)

	testActionContext := &models.ActionContext{
		Function: "function/presamlresponse",
		User: models.User{
			Username:           "user1",
			PreferredLoginName: "user1@user-org.local",
			Human: models.Human{
				FirstName:       "User",
				LastName:        "Lastname",
				NickName:        "User1nickname",
				DisplayName:     "User1 Lastname",
				IsEmailVerified: true,
				AvatarKey:       "/path/to/picture.png",
			},
		},
		Userinfo: models.UserinfoClaims{
			Email:         "user1@user-org.local",
			FamilyName:    "Lastname",
			GivenName:     "User",
			EmailVerified: true,
			Name:          "User Lastname",
			Picture:       "/path/to/picture.png",
			Groups:        []string{"group1", "group2"},
			Roles:         []string{"role1", "role2"},
			Locale:        "en",
			Subject:       "user1@user-org.local",
		},
		UserGrants: []models.UserGrant{
			{
				Roles:            []string{"grantrole1", "grantrole2"},
				UserID:           "userid",
				ProjectName:      "project1",
				OrgName:          "org1",
				OrgPrimaryDomain: "org1.local",
				AvatarUrl:        "/user/image.png",
				GrantedOrgName:   "",
				GrantedOrgDomain: "",
			},
			{
				Roles:            []string{"grantrole1", "grantrole3", "grantrole4"},
				UserID:           "userid",
				ProjectName:      "project1",
				OrgName:          "org1",
				OrgPrimaryDomain: "org1.local",
				AvatarUrl:        "/user/image.png",
				GrantedOrgName:   "",
				GrantedOrgDomain: "",
			},
			{
				Roles:            []string{"grantrole1", "grantrole2", "grantrole3"},
				UserID:           "userid",
				ProjectName:      "project2",
				OrgName:          "org1",
				OrgPrimaryDomain: "org1.local",
				AvatarUrl:        "/user/image.png",
				GrantedOrgName:   "",
				GrantedOrgDomain: "",
			},
		},
		UserMetadata: []models.UserMetadata{},
		Org: models.Org{
			Name:          "User org",
			PrimaryDomain: "user-org.local",
		},
	}

	t.Run("Test for invalid function", func(t *testing.T) {
		testAC2 := getTestActionContext()
		testAC2.Function = "function/none"
		actionContextData, err := json.Marshal(testAC2)
		if err != nil {
			t.Errorf("marshalling test action context failed: %s", err)
		}
		req := httptest.NewRequest("POST", "http://localhost:3443", bytes.NewBuffer(actionContextData))
		if err != nil {
			t.Error("request errored")
			return
		}
		writer := httptest.ResponseRecorder{Body: bytes.NewBuffer(nil)}
		server, err := NewServer(&config.AppConfig{
			Server: config.ConfigServer{
				HTTP: config.ConfigServerHTTP{
					IP:   "0.0.0.0",
					Port: "3000",
				},
			},
			Zitadel: config.ConfigZitadel{},
		})
		if err != nil {
			t.Error("server errored")
			return
		}
		// Handle the request
		server.handleCallSamlAttributes(&writer, req)
		if writer.Code != http.StatusInternalServerError {
			t.Errorf("request not StatusInternalServerError, status: %d", writer.Code)
		}
	})
	t.Run("Test for invalid body", func(t *testing.T) {
		testAC2 := getTestActionContext()
		testAC2.Function = "function/presamlresponse"
		actionContextData, err := json.Marshal(testAC2)
		if err != nil {
			t.Errorf("marshalling test action context failed: %s", err)
		}
		req := httptest.NewRequest("POST", "http://localhost:3443", bytes.NewBuffer(actionContextData[:5]))
		// if err != nil {
		// 	t.Error("request errored")
		// 	return
		// }
		writer := httptest.ResponseRecorder{Body: bytes.NewBuffer(nil)}
		server, err := NewServer(&config.AppConfig{
			Server: config.ConfigServer{
				HTTP: config.ConfigServerHTTP{
					IP:   "0.0.0.0",
					Port: "3000",
				},
			},
			Zitadel: config.ConfigZitadel{},
		})
		if err != nil {
			t.Error("server errored")
			return
		}
		// Handle the request
		server.handleCallSamlAttributes(&writer, req)
		if writer.Code != http.StatusInternalServerError {
			t.Errorf("request not StatusInternalServerError, status: %d", writer.Code)
		}
	})

	t.Run("Test for action context", func(t *testing.T) {
		tests := []struct {
			Name      string
			InputData *models.ActionContext
			Config    config.ConfigZitadel
			// ExpectedResponseData *models.ResponseClaims
			ExpectedResponseMap map[string][]string
		}{
			{
				Name:      "user.username",
				InputData: testActionContext,
				Config: config.ConfigZitadel{
					Actions: config.ConfigActions{
						Claims: config.ConfigAction{Mappings: config.ConfigMappings{
							"CustomUsername": &config.ConfigMapping{
								ValueSelector: "user.username",
							},
						}},
					},
				},
				ExpectedResponseMap: map[string][]string{
					"CustomUsername": {"user1"},
				},
			},
			{
				Name:      "user.preferred_login_name",
				InputData: testActionContext,
				Config: config.ConfigZitadel{
					Actions: config.ConfigActions{
						Claims: config.ConfigAction{Mappings: config.ConfigMappings{
							"CustomUsername": &config.ConfigMapping{
								ValueSelector: "user.preferred_login_name",
							},
						}},
					},
				},
				ExpectedResponseMap: map[string][]string{
					"CustomUsername": {"user1@user-org.local"},
				},
			},
			{
				Name:      "user_grants.project1.roles",
				InputData: testActionContext,
				Config: config.ConfigZitadel{
					Actions: config.ConfigActions{
						Claims: config.ConfigAction{Mappings: config.ConfigMappings{
							"CustomRoles": &config.ConfigMapping{
								ValueSelector: "user_grants.project1.roles",
							},
						}},
					},
				},
				ExpectedResponseMap: map[string][]string{
					"CustomRoles": {"grantrole1", "grantrole2", "grantrole3", "grantrole4"},
				},
			},
			{
				Name:      "user_grants.project1.org_name",
				InputData: testActionContext,
				Config: config.ConfigZitadel{
					Actions: config.ConfigActions{
						Claims: config.ConfigAction{Mappings: config.ConfigMappings{
							"CustomOrgName": &config.ConfigMapping{
								ValueSelector: "user_grants.project1.org_name",
							},
						}},
					},
				},
				ExpectedResponseMap: map[string][]string{
					"CustomOrgName": {"org1"},
				},
			},
		}
		for _, testSet := range tests {
			t.Run(testSet.Name, func(t *testing.T) {
				respMap := testSet.Config.Actions.Claims.Mappings.GetAppendedAttributes(testSet.InputData)
				for key, vals := range respMap {
					if expectedVals, ok := testSet.ExpectedResponseMap[key]; ok {
						if len(expectedVals) != len(vals) {
							t.Errorf("value lengths don't match for key '%s'; expected %d, got %d", key, len(expectedVals), len(vals))
							continue
						}
						for _, val := range expectedVals {
							found := false
							for _, v := range vals {
								if v == val {
									found = true
									break
								}
							}
							if !found {
								t.Errorf("value not found for key '%s'; expected %s", key, val)
							}
						}
					} else {
						t.Errorf("got unexpected data from response map: key: '%s', value: '%#v'", key, vals)
						continue
					}
				}
			})
		}
	})

	t.Run("Test response", func(t *testing.T) {
		tests := []struct {
			Name                 string
			InputData            *models.ActionContext
			Config               config.ConfigZitadel
			ExpectedResponseData *models.ResponseSamlAppendAttributes
			// ExpectedResponseMap map[string][]string
		}{
			{
				Name:      "CustomUsername",
				InputData: testActionContext,
				Config: config.ConfigZitadel{
					Actions: config.ConfigActions{
						SamlAttributes: config.ConfigAction{Mappings: config.ConfigMappings{
							"CustomUsername": &config.ConfigMapping{
								ValueSelector: "user.username",
							},
						}},
					},
				},
				ExpectedResponseData: &models.ResponseSamlAppendAttributes{
					AppendAttribute: []models.ResponseSamlAppendAttribute{
						{
							Name:  "CustomUsername",
							Value: []string{"user1"},
						},
					},
				},
			},
			{
				Name:      "CustomPreferredUsername",
				InputData: testActionContext,
				Config: config.ConfigZitadel{
					Actions: config.ConfigActions{
						SamlAttributes: config.ConfigAction{Mappings: config.ConfigMappings{
							"CustomPreferredUsername": &config.ConfigMapping{
								ValueSelector: "user.preferred_login_name",
							},
						}},
					},
				},
				ExpectedResponseData: &models.ResponseSamlAppendAttributes{
					AppendAttribute: []models.ResponseSamlAppendAttribute{
						{
							Name:  "CustomPreferredUsername",
							Value: []string{"user1@user-org.local"},
						},
					},
				},
			},
			{
				Name:      "DisplayName",
				InputData: testActionContext,
				Config: config.ConfigZitadel{
					Actions: config.ConfigActions{
						SamlAttributes: config.ConfigAction{Mappings: config.ConfigMappings{
							"DisplayName": &config.ConfigMapping{
								ValueSelector: "user.human.display_name",
							},
						}},
					},
				},
				ExpectedResponseData: &models.ResponseSamlAppendAttributes{
					AppendAttribute: []models.ResponseSamlAppendAttribute{
						{
							Name:  "DisplayName",
							Value: []string{"User1 Lastname"},
						},
					},
				},
			},
		}
		for _, testSet := range tests {
			t.Run(testSet.Name, func(t *testing.T) {
				actionContextData, err := json.Marshal(testActionContext)
				if err != nil {
					t.Errorf("marshalling test action context failed: %s", err)
				}
				req := httptest.NewRequest("POST", "http://localhost:3443", bytes.NewBuffer(actionContextData))
				if err != nil {
					t.Error("request errored")
					return
				}
				writer := httptest.ResponseRecorder{Body: bytes.NewBuffer(nil)}
				server, err := NewServer(&config.AppConfig{
					Server: config.ConfigServer{
						HTTP: config.ConfigServerHTTP{
							IP:   "0.0.0.0",
							Port: "3000",
						},
					},
					Zitadel: testSet.Config,
				})
				if err != nil {
					t.Error("server errored")
					return
				}
				// Handle the request
				server.handleCallSamlAttributes(&writer, req)
				if writer.Code != http.StatusOK {
					t.Errorf("request not OK, status: %d", writer.Code)
				}
				respData := writer.Body.Bytes()
				respStr := &models.ResponseSamlAppendAttributes{}
				err = json.Unmarshal(respData, respStr)
				if err != nil {
					t.Errorf("unmarshalling response failed: %s", err)
					return
				}
				if len(respStr.AppendAttribute) == 0 {
					t.Errorf("no appended attributes returned, returned response: '%#v', from data '%s'", respStr, string(respData))
					return
				}
				if len(respStr.AppendAttribute) != len(testSet.ExpectedResponseData.AppendAttribute) {
					t.Errorf("appended attributes lengths don't match")
					return
				}
				for ix, attr := range respStr.AppendAttribute {
					expected := testSet.ExpectedResponseData.AppendAttribute[ix]
					if attr.Name != expected.Name {
						t.Errorf("attribute name doesn't match; expected '%s', got '%s'", expected.Name, attr.Name)
						continue
					}

					for ix, val := range attr.Value {
						found := false
						for _, v := range expected.Value {
							if v == val {
								found = true
								break
							}
						}
						if !found {
							t.Errorf("value not found for key '%s'; expected %s", attr.Name, expected.Value[ix])
						}
					}
				}
			})
		}
	})
}
