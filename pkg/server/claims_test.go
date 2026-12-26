package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/projectbadger/zitadel-actions-roles/pkg/config"
	"github.com/projectbadger/zitadel-actions-roles/pkg/models"
)

func getTestActionContext() *models.ActionContext {
	return &models.ActionContext{
		Function: "function/preuserinfo",
		Application: models.Application{
			ClientID: "clientid",
		},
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
			OrgRoles: map[string]map[string]string{
				"orgrole1": {"1234": "localhost.local"},
				"orgrole2": {"1235": "localhost.local"},
			},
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
}

func TestHandleCallClaims(t *testing.T) {
	// cfgLog := config.ConfigLog{
	// 	Level: "debug",
	// }
	// log.Setup(cfgLog)

	testActionContext := getTestActionContext()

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
		server.handleCallClaims(&writer, req)
		if writer.Code != http.StatusInternalServerError {
			t.Errorf("request not StatusInternalServerError, status: %d", writer.Code)
		}
	})
	t.Run("Test for invalid body", func(t *testing.T) {
		testAC2 := getTestActionContext()
		testAC2.Function = "function/preuserinfo"
		actionContextData, err := json.Marshal(testAC2)
		if err != nil {
			t.Errorf("marshalling test action context failed: %s", err)
		}
		req := httptest.NewRequest("POST", "http://localhost:3443", bytes.NewBuffer(actionContextData[:5]))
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
		server.handleCallClaims(&writer, req)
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
						Claims: config.ConfigAction{
							Mappings: config.ConfigMappings{
								"CustomUsername": &config.ConfigMapping{
									ValueSelector: "user.username",
								},
							},
						},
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
						Claims: config.ConfigAction{
							Mappings: config.ConfigMappings{
								"CustomUsername": &config.ConfigMapping{
									ValueSelector: "user.preferred_login_name",
								},
							},
						},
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
						Claims: config.ConfigAction{
							Mappings: config.ConfigMappings{
								"CustomRoles": &config.ConfigMapping{
									ValueSelector: "user_grants.project1.roles",
								},
							},
						},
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
						Claims: config.ConfigAction{
							Mappings: config.ConfigMappings{
								"CustomOrgName": &config.ConfigMapping{
									ValueSelector: "user_grants.project1.org_name",
								},
							},
						},
					},
				},
				ExpectedResponseMap: map[string][]string{
					"CustomOrgName": {"org1"},
				},
			},
			{
				Name:      "userinfo.org_roles",
				InputData: testActionContext,
				Config: config.ConfigZitadel{
					Actions: config.ConfigActions{
						Claims: config.ConfigAction{
							Mappings: config.ConfigMappings{
								"CustomOrgRoles": &config.ConfigMapping{
									ValueSelector: "userinfo.org_roles",
								},
							},
						},
					},
				},
				ExpectedResponseMap: map[string][]string{
					"CustomOrgRoles": {"orgrole1", "orgrole2"},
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
						for ix, val := range expectedVals {
							found := false
							for _, v := range vals {
								if v == val {
									found = true
									break
								}
							}
							if !found {
								t.Errorf("value not found for key '%s'; expected %s, got '%s'", key, val, vals[ix])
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
			ExpectedResponseData *models.ResponseClaims
			// ExpectedResponseMap map[string][]string
		}{
			{
				Name:      "CustomUsername",
				InputData: testActionContext,
				Config: config.ConfigZitadel{
					Actions: config.ConfigActions{
						Claims: config.ConfigAction{
							Mappings: config.ConfigMappings{
								"CustomUsername": &config.ConfigMapping{
									ValueSelector: "user.username",
								},
							},
						},
					},
				},
				ExpectedResponseData: &models.ResponseClaims{
					AppendClaims: []*models.AppendClaim{
						{
							Key:   "CustomUsername",
							Value: "user1",
						},
					},
				},
			},
			{
				Name:      "CustomPreferredUsername",
				InputData: testActionContext,
				Config: config.ConfigZitadel{
					Actions: config.ConfigActions{
						Claims: config.ConfigAction{Mappings: config.ConfigMappings{
							"CustomPreferredUsername": &config.ConfigMapping{
								ValueSelector: "user.preferred_login_name",
							},
						}},
					},
				},
				ExpectedResponseData: &models.ResponseClaims{
					AppendClaims: []*models.AppendClaim{
						{
							Key:   "CustomPreferredUsername",
							Value: "user1@user-org.local",
						},
					},
				},
			},
			{
				Name:      "DisplayName",
				InputData: testActionContext,
				Config: config.ConfigZitadel{
					Actions: config.ConfigActions{
						Claims: config.ConfigAction{Mappings: config.ConfigMappings{
							"DisplayName": &config.ConfigMapping{
								ValueSelector: "user.human.display_name",
							},
						}},
					},
				},
				ExpectedResponseData: &models.ResponseClaims{
					AppendClaims: []*models.AppendClaim{
						{
							Key:   "DisplayName",
							Value: "User1 Lastname",
						},
					},
				},
			},
			{
				Name:      "GrantRoles",
				InputData: testActionContext,
				Config: config.ConfigZitadel{
					Actions: config.ConfigActions{
						Claims: config.ConfigAction{Mappings: config.ConfigMappings{
							"GrantRoles": &config.ConfigMapping{
								ValueSelector: "user_grants.project1.roles",
							},
						}},
					},
				},
				ExpectedResponseData: &models.ResponseClaims{
					AppendClaims: []*models.AppendClaim{
						{
							Key:   "GrantRoles",
							Value: []string{"grantrole1", "grantrole2", "grantrole3", "grantrole4"},
						},
					},
				},
			},
			{
				Name:      "OrgRoles",
				InputData: testActionContext,
				Config: config.ConfigZitadel{
					Actions: config.ConfigActions{
						Claims: config.ConfigAction{Mappings: config.ConfigMappings{
							"OrgRoles": &config.ConfigMapping{
								ValueSelector: "userinfo.org_roles",
							},
						}},
					},
				},
				ExpectedResponseData: &models.ResponseClaims{
					AppendClaims: []*models.AppendClaim{
						{
							Key:   "OrgRoles",
							Value: []string{"orgrole1", "orgrole2"},
						},
					},
				},
			},
			{
				Name:      "StaticValue",
				InputData: testActionContext,
				Config: config.ConfigZitadel{
					Actions: config.ConfigActions{
						Claims: config.ConfigAction{Mappings: config.ConfigMappings{
							"StaticValue": &config.ConfigMapping{
								ValueSelector: "",
								Value:         func() *string { v := "value"; return &v }(),
							},
						}},
					},
				},
				ExpectedResponseData: &models.ResponseClaims{
					AppendClaims: []*models.AppendClaim{
						{
							Key:   "StaticValue",
							Value: "value",
						},
					},
				},
			},
			{
				Name:      "CustomApplicationClientId",
				InputData: testActionContext,
				Config: config.ConfigZitadel{
					Actions: config.ConfigActions{
						Claims: config.ConfigAction{Mappings: config.ConfigMappings{
							"CustomApplicationClientId": &config.ConfigMapping{
								// ValueSelector: "application.client_id",
								// Value:         func() *string { v := "%{application.client_id}@domain.local"; return &v }(),
								ValueSelector: "application.client_id",
								// Value:         func() *string { v := "%{application.client_id}@domain.local"; return &v }(),
							},
						}},
					},
				},
				ExpectedResponseData: &models.ResponseClaims{
					AppendClaims: []*models.AppendClaim{
						{
							Key:   "CustomApplicationClientId",
							Value: "clientid",
						},
					},
				},
			},
			{
				Name:      "CustomApplicationClientIdString",
				InputData: testActionContext,
				Config: config.ConfigZitadel{
					Actions: config.ConfigActions{
						Claims: config.ConfigAction{Mappings: config.ConfigMappings{
							"CustomApplicationClientIdString": &config.ConfigMapping{
								// ValueSelector: "application.client_id",
								// Value:         func() *string { v := "%{application.client_id}@domain.local"; return &v }(),
								ValueSelector: "application.client_id",
								Value:         func() *string { v := "${application.client_id}@domain.local"; return &v }(),
							},
						}},
					},
				},
				ExpectedResponseData: &models.ResponseClaims{
					AppendClaims: []*models.AppendClaim{
						{
							Key:   "CustomApplicationClientIdString",
							Value: "clientid@domain.local",
						},
					},
				},
			},
			{
				Name:      "CustomApplicationClientIdStringConditionFalse",
				InputData: testActionContext,
				Config: config.ConfigZitadel{
					Actions: config.ConfigActions{
						Claims: config.ConfigAction{Mappings: config.ConfigMappings{
							"CustomApplicationClientIdString": &config.ConfigMapping{
								// ValueSelector: "application.client_id",
								// Value:         func() *string { v := "%{application.client_id}@domain.local"; return &v }(),
								ValueSelector: "application.client_id",
								Value:         func() *string { v := "${application.client_id}@domain.local"; return &v }(),
								Conditions: []map[string]string{
									{"application.client_id": "notclientid"},
									{"application.client_id": "notclientid2"},
								}},
						}},
					},
				},
				ExpectedResponseData: &models.ResponseClaims{
					// AppendClaims: []*models.AppendClaim{
					// 	{
					// 		Key:   "CustomApplicationClientIdString",
					// 		Value: "clientid@domain.local",
					// 	},
					// },
				},
			},
			{
				Name:      "CustomApplicationClientIdStringConditionTrue",
				InputData: testActionContext,
				Config: config.ConfigZitadel{
					Actions: config.ConfigActions{
						Claims: config.ConfigAction{Mappings: config.ConfigMappings{
							"CustomApplicationClientIdString": &config.ConfigMapping{
								// ValueSelector: "application.client_id",
								// Value:         func() *string { v := "%{application.client_id}@domain.local"; return &v }(),
								ValueSelector: "application.client_id",
								Value:         func() *string { v := "${application.client_id}@domain.local"; return &v }(),
								Conditions: []map[string]string{
									{"application.client_id": "clientid"},
									{"application.client_id": "notclientid"},
								}},
						}},
					},
				},
				ExpectedResponseData: &models.ResponseClaims{
					AppendClaims: []*models.AppendClaim{
						{
							Key:   "CustomApplicationClientIdString",
							Value: "clientid@domain.local",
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
				server.handleCallClaims(&writer, req)
				if writer.Code != http.StatusOK {
					t.Errorf("request not OK, status: %d", writer.Code)
				}
				respData := writer.Body.Bytes()
				respStr := &models.ResponseClaims{}
				err = json.Unmarshal(respData, respStr)
				if err != nil {
					t.Errorf("unmarshalling response failed: %s", err)
					return
				}
				if len(respStr.AppendClaims) == 0 {
					if len(testSet.ExpectedResponseData.AppendClaims) != 0 {
						t.Errorf("no appended attributes returned, expected '%#v', returned response: '%#v', from data '%s'", testSet.ExpectedResponseData.AppendClaims, respStr, string(respData))
					}
					return
				}
				if len(respStr.AppendClaims) != len(testSet.ExpectedResponseData.AppendClaims) {
					t.Errorf("appended attributes lengths don't match, response: '%#v', from string: '%s'", respStr, string(respData))
					return
				}

				// for _, claim := range respStr.AppendClaims {
				// 	t.Logf("got appended claim: %#v\n", claim)
				// }
				for ix, attr := range respStr.AppendClaims {
					expected := testSet.ExpectedResponseData.AppendClaims[ix]
					if attr.Key != expected.Key {
						t.Errorf("claim name doesn't match; expected '%s', got '%s'", expected.Key, attr.Key)
						continue
					}

					if expectedStrVal, ok := expected.Value.(string); ok {
						// is string
						if expectedStrVal != attr.Value.(string) {
							t.Errorf("claim value doesn't match for key '%s'; expected '%s', got '%s'", attr.Key, expectedStrVal, attr.Value)
						}
					} else if _, ok := expected.Value.(int); ok {
						// expectedInt, _ := strconv.Atoi(expected.Value.(string))
						if expected.Value.(int) != attr.Value.(int) {
							t.Errorf("claim value doesn't match for key '%s'; expected '%d', got '%d'", attr.Key, expected.Value, attr.Value)
						}
						// is int
					} else if expectedArr, ok := expected.Value.([]string); ok {
						// is []string, but returned as []interface{} ([]any)
						// expectedArr := expected.Value.([]string)
						iArrVal := attr.Value.([]interface{})
						strArrVal := make([]string, 0)
						for _, iArrValComponent := range iArrVal {
							strArrValComponent, ok := iArrValComponent.(string)
							if !ok {
								continue
							}
							strArrVal = append(strArrVal, strArrValComponent)
						}
						if len(expectedArr) != len(strArrVal) {
							t.Errorf("arr length doesn't match, received: '%#v', expected: '%#v'", strArrVal, expectedArr)
							continue
						}
						for ix := range expectedArr {
							found := false
							for _, v := range strArrVal {
								if v == expectedArr[ix] {
									found = true
									break
								}
							}
							if !found {
								t.Errorf("claim value not found for key '%s'; expected '%s'", attr.Key, expectedArr[ix])
							}
						}
					}

					// for ix, val := range attr.Value {
					// 	if val != expected.Value[ix] {
					// 		t.Errorf("values don't match for key '%s'; expected %s, got %s", attr.Name, expected.Value[ix], val)
					// 	}
					// }
				}
			})
		}
	})
}
