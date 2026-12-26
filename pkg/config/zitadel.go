package config

import (
	"flag"
	"fmt"
	"log/slog"
	"strconv"
	"strings"

	"github.com/projectbadger/zitadel-actions-roles/pkg/models"
)

type ConfigZitadel struct {
	SigningKey    string        `yaml:"signing_key"`
	Actions       ConfigActions `yaml:"actions"`
	actionsString string        `yaml:"-" json:"-"`
}

func (c *ConfigZitadel) setupFlags() {
	flag.StringVar(&c.SigningKey, "zitadel-signing-key", "", "Zitadel action target signing key. Default: \"\"")
	flag.StringVar(&c.actionsString, "zitadel-actions-claims", "", "Claim mappings, separated by commas. Default: \"\"")
	flag.StringVar(&c.actionsString, "zitadel-actions-saml-attributes", "", "SAML Attribute mappings for service providers, separated by commas. Default: \"\"")
}

func (c *ConfigZitadel) parse() error {
	return nil
}

func (c *ConfigZitadel) applyIfEmpty(cfg *ConfigZitadel) {
	if len(c.Actions.Claims.Mappings) == 0 && len(cfg.Actions.Claims.Mappings) > 0 {
		c.Actions.Claims = cfg.Actions.Claims
	}
	if len(c.Actions.SamlAttributes.Mappings) == 0 && len(cfg.Actions.SamlAttributes.Mappings) > 0 {
		c.Actions.SamlAttributes = cfg.Actions.SamlAttributes
	}
	if c.SigningKey == "" && cfg.SigningKey != "" {
		c.SigningKey = cfg.SigningKey
	}
	c.parse()
}

type ConfigActions struct {
	Claims         ConfigAction `yaml:"claims" json:"claims"`
	SamlAttributes ConfigAction `yaml:"saml_attributes" json:"saml_attributes"`
}

type ConfigAction struct {
	Mappings ConfigMappings `yaml:"mappings,omitempty" json:"mappings,omitempty"`
}

type ConfigMappings map[string]*ConfigMapping

func (m ConfigMappings) Get(key string) *ConfigMapping {
	if m == nil {
		return nil
	}
	if val, ok := m[key]; ok {
		return val
	}
	return nil
}

func (m ConfigMappings) MapAttribute(expectedAttributeName string, actionContext *models.ActionContext) (string, []string) {
	cfgMapping := m.Get(expectedAttributeName)
	if cfgMapping == nil {
		slog.Error("cfg mapping is empty", "expected_attribute_name", expectedAttributeName, "config_mappings", m)
		return expectedAttributeName, nil
	}
	cfgValue := ""
	cfgValueSelector := ""
	if cfgMapping.ValueSelector != "" {
		cfgValueSelector = cfgMapping.ValueSelector
		cfgValue = actionContext.GetComponentString(cfgValueSelector)
		if cfgMapping.Value != nil && *cfgMapping.Value != "" {
			// config.value is set and is string
			cfgValue = strings.ReplaceAll(*cfgMapping.Value, "${"+cfgValueSelector+"}", cfgValue)
		}
	}
	if cfgMapping.Value != nil {
		if cfgValue == "" {
			cfgValue = *cfgMapping.Value
		}
		// cfgValue = *cfgMapping.Value
	}
	if len(cfgMapping.Conditions) > 0 {
		ok := false
	conds:
		for _, conditions := range cfgMapping.Conditions {
			// OR
			for condition, mappingVal := range conditions {
				condVal := actionContext.GetComponent(condition)
				if condValStr, ok := condVal.(string); ok {
					if condValStr != mappingVal {
						continue conds
					}
					continue
				} else if condValStrArr, ok := condVal.([]string); ok {
					found := false
					for _, cv := range condValStrArr {
						if cv == mappingVal {
							found = true
							break
						}
					}
					if !found {
						continue conds
					}
					continue
				} else if condValInt, ok := condVal.(int); ok {
					mappingValInt, err := strconv.Atoi(mappingVal)
					if err != nil {
						slog.Error("error converting mapping value to int", "error", err)
						continue conds
					}
					if condValInt != mappingValInt {
						continue conds
					}
					continue
				}
				// if condVal != mappingVal {
				// 	continue conds
				// }
			}
			ok = true
			break conds
		}
		if !ok {
			// return expectedAttributeName, strings.Split(cfgValue, ",")
			return "", nil
		}
	}

	return expectedAttributeName, strings.Split(cfgValue, ",")
}

