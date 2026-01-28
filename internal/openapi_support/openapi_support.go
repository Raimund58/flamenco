package openapi_support

import (
	"regexp"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/labstack/echo/v4"
	"github.com/rs/zerolog/log"
)

// Regexp to find variables in `/path/:task_id` or `/path/:variable/subpath`.
var urlVariablesReplacer = regexp.MustCompile("/:([^/]+)(/?)")

// Return a 'Skipper' function that skips OpenAPI validation on non-OpenAPI requests.
func MakeSkipper(swagger openapi3.T) func(e echo.Context) bool {
	// Skip OAPI validation when the request is not for the OAPI interface.
	skipper := func(e echo.Context) bool {
		isOapi := isOpenAPIPath(&swagger, e.Path())
		log.Trace().
			Bool("isOpenAPI", isOapi).
			Str("path", e.Path()).
			Msg("checking validation skipperoo")
		return !isOapi
	}
	return skipper
}

func isOpenAPIPath(swagger *openapi3.T, urlPath string) bool {
	oapiPath := replaceURLPathVariables(urlPath)
	found := swagger.Paths.Find(oapiPath) != nil
	return found
}

// replaceURLPathVariables replaces variable style (`:task_id` to `{task_id}`)
// to suit the swagger.Paths path list.
func replaceURLPathVariables(urlPath string) string {
	pathBytes := []byte(urlPath)
	replacement := []byte("/{$1}$2")
	oapiPathBytes := urlVariablesReplacer.ReplaceAll(pathBytes, replacement)
	return string(oapiPathBytes)
}
