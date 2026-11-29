(storage-btrfs)=
# Btrfs - `btrfs`

{abbr}`Btrfs (B-tree file system)` is a local file system based on the {abbr}`COW (copy-on-write)` principle.
COW means that data is stored to a different block after it has been modified instead of overwriting the existing data, reducing the risk of data corruption.
Unlike other file systems, Btrfs is extent-based, which means that it stores data in contiguous areas of memory.

In addition to basic file system features, Btrfs offers RAID and volume management, pooling, snapshots, checksums, compression and other features.

To use Btrfs, make sure you have `btrfs-progs` installed on your machine.

## Terminology

A Btrfs file system can have *subvolumes*, which are named binary subtrees of the main tree of the file system with their own independent file and directory hierarchy.
A *Btrfs snapshot* is a special type of subvolume that captures a specific state of another subvolume.
Snapshots can be read-write or read-only.

## `btrfs` driver in Incus

The `btrfs` driver in Incus uses a subvolume per instance, image and snapshot.
When creating a new entity (for example, launching a new instance), it creates a Btrfs snapshot.

Btrfs doesn't natively support storing block devices.
Therefore, when using Btrfs for VMs, Incus creates a big file on disk to store the VM.
This approach is not very efficient and might cause issues when creating snapshots.

Btrfs can be used as a storage backend inside a container in a nested Incus environment.
In this case, the parent container itself must use Btrfs.
Note, however, that the nested Incus setup does not inherit the Btrfs quotas from the parent (see {ref}`storage-btrfs-quotas` below).

(storage-btrfs-quotas)=
### Quotas

Btrfs supports storage quotas via qgroups.
Btrfs qgroups are hierarchical, but new subvolumes will not automatically be added to the qgroups of their parent subvolumes.
This means that users can trivially escape any quotas that are set.
Therefore, if strict quotas are needed, you should consider using a different storage driver (for example, ZFS with `refquota` or LVM with Btrfs on top),
or use simple quotas as described below.

(storage-btrfs-simple-quotas)=
#### Simple quotas

When creating a pool with `btrfs.quota_mode=simple`, Incus uses Btrfs simple quotas instead of qgroups.
Each volume quota is then set on a parent qgroup, and Incus intercepts the creation of subvolumes and snapshots in unprivileged containers to add them to the parent qgroup of the volume they are created in.
This way, nested subvolumes count towards the quota of their volume.

Simple quotas charge data to the subvolume that wrote it, for as long as the data exists. This changes what counts towards a quota:

- Data shared with the image an instance was created from, or with the source of a copy, doesn't count towards the quota of the new volume.
- After restoring a snapshot, data that is shared with the snapshot keeps counting towards the quota.
- Data owned by deleted subvolumes, for example an image that was replaced by a newer version, keeps using space in the pool until no volume references it anymore, without counting towards any quota.

Using simple quotas requires Linux 6.7 and `btrfs-progs` 6.7 or later.
The resulting file system can't be mounted on older kernels.
The option can only be set when creating the pool. For pools on an existing Btrfs file system, simple quotas must already be enabled on it (`btrfs quota enable --simple`),
and all pools on such a file system must use `btrfs.quota_mode=simple`.

Unprivileged containers using a pool with simple quotas can't use `raw.seccomp`, and disks from such a pool can only be added to an unprivileged container while it's stopped.

When using quotas, you must take into account that Btrfs extents are immutable.
When blocks are written, they end up in new extents.
The old extents remain until all their data is dereferenced or rewritten.
This means that a quota can be reached even if the total amount of space used by the current files in the subvolume is smaller than the quota.

```{note}
This issue is seen most often when using VMs on Btrfs, due to the random I/O nature of using raw disk image files on top of a Btrfs subvolume.

Therefore, you should never use VMs with Btrfs storage pools.

If you really need to use VMs with Btrfs storage pools, set the instance root disk's [`size.state`](devices-disk) property to twice the size of the root disk's size.
This configuration allows all blocks in the disk image file to be rewritten without reaching the qgroup quota.
The per-volume `btrfs.compression` option can also help with this quota issue, as enabling compression reduces the maximum extent size so that block rewrites don't cause as much storage to be double-tracked.
It does however prevent Incus from disabling copy-on-write on the volume, since the two are mutually exclusive.
Set `btrfs.compression=none` to keep copy-on-write disabled.
```

## Configuration options

The following configuration options are available for storage pools that use the `btrfs` driver and for storage volumes in these pools.

(storage-btrfs-pool-config)=
### Storage pool configuration

% Include content from [config_options.txt](../config_options.txt)
```{include} ../config_options.txt
    :start-after: <!-- config group storage_btrfs-common start -->
    :end-before: <!-- config group storage_btrfs-common end -->
```

{{volume_configuration}}

### Storage volume configuration

% Include content from [config_options.txt](../config_options.txt)
```{include} ../config_options.txt
    :start-after: <!-- config group storage_volume_btrfs-common start -->
    :end-before: <!-- config group storage_volume_btrfs-common end -->
```

[^*]: {{snapshot_pattern_detail}}

### Storage bucket configuration

To enable storage buckets for local storage pool drivers and allow applications to access the buckets via the S3 protocol, you must configure the {config:option}`server-core:core.storage_buckets_address` server setting.

% Include content from [config_options.txt](../config_options.txt)
```{include} ../config_options.txt
    :start-after: <!-- config group storage_bucket_btrfs-common start -->
    :end-before: <!-- config group storage_bucket_btrfs-common end -->
```
