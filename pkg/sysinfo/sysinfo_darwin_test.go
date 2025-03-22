package sysinfo

// SPDX-License-Identifier: GPL-3.0-or-later

import (
	"os"
	"testing"
)

func TestGetSystemInfo_ValidPlist(t *testing.T) {
	plistContent := `<?xml version="1.0" encoding="UTF-8"?>
		<plist version="1.0">
			<dict>
				<key>ProductName</key>
				<string>macOS</string>
				<key>ProductVersion</key>
				<string>15.3.1</string>
				<key>ProductBuildVersion</key>
				<string>24D70</string>
			</dict>
		</plist>`

	tempFile, cleanup := createTempPlist(t, plistContent)
	defer cleanup()

	expected := "macOS 15.3.1 (Build 24D70)"
	result, err := getSystemInfo(tempFile)
	if err != nil {
		t.Fatalf("Expected no error, but got: %v", err)
	}
	if result != expected {
		t.Errorf("Expected '%s', but got '%s'", expected, result)
	}
}
func TestGetSystemInfo_NoProductName(t *testing.T) {
	plistContent := `<?xml version="1.0" encoding="UTF-8"?>
		<plist version="1.0">
			<dict>
				<key>ProductVersion</key>
				<string>15.3.1</string>
				<key>ProductBuildVersion</key>
				<string>24D70</string>
			</dict>
		</plist>`

	tempFile, cleanup := createTempPlist(t, plistContent)
	defer cleanup()

	expected := "macOS 15.3.1 (Build 24D70)"
	result, err := getSystemInfo(tempFile)
	if err != nil {
		t.Fatalf("Expected no error, but got: %v", err)
	}
	if result != expected {
		t.Errorf("Expected '%s', but got '%s'", expected, result)
	}
}

func TestGetSystemInfo_OnlyProductName(t *testing.T) {
	plistContent := `<?xml version="1.0" encoding="UTF-8"?>
		<plist version="1.0">
			<dict>
				<key>ProductName</key>
				<string>macOS Custom</string>
			</dict>
		</plist>`

	tempFile, cleanup := createTempPlist(t, plistContent)
	defer cleanup()

	expected := "macOS Custom"
	result, err := getSystemInfo(tempFile)
	if err != nil {
		t.Fatalf("Expected no error, but got: %v", err)
	}
	if result != expected {
		t.Errorf("Expected '%s', but got '%s'", expected, result)
	}
}

func TestGetSystemInfo_EmptyDict(t *testing.T) {
	plistContent := `<?xml version="1.0" encoding="UTF-8"?>
		<plist version="1.0">
			<dict>
			</dict>
		</plist>`

	tempFile, cleanup := createTempPlist(t, plistContent)
	defer cleanup()

	expected := "macOS"
	result, err := getSystemInfo(tempFile)
	if err != nil {
		t.Fatalf("Expected no error, but got: %v", err)
	}
	if result != expected {
		t.Errorf("Expected '%s', but got '%s'", expected, result)
	}
}

func TestGetSystemInfo_InvalidXML(t *testing.T) {
	plistContent := `INVALID_XML_DATA`

	tempFile, cleanup := createTempPlist(t, plistContent)
	defer cleanup()

	_, err := getSystemInfo(tempFile)
	if err == nil {
		t.Fatal("Expected an error but got none")
	}
}

func TestGetSystemInfo_FileNotFound(t *testing.T) {
	_, err := getSystemInfo("/path/to/nonexistent.plist")
	if err == nil {
		t.Fatal("Expected an error but got none")
	}
}

func TestGetSystemInfo_VariousInfoCombinations(t *testing.T) {
	tests := []struct {
		name           string
		plistContent   string
		expectedOutput string
	}{
		{
			name: "Only Product Name",
			plistContent: `<?xml version="1.0" encoding="UTF-8"?>
				<plist version="1.0">
					<dict>
						<key>ProductName</key>
						<string>macOS Test</string>
					</dict>
				</plist>`,
			expectedOutput: "macOS Test",
		},
		{
			name: "Product Name and Version",
			plistContent: `<?xml version="1.0" encoding="UTF-8"?>
				<plist version="1.0">
					<dict>
						<key>ProductName</key>
						<string>macOS Test</string>
						<key>ProductVersion</key>
						<string>15.3</string>
					</dict>
				</plist>`,
			expectedOutput: "macOS Test 15.3",
		},
		{
			name: "Product Name and Build",
			plistContent: `<?xml version="1.0" encoding="UTF-8"?>
				<plist version="1.0">
					<dict>
						<key>ProductName</key>
						<string>macOS Test</string>
						<key>ProductBuildVersion</key>
						<string>ABC123</string>
					</dict>
				</plist>`,
			expectedOutput: "macOS Test (Build ABC123)",
		},
		{
			name: "Default Product Name",
			plistContent: `<?xml version="1.0" encoding="UTF-8"?>
				<plist version="1.0">
					<dict>
						<key>ProductVersion</key>
						<string>15.3</string>
						<key>ProductBuildVersion</key>
						<string>ABC123</string>
					</dict>
				</plist>`,
			expectedOutput: "macOS 15.3 (Build ABC123)",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tempFile, cleanup := createTempPlist(t, tc.plistContent)
			defer cleanup()

			result, err := getSystemInfo(tempFile)
			if err != nil {
				t.Fatalf("Expected no error, but got: %v", err)
			}
			if result != tc.expectedOutput {
				t.Errorf("Expected '%s', but got '%s'", tc.expectedOutput, result)
			}
		})
	}
}

func createTempPlist(t *testing.T, content string) (string, func()) {
	tempFile, err := os.CreateTemp("", "test_plist_*.plist")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	if _, err := tempFile.WriteString(content); err != nil {
		t.Fatalf("Failed to write temp file: %v", err)
	}
	if err := tempFile.Close(); err != nil {
		t.Fatalf("Failed to close temp file: %v", err)
	}
	cleanup := func() {
		os.Remove(tempFile.Name())
	}

	return tempFile.Name(), cleanup
}
