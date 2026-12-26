package models

import (
	"strconv"
	"strings"
)

type ActionContext struct {
	Function     string         `json:"function"`
	Userinfo     UserinfoClaims `json:"userinfo"`
	User         User           `json:"user"`
	UserMetadata []UserMetadata `json:"user_metadata"`
	Org          Org            `json:"org"`
	UserGrants   []UserGrant    `json:"user_grants"`
	Application  Application    `json:"application"`
}

func (ac *ActionContext) GetComponent(selector string) any {
	splitKey := strings.SplitN(selector, ".", 2)
	// fmt.Println("getting action context component", "split", splitKey)
	switch splitKey[0] {
	case "function":
		if len(splitKey) != 1 {
			return ""
		}
		return ac.Function
	case "application":
		if len(splitKey) == 2 && splitKey[1] == "client_id" {
			return ac.Application.ClientID
		}
		return ""
		// return ac.Application.GetComponent(splitKey[1])
	case "userinfo":
		if len(splitKey) < 2 {
			return nil
		}
		return ac.Userinfo.GetComponent(splitKey[1])
	case "user_metadata":
		if len(splitKey) < 2 {
			return nil
		}
		splitKey = strings.SplitN(splitKey[1], ".", 2)
		if len(splitKey) < 2 {
			return nil
		}
		for ix, metadata := range ac.UserMetadata {
			if metadata.Key == splitKey[0] {
				// found metadata
				return ac.UserMetadata[ix].GetComponent(splitKey[1])
			}
		}
		return ""
	case "user":
		if len(splitKey) < 2 {
			return nil
		}
		return ac.User.GetComponent(splitKey[1])
	case "org":
		if len(splitKey) < 2 {
			return nil
		}
		return ac.Org.GetComponent(splitKey[1])
	case "user_grants":
		if len(splitKey) < 2 {
			return nil
		}
		splitKey = strings.SplitN(splitKey[1], ".", 2)
		if len(splitKey) < 2 {
			return nil
		}
		grantsArr := make([]any, 0)
		isArr := false
		for _, grant := range ac.UserGrants {
			if grant.ProjectName == strings.ReplaceAll(splitKey[0], "-dot-", ".") {
				cmp := grant.GetComponent(splitKey[1])
				if cmpStr, ok := cmp.(string); ok {
					grantsArr = []any{cmpStr}
				} else if cmpStrArr, ok := cmp.([]string); ok {
					isArr = true
					// got grant
					newComponents := make([]any, 0)
					for _, newComponent := range cmpStrArr {
						grantExists := false
						for _, existingGrant := range grantsArr {
							if existingGrant == newComponent {
								grantExists = true
								break
							}
						}
						if !grantExists {
							newComponents = append(newComponents, newComponent)
						}
					}
					if len(newComponents) > 0 {
						grantsArr = append(grantsArr, newComponents...)
					}
				} else {
					grantsArr = []any{cmp}
				}
			}
		}
		if isArr {
			return grantsArr
		}
		// return single value
		if len(grantsArr) > 0 {
			return grantsArr[0]
		}
		return nil
	}
	return nil
}

