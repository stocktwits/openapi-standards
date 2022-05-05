//go:generate go run github.com/deepmap/oapi-codegen/cmd/oapi-codegen@latest -config=types.cfg.yaml ../reference/Standard-Endpoints.yaml
//go:generate go run github.com/deepmap/oapi-codegen/cmd/oapi-codegen@latest -config=routes.cfg.yaml ../reference/Standard-Endpoints.yaml
package standardecho
