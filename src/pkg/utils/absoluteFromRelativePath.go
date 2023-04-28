package utils

import (
	"fmt"
	"os"
	"path/filepath"
)

func AbsoluteFromRelativePath(relativePath string) string {
	absolutePath, err := filepath.Abs(relativePath)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	return absolutePath
}
