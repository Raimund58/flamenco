// Package api_impl implements the OpenAPI API from pkg/api/flamenco-openapi.yaml.
package api_impl

// SPDX-License-Identifier: GPL-3.0-or-later

import (
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/labstack/echo/v4"
	oapi_middle "github.com/oapi-codegen/echo-middleware"
	"projects.blender.org/studio/flamenco/internal/openapi_support"
)

// SwaggerValidator constructs the OpenAPI validator. There is no authentication.
func SwaggerValidator(swagger openapi3.T) echo.MiddlewareFunc {
	// Clear out the servers array in the swagger spec, that skips validating
	// that server names match. We don't know how this thing will be run.
	//
	// See https://github.com/oapi-codegen/oapi-codegen/issues/882
	swagger.Servers = nil

	options := oapi_middle.Options{
		Skipper: openapi_support.MakeSkipper(swagger),
	}

	validator := oapi_middle.OapiRequestValidatorWithOptions(&swagger, &options)
	return validator
}
