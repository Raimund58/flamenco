package api_impl

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

// GetToolPaths returns the paths for the given tool.
// (GET /api/v3/tools/{toolName})
func (api *WorkerAPI) GetToolPaths(e echo.Context, toolName string) error {
	return sendAPIError(e, http.StatusNotImplemented, "not implemented")
}

// UpdateToolPath sets the desired tool path for a given tool.
// (PUT /api/v3/tools/{toolName})
func (api *WorkerAPI) UpdateToolPath(e echo.Context, toolName string) error {
	return sendAPIError(e, http.StatusNotImplemented, "not implemented")
}
