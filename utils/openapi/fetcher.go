package utils

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

func OpenAPIFetcher(urls []string, versions []string) error {
	specDir := "spec"

	if err := os.MkdirAll(specDir, 0755); err != nil {
		return fmt.Errorf("failed to create spec directory: %w", err)
	}

	for _, version := range versions {
		versionDir := filepath.Join(specDir, version)
		if err := os.MkdirAll(versionDir, 0755); err != nil {
			return fmt.Errorf("failed to create version directory %s: %w", versionDir, err)
		}

		for _, url := range urls {
			resp, err := http.Get(url)
			if err != nil {
				return fmt.Errorf("failed to fetch %s: %w", url, err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusOK {
				return fmt.Errorf("failed to fetch %s: status code %d", url, resp.StatusCode)
			}

			body, err := io.ReadAll(resp.Body)
			if err != nil {
				return fmt.Errorf("failed to read response body from %s: %w", url, err)
			}

			body = bytes.ReplaceAll(body, []byte(`,{"type":"null"}`), []byte(""))

			outputPath := filepath.Join(versionDir, "openapi.json")

			if err := os.WriteFile(outputPath, body, 0644); err != nil {
				return fmt.Errorf("failed to write file %s: %w", outputPath, err)
			}

			fmt.Printf("Saved %s to %s\n", url, outputPath)
		}
	}

	return nil
}
