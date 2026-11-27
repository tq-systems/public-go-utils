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
	"encoding/json"

	"github.com/google/renameio/v2"
)

// WriteJSON writes data into the specified file.
// If the file does not exist, the file will be created.
// The file is replaced atomically, to avoid partial writes.
//
// Deprecated: Use [Store.WriteJSON] instead to retain a
// configuration history on the file system.
func WriteJSON(file string, dst any) error {
	configFile, err := renameio.NewPendingFile(file,
		renameio.WithPermissions(0666), renameio.WithExistingPermissions())
	if err != nil {
		return err
	}
	defer func() {
		// Ignore error here. There is nothing we can do.
		_ = configFile.Cleanup()
	}()

	jsonParser := json.NewEncoder(configFile)
	err = jsonParser.Encode(dst)
	if err != nil {
		return err
	}

	return configFile.CloseAtomicallyReplace()
}
