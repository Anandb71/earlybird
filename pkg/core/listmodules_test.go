/*
 * Copyright 2021 American Express
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 * http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express
 * or implied. See the License for the specific language governing
 * permissions and limitations under the License.
 */

package core

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	cfgreader "github.com/americanexpress/earlybird/v4/pkg/config"
)

func TestDisplayModulesConsole(t *testing.T) {
	eb := &EarlybirdCfg{}
	eb.Config.ModuleDescriptions = make(map[string]string)
	eb.Config.ModuleDescriptions["test-module"] = "Test module description"
	eb.Config.AvailableModules = []string{"test-module"}
	eb.Config.RuleModulesFilenameMap = make(map[string]string)
	eb.Config.RuleModulesFilenameMap["test-module"] = "test-module.yaml"

	modules := []cfgreader.ModuleInfo{
		{
			Name:        "test-module",
			Description: "Test module description",
			Filename:    "test-module.yaml",
		},
	}

	// Capture stdout
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	eb.displayModulesConsole(modules)

	w.Close()
	os.Stdout = oldStdout

	var buf bytes.Buffer
	buf.ReadFrom(r)
	output := buf.String()

	if !strings.Contains(output, "test-module") {
		t.Errorf("Expected output to contain module name 'test-module', got: %s", output)
	}

	if !strings.Contains(output, "Test module description") {
		t.Errorf("Expected output to contain description, got: %s", output)
	}
}

func TestDisplayModulesJSON(t *testing.T) {
	eb := &EarlybirdCfg{}
	modules := []cfgreader.ModuleInfo{
		{
			Name:        "test-module",
			Description: "Test module description",
			Filename:    "test-module.yaml",
		},
	}

	// Capture stdout
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	eb.displayModulesJSON(modules)

	w.Close()
	os.Stdout = oldStdout

	var buf bytes.Buffer
	buf.ReadFrom(r)
	output := buf.String()

	// Parse the JSON to validate it
	var result struct {
		Modules []cfgreader.ModuleInfo `json:"modules"`
	}

	err := json.Unmarshal([]byte(output), &result)
	if err != nil {
		t.Errorf("Failed to parse JSON output: %v\nOutput: %s", err, output)
	}

	if len(result.Modules) != 1 {
		t.Errorf("Expected 1 module, got %d", len(result.Modules))
	}

	if result.Modules[0].Name != "test-module" {
		t.Errorf("Expected module name 'test-module', got '%s'", result.Modules[0].Name)
	}

	if result.Modules[0].Description != "Test module description" {
		t.Errorf("Expected description 'Test module description', got '%s'", result.Modules[0].Description)
	}
}

func TestDisplayModulesCSV(t *testing.T) {
	eb := &EarlybirdCfg{}
	modules := []cfgreader.ModuleInfo{
		{
			Name:        "test-module",
			Description: "Test module description",
			Filename:    "test-module.yaml",
		},
	}

	// Capture stdout
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	eb.displayModulesCSV(modules)

	w.Close()
	os.Stdout = oldStdout

	var buf bytes.Buffer
	buf.ReadFrom(r)
	output := buf.String()

	lines := strings.Split(strings.TrimSpace(output), "\n")

	if len(lines) < 2 {
		t.Errorf("Expected at least 2 lines (header + data), got %d", len(lines))
	}

	if lines[0] != "name,description" {
		t.Errorf("Expected CSV header 'name,description', got '%s'", lines[0])
	}

	if !strings.Contains(lines[1], "test-module") {
		t.Errorf("Expected data row to contain 'test-module', got '%s'", lines[1])
	}

	if !strings.Contains(lines[1], "Test module description") {
		t.Errorf("Expected data row to contain 'Test module description', got '%s'", lines[1])
	}
}

func TestGetRuleModulesMapWithDescriptions(t *testing.T) {
	// Create a temporary directory for test config
	tempDir := t.TempDir()
	rulesDir := filepath.Join(tempDir, "rules")
	err := os.MkdirAll(rulesDir, 0755)
	if err != nil {
		t.Fatalf("Failed to create temp rules directory: %v", err)
	}

	// Create a test module file with description
	testModuleContent := `---
Description: Test module for unit testing
Searcharea: body
rules:
  - Code: 9999
    Pattern: "test"
    Caption: Test rule
    Category: test
    SolutionID: 1
    Severity: 2
    Confidence: 2
`
	moduleFile := filepath.Join(rulesDir, "testmodule.yaml")
	err = os.WriteFile(moduleFile, []byte(testModuleContent), 0644)
	if err != nil {
		t.Fatalf("Failed to write test module file: %v", err)
	}

	// Test GetRuleModulesMap
	eb := &EarlybirdCfg{}
	eb.Config.ConfigDir = tempDir

	err = eb.GetRuleModulesMap()
	if err != nil {
		t.Fatalf("GetRuleModulesMap failed: %v", err)
	}

	// Verify the module was loaded
	if len(eb.Config.AvailableModules) != 1 {
		t.Errorf("Expected 1 module, got %d", len(eb.Config.AvailableModules))
	}

	moduleName := "testmodule"
	if eb.Config.AvailableModules[0] != moduleName {
		t.Errorf("Expected module name '%s', got '%s'", moduleName, eb.Config.AvailableModules[0])
	}

	// Verify the description was loaded
	description, ok := eb.Config.ModuleDescriptions[moduleName]
	if !ok {
		t.Errorf("Module description not found for '%s'", moduleName)
	}

	expectedDesc := "Test module for unit testing"
	if description != expectedDesc {
		t.Errorf("Expected description '%s', got '%s'", expectedDesc, description)
	}
}
