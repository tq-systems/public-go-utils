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

package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/google/renameio/v2"
	"github.com/tq-systems/public-go-utils/v3/log"
)

// A Store manages the storage of configuration files. It is not safe
// for concurrent use with the same file.
//
// Only instantiate it through [NewStore] or [NewDefaultStore].
type Store struct {
	cfg StoreConfig
}

// A StoreConfig is a configuration used to instantiate [Store].
type StoreConfig struct {
	// HistoryLength is the length of the configuration file history. See
	// [Store.WriteJSON] for details of the history.
	//
	// A value of 0 means that no history is kept.
	HistoryLength int
}

// NewDefaultStore instantiates a new store using the default
// configuration with a history length of 10.
func NewDefaultStore() *Store {
	return NewStore(StoreConfig{HistoryLength: 10})
}

// NewStore instantiates a new store using cfg.
func NewStore(cfg StoreConfig) *Store {
	return &Store{cfg: cfg}
}

// ReadJSON reads and parses a JSON configuration file. dst must be a pointer.
//
// At the moment, this method is just a wrapper for [ReadJSON] for consistency
// with [Store.WriteJSON].
func (s *Store) ReadJSON(file string, dst any) error {
	return ReadJSON(file, dst)
}

// ReadJSON reads and parses a JSON configuration file.
func ReadJSON(file string, dst any) error {
	// Open file for reading
	configFile, err := os.Open(file)
	if err != nil {
		return err
	}
	defer configFile.Close()

	// create new decoder and decode file
	jsonParser := json.NewDecoder(configFile)
	err = jsonParser.Decode(dst)
	if err != nil {
		return err
	}

	return nil
}

// WriteJSON writes data into the specified file.
// If the file does not exist, the file will be created.
// The file is replaced atomically, to avoid partial writes.
//
// If the file content is already up to date, nothing is done.
//
// If configured at s, historic configs are stored as
// `<dir>/.history/<filename>/0000000042_2026-11-24T13:04:01Z<ext>` when
// [Store.WriteJSON] is called and the file already exists. The first part
// is a counter, which is increased with each write and determines the
// order of the history. <ext> is the extension of the file (e.g. `.json`).
func (s *Store) WriteJSON(file string, src any) error {
	var content bytes.Buffer
	if err := json.NewEncoder(&content).Encode(src); err != nil {
		return err
	}
	if current, err := os.ReadFile(file); err == nil && bytes.Equal(current, content.Bytes()) {
		return nil
	}

	configFile, err := renameio.NewPendingFile(file,
		renameio.WithPermissions(0666), renameio.WithExistingPermissions())
	if err != nil {
		return err
	}
	defer func() {
		// Ignore error here. There is nothing we can do.
		_ = configFile.Cleanup()
	}()

	if _, err = configFile.Write(content.Bytes()); err != nil {
		return err
	}

	if err = s.archivePredecessor(file); err != nil {
		return fmt.Errorf("could not create config history: %s", err)
	}

	return configFile.CloseAtomicallyReplace()
}

func (s *Store) archivePredecessor(file string) error {
	historyDir := filepath.Join(filepath.Dir(file), ".history", filepath.Base(file))
	entries, err := os.ReadDir(historyDir) // sorted by name, i.e. oldest first
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	var history []string
	for _, entry := range entries {
		history = append(history, filepath.Join(historyDir, entry.Name()))
	}
	next := 0
	if len(entries) > 0 {
		if _, err = fmt.Sscanf(entries[len(entries)-1].Name(), "%d_", &next); err != nil {
			log.Errorf("Could not parse config history counter in %s: %v", historyDir, err)
		}
		next++
	}

	if err = s.makeRoomInHistory(history); err != nil {
		return err
	}

	return s.moveToHistory(file, historyDir, next)
}

func (s *Store) makeRoomInHistory(history []string) error {
	for len(history) > 0 && len(history) >= s.cfg.HistoryLength {
		if err := os.Remove(history[0]); err != nil {
			return err
		}
		history = history[1:]
	}
	return nil
}

func (s *Store) moveToHistory(file, historyDir string, counter int) error {
	if s.cfg.HistoryLength == 0 {
		return nil
	}
	if err := os.MkdirAll(historyDir, 0777); err != nil {
		return err
	}
	// The zero-padded counter makes names sort in write order, regardless
	// of the system clock:
	name := fmt.Sprintf("%010d_%s%s", counter,
		time.Now().UTC().Format(time.RFC3339), filepath.Ext(file))
	path := filepath.Join(historyDir, name)
	err := os.Link(file, path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil // Nothing to archive
	} else if err == nil {
		log.Infof("File %q has been archived at %q before storing change.", file, path)
	}
	return err
}