func (ac *ActionContext) GetComponentString(selector string) string {
	splitKey := strings.SplitN(selector, ".", 2)
	// fmt.Println("getting action context component", "split", splitKey)
	switch splitKey[0] {
	case "function":
		if len(splitKey) != 1 {
			return ""
		}
		return ac.Function
	case "application":
		if len(splitKey) == 2 && splitKey[1] == "client_id" {
			return ac.Application.ClientID
		}
		return ""
	case "userinfo":
		if len(splitKey) < 2 {
			return ""
		}
		return ac.Userinfo.GetComponentString(splitKey[1])
	case "user_metadata":
		if len(splitKey) < 2 {
			return ""
		}
		splitKey = strings.SplitN(splitKey[1], ".", 2)
		if len(splitKey) < 2 {
			return ""
		}
		for ix, metadata := range ac.UserMetadata {
			if metadata.Key == splitKey[0] {
				// found metadata
				return ac.UserMetadata[ix].GetComponentString(splitKey[1])
			}
		}
		return ""
	case "user":
		if len(splitKey) < 2 {
			return ""
		}
		return ac.User.GetComponentString(splitKey[1])
	case "org":
		if len(splitKey) < 2 {
			return ""
		}
		return ac.Org.GetComponentString(splitKey[1])
	case "user_grants":
		if len(splitKey) < 2 {
			return ""
		}
		splitKey = strings.SplitN(splitKey[1], ".", 2)
		if len(splitKey) < 2 {
			return ""
		}
		grantsArr := make([]string, 0)
		for _, grant := range ac.UserGrants {
			if grant.ProjectName == strings.ReplaceAll(splitKey[0], "-dot-", ".") {
				// got grant
				componentSplit := strings.Split(grant.GetComponentString(splitKey[1]), ",")
				newComponents := make([]string, 0)
				for _, newComponent := range componentSplit {
					grantExists := false
					for _, existingGrant := range grantsArr {
						if existingGrant == newComponent {
							grantExists = true
							break
						}
					}
					if !grantExists {
						newComponents = append(newComponents, newComponent)
					}
				}
				if len(newComponents) > 0 {
					grantsArr = append(grantsArr, newComponents...)
				}
			}
		}
		return strings.Join(grantsArr, ",")
	}
	return ""
}

type UserinfoClaims struct {
	Email             string   `json:"email"`
	EmailVerified     bool     `json:"email_verified"`
	FamilyName        string   `json:"family_name"`
	GivenName         string   `json:"given_name"`
	Groups            []string `json:"groups"`
	Locale            string   `json:"locale"`
	Name              string   `json:"name"`
	Nickname          string   `json:"nickname"`
	Picture           string   `json:"picture"`
	PreferredUsername string   `json:"preferred_username"`
	Roles             []string `json:"roles"`
	Subject           string   `json:"sub"`
	UpdatedAt         int64    `json:"updated_at"`

	// ZITADEL project roles (URNs are dynamic → use map)
	ProjectRoles map[string]map[string]string `json:"urn:zitadel:iam:org:project:210817257900439575:roles"`
	OrgRoles     map[string]map[string]string `json:"urn:zitadel:iam:org:project:roles"`
	Extra        map[string]interface{}       `json:"-,unknown"`
}

// func (h *UserinfoClaims) UnmarshalJSON(data []byte) error {
// 	dataMap := make(map[string]any)
// 	err := json.Unmarshal(data, &dataMap)
// 	if err != nil {
// 		return err
// 	}
// 	if dataMap == nil {
// 		return nil
// 	}
// 	h.Extra = make(map[string]interface{})
// 	for key, interfaceVal := range dataMap {
// 		switch key {
// 		case "email":
// 			if email, ok := interfaceVal.(string); ok {
// 				h.Email = email
// 			}
// 		case "email_verified":
// 			if emailVerified, ok := interfaceVal.(bool); ok {
// 				h.EmailVerified = emailVerified
// 			}
// 		case "family_name":
// 			if familyName, ok := interfaceVal.(string); ok {
// 				h.FamilyName = familyName
// 			}
// 		case "given_name":
// 			if givenName, ok := interfaceVal.(string); ok {
// 				h.GivenName = givenName
// 			}
// 		case "nick_name":
// 			if nickName, ok := interfaceVal.(string); ok {
// 				h.Nickname = nickName
// 			}
// 		case "name":
// 			if name, ok := interfaceVal.(string); ok {
// 				h.Name = name
// 			}
// 		case "picture":
// 			if picture, ok := interfaceVal.(string); ok {
// 				h.Picture = picture
// 			}
// 		case "locale":
// 			if locale, ok := interfaceVal.(string); ok {
// 				h.Locale = locale
// 			}
// 		case "preferred_username":
// 			if preferredUsername, ok := interfaceVal.(string); ok {
// 				h.PreferredUsername = preferredUsername
// 			}
// 		case "subject":
// 			if subject, ok := interfaceVal.(string); ok {
// 				h.Subject = subject
// 			}
// 		case "updated_at":
// 			if updatedAt, ok := interfaceVal.(int64); ok {
// 				h.UpdatedAt = updatedAt
// 			}
// 		case "groups":
// 			if groups, ok := interfaceVal.([]interface{}); ok {
// 				newGroups := make([]string, 0)
// 				for _, g := range groups {
// 					if strGroup, ok := g.(string); ok {
// 						newGroups = append(newGroups, strGroup)
// 					}
// 				}
// 				h.Groups = newGroups
// 			}
// 		case "roles":
// 			if roles, ok := interfaceVal.([]interface{}); ok {
// 				newRoles := make([]string, 0)
// 				for _, g := range roles {
// 					if strRole, ok := g.(string); ok {
// 						newRoles = append(newRoles, strRole)
// 					}
// 				}
// 				h.Roles = newRoles
// 			}
// 		case "urn:zitadel:iam:org:project:roles":
// 			// org_roles
// 			if roles, ok := interfaceVal.(map[string]any); ok {
// 				newRoles := make([]string, 0)
// 				h.OrgRoles = make(map[string]map[string]string)
// 				for key, roleVal := range roles {
// 					newRoles = append(newRoles, key)

