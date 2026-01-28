package api_impl

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

// GetWorkerMetadata returns metadata about the Worker.
// (GET /api/v3/metadata)
func (api *WorkerAPI) GetWorkerMetadata(e echo.Context) error {
	return sendAPIError(e, http.StatusNotImplemented, "not implemented")
}

// GetTaskTypes returns the supported task types.
// (GET /api/v3/task-types)
func (api *WorkerAPI) GetTaskTypes(e echo.Context) error {
	return sendAPIError(e, http.StatusNotImplemented, "not implemented")
}

// UpdateTaskTypes writes a new set of supported task types to the config file.
// (PUT /api/v3/task-types)
func (api *WorkerAPI) UpdateTaskTypes(e echo.Context) error {
	return sendAPIError(e, http.StatusNotImplemented, "not implemented")
}
