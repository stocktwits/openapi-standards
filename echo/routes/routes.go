package standardechoroutes

import "github.com/getkin/kin-openapi/openapi3"

// CombineOpenAPISpecs takes two swagger definitions and combines them
func CombineOpenAPISpecs(swagger *openapi3.T, supplementSwagger *openapi3.T) *openapi3.T {
	ret := swagger

	// If the main swagger definition doesn't have a path from supplement lets use it
	for _, k := range supplementSwagger.Paths.Keys() {
		if ret.Paths.Value(k) == nil {
			swagger.Paths.Set(k, supplementSwagger.Paths.Value(k))
		}
	}

	// Copying over tags
	ret.Tags = append(ret.Tags, supplementSwagger.Tags...)

	return ret
}
