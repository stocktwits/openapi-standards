package standardechoroutes

import "github.com/getkin/kin-openapi/openapi3"

// CombineOpenAPISpecs takes two swagger definitions and combines them
func CombineOpenAPISpecs(swagger *openapi3.T, supplementSwagger *openapi3.T) *openapi3.T {
	ret := swagger

	// If the main swagger definition doesn't have a path from supplement lets use it
	for k, v := range supplementSwagger.Paths {
		if _, ok := ret.Paths[k]; !ok {
			swagger.Paths[k] = v
		}
	}

	// Copying over tags
	ret.Tags = append(ret.Tags, supplementSwagger.Tags...)

	return ret
}
