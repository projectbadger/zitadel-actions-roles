package config

import (
	"testing"

	"github.com/projectbadger/zitadel-actions-roles/pkg/models"
)

func TestConfigMappings(t *testing.T) {
	t.Run("Test searching config mappings", func(t *testing.T) {
		tests := map[string]*struct {
			InputKey          string
			Conditions        []map[string]string
			ActionContext     *models.ActionContext
			ExpectedAttrName  string
			ExpectedAttrValue []string
			ExpectedEmpty     bool
		}{
			"userinfo.preferred_username": {
				InputKey: "userinfo.preferred_username",
				ActionContext: &models.ActionContext{
					Userinfo: models.UserinfoClaims{
						PreferredUsername: "user@domain.local",
						Email:             "mail@domain.local",
					},
				},
				ExpectedAttrName:  "CustomUserName",
				ExpectedAttrValue: []string{"user@domain.local"},
			},
			"userinfo.preferred_username if username matches ok": {
				InputKey: "userinfo.preferred_username",
				ActionContext: &models.ActionContext{
					User: models.User{
						Username:           "user",
						PreferredLoginName: "user@domain.local",
					},
					Userinfo: models.UserinfoClaims{
						PreferredUsername: "user@domain.local",
						Email:             "mail@domain.local",
					},
				},
				Conditions: []map[string]string{
					{
						"user.preferred_login_name": "user@domain.local",
					},
					{
						"user.preferred_login_name": "notuser@domain.local",
					},
				},
				ExpectedAttrName:  "CustomUserName",
				ExpectedAttrValue: []string{"user@domain.local"},
			},
			"userinfo.preferred_username if org_role matches ok": {
				InputKey: "userinfo.preferred_username",
				ActionContext: &models.ActionContext{
					User: models.User{
						Username:           "user",
						PreferredLoginName: "user@domain.local",
					},
					Userinfo: models.UserinfoClaims{
						PreferredUsername: "user@domain.local",
						Email:             "mail@domain.local",
						OrgRoles: map[string]map[string]string{
							"orgrole1": {},
							"orgrole2": {},
						},
					},
				},
				Conditions: []map[string]string{
					{
						"userinfo.org_roles": "orgrole1",
					},
				},
				ExpectedAttrName:  "CustomUserName",
				ExpectedAttrValue: []string{"user@domain.local"},
			},
			"userinfo.preferred_username if grant role matches ok": {
				InputKey: "userinfo.preferred_username",
				ActionContext: &models.ActionContext{
					User: models.User{
						Username:           "user",
						PreferredLoginName: "user@domain.local",
					},
					Userinfo: models.UserinfoClaims{
						PreferredUsername: "user@domain.local",
						Email:             "mail@domain.local",
						OrgRoles: map[string]map[string]string{
							"orgrole1": {},
							"orgrole2": {},
						},
					},
					UserGrants: []models.UserGrant{
						{
							ProjectID:   "project1",
							ProjectName: "Project 1",
							Roles: []string{
								"grantrole1",
								"grantrole2",
							},
						},
					},
				},
				Conditions: []map[string]string{
					{
						"user_grants.Project 1.roles": "grantrole1",
					},
				},
				ExpectedAttrName:  "CustomUserName",
				ExpectedAttrValue: []string{"user@domain.local"},
			},
			"userinfo.preferred_username if gender matches ok": {
				InputKey: "userinfo.preferred_username",
				ActionContext: &models.ActionContext{
					User: models.User{
						Username:           "user",
						PreferredLoginName: "user@domain.local",
					},
					Userinfo: models.UserinfoClaims{
						PreferredUsername: "user@domain.local",
						Email:             "mail@domain.local",
						OrgRoles: map[string]map[string]string{
							"orgrole1": {},
							"orgrole2": {},
						},
					},
					UserGrants: []models.UserGrant{
						{
							ProjectID:   "project1",
							ProjectName: "Project 1",
							UserType:    1,
							Roles: []string{
								"grantrole1",
								"grantrole2",
							},
						},
					},
				},
				Conditions: []map[string]string{
					{
						"user_grants.Project 1.user_type": "1",
					},
				},
				ExpectedAttrName:  "CustomUserName",
				ExpectedAttrValue: []string{"user@domain.local"},
			},
			"userinfo.preferred_username if username matches not ok": {
				InputKey: "userinfo.preferred_username",
				ActionContext: &models.ActionContext{
					Userinfo: models.UserinfoClaims{
						PreferredUsername: "user@domain.local",
						Email:             "mail@domain.local",
					},
				},
				Conditions: []map[string]string{
					{
						"user.preferred_login_name": "notuser@domain.local",
					},
					{
						"user.preferred_login_name": "notuser2@domain.local",
					},
				},
				ExpectedEmpty:     true,
				ExpectedAttrName:  "CustomUserName",
				ExpectedAttrValue: []string{""},
			},
			"userinfo.email": {
				InputKey: "userinfo.email",
				ActionContext: &models.ActionContext{
					Userinfo: models.UserinfoClaims{
						Email:             "mail@domain.local",
						PreferredUsername: "username",
					},
				},
				ExpectedAttrName:  "CustomMail",
				ExpectedAttrValue: []string{"mail@domain.local"},
			},
			"user.id": {
				InputKey: "user.id",
				ActionContext: &models.ActionContext{
					User: models.User{
						ID:       "userid",
						Username: "username",
					},
				},
				ExpectedAttrName:  "CustomID",
				ExpectedAttrValue: []string{"userid"},
			},
			"user.human.first_name": {
				InputKey: "user.human.first_name",
				ActionContext: &models.ActionContext{
					User: models.User{
						ID:       "userid",
						Username: "username",
						Human: models.Human{
							FirstName: "Firstname",
							LastName:  "Lastname",
							Email:     "email@domain.com",
						},
					},
				},
				ExpectedAttrName:  "CustomName",
				ExpectedAttrValue: []string{"Firstname"},
			},
			"function": {
				InputKey: "function",
				ActionContext: &models.ActionContext{
					Function: "functionname",
					User: models.User{
						ID:       "userid",
						Username: "username",
					},
				},
				ExpectedAttrName:  "CustomID",
				ExpectedAttrValue: []string{"functionname"},
			},
			"org.name": {
				InputKey: "org.name",
				ActionContext: &models.ActionContext{
					Function: "functionname",
					Org: models.Org{
						ID:   "userid",
						Name: "orgname",
					},
				},
				ExpectedAttrName:  "CustomOrgName",
				ExpectedAttrValue: []string{"orgname"},
			},
			"user_grants.Test Project Name.org_name": {
				InputKey: "user_grants.Test Project Name.org_name",
				ActionContext: &models.ActionContext{
					Function: "functionname",
					UserGrants: []models.UserGrant{
						{
							ProjectName:      "Test Project Name",
							OrgName:          "Test Org Name",
							OrgPrimaryDomain: "domain.com",
						},
					},
				},
				ExpectedAttrName:  "CustomOrgName",
				ExpectedAttrValue: []string{"Test Org Name"},
			},
			"user_grants.Test-Org-dot-Name.org_primary_domain": {
				InputKey: "user_grants.Test-Org-dot-Name.org_primary_domain",
				ActionContext: &models.ActionContext{
					Function: "functionname",
					UserGrants: []models.UserGrant{
						{
							ProjectName:      "Test-Org.Name",
							OrgName:          "Test-Org.Name",
							OrgPrimaryDomain: "domain.com",
						},
					},
				},
				ExpectedAttrName:  "CustomOrgDomain",
				ExpectedAttrValue: []string{"domain.com"},
			},
			"user_metadata.TestMetadata.value": {
				InputKey: "user_metadata.TestMetadata.value",
				ActionContext: &models.ActionContext{
					Function: "functionname",
					UserMetadata: []models.UserMetadata{
						{
							Key:   "Some Key",
							Value: "firstval",
						},
						{
							Key:   "TestMetadata",
							Value: "secondval",
						},
					},
				},
				ExpectedAttrName:  "CustomMetadataVal",
				ExpectedAttrValue: []string{"secondval"},
			},
		}
		// Test for empty
		var ecms ConfigMappings = nil
		appendedAttrsNil := ecms.GetAppendedAttributes(nil)
		aaCount := 0
		for range appendedAttrsNil {
			aaCount++
		}
		if aaCount > 0 {
			t.Error("ecms.GetAppendedAttributes(nil) returned non-nil value:", appendedAttrsNil)
		}

		claimsNil := ecms.GetAppendedClaims(nil)
		cCount := 0
		for range claimsNil {
			cCount++
		}
		if cCount > 0 {
			t.Error("ecms.GetAppendedClaims(nil) returned non-nil value:", claimsNil)
		}

		mappedClaimNil, _ := ecms.MapClaim("test", nil)
		if mappedClaimNil != "test" {
			t.Error("ecms.MapClaim(\"test\", nil) returned a different value that \"test\":", mappedClaimNil)
		}
		mappedAttributeNil, _ := ecms.MapAttribute("test", nil)
		if mappedAttributeNil != "test" {
			t.Error("ecms.MapAttribute(\"test\", nil) returned a different value that \"test\":", mappedAttributeNil)
		}
		for testName, testData := range tests {
			t.Run(testName, func(t *testing.T) {
				cm := &ConfigMapping{
					// MappedKey:     testData.ExpectedAttrName,
					ValueSelector: testData.InputKey,
					Conditions:    testData.Conditions,
				}
				cms := make(ConfigMappings)
				cms[testData.ExpectedAttrName] = cm
				// gotInputKey := cms.Get(testData.ExpectedAttrName)
				// if gotInputKey.MappedKey != testData.ExpectedAttrName {
				// 	t.Errorf("expected '%s', got '%s'", testData.ExpectedAttrName, gotInputKey.MappedKey)
				// }
				mappedAttrName, mappedAttrValue := cms.MapAttribute(testData.ExpectedAttrName, testData.ActionContext)
				appendedAttrs := cms.GetAppendedAttributes(testData.ActionContext)
				if len(testData.Conditions) == 0 && mappedAttrName != testData.ExpectedAttrName {
					t.Errorf("expected '%s', got '%s'", testData.ExpectedAttrName, mappedAttrName)
				}
				if testData.ExpectedEmpty && (mappedAttrName != "" || mappedAttrValue != nil) {
					t.Errorf("expected empty, got '%s':'%#v'", mappedAttrName, mappedAttrValue)
				}
				if !testData.ExpectedEmpty && (mappedAttrName == "" || mappedAttrValue == nil) {
					t.Errorf("expected '%s', got empty", testData.ExpectedAttrName)
				}
				if testData.ExpectedEmpty {
					// finish test, empty attribute
					return
				}
				appendedAttrVal, ok := appendedAttrs[mappedAttrName]
				if !ok {
					t.Errorf("GetAppendedAttributes value not present")
				}
				for _, v := range appendedAttrVal {
					found := false
					for _, v2 := range mappedAttrValue {
						if v2 == v {
							found = true
							break
						}
					}
					if !found {
						t.Errorf("not found val in mappedAttrValue: %s", v)
					}
				}
				if len(mappedAttrValue) != len(testData.ExpectedAttrValue) {
					t.Errorf("Attribute value lengths don't match")
				}
				for i, v := range mappedAttrValue {
					if v != testData.ExpectedAttrValue[i] {
						t.Errorf("Attribute values don't match, for selector '%s': expected '%#v', got '%#v', all mapped attributes: '%#v'", testData.InputKey, testData.ExpectedAttrValue[i], v, mappedAttrValue)
						continue
					}
				}
			})
		}
	})
	t.Run("Test value replacement", func(t *testing.T) {
		tests := map[string]*struct {
			InputKey          string
			ConfigValue       string
			Conditions        []map[string]string
			ActionContext     *models.ActionContext
			ExpectedAttrName  string
			ExpectedAttrValue []string
			ExpectedEmpty     bool
		}{
			"userinfo.preferred_username empty value": {
				InputKey:    "userinfo.preferred_username",
				ConfigValue: "",
				ActionContext: &models.ActionContext{
					Userinfo: models.UserinfoClaims{
						PreferredUsername: "user@domain.local",
						Email:             "mail@domain.local",
					},
				},
				ExpectedAttrName:  "CustomUserName",
				ExpectedAttrValue: []string{"user@domain.local"},
			},
			"userinfo.preferred_username default value": {
				InputKey:    "userinfo.preferred_username",
				ConfigValue: "${userinfo.preferred_username}",
				ActionContext: &models.ActionContext{
					Userinfo: models.UserinfoClaims{
						PreferredUsername: "user@domain.local",
						Email:             "mail@domain.local",
					},
				},
				ExpectedAttrName:  "CustomUserName",
				ExpectedAttrValue: []string{"user@domain.local"},
			},
			"userinfo.preferred_username custom value": {
				InputKey:    "userinfo.preferred_username",
				ConfigValue: "custom-${userinfo.preferred_username}",
				ActionContext: &models.ActionContext{
					Userinfo: models.UserinfoClaims{
						PreferredUsername: "user@domain.local",
						Email:             "mail@domain.local",
					},
				},
				ExpectedAttrName:  "CustomUserName",
				ExpectedAttrValue: []string{"custom-user@domain.local"},
			},
		}
		for name, testData := range tests {
			t.Run(name, func(t *testing.T) {
				cm := &ConfigMapping{
					ValueSelector: testData.InputKey,
					Conditions:    testData.Conditions,
					Value:         &testData.ConfigValue,
				}
				cms := make(ConfigMappings)
				cms[testData.ExpectedAttrName] = cm

				mappedAttrName, mappedAttrValue := cms.MapAttribute(testData.ExpectedAttrName, testData.ActionContext)
				// notMappedAttrName, notMappedAttrValue := cms.MapAttribute(testData.ExpectedAttrName+"-not", testData.ActionContext)
				// if notMappedAttrName != "" {
				// 	t.Errorf("wrong mapping returned value: %#v", notMappedAttrValue)
				// }
				if len(testData.Conditions) == 0 && mappedAttrName != testData.ExpectedAttrName {
					t.Errorf("expected '%s', got '%s'", testData.ExpectedAttrName, mappedAttrName)
				}
				if testData.ExpectedEmpty && (mappedAttrName != "" || mappedAttrValue != nil) {
					t.Errorf("expected empty, got '%s':'%#v'", mappedAttrName, mappedAttrValue)
				}
				if !testData.ExpectedEmpty && (mappedAttrName == "" || mappedAttrValue == nil) {
					t.Errorf("expected '%s', got empty", testData.ExpectedAttrName)
				}
				if testData.ExpectedEmpty {
					// finish test, empty attribute
					return
				}
				if len(mappedAttrValue) != len(testData.ExpectedAttrValue) {
					t.Errorf("Attribute value lengths don't match")
				}
				for i, v := range mappedAttrValue {
					if v != testData.ExpectedAttrValue[i] {
						t.Errorf("Attribute values don't match, for selector '%s': expected '%#v', got '%#v', all mapped attributes: '%#v'", testData.InputKey, testData.ExpectedAttrValue[i], v, mappedAttrValue)
						continue
					}
				}
			})
		}
	})
	t.Run("Test claims mapping", func(t *testing.T) {
		tests := map[string]*struct {
			InputKey           string
			ConfigValue        *string
			Conditions         []map[string]string
			ActionContext      *models.ActionContext
			ExpectedClaimKey   string
			ExpectedClaimValue any
			ExpectedEmpty      bool
		}{
			"userinfo.preferred_username": {
				InputKey: "userinfo.preferred_username",
				ActionContext: &models.ActionContext{
					Userinfo: models.UserinfoClaims{
						PreferredUsername: "user@domain.local",
						Email:             "mail@domain.local",
					},
				},
				ExpectedClaimKey:   "CustomUserName",
				ExpectedClaimValue: "user@domain.local",
			},
			"userinfo.preferred_username custom": {
				InputKey:    "userinfo.preferred_username",
				ConfigValue: func() *string { v := "custom-${userinfo.preferred_username}"; return &v }(),
				ActionContext: &models.ActionContext{
					Userinfo: models.UserinfoClaims{
						PreferredUsername: "user@domain.local",
						Email:             "mail@domain.local",
					},
				},
				ExpectedClaimKey:   "CustomUserName",
				ExpectedClaimValue: "custom-user@domain.local",
			},
			"userinfo.preferred_username static": {
				InputKey:    "",
				ConfigValue: func() *string { v := "custom value"; return &v }(),
				ActionContext: &models.ActionContext{
					Userinfo: models.UserinfoClaims{
						PreferredUsername: "user@domain.local",
						Email:             "mail@domain.local",
					},
				},
				ExpectedClaimKey:   "CustomUserName",
				ExpectedClaimValue: "custom value",
			},
			"userinfo.preferred_username if username matches ok": {
				InputKey: "userinfo.preferred_username",
				ActionContext: &models.ActionContext{
					User: models.User{
						Username:           "user",
						PreferredLoginName: "user@domain.local",
					},
					Userinfo: models.UserinfoClaims{
						PreferredUsername: "user@domain.local",
						Email:             "mail@domain.local",
					},
				},
				Conditions: []map[string]string{
					{
						"user.preferred_login_name": "user@domain.local",
					},
				},
				ExpectedClaimKey:   "CustomUserName",
				ExpectedClaimValue: "user@domain.local",
			},
			"userinfo.preferred_username if username matches not ok": {
				InputKey: "userinfo.preferred_username",
				ActionContext: &models.ActionContext{
					Userinfo: models.UserinfoClaims{
						PreferredUsername: "user@domain.local",
						Email:             "mail@domain.local",
					},
				},
				Conditions: []map[string]string{
					{
						"user.preferred_login_name": "notuser@domain.local",
					},
				},
				ExpectedEmpty:      true,
				ExpectedClaimKey:   "CustomUserName",
				ExpectedClaimValue: nil,
			},
			"userinfo.email": {
				InputKey: "userinfo.email",
				ActionContext: &models.ActionContext{
					Userinfo: models.UserinfoClaims{
						Email:             "mail@domain.local",
						PreferredUsername: "username",
					},
				},
				ExpectedClaimKey:   "CustomMail",
				ExpectedClaimValue: "mail@domain.local",
			},
			"user.id": {
				InputKey: "user.id",
				ActionContext: &models.ActionContext{
					User: models.User{
						ID:       "userid",
						Username: "username",
					},
				},
				ExpectedClaimKey:   "CustomID",
				ExpectedClaimValue: "userid",
			},
			"user.human.first_name": {
				InputKey: "user.human.first_name",
				ActionContext: &models.ActionContext{
					User: models.User{
						ID:       "userid",
						Username: "username",
						Human: models.Human{
							FirstName: "Firstname",
							LastName:  "Lastname",
							Email:     "email@domain.com",
						},
					},
				},
				ExpectedClaimKey:   "CustomName",
				ExpectedClaimValue: "Firstname",
			},
			"function": {
				InputKey: "function",
				ActionContext: &models.ActionContext{
					Function: "functionname",
					User: models.User{
						ID:       "userid",
						Username: "username",
					},
				},
				ExpectedClaimKey:   "CustomID",
				ExpectedClaimValue: "functionname",
			},
			"org.name": {
				InputKey: "org.name",
				ActionContext: &models.ActionContext{
					Function: "functionname",
					Org: models.Org{
						ID:   "userid",
						Name: "orgname",
					},
				},
				ExpectedClaimKey:   "CustomOrgName",
				ExpectedClaimValue: "orgname",
			},
			"user_grants.Test Project Name.org_name": {
				InputKey: "user_grants.Test Project Name.org_name",
				ActionContext: &models.ActionContext{
					Function: "functionname",
					UserGrants: []models.UserGrant{
						{
							ProjectName:      "Test Project Name",
							OrgName:          "Test Org Name",
							OrgPrimaryDomain: "domain.com",
						},
					},
				},
				ExpectedClaimKey:   "CustomOrgName",
				ExpectedClaimValue: "Test Org Name",
			},
			"user_grants.Test-Org-dot-Name.org_primary_domain": {
				InputKey: "user_grants.Test-Org-dot-Name.org_primary_domain",
				ActionContext: &models.ActionContext{
					Function: "functionname",
					UserGrants: []models.UserGrant{
						{
							ProjectName:      "Test-Org.Name",
							OrgName:          "Test-Org.Name",
							OrgPrimaryDomain: "domain.com",
						},
					},
				},
				ExpectedClaimKey:   "CustomOrgDomain",
				ExpectedClaimValue: "domain.com",
			},
			"user_metadata.TestMetadata.value": {
				InputKey: "user_metadata.TestMetadata.value",
				ActionContext: &models.ActionContext{
					Function: "functionname",
					UserMetadata: []models.UserMetadata{
						{
							Key:   "Some Key",
							Value: "firstval",
						},
						{
							Key:   "TestMetadata",
							Value: "secondval",
						},
					},
				},
				ExpectedClaimKey:   "CustomMetadataVal",
				ExpectedClaimValue: "secondval",
			},
			"user_grants.TestGrant.roles": {
				InputKey: "user_grants.TestGrant.roles",
				ActionContext: &models.ActionContext{
					Function: "functionname",
					UserGrants: []models.UserGrant{
						{
							ProjectName: "TestGrant",
							Roles:       []string{"role1", "role2"},
						},
						{
							ProjectName: "TestGrant",
							Roles:       []string{"role1", "role3"},
						},
					},
				},
				ExpectedClaimKey:   "CustomRolesVal",
				ExpectedClaimValue: []interface{}{"role1", "role2", "role3"},
			},
		}
		for testName, testData := range tests {
			t.Run(testName, func(t *testing.T) {
				cm := &ConfigMapping{
					// MappedKey:     testData.ExpectedAttrName,
					ValueSelector: testData.InputKey,
					Value:         testData.ConfigValue,
					Conditions:    testData.Conditions,
					// Value:         testData.Value,
				}
				cms := make(ConfigMappings)
				cms[testData.ExpectedClaimKey] = cm
				// gotInputKey := cms.Get(testData.ExpectedAttrName)
				// if gotInputKey.MappedKey != testData.ExpectedAttrName {
				// 	t.Errorf("expected '%s', got '%s'", testData.ExpectedAttrName, gotInputKey.MappedKey)
				// }
				mappedAttrName, mappedAttrValue := cms.MapClaim(testData.ExpectedClaimKey, testData.ActionContext)
				appendedClaims := cms.GetAppendedClaims(testData.ActionContext)
				if len(testData.Conditions) == 0 && mappedAttrName != testData.ExpectedClaimKey {
					t.Errorf("expected '%s', got '%s'", testData.ExpectedClaimKey, mappedAttrName)
				}
				if testData.ExpectedEmpty && (mappedAttrName != "" || mappedAttrValue != nil) {
					t.Errorf("expected empty, got '%s':'%#v'", mappedAttrName, mappedAttrValue)
				}
				if !testData.ExpectedEmpty && (mappedAttrName == "" || mappedAttrValue == nil) {
					t.Errorf("expected '%s', got empty", testData.ExpectedClaimKey)
				}
				if testData.ExpectedEmpty {
					// finish test, empty attribute
					return
				}
				appendedAttrVal, ok := appendedClaims[mappedAttrName]
				if !ok {
					t.Errorf("GetAppendedAttributes value not present")
				}
				// if len(mappedAttrValue) != len(testData.ExpectedClaimValue) {
				// 	t.Errorf("Attribute value lengths don't match")
				// }
				cfgValue := testData.ExpectedClaimValue
				// cfgValueIsString := false
				// cfgValueIsArray := false
				// cfgValueIsInt := false
				// cfgValueStr := ""
				if cfgVStr, ok := cfgValue.(string); ok {
					// cfgValueIsString = true
					// cfgValueStr := cfgVStr
					if attrVal, ok := mappedAttrValue.(string); ok {
						if attrVal != cfgVStr {
							t.Errorf("values don't match: expected '%s', got '%s'", cfgVStr, attrVal)
							return
						}
						if appendedAttrValS, ok := appendedAttrVal.(string); !ok || appendedAttrValS != attrVal {
							t.Errorf("values don't match: appended claim '%s', attr val '%s'", appendedAttrValS, attrVal)
							return
						}
					} else {
						t.Errorf("attr val not string: '%#v'", mappedAttrValue)
						return
					}
				} else if cfgVStr, ok := cfgValue.([]string); ok {
					// cfgValueIsArray = true
					if _, ok := mappedAttrValue.([]string); !ok {
						t.Errorf("mapped claim not []string: '%#v' for key '%s'", mappedAttrValue, mappedAttrName)
						return
					}
					attrVals, ok := mappedAttrValue.([]string)
					if !ok {
						t.Errorf("attrVals not []string: '%#v'", attrVals)
						return
					}
					for i, v := range cfgVStr {
						if v != attrVals[i] {
							t.Errorf("values don't match: expected '%s', got '%s'", v, attrVals[i])
							continue
						}
						// if cfgAVStr, ok := v.(string); ok {
						// 	cfgValueIsString = true
						// 	if _, ok := v.(string); !ok {

						// 	}
						// 	// if cfgAVStr !=
						// } else if cfgAVInt, ok := cfgValue.(int); ok {
						// 	cfgValueStr = strconv.Itoa(cfgVInt)
						// }
						// cfgValueIsString = true
						// cfgValueStr = cfgVStr
					}
					// if v != testData.ExpectedClaimValue[i] {
					// 	t.Errorf("Attribute values don't match, for selector '%s': expected '%#v', got '%#v', all mapped attributes: '%#v'", testData.InputKey, testData.ExpectedClaimValue[i], v, mappedAttrValue)
					// 	continue
					// }
				} else if cfgVInt, ok := cfgValue.(int); ok {
					if cfgVInt != mappedAttrValue.(int) {
						t.Errorf("values don't match: expected %d, got %d", cfgVInt, mappedAttrValue.(int))
						return
					}
				}

			})
		}
	})
}
