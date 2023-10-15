package main

import (
	"flag"
	"os"
	"runtime"
	"syscall"
	"time"

	"github.com/mattn/go-colorable"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"projects.blender.org/studio/flamenco/internal/appinfo"
	"projects.blender.org/studio/flamenco/pkg/sysinfo"
)

var cliArgs struct {
	quiet, debug, trace bool

	workerID string
	secret   string
}

func main() {
	parseCliArgs()

	output := zerolog.ConsoleWriter{Out: colorable.NewColorableStdout(), TimeFormat: time.RFC3339}
	log.Logger = log.Output(output)

	osDetail, err := sysinfo.Description()
	if err != nil {
		osDetail = err.Error()
	}

	log.Info().
		Str("os", runtime.GOOS).
		Str("osDetail", osDetail).
		Str("arch", runtime.GOARCH).
		Int("pid", os.Getpid()).
		Msgf("starting %v Symlinker", appinfo.ApplicationName)
	configLogLevel()

	if err := checkPolicies(); err != nil {
		log.Fatal().Err(err).Msg("error checking policies")
	}

	_ = os.Remove("symlinked.md")
	if err := os.Symlink("CHANGELOG.md", "symlinked.md"); err != nil {
		log.Fatal().Err(err).Msg("error making symlink")
	}
	log.Info().Msg("symlink OK")
}

func parseCliArgs() {
	flag.BoolVar(&cliArgs.quiet, "quiet", false, "Only log warning-level and worse.")
	flag.BoolVar(&cliArgs.debug, "debug", false, "Enable debug-level logging.")
	flag.BoolVar(&cliArgs.trace, "trace", false, "Enable trace-level logging.")

	flag.Parse()
}

func configLogLevel() {
	var logLevel zerolog.Level
	switch {
	case cliArgs.trace:
		logLevel = zerolog.TraceLevel
	case cliArgs.debug:
		logLevel = zerolog.DebugLevel
	case cliArgs.quiet:
		logLevel = zerolog.WarnLevel
	default:
		logLevel = zerolog.InfoLevel
	}
	zerolog.SetGlobalLevel(logLevel)
}

func openDLL(libname string) (syscall.Handle, func()) {
	dllhandle, err := syscall.LoadLibrary(libname)
	if err != nil {
		log.Fatal().Err(err).Str("dll", libname).Msg("loading dll")
	}

	close := func() { _ = syscall.FreeLibrary(dllhandle) }

	return dllhandle, close
}

func findFunc(dll syscall.Handle, funcname string) uintptr {
	funcPtr, err := syscall.GetProcAddress(dll, funcname)
	if err != nil {
		log.Fatal().Err(err).Str("funcname", funcname).Msg("error finding function")
	}

	return funcPtr
}

func checkPolicies() error {
	// libUserenv, close := openDLL("userenv.dll")
	// defer close()
	libAdvapi32, close := openDLL("Advapi32.dll")
	defer close()

	lsaOpenPolicy := findFunc(libAdvapi32, "LsaOpenPolicy")

	result1, result2, errno := syscall.SyscallN(
		lsaOpenPolicy,
		uintptr(0), // [in]      PLSA_UNICODE_STRING    SystemName,
		uintptr(0), // [in]      PLSA_OBJECT_ATTRIBUTES ObjectAttributes,
		uintptr(0), // [in]      ACCESS_MASK            DesiredAccess,
		uintptr(0), // [in, out] PLSA_HANDLE            PolicyHandle
	)

	log.Info().
		Int("result1", int(result1)).
		Int("result2", int(result2)).
		Int("errno", int(errno)).
		Msg("function call result")
	return nil
}
