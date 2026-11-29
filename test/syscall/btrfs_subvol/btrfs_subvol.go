package main

import (
	"encoding/binary"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"unsafe"

	"golang.org/x/sys/unix"
)

// BTRFS_IOC_SUBVOL_CREATE_V2.
const btrfsIocSubvolCreateV2 = 0x50009418

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "Usage: btrfs_subvol <directory> <name> [<qgroup id>]")
		os.Exit(1)
	}

	dir, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	// struct btrfs_ioctl_vol_args_v2 with the name at offset 56.
	args := make([]byte, 4096)
	copy(args[56:], os.Args[2])

	// struct btrfs_qgroup_inherit: flags, num_qgroups, two copy counts, five limit fields and the qgroups.
	inherit := make([]uint64, 10)
	if len(os.Args) > 3 {
		qgroupID, err := strconv.ParseUint(os.Args[3], 10, 64)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}

		inherit[1] = 1
		inherit[9] = qgroupID
		binary.NativeEndian.PutUint64(args[16:], 1<<2)
		binary.NativeEndian.PutUint64(args[24:], uint64(len(inherit)*8))
		binary.NativeEndian.PutUint64(args[32:], uint64(uintptr(unsafe.Pointer(&inherit[0]))))
	}

	_, _, errno := unix.Syscall(unix.SYS_IOCTL, dir.Fd(), btrfsIocSubvolCreateV2, uintptr(unsafe.Pointer(&args[0])))
	runtime.KeepAlive(inherit)
	if errno != 0 {
		fmt.Fprintln(os.Stderr, errno)
		os.Exit(1)
	}
}