// 					h.OrgRoles[key] = make(map[string]string)
// 					if mapVal, ok := roleVal.(map[string]string); ok {
// 						for mapKey, mapVal2 := range mapVal {
// 							h.OrgRoles[key][mapKey] = mapVal2
// 						}
// 					}
// 				}
// 				// h.Roles = newRoles
// 			}
// 		default:
// 			// extra
// 			h.Extra[key] = interfaceVal
// 			// if intVal, ok := interfaceVal.(int); ok {

// 			// } else if strArrVal, ok := interfaceVal.([]string); ok {

// 			// } else if mapVal, ok := interfaceVal.(map[string]any); ok {

// 			// } else if strVal, ok := interfaceVal.(string); ok {

// 			// }
// 		}
// 	}
// 	// err := json.Unmarshal(data, h)
// 	return nil
// }

func (h *UserinfoClaims) GetComponent(selector string) any {
	splitKey := strings.SplitN(selector, ".", 2)
	// fmt.Println("getting userinfo component", "split", splitKey)
	switch splitKey[0] {
	case "email":
		return h.Email
	case "email_verified":
		return h.EmailVerified
	case "family_name":
		return h.FamilyName
	case "given_name":
		return h.GivenName
	case "groups":
		return h.Groups
	case "locale":
		return h.Locale
	case "name":
		return h.Name
	case "nick_name":
		return h.Nickname
	case "picture":
		return h.Picture
	case "preferred_username":
		return h.PreferredUsername
	case "roles":
		return h.Roles
	case "subject":
		return h.Subject
	case "project_roles":
		newRoles := make([]string, 0)
		for roleName := range h.ProjectRoles {
			newRoles = append(newRoles, roleName)
		}
		return newRoles
	case "org_roles", "urn:zitadel:iam:org:project:roles":
		newRoles := make([]string, 0)
		for roleName := range h.OrgRoles {
			newRoles = append(newRoles, roleName)
		}
		return newRoles
	}
	return ""
}

func (h *UserinfoClaims) GetComponentString(selector string) string {
	splitKey := strings.SplitN(selector, ".", 2)
	// fmt.Println("getting userinfo component", "split", splitKey)
	switch splitKey[0] {
	case "email_verified":
		if h.EmailVerified {
			return "true"
		}
		return "false"
	case "groups":
		return strings.Join(h.Groups, ",")
	case "roles":
		return strings.Join(h.Roles, ",")
	case "project_roles":
		newRoles := make([]string, 0)
		for roleName := range h.ProjectRoles {
			newRoles = append(newRoles, roleName)
		}
		return strings.Join(newRoles, ",")
	case "org_roles", "urn:zitadel:iam:org:project:roles":
		newRoles := make([]string, 0)
		for roleName := range h.OrgRoles {
			newRoles = append(newRoles, roleName)
		}
		return strings.Join(newRoles, ",")
	}
	strVal, ok := h.GetComponent(selector).(string)
	if !ok {
		return ""
	}
	return strVal
}

