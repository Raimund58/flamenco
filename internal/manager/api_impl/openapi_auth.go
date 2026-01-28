// Package api_impl implements the OpenAPI API from pkg/api/flamenco-openapi.yaml.
package api_impl

// SPDX-License-Identifier: GPL-3.0-or-later

import (
	"context"
	"errors"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/labstack/echo/v4"
	oapi_middle "github.com/oapi-codegen/echo-middleware"
	"github.com/rs/zerolog/log"
	"projects.blender.org/studio/flamenco/internal/openapi_support"
)

// SwaggerValidator constructs the OpenAPI validator, which also handles authentication.
func SwaggerValidator(swagger openapi3.T, persist PersistenceService) echo.MiddlewareFunc {
	// Clear out the servers array in the swagger spec, that skips validating
	// that server names match. We don't know how this thing will be run.
	//
	// See https://github.com/oapi-codegen/oapi-codegen/issues/882
	swagger.Servers = nil

	options := oapi_middle.Options{
		Options: openapi3filter.Options{
			AuthenticationFunc: func(ctx context.Context, authInfo *openapi3filter.AuthenticationInput) error {
				return authenticator(ctx, authInfo, persist)
			},
		},

		Skipper: openapi_support.MakeSkipper(swagger),
	}

	validator := oapi_middle.OapiRequestValidatorWithOptions(&swagger, &options)
	return validator
}

// authenticator runs the appropriate authentication function given the security
// scheme name.
func authenticator(ctx context.Context, authInfo *openapi3filter.AuthenticationInput, persist PersistenceService) error {
	switch authInfo.SecuritySchemeName {
	case "worker_auth":
		return WorkerAuth(ctx, authInfo, persist)
	default:
		log.Warn().Str("scheme", authInfo.SecuritySchemeName).Msg("unknown security scheme")
		return errors.New("unknown security scheme")
	}
}
