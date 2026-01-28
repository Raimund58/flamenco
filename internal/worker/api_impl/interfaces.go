package api_impl

import "projects.blender.org/studio/flamenco/internal/worker"

type WorkerConfigWrangler interface {
	WorkerConfig() (worker.WorkerConfig, error)
	ConfigPaths() worker.WorkerConfigPaths

	SaveConfig() error
	SetTaskTypes([]string)
}
