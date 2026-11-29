//go:build windows

package record

import "golang.org/x/sys/windows"

// DiskSpace returns the free bytes available to Sloop and the total size of
// the disk that holds path.
func DiskSpace(path string) (free, total uint64, err error) {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0, 0, err
	}
	var totalFree uint64
	err = windows.GetDiskFreeSpaceEx(p, &free, &total, &totalFree)
	return free, total, err
}
