package mdm

import "os"

// FileSystem interface
// helper for mocking & testing
type FileSystem interface {
	Stat(name string) (os.FileInfo, error)
}

var fs FileSystem = OSFileSystem{}

func FileExists(filename string) bool {
	info, err := fs.Stat(filename)
	if info == nil && err == nil {
		return true
	}
	if os.IsNotExist(err) {
		return false
	}
	return info != nil
}

type OSFileSystem struct{}

func (OSFileSystem) Stat(name string) (os.FileInfo, error) {
	return os.Stat(name)
}