type User struct {
	ID                 string   `json:"id"`
	CreationDate       string   `json:"creation_date"`
	ChangeDate         string   `json:"change_date"`
	ResourceOwner      string   `json:"resource_owner"`
	Sequence           uint64   `json:"sequence"`
	State              int      `json:"state"`
	Username           string   `json:"username"`
	LoginNames         []string `json:"login_names"`
	PreferredLoginName string   `json:"preferred_login_name"`
	Human              Human    `json:"human"`
}

func (h *User) GetComponent(selector string) any {
	splitKey := strings.SplitN(selector, ".", 2)
	// fmt.Println("getting user component", "split", splitKey)
	switch splitKey[0] {
	case "id":
		return h.ID
	case "creation_date":
		return h.CreationDate
	case "change_date":
		return h.ChangeDate
	case "resource_owner":
		return h.ResourceOwner
	case "state":
		return h.State
	// case "sequence":
	// 	return h.Sequence
	case "username":
		return h.Username
	case "preferred_login_name":
		return h.PreferredLoginName
	case "human":
		if len(splitKey) < 2 {
			return h.Human.DisplayName
		}
		return h.Human.GetComponent(splitKey[1])
	}
	return nil
}

func (h *User) GetComponentString(selector string) string {
	splitKey := strings.SplitN(selector, ".", 2)
	// fmt.Println("getting user component", "split", splitKey)
	switch splitKey[0] {
	case "state":
		return strconv.Itoa(int(h.State))
	case "sequence":
		return strconv.Itoa(int(h.Sequence))
	case "human":
		if len(splitKey) < 2 {
			return h.Human.DisplayName
		}
		return h.Human.GetComponentString(splitKey[1])
	}
	strVal, ok := h.GetComponent(selector).(string)
	if !ok {
		return ""
	}
	return strVal
}

type Human struct {
	FirstName         string `json:"first_name"`
	LastName          string `json:"last_name"`
	NickName          string `json:"nick_name"`
	DisplayName       string `json:"display_name"`
	AvatarKey         string `json:"avatar_key"`
	PreferredLanguage string `json:"preferred_language"`
	Gender            int    `json:"gender"`
	Email             string `json:"email"`
	IsEmailVerified   bool   `json:"is_email_verified"`
	PasswordChanged   string `json:"password_changed"`
	MFAInitSkipped    string `json:"mfa_init_skipped"`
}

func (h *Human) GetComponent(selector string) any {
	// fmt.Println("getting human component", "selector", selector)
	switch selector {
	case "first_name":
		return h.FirstName
	case "last_name":
		return h.LastName
	case "nick_name":
		return h.NickName
	case "display_name":
		return h.DisplayName
	case "gender":
		return h.Gender
	case "avatar_key":
		return h.AvatarKey
	case "preferred_language":
		return h.PreferredLanguage
	case "email":
		return h.Email
	case "is_email_verified":
		return h.IsEmailVerified
	}
	return ""
}

func (h *Human) GetComponentString(selector string) string {
	// fmt.Println("getting human component", "selector", selector)
	switch selector {
	case "gender":
		return strconv.Itoa(int(h.Gender))
	case "is_email_verified":
		if h.IsEmailVerified {
			return "true"
		}
		return "false"
	}
	strVal, ok := h.GetComponent(selector).(string)
	if !ok {
		return ""
	}
	return strVal
}

type UserMetadata struct {
	CreationDate  string `json:"creation_date"`
	ChangeDate    string `json:"change_date"`
	ResourceOwner string `json:"resource_owner"`
	Sequence      uint64 `json:"sequence"`
	Key           string `json:"key"`
	Value         string `json:"value"` // base64-encoded
}

func (um *UserMetadata) GetComponent(selector string) any {
	switch selector {
	case "creation_date":
		return um.CreationDate
	case "change_date":
		return um.ChangeDate
	case "resource_owner":
		return um.ResourceOwner
	case "sequence":
		return um.Sequence
	case "key":
		return um.Key
	case "value":
		return um.Value
	}
	return ""
}

