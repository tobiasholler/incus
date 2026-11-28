//go:build linux && cgo

package seccomp

import (
	"fmt"
	"testing"

	"golang.org/x/sys/unix"
)

func TestMountFlagsToOpts(t *testing.T) {
	opts := mountFlagsToOpts(knownFlags)
	if opts != "ro,nosuid,nodev,noexec,sync,remount,mand,noatime,nodiratime,bind,strictatime,lazytime" {
		t.Fatal(fmt.Errorf("Mount options parsing failed with invalid option string: %s", opts))
	}

	opts = mountFlagsToOpts(knownFlagsRecursive)
	if opts != "ro,nosuid,nodev,noexec,sync,remount,mand,noatime,nodiratime,rbind,strictatime,lazytime" {
		t.Fatal(fmt.Errorf("Mount options parsing failed with invalid option string: %s", opts))
	}
}

func TestStatfsApplyQuota(t *testing.T) {
	// 20 GiB quota, 3 GiB used, plenty of space left in the pool.
	st := unix.Statfs_t{Frsize: 4096, Blocks: 1 << 30, Bfree: 1 << 29, Bavail: 1 << 29}
	statfsApplyQuota(&st, 20<<30, 3<<30)
	if st.Blocks != 20<<18 || st.Bfree != 17<<18 || st.Bavail != 17<<18 {
		t.Fatalf("Unexpected result: %+v", st)
	}

	// Pool nearly full, available space is capped by the pool.
	st = unix.Statfs_t{Frsize: 4096, Blocks: 1 << 30, Bfree: 100, Bavail: 50}
	statfsApplyQuota(&st, 20<<30, 3<<30)
	if st.Blocks != 20<<18 || st.Bfree != 100 || st.Bavail != 50 {
		t.Fatalf("Unexpected result: %+v", st)
	}

	// Usage over quota.
	st = unix.Statfs_t{Frsize: 4096, Blocks: 1 << 30, Bfree: 1 << 29, Bavail: 1 << 29}
	statfsApplyQuota(&st, 1<<30, 2<<30)
	if st.Blocks != 1<<18 || st.Bfree != 0 || st.Bavail != 0 {
		t.Fatalf("Unexpected result: %+v", st)
	}
}
