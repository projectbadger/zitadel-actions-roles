package models

import (
	"strings"
	"testing"
)

func TestUser(t *testing.T) {
	testActionContext := &ActionContext{
		Function:    "function/presamlresponse",
		Application: Application{ClientID: "clientid"},
		User: User{
			ID:                 "userid",
			Username:           "user1",
			PreferredLoginName: "user1@user-org.local",
			CreationDate:       "2026",
			ChangeDate:         "2026",
			State:              1,
			ResourceOwner:      "user1",
			Human: Human{
				FirstName:         "User",
				LastName:          "Lastname",
				NickName:          "User1nickname",
				DisplayName:       "User Lastname",
				IsEmailVerified:   true,
				AvatarKey:         "/path/to/picture.png",
				PreferredLanguage: "en",
				Gender:            1,
				Email:             "user1@user-org.local",
			},
		},
		Userinfo: UserinfoClaims{
			Email:             "user1@user-org.local",
			FamilyName:        "Lastname",
			GivenName:         "User",
			EmailVerified:     true,
			Name:              "User Lastname",
			Nickname:          "User1nickname",
			PreferredUsername: "user1@user-org.local",
			Picture:           "/path/to/picture.png",
			Groups:            []string{"group1", "group2"},
			Roles:             []string{"role1", "role2"},
			Locale:            "en",
			Subject:           "user1@user-org.local",
			ProjectRoles:      map[string]map[string]string{},
			OrgRoles: map[string]map[string]string{
				"orgrole1": {"12345678": "localhost.local"},
				"orgrole2": {"22345678": "localhost.local"},
			},
		},
		UserGrants: []UserGrant{
			{
				Roles:                   []string{"grantrole1"},
				UserID:                  "userid",
				OrgName:                 "org1",
				OrgPrimaryDomain:        "org1.com",
				ID:                      "grant1",
				ProjectID:               "project1",
				ProjectName:             "project1",
				ProjectResourceOwner:    "adminuser",
				ChangeDate:              "2026",
				CreationDate:            "2025",
				UserType:                1,
				Sequence:                1,
				State:                   1,
				FirstName:               "User",
				LastName:                "Lastname",
				DisplayName:             "User Lastname",
				UserResourceOwnerDomain: "admindomain.local",
				GrantedOrgID:            "org1id",
				GrantedOrgName:          "org1",
				GrantedOrgDomain:        "org1domain.local",
				ResourceOwner:           "adminuser",
				UserResourceOwner:       "adminuser",
				Username:                "user1@user-org.local",
				PreferredLoginName:      "user1@user-org.local",
				Email:                   "user1@user-org.local",
				AvatarUrl:               "/path/to/image.png",
			},
			{
				Roles:                []string{"grantrole1", "grantrole2"},
				UserID:               "userid",
				OrgName:              "org1",
				OrgPrimaryDomain:     "org1.com",
				ID:                   "grant2",
				UserType:             1,
				ProjectID:            "project1",
				ProjectName:          "project1",
				ProjectResourceOwner: "adminuser",
				CreationDate:         "2026",
				ChangeDate:           "2026",
				Sequence:             3,
				State:                1,
				FirstName:            "User",
				LastName:             "Lastname",
				DisplayName:          "User Lastname",
				GrantedOrgID:         "org1id",
				GrantedOrgName:       "org1",
				GrantedOrgDomain:     "org1domain.local",
				ResourceOwner:        "adminuser",
				UserResourceOwner:    "adminuser",
				Username:             "user1@user-org.local",
				PreferredLoginName:   "user1@user-org.local",
				Email:                "user1@user-org.local",
				AvatarUrl:            "/path/to/image.png",
			},
			{
				Roles:                []string{"grantrole2", "grantrole3", "grantrole4"},
				UserID:               "userid",
				OrgName:              "org1",
				OrgPrimaryDomain:     "org1.com",
				ID:                   "grant3",
				UserType:             1,
				ProjectID:            "project2",
				ProjectName:          "project2",
				ProjectResourceOwner: "adminuser",
				ChangeDate:           "2026",
				CreationDate:         "2026",
				Sequence:             5,
				State:                1,
				FirstName:            "User",
				LastName:             "Lastname",
				DisplayName:          "User Lastname",
				GrantedOrgID:         "org1id",
				GrantedOrgName:       "org1",
				GrantedOrgDomain:     "org1domain.local",
				ResourceOwner:        "adminuser",
				UserResourceOwner:    "adminuser",
				Username:             "user1@user-org.local",
				PreferredLoginName:   "user1@user-org.local",
				Email:                "user1@user-org.local",
				AvatarUrl:            "/path/to/image.png",
			},
		},
		UserMetadata: []UserMetadata{
			{
				Key:           "metadatakey",
				Value:         "metadatavalue",
				CreationDate:  "2026",
				ChangeDate:    "2026",
				ResourceOwner: "user1",
				Sequence:      2,
			},
		},
		Org: Org{
			ID:            "orgid",
			Name:          "User org",
			PrimaryDomain: "user-org.local",
		},
	}
	t.Run("Test ActionContext Component String", func(t *testing.T) {
		tests := map[string]any{
			"function":                        "function/presamlresponse",
			"function.1":                      "",
			"application":                     "",
			"none":                            "",
			"application.client_id":           "clientid",
			"user.username":                   "user1",
			"user.preferred_login_name":       "user1@user-org.local",
			"user.id":                         "userid",
			"user.creation_date":              "2026",
			"user.change_date":                "2026",
			"user":                            "",
			"org":                             "",
			"user_grants":                     "",
			"user_grants.project1":            "",
			"user_grants.projectNone.roles":   "",
			"user_metadata":                   "",
			"user_metadata.key0":              "",
			"user_metadata.metadatakey.value": "metadatavalue",
			"user.resource_owner":             "user1",
			"user.state":                      "1",
			"user.human.first_name":           "User",
			"user.human.last_name":            "Lastname",
			"user.human.display_name":         "User Lastname",
			"user.human":                      "User Lastname",
			"user.human.none":                 "",
			"user.human.nick_name":            "User1nickname",
			"user.human.preferred_language":   "en",
			"user.human.gender":               "1",
			"user.human.avatar_key":           "/path/to/picture.png",
			"user.human.email":                "user1@user-org.local",
			"user.human.is_email_verified":    "true",
			"userinfo":                        "",
			"userinfo.email":                  "user1@user-org.local",
			"userinfo.family_name":            "Lastname",
			"userinfo.given_name":             "User",
			"userinfo.nick_name":              "User1nickname",
			"userinfo.name":                   "User Lastname",
			"userinfo.email_verified":         "true",
			"userinfo.picture":                "/path/to/picture.png",
			"userinfo.preferred_username":     "user1@user-org.local",
			"userinfo.subject":                "user1@user-org.local",
			// "userinfo.project_roles":          "projectrole1,projectrole2",
			// "userinfo.org_roles":              "orgrole1,orgrole2",
			"userinfo.locale":                             "en",
			"userinfo.groups":                             "group1,group2",
			"userinfo.roles":                              "role1,role2",
			"userinfo.org_roles":                          "orgrole1,orgrole2",
			"user_grants.project1.roles":                  "grantrole1,grantrole2",
			"user_grants.project1.org_name":               "org1",
			"user_grants.project1.org_primary_domain":     "org1.com",
			"user_grants.project1.creation_date":          "2025,2026",
			"user_grants.project1.changed_date":           "2026",
			"user_grants.project1.user_id":                "userid",
			"user_grants.project1.id":                     "grant1,grant2",
			"user_grants.project1.project_id":             "project1",
			"user_grants.project1.resource_owner":         "adminuser",
			"user_grants.project1.sequence":               "1,3",
			"user_grants.project1.state":                  "1",
			"user_grants.project1.user_type":              "1",
			"user_grants.project1.non_existing":           "",
			"user_grants.project1.project_name":           "project1",
			"user_grants.project1.project_resource_owner": "adminuser",
			"user_grants.project1.granted_org_id":         "org1id",
			"user_grants.project1.granted_org_name":       "org1",
			"user_grants.project1.granted_org_domain":     "org1domain.local",
			"user_grants.project1.first_name":             "User",
			"user_grants.project1.last_name":              "Lastname",
			"user_grants.project1.display_name":           "User Lastname",
			"user_grants.project1.username":               "user1@user-org.local",
			"user_grants.project1.email":                  "user1@user-org.local",
			"user_grants.project1.preferred_login_name":   "user1@user-org.local",
			"user_grants.project1.avatar_url":             "/path/to/image.png",
			"user_grants.project1.user_resource_owner":    "adminuser",
			"org.id":             "orgid",
			"org.name":           "User org",
			"org.none":           "",
			"org.primary_domain": "user-org.local",
			"user_metadata.metadatakey.creation_date":  "2026",
			"user_metadata.metadatakey.change_date":    "2026",
			"user_metadata.metadatakey.resource_owner": "user1",
			"user_metadata.metadatakey.key":            "metadatakey",
			"user_metadata.metadatakey.none":           "",
		}
		// TODO: fix loop to prevent errors
		for selector, expectedValue := range tests {
			t.Run(selector, func(t *testing.T) {
				val := testActionContext.GetComponentString(selector)
				if val != expectedValue {
					splVal := strings.Split(val, ",")
					if len(splVal) == 2 {
						if expectedValue == splVal[1]+","+splVal[0] {
							// Just wrong order
							return
						}
					}
					t.Errorf("expected: '%s', got: '%s'", expectedValue, val)
				}
			})
		}
	})

	t.Run("Test ActionContext Component Value", func(t *testing.T) {
		tests := map[string]any{
			"function":                      "function/presamlresponse",
			"function.none":                 "",
			"application":                   "",
			"application.test":              "",
			"application.client_id":         "clientid",
			"user.username":                 "user1",
			"user.preferred_login_name":     "user1@user-org.local",
			"user.id":                       "userid",
			"user.creation_date":            "2026",
			"user.change_date":              "2026",
			"user":                          nil,
			"user.human.first_name":         "User",
			"user.human.last_name":          "Lastname",
			"user.human.display_name":       "User Lastname",
			"user.human.nick_name":          "User1nickname",
			"user.human.preferred_language": "en",
			"user.human.gender":             1,
			"userinfo":                      nil,
			"userinfo.email":                "user1@user-org.local",
			"userinfo.family_name":          "Lastname",
			"userinfo.given_name":           "User",
			"userinfo.name":                 "User Lastname",
			"userinfo.email_verified":       true,
			"userinfo.picture":              "/path/to/picture.png",
			"userinfo.preferred_username":   "user1@user-org.local",
			"userinfo.subject":              "user1@user-org.local",
			// "userinfo.project_roles":          "projectrole1,projectrole2",
			// "userinfo.org_roles":              "orgrole1,orgrole2",
			"userinfo.locale":                         "en",
			"userinfo.groups":                         []string{"group1", "group2"},
			"userinfo.roles":                          []string{"role1", "role2"},
			"userinfo.org_roles":                      []string{"orgrole1", "orgrole2"},
			"user_grants":                             nil,
			"user_grants.none":                        nil,
			"user_grants.project1":                    nil,
			"user_grants.project1.roles":              []string{"grantrole1", "grantrole2"},
			"user_grants.project1.org_name":           "org1",
			"user_grants.project1.org_primary_domain": "org1.com",
			"user_grants.project1.user_type":          1,
			"user_grants.project1.state":              1,
			"org":                                     nil,
			"org.name":                                "User org",
			"org.primary_domain":                      "user-org.local",
			"user_metadata.metadatakey.value":         "metadatavalue",
			"user_metadata.metadatakey.none":          nil,
			"user_metadata":                           nil,
		}
		for selector, expectedValue := range tests {
			t.Run(selector, func(t *testing.T) {
				val := testActionContext.GetComponent(selector)
				if ev, ok := expectedValue.([]string); ok {
					rv, ok := val.([]interface{})
					if ok {
						for ix, evv := range ev {
							if rv[ix] != evv {
								t.Errorf("expected: '%s', got: '%s'", evv, rv[ix])
								continue
							}
						}
						return
					} else {
						rv, ok := val.([]string)
						if ok {
							for _, evv := range ev {
								found := false
								for _, rvv := range rv {
									if rvv == evv {
										found = true
									}
								}
								if !found {
									t.Errorf("expected: '%s', not found in returned data", evv)
									continue
								}
								// if rv[ix] != evv {
								// 	t.Errorf("expected: '%s', got: '%s'", evv, rv[ix])
								// 	continue
								// }
							}
						} else {
							t.Errorf("!ok converting val to []string, got: '%#v'", val)
						}
					}

				} else if ev, ok := expectedValue.(string); ok {
					rv := val.(string)
					if rv != ev {
						t.Errorf("expected: '%s', got: '%s'", ev, rv)
					}
				} else if ev, ok := expectedValue.(int); ok {
					rv := val.(int)
					if rv != ev {
						t.Errorf("expected: '%d', got: '%d'", ev, rv)
					}
				}
			})
		}
	})
}
