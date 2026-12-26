package models

// type ActionContextValueSelector struct {
// 	selector   string
// 	components map[string]*ActionContextValueSelectorComponent
// }

// func NewActionContextSelector(selector string) *ActionContextValueSelector {
// 	componentsMap := make(map[string]*ActionContextValueSelectorComponent)
// 	selectorSplit := strings.Split(selector, ".")
// 	for ix, selPart := range selectorSplit {
// 		componentsMap[strconv.Itoa(ix)] = NewActionContextSelectorComponent(selPart)
// 	}
// 	return &ActionContextValueSelector{
// 		selector:   selector,
// 		components: componentsMap,
// 	}
// }

// // func (a *ActionContextValueSelector) GetFromActionContext(ac *ActionContext) ActionContextValueSelectorComponent {
// // 	for _, component := range a.components {

// // 	}
// // }

// type ActionContextValueSelectorComponent struct {
// 	selector     string
// 	nextSelector string
// 	isArray      bool
// 	value        any
// 	valueStr     string
// 	component    *ActionContextValueSelectorComponent
// }

// func NewActionContextSelectorComponent(selector string) *ActionContextValueSelectorComponent {
// 	selectorSplit := strings.SplitN(selector, ".", 2)

// 	isArray := strings.HasSuffix(selectorSplit[0], "[]")
// 	if isArray {
// 		selectorSplit[0] = strings.TrimSuffix(selectorSplit[0], "[]")
// 	}
// 	return &ActionContextValueSelectorComponent{
// 		selector:     selectorSplit[0],
// 		nextSelector: selectorSplit[1],
// 		isArray:      isArray,
// 		// isObject:     isObject,
// 	}
// }

// var (
// 	regexSelectorComponentSelect = regexp.MustCompile(`([a-zA-Z0-9_-]+)(\[(([a-zA-Z0-9_-]+) *= *([^]]+))?\])?`)
// )

// func getSelectorComponentMatches(selector string) []string {
// 	matches := regexSelectorComponentSelect.FindAllStringSubmatch(selector, -1)
// 	if matches == nil {
// 		return nil
// 	}
// 	return matches[0]
// }

// func selectorComponentHasArray(selector string) bool {
// 	matches := regexSelectorComponentSelect.FindAllStringSubmatch(selector, -1)
// 	if matches == nil {
// 		return false
// 	}
// 	return matches[0][2] == "[]"
// }

// func selectorComponentHasSearch(selector string) bool {
// 	match := regexSelectorComponentSelect.FindAllStringSubmatch(selector, -1)
// 	if match == nil {
// 		return false
// 	}
// 	return match[0][4] != ""
// }
