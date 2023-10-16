#!/usr/bin/env python
import ctypes
from ctypes import wintypes, windll

libKernel32 = ctypes.WinDLL("kernel32", use_last_error=True)
libAdvapi32 = ctypes.WinDLL("advapi32", use_last_error=True)

GetCurrentProcess = windll.kernel32.GetCurrentProcess
OpenProcessToken = windll.kernel32.OpenProcessToken
LookupPrivilegeValue = windll.advapi32.LookupPrivilegeValueW
GetTokenInformation = windll.advapi32.GetTokenInformation

hProcess = GetCurrentProcess()
print(f"hProcess = {hProcess}")

STANDARD_RIGHTS_READ = 0x00020000
TOKEN_QUERY = 0x0008
TOKEN_READ = STANDARD_RIGHTS_READ | TOKEN_QUERY
processToken = wintypes.HANDLE(0)
OpenProcessToken.argtypes = [wintypes.HANDLE, wintypes.DWORD, wintypes.PHANDLE]
OpenProcessToken.restype = bool
result1 = OpenProcessToken(hProcess, TOKEN_READ, ctypes.byref(processToken))
print(f"OpenProcessToken() -> {result1}")
print(f"  processToken = {processToken}")
if not result1:
    print(f"  err = {windll.kernel32.GetLastError()}")
    raise ctypes.WinError()


GetTokenInformation.argtypes = [
    wintypes.HANDLE,
    ctypes.c_int,
    wintypes.LPVOID,
    wintypes.DWORD,
    wintypes.PDWORD,
]
GetTokenInformation.restype = bool
TokenPrivileges = 3
bufferSize = wintypes.DWORD(0)
result1 = GetTokenInformation(
    processToken, TokenPrivileges, 0, 0, ctypes.byref(bufferSize)
)
print(f"GetTokenInformation() -> {result1}")
print(f"  bufferSize = {bufferSize}")
if not result1:
    print(f"  err = {windll.kernel32.GetLastError()}")
    raise ctypes.WinError()
