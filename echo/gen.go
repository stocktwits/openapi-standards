//go:generate go run github.com/deepmap/oapi-codegen/cmd/oapi-codegen -config=types.cfg.yaml ../reference/Standard-Endpoints.yaml
//go:generate go run github.com/deepmap/oapi-codegen/cmd/oapi-codegen -config=routes.cfg.yaml ../reference/Standard-Endpoints.yaml
package standardecho

import _ "github.com/deepmap/oapi-codegen/pkg/codegen"
