package standardechoroutes

import "github.com/getkin/kin-openapi/openapi3"

// CombineOpenAPISpecs takes two swagger definitions and combines them
func CombineOpenAPISpecs(swagger *openapi3.T, supplementSwagger *openapi3.T) *openapi3.T {
	ret := swagger

	if swagger.Paths == nil {
		swagger.Paths = &openapi3.Paths{}
	}

	// If the main swagger definition doesn't have a path from supplement lets use it
	for k, v := range supplementSwagger.Paths.Map() {
		if ret.Paths.Value(k) == nil {
			swagger.Paths.Set(k, v)
		}
	}

	// Copying over tags
	ret.Tags = append(ret.Tags, supplementSwagger.Tags...)

	return ret
}
