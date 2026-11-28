//go:build linux && cgo

package linux

/*
#include <linux/btrfs.h>
#include <linux/btrfs_tree.h>
*/
import "C"

import (
	"unsafe"

	"github.com/google/uuid"
	"golang.org/x/sys/unix"
)

// BtrfsSubvolume returns the filesystem UUID and the subvolume ID the file descriptor belongs to.
func BtrfsSubvolume(fd int) (string, uint64, error) {
	var fsInfo C.struct_btrfs_ioctl_fs_info_args

	_, _, errno := unix.Syscall(unix.SYS_IOCTL, uintptr(fd), C.BTRFS_IOC_FS_INFO, uintptr(unsafe.Pointer(&fsInfo)))
	if errno != 0 {
		return "", 0, errno
	}

	// Looking up the first inode of the tree is allowed unprivileged and returns the subvolume ID.
	var lookup C.struct_btrfs_ioctl_ino_lookup_args
	lookup.objectid = C.BTRFS_FIRST_FREE_OBJECTID

	_, _, errno = unix.Syscall(unix.SYS_IOCTL, uintptr(fd), C.BTRFS_IOC_INO_LOOKUP, uintptr(unsafe.Pointer(&lookup)))
	if errno != 0 {
		return "", 0, errno
	}

	fsid := uuid.UUID(*(*[16]byte)(unsafe.Pointer(&fsInfo.fsid)))

	return fsid.String(), uint64(lookup.treeid), nil
}
