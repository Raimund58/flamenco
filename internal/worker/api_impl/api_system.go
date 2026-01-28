package api_impl

import (
	"net/http"
	"runtime"

	"github.com/labstack/echo/v4"
	"github.com/rs/zerolog/log"
	"projects.blender.org/studio/flamenco/internal/appinfo"
	"projects.blender.org/studio/flamenco/pkg/api_worker"
	"projects.blender.org/studio/flamenco/pkg/sysinfo"
)

// GetWorkerMetadata returns metadata about the Worker.
// (GET /api/v3/metadata)
func (api *WorkerAPI) GetWorkerMetadata(e echo.Context) error {
	// Get the configuration.
	cfg, err := api.configGetter.WorkerConfig()
	if err != nil {
		log.Error().Err(err).Msg("unable to get configuration")
		return sendAPIError(e, http.StatusInternalServerError, "error getting config: %v", err)
	}
	cfgPaths := api.configGetter.ConfigPaths()

	// Get the worker name.
	workerName, err := cfg.WorkerNameEffective()
	if err != nil {
		log.Error().Err(err).Msg("unable to determine worker name")
		return sendAPIError(e, http.StatusInternalServerError,
			"unable to determine worker name: %v", err)
	}

	// Get the OS detail. If this fails, it's not a huge problem.
	osDetail, err := sysinfo.Description()
	if err != nil {
		log.Warn().AnErr("cause", err).Msg("unable to determine description of this OS")
		osDetail = err.Error()
	}

	meta := api_worker.WorkerMetadata{
		// Version.
		Version:      appinfo.ExtendedVersion(),
		ReleaseCycle: api_worker.WorkerMetadataReleaseCycle(appinfo.ReleaseCycle),

		// Configuration.
		Name:            workerName,
		ConfigPath:      cfgPaths.Main,
		CredentialsPath: cfgPaths.Credentials,
		CanRestart:      cfg.RestartExitCode != 0,

		// Architecture.
		CpuArchitecture: runtime.GOARCH,
		Os:              runtime.GOOS,
		OsDetail:        osDetail,
	}

	if meta.CanRestart {
		meta.RestartExitCode = &cfg.RestartExitCode
	}
	if cfg.ManagerURL != "" {
		meta.ManagerUrl = &cfg.ManagerURL
	}

	return e.JSON(http.StatusOK, meta)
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
