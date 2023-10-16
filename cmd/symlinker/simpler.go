package main

import (
	"encoding/binary"
	"fmt"
	"syscall"
	"time"
	"unsafe"

	"github.com/mattn/go-colorable"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"golang.org/x/sys/windows"
)

func main() {
	output := zerolog.ConsoleWriter{Out: colorable.NewColorableStdout(), TimeFormat: time.RFC3339}
	log.Logger = log.Output(output)

	has, err := hasCreateSymbolicLinkPrivilege()
	if err != nil {
		log.Fatal().Err(err).Msg("unable to find your system privileges")
	}
	log.Info().Bool("has", has).Msg("found your system privileges")
}

func hasCreateSymbolicLinkPrivilege() (bool, error) {
	// This doesn't fail, and just returns -1. The Microsoft docs still recommend
	// calling this function, though, instead of just hard-coding the -1 value.
	hProcess := windows.CurrentProcess()

	// Open a process token, necessary for the subsequent calls.
	var processToken windows.Token
	err := windows.OpenProcessToken(hProcess, windows.TOKEN_READ, &processToken)
	if err != nil {
		return false, fmt.Errorf("calling OpenProcessToken: %w", err)
	}
	defer func() {
		_ = processToken.Close()
	}()

	name, err := syscall.UTF16PtrFromString("SeCreateSymbolicLinkPrivilege")
	if err != nil {
		// This will not happen, as the string constant above can simply be
		// converted. The only way in which it can fail if it has a 0-byte somewhere
		// in the string.
		panic(err)
	}

	var seCreateSymbolicLinkPrivilege windows.LUID

	// Look up the LUID for the privilege.
	err = windows.LookupPrivilegeValue(nil, name, &seCreateSymbolicLinkPrivilege)
	if err != nil {
		return false, fmt.Errorf("calling LookupPrivilegeValue: %w", err)
	}

	// Get the size of the buffer needed for the actual data.
	var TokenPrivileges uint32 = 3
	var bufferSize uint32
	err = windows.GetTokenInformation(processToken, TokenPrivileges, nil, 0, &bufferSize)
	if errno, ok := err.(syscall.Errno); !ok || errno != 122 {
		return false, fmt.Errorf("unexpected error from first GetTokenInformation call: %w", err)
	}

	buffer := make([]byte, bufferSize)
	err = windows.GetTokenInformation(processToken, TokenPrivileges, &buffer[0], bufferSize, &bufferSize)
	if err != nil {
		return false, fmt.Errorf("unexpected error from second GetTokenInformation call: %w", err)
	}

	foundPrivilege := false
	privCount := int(binary.LittleEndian.Uint32(buffer))
	offset := int(unsafe.Sizeof(uint32(0)))
	structSize := int(unsafe.Sizeof(windows.LUIDAndAttributes{}))

	for i := 0; i < privCount; i++ {
		structPtr := &buffer[offset+structSize*i]
		luidAndAttr := *(*windows.LUIDAndAttributes)(unsafe.Pointer(structPtr))
		if luidAndAttr.Luid == seCreateSymbolicLinkPrivilege {
			foundPrivilege = true
			log.Debug().Msg("found seCreateSymbolicLinkPrivilege!")
		}
	}

	return foundPrivilege, nil
}
