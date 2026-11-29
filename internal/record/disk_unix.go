//go:build unix

package record

import "golang.org/x/sys/unix"

// DiskSpace returns the free bytes available to Sloop and the total size of
// the disk that holds path.
func DiskSpace(path string) (free, total uint64, err error) {
	var st unix.Statfs_t
	if err := unix.Statfs(path, &st); err != nil {
		return 0, 0, err
	}
	bsize := uint64(st.Bsize)
	return uint64(st.Bavail) * bsize, uint64(st.Blocks) * bsize, nil
}