func (m ConfigMappings) MapClaim(expectedClaimKey string, actionContext *models.ActionContext) (string, any) {
	cfgMapping := m.Get(expectedClaimKey)
	if cfgMapping == nil {
		slog.Error("cfg mapping is empty", "expected_attribute_name", expectedClaimKey, "config_mappings", m)
		return expectedClaimKey, nil
	}
	var cfgValue any
	cfgValueStr := ""
	cfgValueSelector := ""
	if cfgMapping.ValueSelector != "" {
		cfgValueSelector = cfgMapping.ValueSelector
		cfgValue = actionContext.GetComponent(cfgValueSelector)
		if cfgMapping.Value != nil && *cfgMapping.Value != "" {
			// config.value is set and is string
			cfgValueStr = strings.ReplaceAll(*cfgMapping.Value, "${"+cfgMapping.ValueSelector+"}", actionContext.GetComponentString(cfgMapping.ValueSelector))
			cfgValue = cfgValueStr
		}
	} else if cfgMapping.Value != nil && *cfgMapping.Value != "" {
		cfgValueStr = *cfgMapping.Value
		cfgValue = *cfgMapping.Value
	}

	if len(cfgMapping.Conditions) > 0 {
		ok := false
	conds:
		for _, conditions := range cfgMapping.Conditions {
			// OR
		condsAnd:
			for condition, mappingVal := range conditions {
				condVal := actionContext.GetComponent(condition)
				if condVal != mappingVal {
					continue conds
				}
				continue condsAnd
			}
			ok = true
			break conds
		}
		if !ok {
			// return expectedAttributeName, strings.Split(cfgValue, ",")
			return "", nil
		}
	}

	return expectedClaimKey, cfgValue
}

type ConfigMapping struct {
	Conditions    []map[string]string `yaml:"conditions,omitempty" json:"conditions,omitempty"`
	ValueSelector string              `yaml:"value_selector,omitempty" json:"value_selector,omitempty"`
	Value         *string             `yaml:"value,omitempty" json:"value,omitempty"`
}

func (cfgMappings ConfigMappings) GetAppendedAttributes(actionContext *models.ActionContext) map[string][]string {
	appendedAttributes := make(map[string][]string)
	if cfgMappings == nil {
		return appendedAttributes
	}
	for attrName, cfgMapping := range cfgMappings {
		newAttrName, newAttrVal := cfgMappings.MapAttribute(attrName, actionContext)
		if cfgMapping.Value == nil {
			newVal := "${" + cfgMapping.ValueSelector + "}"
			cfgMapping.Value = &newVal
		}
		// Parse cfgMapping value
		for ix, attrVal := range newAttrVal {
			if cfgMapping.Value != nil {
				existingValue := *cfgMapping.Value
				if existingValue != "" {
					newAttrVal[ix] = parseValueMatch(existingValue, cfgMapping.ValueSelector, attrVal)
				}
			}
		}
		appendedAttributes[newAttrName] = newAttrVal
	}
	return appendedAttributes
}

func parseValueMatch(str string, selector string, value any) (val string) {
	strValue := fmt.Sprintf("%s", value)
	val = str
	val = strings.ReplaceAll(str, "${"+selector+"}", strValue)
	return
}

func (cfgMappings ConfigMappings) GetAppendedClaims(actionContext *models.ActionContext) map[string]any {
	appendedClaims := make(map[string]any)
	if cfgMappings == nil {
		return appendedClaims
	}
	for attrName := range cfgMappings {
		newAttrName, newAttrVal := cfgMappings.MapClaim(attrName, actionContext)
		appendedClaims[newAttrName] = newAttrVal
	}
	return appendedClaims
}
