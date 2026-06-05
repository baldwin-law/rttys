/* SPDX-License-Identifier: MIT */
/*
 * Author: Jianhui Zhao <zhaojh329@gmail.com>
 */

package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/rs/zerolog/log"
)

// loadRemarksFile reads a JSON file of device remarks and returns them as a map.
// If the file does not exist, an empty map is returned with no error.
// If the file contains invalid JSON, a warning is logged and an empty map is returned.
func loadRemarksFile(filePath string) (map[string]string, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return make(map[string]string), nil
		}
		return nil, fmt.Errorf("failed to read remarks file: %w", err)
	}

	remarks := make(map[string]string)
	if err := json.Unmarshal(data, &remarks); err != nil {
		log.Warn().Err(err).Msgf("failed to parse remarks file, starting fresh")
		return make(map[string]string), nil
	}

	return remarks, nil
}

// saveRemarksFile writes the remarks map to a JSON file atomically.
// It writes to a temporary file first, then renames it to the target path.
// If the map is empty, it writes an empty JSON object.
func saveRemarksFile(filePath string, data map[string]string) error {
	if data == nil {
		data = make(map[string]string)
	}

	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal remarks: %w", err)
	}

	tmpPath := filePath + ".tmp"
	if err := os.WriteFile(tmpPath, jsonData, 0644); err != nil {
		return fmt.Errorf("failed to write temp remarks file: %w", err)
	}

	if err := os.Rename(tmpPath, filePath); err != nil {
		// Fallback: Docker/Podman direct bind-mounts of single files cannot be renamed
		// because they are active mount points ("device or resource busy").
		// Clean up the temp file and write directly to the target file.
		_ = os.Remove(tmpPath)
		if err2 := os.WriteFile(filePath, jsonData, 0644); err2 != nil {
			return fmt.Errorf("failed to save remarks file (rename failed: %v, write failed: %w)", err, err2)
		}
	}

	return nil
}