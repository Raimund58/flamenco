package worker

// SPDX-License-Identifier: GPL-3.0-or-later

import (
	"log/slog"
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
	"github.com/rs/zerolog/log"
	slogzerolog "github.com/samber/slog-zerolog/v2"
	"github.com/spf13/viper"

	"projects.blender.org/studio/flamenco/internal/appinfo"
)

type WorkerConfigViper struct {
	vConfig      *viper.Viper
	vCredentials *viper.Viper
}

func init() {
	// Overwrite Viper's default set of supported extensions. Flamenco should only
	// try to load documented files, and not suddenly ignore
	// `flamenco-worker.yaml` just because there is a `flamenco-worker.json` file
	// in the same directory.
	//
	// See https://github.com/spf13/viper/issues/844#issuecomment-2545767670
	// for more info.
	viper.SupportedExts = []string{"yaml"}
}

func ConfigViper() (WorkerConfigViper, error) {
	// Load .env file into environment variables, so that Viper can pick them up.
	if err := godotenv.Load(".env"); err != nil && !os.IsNotExist(err) {
		log.Error().AnErr("cause", err).Msg("could not load .env file")
	}

	// Get the 'home' directory of Flamenco for the config file locations.
	// This function does require a filename, and will create a suitable directory
	// to store that file. It doesn't create the file itself.
	probePath, err := appinfo.InFlamencoDataHome("probe.txt")
	if err != nil {
		return WorkerConfigViper{}, err
	}
	configHomeDir := filepath.Dir(probePath)

	configFallbackDir, err := os.Getwd()
	if err != nil {
		return WorkerConfigViper{}, err
	}

	log.Info().
		Str("directory", configHomeDir).
		Str("fallback_dir", configFallbackDir).
		Msg("config: loading")

	// Hook up Viper to Zerolog. Since Viper uses log/slog only, we have to use an adapter.
	logOptions := slogzerolog.Option{
		// Level: slog.LevelDebug,
		Level:  slog.LevelWarn, // Viper is IMO too noisy at INFO level.
		Logger: &log.Logger,
	}
	slogger := slog.New(logOptions.NewZerologHandler())

	// Set up the configuration file handling.
	vConfig := viper.NewWithOptions(viper.WithLogger(slogger))
	vConfig.SetConfigName("flamenco-worker")
	// Do NOT set a "config type" here, because then Viper will find the
	// 'flamenco-worker' executable and parse it as that type. Without a "config
	// type", Viper will avoid extensionless files.
	vConfig.AddConfigPath(configHomeDir)
	// The main config file is also read from cwd if it exists:
	vConfig.AddConfigPath(".")

	// Set default configuration.
	vConfig.SetDefault("worker_name", "")
	vConfig.SetDefault("manager_url", "")
	vConfig.SetDefault("task_types", []string{"blender", "ffmpeg", "file-management", "misc"})

	// Read the configuration, and write the default values when there is no config file yet.
	if err := vConfig.ReadInConfig(); err != nil {
		switch err.(type) {
		case viper.ConfigFileNotFoundError:
			log.Info().Msg("config: file does not exist, creating it with current defaults")
			vConfig.SetConfigType("yaml")
			if err := vConfig.SafeWriteConfig(); err != nil {
				log.Error().AnErr("cause", err).Msg("config: could not write default configuration file")
			}
			vConfig.SetConfigType("") // See https://github.com/spf13/viper/issues/844#issuecomment-2545767670
		default:
			log.Warn().AnErr("cause", err).Msg("config: could not read configuration file, using defaults")
		}
	}

	// Set up the credentials file handling.
	vCredentials := viper.NewWithOptions(viper.WithLogger(slogger))
	vCredentials.SetConfigName("flamenco-worker-credentials")
	vCredentials.AddConfigPath(configHomeDir)
	// The credentials file is never read from cwd.

	if err := vConfig.ReadInConfig(); err != nil {
		switch err.(type) {
		case viper.ConfigFileNotFoundError:
			log.Info().Msg("config: did not find credentials, will establish those when connecting to the Manager")
		default:
			log.Warn().AnErr("cause", err).
				Msg("config: could not read credentials file, will try to re-register when connecting to the Manager")
		}
	}

	// Return the Vipers to the caller.
	return WorkerConfigViper{
		vConfig:      vConfig,
		vCredentials: vCredentials,
	}, nil
}
