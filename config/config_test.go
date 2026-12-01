/*
 * Copyright (c) 2021-2026 TQ-Systems GmbH <license@tq-group.com>, D-82229
 * Seefeld, Germany. All rights reserved.
 * Author: Christoph Krutz and the Energy Manager development team
 *
 * This software is licensed under the TQ-Systems Product Software License
 * Agreement Version 1.0.3 or any later version.
 * You can obtain a copy of the License Agreement in the TQS (TQ-Systems
 * Software Licenses) folder on the following website:
 * https://www.tq-group.com/en/support/downloads/tq-software-license-conditions/
 * In case of any license issues please contact license@tq-group.com.
 */

package config_test

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/tq-systems/public-go-utils/v3/config"
)

type file struct {
	Config string `json:"config"`
}

func ExampleReadJSON() {
	var readData file
	err := config.ReadJSON("./config.json", &readData)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(readData.Config)
	// Output: Hello World!
}

func ExampleStore_ReadJSON() {
	var readData file
	err := config.NewDefaultStore().ReadJSON("./config.json", &readData)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(readData.Config)
	// Output: Hello World!
}

func ExampleStore_WriteJSON() {
	dir, err := os.MkdirTemp("", "config")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer os.RemoveAll(dir)

	store := config.NewDefaultStore()
	configFile := filepath.Join(dir, "config.json")
	writeData := file{Config: "Hello World 2.0!"}
	err = store.WriteJSON(configFile, &writeData)
	if err != nil {
		fmt.Println(err)
		return
	}

	var readData file
	err = store.ReadJSON(configFile, &readData)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(readData.Config)
	// Output: Hello World 2.0!
}

func TestStore_WriteJSON_KeepsLast10Versions(t *testing.T) {
	configFile := writeVersions(t, config.NewDefaultStore(), 12)

	var expected []string
	for i := 1; i <= 10; i++ {
		expected = append(expected, fmt.Sprintf(`{"config":"%d"}`+"\n", i))
	}
	if history := readHistory(t, configFile); !slices.Equal(history, expected) {
		t.Errorf("history is %q, expected %q", history, expected)
	}
	if content := readFile(t, configFile); content != `{"config":"11"}`+"\n" {
		t.Errorf("config is %q, expected version 11", content)
	}
}

func TestStore_WriteJSON_WithoutHistory(t *testing.T) {
	configFile := writeVersions(t, config.NewStore(config.StoreConfig{HistoryLength: 0}), 2)

	_, err := os.Stat(filepath.Join(filepath.Dir(configFile), ".history"))
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("expected no history directory, got %v", err)
	}
}

func TestStore_WriteJSON_SkipsUnchangedContent(t *testing.T) {
	store := config.NewDefaultStore()
	configFile := writeVersions(t, store, 2) // Write config 0 and 1.

	// Write config 1 again; nothing should be written here:
	if err := store.WriteJSON(configFile, file{Config: "1"}); err != nil {
		t.Fatal(err)
	}

	// Ensure that config 1 did not move to the history:
	expected := []string{`{"config":"0"}` + "\n"}
	if history := readHistory(t, configFile); !slices.Equal(history, expected) {
		t.Errorf("history is %q, expected %q", history, expected)
	}
}

// writeVersions writes the versions 0 to n-1 into a new config.json and
// returns its path.
func writeVersions(t testing.TB, store *config.Store, n int) string {
	t.Helper()
	configFile := filepath.Join(t.TempDir(), "config.json")
	for i := range n {
		if err := store.WriteJSON(configFile, file{Config: fmt.Sprint(i)}); err != nil {
			t.Fatal(err)
		}
	}
	return configFile
}

func readFile(t testing.TB, name string) string {
	t.Helper()
	content, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

// readHistory returns the contents of the history of configFile, oldest first.
func readHistory(t testing.TB, configFile string) []string {
	t.Helper()
	historyDir := filepath.Join(filepath.Dir(configFile), ".history", "config.json")
	entries, err := os.ReadDir(historyDir)
	if err != nil {
		t.Fatal(err)
	}
	var history []string
	for _, entry := range entries {
		if filepath.Ext(entry.Name()) != ".json" {
			t.Errorf("history file %s lacks extension .json", entry.Name())
		}
		history = append(history, readFile(t, filepath.Join(historyDir, entry.Name())))
	}
	return history
}
