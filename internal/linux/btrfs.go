//go:build linux && cgo

package linux

/*
#include <linux/btrfs.h>
#include <linux/btrfs_tree.h>
*/
import "C"

import (
	"math"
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

// BtrfsSubvolumeParent returns the ID of the subvolume containing the given subvolume, or 0 for the top level one.
func BtrfsSubvolumeParent(fd int, subvolID uint64) (uint64, error) {
	var args C.struct_btrfs_ioctl_search_args

	args.key.tree_id = C.BTRFS_ROOT_TREE_OBJECTID
	args.key.min_objectid = C.__u64(subvolID)
	args.key.max_objectid = C.__u64(subvolID)
	args.key.min_type = C.BTRFS_ROOT_BACKREF_KEY
	args.key.max_type = C.BTRFS_ROOT_BACKREF_KEY
	args.key.max_offset = math.MaxUint64
	args.key.max_transid = math.MaxUint64
	args.key.nr_items = 1

	_, _, errno := unix.Syscall(unix.SYS_IOCTL, uintptr(fd), C.BTRFS_IOC_TREE_SEARCH, uintptr(unsafe.Pointer(&args)))
	if errno != 0 {
		return 0, errno
	}

	if args.key.nr_items == 0 {
		return 0, nil
	}

	// The backref key offset is the ID of the parent subvolume.
	header := (*C.struct_btrfs_ioctl_search_header)(unsafe.Pointer(&args.buf[0]))

	return uint64(header.offset), nil
}
