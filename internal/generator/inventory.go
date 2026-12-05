package generator

import (
	
	"path/filepath"
)

func FindJSONFiles(
	dir string,
) ([]string, error) {

	return filepath.Glob(
		filepath.Join(dir, "*.json"),
	)
}

type InventoryData struct {
    Rows string
}