package api_impl

import (
	"net/http"
	"runtime"
	"slices"

	"github.com/labstack/echo/v4"
	"github.com/rs/zerolog/log"
	"projects.blender.org/studio/flamenco/internal/appinfo"
	"projects.blender.org/studio/flamenco/internal/worker"
	"projects.blender.org/studio/flamenco/pkg/api_worker"
	"projects.blender.org/studio/flamenco/pkg/sysinfo"
)

// GetWorkerMetadata returns metadata about the Worker.
// (GET /api/v3/metadata)
func (api *WorkerAPI) GetWorkerMetadata(e echo.Context) error {
	// Get the configuration.
	cfg, ok, err := api.getConfig(e)
	if !ok {
		return err
	}
	cfgPaths := api.configWrangler.ConfigPaths()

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
	cfg, ok, err := api.getConfig(e)
	if !ok {
		return err
	}
	return e.JSON(http.StatusOK, api_worker.TaskTypes{
		TaskTypes: cfg.TaskTypes,
	})
}

// UpdateTaskTypes writes a new set of supported task types to the config file.
// (PUT /api/v3/task-types)
func (api *WorkerAPI) UpdateTaskTypes(e echo.Context) error {
	var taskTypes api_worker.TaskTypes
	if err := e.Bind(&taskTypes); err != nil {
		return sendAPIError(e, http.StatusBadRequest, err.Error())
	}
	if len(taskTypes.TaskTypes) == 0 {
		return sendAPIError(e, http.StatusBadRequest, "Worker must at least support one task type")
	}

	// See if anything actually changed.
	cfg, ok, err := api.getConfig(e)
	if !ok {
		return err
	}
	if slices.Equal(cfg.TaskTypes, taskTypes.TaskTypes) {
		log.Info().
			Strs("taskTypes", cfg.TaskTypes).
			Msg("API: not updating supported task types, submitted task types are identical to current configuration")
		return e.NoContent(http.StatusNoContent)
	}

	log.Info().
		Strs("oldTaskTypes", cfg.TaskTypes).
		Strs("newTaskTypes", taskTypes.TaskTypes).
		Msg("API: updating supported task types")

	// Perform the changes.
	api.configWrangler.SetTaskTypes(taskTypes.TaskTypes)
	if err := api.configWrangler.SaveConfig(); err != nil {
		return sendAPIError(e, http.StatusInternalServerError,
			"error saving config file: %v", err)
	}

	return e.NoContent(http.StatusNoContent)
}

// getConfig gets the worker config.
// On error, it sends an error response to the echo context.
// Returns a tuple (config, ok, error sending an error response).
func (api *WorkerAPI) getConfig(e echo.Context) (worker.WorkerConfig, bool, error) {
	cfg, err := api.configWrangler.WorkerConfig()
	if err != nil {
		log.Error().Err(err).Msg("unable to get configuration")
		sendErr := sendAPIError(e, http.StatusInternalServerError, "error getting config: %v", err)
		return worker.WorkerConfig{}, false, sendErr
	}
	return cfg, true, nil
}
