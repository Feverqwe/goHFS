package internal

import (
	"fmt"
	"io/fs"
)

type DirectoryInfo struct {
	DirCount  int64 `json:"dirCount"`
	FileCount int64 `json:"fileCount"`
	TotalSize int64 `json:"totalSize"`
}

func GetDirInfo(fSys fs.FS) (DirectoryInfo, error) {
	var info DirectoryInfo
	err := fs.WalkDir(fSys, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			info.DirCount++
			return nil
		}
		fileInfo, err := entry.Info()
		if err != nil {
			return fmt.Errorf("read file information for %q: %w", name, err)
		}
		info.FileCount++
		info.TotalSize += fileInfo.Size()
		return nil
	})
	if err != nil {
		return DirectoryInfo{}, err
	}

	return info, nil
}
