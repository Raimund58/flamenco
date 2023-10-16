package main

import (
	"flag"
	"fmt"
	"syscall"
	"time"
	"unsafe"

	"github.com/mattn/go-colorable"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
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
	configLogLevel()

	if err := checkPolicies(); err != nil {
		log.Fatal().Err(err).Msg("error checking policies")
	}

	// _ = os.Remove("symlinked.md")
	// if err := os.Symlink("CHANGELOG.md", "symlinked.md"); err != nil {
	// 	log.Fatal().Err(err).Msg("error making symlink")
	// }
	// log.Info().Msg("symlink OK")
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

type LSA_OBJECT_ATTRIBUTES struct {
	Length                   uint64  // ULONG
	RootDirectory            uintptr // HANDLE
	ObjectName               uintptr // PLSA_UNICODE_STRING
	Attributes               uint64  // ULONG
	SecurityDescriptor       uintptr // PVOID
	SecurityQualityOfService uintptr // PVOID
}

type LUID struct {
	LowPart  uint32 // DWORD
	HighPart int64  // LONG
}

const (
	POLICY_VIEW_LOCAL_INFORMATION   = 0x00000001
	POLICY_VIEW_AUDIT_INFORMATION   = 0x00000002
	POLICY_GET_PRIVATE_INFORMATION  = 0x00000004
	POLICY_TRUST_ADMIN              = 0x00000008
	POLICY_CREATE_ACCOUNT           = 0x00000010
	POLICY_CREATE_SECRET            = 0x00000020
	POLICY_CREATE_PRIVILEGE         = 0x00000040
	POLICY_SET_DEFAULT_QUOTA_LIMITS = 0x00000080
	POLICY_SET_AUDIT_REQUIREMENTS   = 0x00000100
	POLICY_AUDIT_LOG_ADMIN          = 0x00000200
	POLICY_SERVER_ADMIN             = 0x00000400
	POLICY_LOOKUP_NAMES             = 0x00000800
	POLICY_NOTIFICATION             = 0x00001000
)

const (
	READ_CONTROL             = 0x00020000
	STANDARD_RIGHTS_REQUIRED = 0x000F0000
	STANDARD_RIGHTS_READ     = READ_CONTROL
	STANDARD_RIGHTS_WRITE    = READ_CONTROL
	STANDARD_RIGHTS_EXECUTE  = READ_CONTROL
	STANDARD_RIGHTS_ALL      = 0x001F0000
	SPECIFIC_RIGHTS_ALL      = 0x0000FFFF
)

const POLICY_ALL_ACCESS = (STANDARD_RIGHTS_REQUIRED |
	POLICY_VIEW_LOCAL_INFORMATION |
	POLICY_VIEW_AUDIT_INFORMATION |
	POLICY_GET_PRIVATE_INFORMATION |
	POLICY_TRUST_ADMIN |
	POLICY_CREATE_ACCOUNT |
	POLICY_CREATE_SECRET |
	POLICY_CREATE_PRIVILEGE |
	POLICY_SET_DEFAULT_QUOTA_LIMITS |
	POLICY_SET_AUDIT_REQUIREMENTS |
	POLICY_AUDIT_LOG_ADMIN |
	POLICY_SERVER_ADMIN |
	POLICY_LOOKUP_NAMES)

const POLICY_READ = (STANDARD_RIGHTS_READ |
	POLICY_VIEW_AUDIT_INFORMATION |
	POLICY_GET_PRIVATE_INFORMATION)

const POLICY_WRITE = (STANDARD_RIGHTS_WRITE |
	POLICY_TRUST_ADMIN |
	POLICY_CREATE_ACCOUNT |
	POLICY_CREATE_SECRET |
	POLICY_CREATE_PRIVILEGE |
	POLICY_SET_DEFAULT_QUOTA_LIMITS |
	POLICY_SET_AUDIT_REQUIREMENTS |
	POLICY_AUDIT_LOG_ADMIN |
	POLICY_SERVER_ADMIN)

const POLICY_EXECUTE = (STANDARD_RIGHTS_EXECUTE |
	POLICY_VIEW_LOCAL_INFORMATION |
	POLICY_LOOKUP_NAMES)

// winnt.h
const (
	TOKEN_ASSIGN_PRIMARY    = 0x0001
	TOKEN_DUPLICATE         = 0x0002
	TOKEN_IMPERSONATE       = 0x0004
	TOKEN_QUERY             = 0x0008
	TOKEN_QUERY_SOURCE      = 0x0010
	TOKEN_ADJUST_PRIVILEGES = 0x0020
	TOKEN_ADJUST_GROUPS     = 0x0040
	TOKEN_ADJUST_DEFAULT    = 0x0080
	TOKEN_ADJUST_SESSIONID  = 0x0100

	TOKEN_READ = STANDARD_RIGHTS_READ | TOKEN_QUERY

	TOKEN_ALL_ACCESS_P = STANDARD_RIGHTS_REQUIRED |
		TOKEN_ASSIGN_PRIMARY |
		TOKEN_DUPLICATE |
		TOKEN_IMPERSONATE |
		TOKEN_QUERY |
		TOKEN_QUERY_SOURCE |
		TOKEN_ADJUST_PRIVILEGES |
		TOKEN_ADJUST_GROUPS |
		TOKEN_ADJUST_DEFAULT

	SE_CREATE_SYMBOLIC_LINK_NAME = "SeCreateSymbolicLinkPrivilege"

	TokenPrivileges = 1
)

const ERROR_INSUFFICIENT_BUFFER = 122

func checkPolicies() error {
	var result1, result2 uintptr
	var errno syscall.Errno

	// libUserenv, close := openDLL("userenv.dll")
	// defer close()
	libAdvapi32, closeLibAdvapi32 := openDLL("Advapi32.dll")
	defer closeLibAdvapi32()
	libKernel32, closelibKernel32 := openDLL("Kernel32.dll")
	defer closelibKernel32()

	// Source: https://github.com/dra27/opam-experiments/blob/master/symlinks/symlink.c
	GetCurrentProcess := findFunc(libKernel32, "GetCurrentProcess")
	OpenProcessToken := findFunc(libKernel32, "OpenProcessToken")
	LookupPrivilegeValue := findFunc(libAdvapi32, "LookupPrivilegeValueW")
	GetTokenInformation := findFunc(libAdvapi32, "GetTokenInformation")

	hProcess, _, errno := syscall.SyscallN(GetCurrentProcess)
	log.Info().
		Uint64("currentProcessHandle", uint64(hProcess)).
		Uint64("errno", uint64(errno)).
		Msg("GetCurrentProcess()")

	var processToken uintptr
	result1, result2, errno = syscall.SyscallN(
		OpenProcessToken,
		hProcess,
		uintptr(TOKEN_READ),
		uintptr(unsafe.Pointer(&processToken)),
	)
	log.Info().
		Uint64("result1", uint64(result1)).
		Uint64("result2", uint64(result2)).
		Uint64("errno", uint64(errno)).
		Str("processToken", fmt.Sprintf("0x%04x", processToken)).
		Msg("OpenProcessToken()")

	// ----- LookupPrivilegeValue
	name, err := syscall.UTF16PtrFromString(SE_CREATE_SYMBOLIC_LINK_NAME)
	if err != nil {
		log.Fatal().Err(err).Msg("SE_CREATE_SYMBOLIC_LINK_NAME")
	}
	var seCreateSymbolicLinkPrivilege LUID
	result1, result2, errno = syscall.SyscallN(
		LookupPrivilegeValue,
		0,
		uintptr(unsafe.Pointer(name)),
		uintptr(unsafe.Pointer(&seCreateSymbolicLinkPrivilege)),
	)
	log.Info().
		Uint64("result1", uint64(result1)).
		Uint64("result2", uint64(result2)).
		Uint64("errno", uint64(errno)).
		Interface("seCreateSymbolicLinkPrivilege", seCreateSymbolicLinkPrivilege).
		Msg("LookupPrivilegeValue()")

	// ----- GetTokenInformation (getting length)
	var bufferSize uint32
	result1, result2, errno = syscall.SyscallN(
		GetTokenInformation,
		processToken,
		TokenPrivileges,
		0,
		0,
		uintptr(unsafe.Pointer(&bufferSize)),
	)
	if errno != ERROR_INSUFFICIENT_BUFFER {
		log.Fatal().
			Uint64("result1", uint64(result1)).
			Uint64("result2", uint64(result2)).
			Uint64("errno", uint64(errno)).
			Uint64("errnoExpected", ERROR_INSUFFICIENT_BUFFER).
			Uint64("bufferSize", uint64(bufferSize)).
			Msg("GetTokenInformation()")
	}
	log.Info().
		Uint64("result1", uint64(result1)).
		Uint64("result2", uint64(result2)).
		Uint64("errno", uint64(errno)).
		Uint64("bufferSize", uint64(bufferSize)).
		Msg("GetTokenInformation()")

	// type LUID_AND_ATTRIBUTES struct {
	// 	Luid       LUID
	// 	Attributes uint32 // DWORD
	// }

	// type TOKEN_PRIVILEGES struct {
	// 	PrivilegeCount uint32              // DWORD
	// 	Privileges     LUID_AND_ATTRIBUTES // []LUID_AND_ATTRIBUTES
	// }
	// log.Info().
	// 	64Uint("size", uint64(unsafe.Sizeof(TOKEN_PRIVILEGES{}))).
	// 	Msg("size of TOKEN_PRIVILEGES struct")

	// buffer := make([]byte, bufferSize)
	// result1, result2, errno = syscall.SyscallN(
	// 	GetTokenInformation,
	// 	processToken,
	// 	TokenPrivileges,
	// 	uintptr(unsafe.Pointer(&buffer[0])),
	// 	uintptr(bufferSize),
	// 	uintptr(unsafe.Pointer(&bufferSize)),
	// )
	// var privCount *uint32 = (*uint32)(unsafe.Pointer(&buffer[0]))
	// log.Info().
	// 	64Uint("result1", uint64(result1)).
	// 	64Uint("result2", uint64(result2)).
	// 	64Uint("errno", uint64(errno)).
	// 	64Uint("bufferSize", uint64(bufferSize)).
	// 	Uint32("privCount", *privCount).
	// 	Msg("GetTokenInformation()")
	// log.Info().Hex("buffer", buffer).Msg("the bytes")

	// tokenPrivs := (*TOKEN_PRIVILEGES)(unsafe.Pointer(&buffer[0]))
	// log.Info().Interface("tokenPrivs", *tokenPrivs).Msg("tokenPrivs")

	// for index, priv := range luidsAndAttrs[:bufferSize] {
	// 	log.Info().
	// 	64	Uint("index", uindex64).
	// 		Interface("luid", priv.Luid).
	// 		Uint32("attr", priv.Attributes).
	// 		Msg("privilege")
	// }

	// -------------------------

	// lsaOpenPolicy := findFunc(libAdvapi32, "LsaOpenPolicy")
	// lsaEnumerateAccountRights := findFunc(libAdvapi32, "LsaEnumerateAccountRights")
	// convertStringSidToSid := findFunc(libAdvapi32, "ConvertStringSidToSidA")
	// localFree := findFunc(libKernel32, "LocalFree")

	// objectAttrs := LSA_OBJECT_ATTRIBUTES{
	// 	Length:                   0,
	// 	RootDirectory:            0,
	// 	ObjectName:               0,
	// 	Attributes:               0,
	// 	SecurityDescriptor:       0,
	// 	SecurityQualityOfService: 0,
	// }
	// var policyHandle uintptr

	// result1, result2, errno = syscall.SyscallN(
	// 	lsaOpenPolicy,
	// 	uintptr(0),                             // [in]      PLSA_UNICODE_STRING    SystemName,
	// 	uintptr(unsafe.Pointer(&objectAttrs)),  // [in]      PLSA_OBJECT_ATTRIBUTES ObjectAttributes,
	// 	uintptr(POLICY_LOOKUP_NAMES),           // [in]      ACCESS_MASK            DesiredAccess,
	// 	uintptr(unsafe.Pointer(&policyHandle)), // [in, out] PLSA_HANDLE            PolicyHandle
	// )
	// log.Info().
	// 	64Uint("result1", uint64(result1)).
	// 	64Uint("result2", uint64(result2)).
	// 	64Uint("errno", uint64(errno)).
	// 	64Uint("policyHandle", uint64(policyHandle)).
	// 	Msg("lsaOpenPolicy()")

	// var userRights = make([]uint16, 1024)
	// var countOfRights uint64 = 3

	// // Obtained via `wmic useraccount get name,sid`
	// // should use https://learn.microsoft.com/en-us/windows/win32/api/winbase/nf-winbase-lookupaccountsida
	// userSIDStr := []byte("S-1-5-21-364890955-314971377-4020519642-1001")
	// var ptrSID uintptr
	// result1, result2, errno = syscall.SyscallN(
	// 	convertStringSidToSid,
	// 	uintptr(unsafe.Pointer(&userSIDStr[0])), //   [in]  LPCSTR StringSid,
	// 	uintptr(unsafe.Pointer(&ptrSID)),        //   [out] PSID   *Sid
	// )
	// log.Info().
	// 	64Uint("result1", uint64(result1)).
	// 	64Uint("result2", uint64(result2)).
	// 	64Uint("errno", uint64(errno)).
	// 	64Uint("ptrSID", uint64(ptrSID)).
	// 	Msg("convertStringSidToSid()")

	// result1, result2, errno = syscall.SyscallN(
	// 	lsaEnumerateAccountRights,
	// 	uintptr(policyHandle),                   // [in]  LSA_HANDLE          PolicyHandle,
	// 	ptrSID,                                  // [in]  PSID                AccountSid,
	// 	uintptr(unsafe.Pointer(&userRights[0])), // [out] PLSA_UNICODE_STRING *UserRights,
	// 	uintptr(unsafe.Pointer(&countOfRights)), // [out] PULONG              CountOfRights
	// )
	// log.Info().
	// 	64Uint("result1", uint64(result1)).
	// 	64Uint("result2", uint64(result2)).
	// 	64Uint("errno", uint64(errno)).
	// 	64Uint("countOfRights", uint64(countOfRights)).
	// 	Msg("lsaEnumerateAccountRights()")

	// _, _, _ = syscall.SyscallN(localFree, ptrSID)

	return nil
}
