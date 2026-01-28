package api_impl

import "projects.blender.org/studio/flamenco/internal/worker"

type WorkerConfigGetter interface {
	WorkerConfig() (worker.WorkerConfig, error)
	ConfigPaths() worker.WorkerConfigPaths
}