func (um *UserMetadata) GetComponentString(selector string) string {
	switch selector {
	case "sequence":
		return strconv.Itoa(int(um.Sequence))
	}
	strVal, ok := um.GetComponent(selector).(string)
	if !ok {
		return ""
	}
	return strVal
}

type Org struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	PrimaryDomain string `json:"primary_domain"`
}

func (ac *Org) GetComponent(selector string) any {
	switch selector {
	case "id":
		return ac.ID
	case "name":
		return ac.Name
	case "primary_domain":
		return ac.PrimaryDomain
	}
	return ""
}

func (ac *Org) GetComponentString(selector string) string {
	strVal, ok := ac.GetComponent(selector).(string)
	if !ok {
		return ""
	}
	return strVal
}

type UserGrant struct {
	ID                      string   `json:"id"`
	CreationDate            string   `json:"creation_date"`
	ChangeDate              string   `json:"change_date"`
	Sequence                uint64   `json:"sequence"`
	Roles                   []string `json:"roles"`
	State                   int      `json:"state"`
	UserID                  string   `json:"user_id"`
	UserType                int      `json:"user_type"`
	UserResourceOwner       string   `json:"user_resource_owner"`
	UserResourceOwnerDomain string   `json:"user_resource_owner_domain"`
	Username                string   `json:"username"`
	PreferredLoginName      string   `json:"preferred_login_name"`
	FirstName               string   `json:"first_name"`
	LastName                string   `json:"last_name"`
	Email                   string   `json:"email"`
	DisplayName             string   `json:"display_name"`
	AvatarUrl               string   `json:"avatar_url"`
	ResourceOwner           string   `json:"resource_owner"`
	OrgName                 string   `json:"org_name"`
	OrgPrimaryDomain        string   `json:"org_primary_domain"`
	ProjectID               string   `json:"project_id"`
	ProjectName             string   `json:"project_name"`
	ProjectResourceOwner    string   `json:"project_resource_owner"`
	GrantedOrgID            string   `json:"granted_org_id"`
	GrantedOrgName          string   `json:"granted_org_name"`
	GrantedOrgDomain        string   `json:"granted_org_domain"`
}

func (grant *UserGrant) GetComponent(selector string) any {
	splitKey := strings.SplitN(selector, ".", 2)

	switch splitKey[0] {
	case "creation_date":
		return grant.CreationDate
	case "changed_date":
		return grant.ChangeDate
	case "sequence":
		return grant.Sequence
	case "state":
		return grant.State
	case "id":
		return grant.ID
	case "org_name":
		return grant.OrgName
	case "org_primary_domain":
		return grant.OrgPrimaryDomain
	case "project_id":
		return grant.ProjectID
	case "project_name":
		return grant.ProjectName
	case "project_resource_owner":
		return grant.ProjectResourceOwner
	case "granted_org_id":
		return grant.GrantedOrgID
	case "granted_org_name":
		return grant.GrantedOrgName
	case "granted_org_domain":
		return grant.GrantedOrgDomain
	case "resource_owner":
		return grant.ResourceOwner
	case "user_id":
		return grant.UserID
	case "user_type":
		return grant.UserType
	case "username":
		return grant.Username
	case "email":
		return grant.Email
	case "display_name":
		return grant.DisplayName
	case "first_name":
		return grant.FirstName
	case "last_name":
		return grant.LastName
	case "preferred_login_name":
		return grant.PreferredLoginName
	case "avatar_url":
		return grant.AvatarUrl
	case "user_resource_owner":
		return grant.UserResourceOwner
	case "roles":
		return grant.Roles

	}
	return ""
}

func (grant *UserGrant) GetComponentString(selector string) string {
	splitKey := strings.SplitN(selector, ".", 2)

	switch splitKey[0] {
	case "sequence":
		return strconv.Itoa(int(grant.Sequence))
	case "state":
		return strconv.Itoa(int(grant.State))
	case "user_type":
		return strconv.Itoa(grant.UserType)
	case "roles":
		return strings.Join(grant.Roles, ",")
	}
	str, ok := grant.GetComponent(selector).(string)
	if !ok {
		return ""
	}
	return str
}

type Application struct {
	ClientID string `json:"client_id"`
}
