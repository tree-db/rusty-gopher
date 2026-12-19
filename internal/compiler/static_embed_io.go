//go:build linux && amd64

package compiler

import (
	"fmt"
	"io"
	"os"
	"path"
	"sort"
	"strconv"
	"strings"
	"syscall"
)

const (
	// Linux/amd64 UAPI: metadata-only, even for a final symlink, FIFO or
	// device. syscall lacks O_PATH and PROC_SUPER_MAGIC in this profile.
	embedOPath         = 0o10000000
	embedProcSuper     = 0x9fa0
	embedPinnedDirMode = embedOPath | syscall.O_NOFOLLOW | syscall.O_DIRECTORY | syscall.O_CLOEXEC
	embedFileMax       = 64 << 10
	embedTotalMax      = 256 << 10
)

// Each openat receives one component and a pinned directory descriptor, never
// a multi-component unresolved input path. "." is only the already pinned dir.
func embedDirAt(base int, rel string) (int, error) {
	fd, err := syscall.Openat(base, ".", embedPinnedDirMode, 0)
	if err != nil || rel == "." {
		return fd, err
	}
	for _, component := range strings.Split(rel, "/") {
		if component == "" || component == "." || component == ".." {
			syscall.Close(fd)
			return -1, fmt.Errorf("invalid asset directory component")
		}
		child, err := syscall.Openat(fd, component, embedPinnedDirMode, 0)
		syscall.Close(fd)
		if err != nil {
			return -1, err
		}
		fd = child
	}
	return fd, nil
}

func embedRealRoot(dir string) (int, error) {
	if !strings.HasPrefix(dir, "/") || dir == "/" || path.Clean(dir) != dir {
		return -1, fmt.Errorf("module asset root must be an absolute real directory")
	}
	base, err := syscall.Open("/", embedPinnedDirMode, 0)
	if err != nil {
		return -1, fmt.Errorf("cannot pin filesystem root")
	}
	defer syscall.Close(base)
	root, err := embedDirAt(base, dir[1:])
	if err != nil {
		return -1, fmt.Errorf("module asset root must be an absolute real directory")
	}
	return root, nil
}

type embedPinnedFile struct {
	fd   int
	stat syscall.Stat_t
}

func embedFileAt(root int, name string) (embedPinnedFile, error) {
	if !validEmbedPath(name) {
		return embedPinnedFile{}, fmt.Errorf("invalid embed asset path")
	}
	dir, err := embedDirAt(root, path.Dir(name))
	if err != nil {
		return embedPinnedFile{}, fmt.Errorf("embed asset parent must be a real directory")
	}
	defer syscall.Close(dir)
	fd, err := syscall.Openat(dir, path.Base(name), embedOPath|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if err != nil {
		return embedPinnedFile{}, fmt.Errorf("cannot pin listed embed asset")
	}
	f := embedPinnedFile{fd: fd}
	if err := syscall.Fstat(fd, &f.stat); err != nil || f.stat.Mode&syscall.S_IFMT != syscall.S_IFREG {
		syscall.Close(fd)
		return embedPinnedFile{}, fmt.Errorf("listed embed asset is not a plain regular file")
	}
	if f.stat.Size < 0 || f.stat.Size > embedFileMax {
		syscall.Close(fd)
		return embedPinnedFile{}, fmt.Errorf("embed asset exceeds byte budget")
	}
	return f, nil
}

func embedSameFile(x, y syscall.Stat_t) bool {
	return x.Dev == y.Dev && x.Ino == y.Ino && x.Mode == y.Mode && x.Nlink == y.Nlink &&
		x.Size == y.Size && x.Mtim == y.Mtim && x.Ctim == y.Ctim
}

// Linux procfs is the only intentional link traversal: its kernel-owned fd
// entry refers to an open object, not the original lexical pathname. No user
// asset path is reopened for data; O_PATH metadata had to certify the inode.
func embedProcDescriptors() (int, error) {
	fd, err := syscall.Open("/proc/self/fd", syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_CLOEXEC, 0)
	if err != nil {
		return -1, fmt.Errorf("cannot pin Linux procfs descriptor directory")
	}
	var fs syscall.Statfs_t
	if err := syscall.Fstatfs(fd, &fs); err != nil || fs.Type != embedProcSuper {
		syscall.Close(fd)
		return -1, fmt.Errorf("embed asset reads require the Linux procfs descriptor directory")
	}
	return fd, nil
}

func embedReadPinned(proc int, pin embedPinnedFile) ([]byte, error) {
	fd, err := syscall.Openat(proc, strconv.Itoa(pin.fd), syscall.O_RDONLY|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
	if err != nil {
		return nil, fmt.Errorf("cannot open pinned embed asset for reading")
	}
	f := os.NewFile(uintptr(fd), "embedded asset")
	defer f.Close()
	var pre, post syscall.Stat_t
	if err := syscall.Fstat(fd, &pre); err != nil || !embedSameFile(pin.stat, pre) {
		return nil, fmt.Errorf("pinned embed asset changed before read")
	}
	raw, err := io.ReadAll(io.LimitReader(f, embedFileMax+1))
	if err != nil || len(raw) > embedFileMax {
		return nil, fmt.Errorf("embed asset read failed or exceeded byte budget")
	}
	if err := syscall.Fstat(fd, &post); err != nil || !embedSameFile(pre, post) || int64(len(raw)) != post.Size {
		return nil, fmt.Errorf("pinned embed asset changed during read")
	}
	return raw, nil
}

func embedInventory(root int, fileset map[string]bool, ordered []string) (map[string][]string, error) {
	matches := map[string][]string{}
	seen := map[string]bool{}
	for _, pat := range ordered {
		if !strings.Contains(pat, "*") {
			if !fileset[pat] {
				return nil, fmt.Errorf("expected a listed regular file for each exact embed path")
			}
			matches[pat] = []string{pat}
			seen[pat] = true
			continue
		}
		dirpath := path.Dir(pat)
		dir, err := embedDirAt(root, dirpath)
		if err != nil {
			return nil, fmt.Errorf("embed glob parent must be a real directory")
		}
		fd, err := syscall.Openat(dir, ".", syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_CLOEXEC, 0)
		syscall.Close(dir)
		if err != nil {
			return nil, fmt.Errorf("cannot read pinned embed glob directory")
		}
		f := os.NewFile(uintptr(fd), "embed glob directory")
		entries, err := f.ReadDir(513)
		f.Close()
		if err != nil && err != io.EOF || len(entries) > 512 {
			return nil, fmt.Errorf("embed glob directory exceeds bounded inventory")
		}
		for _, e := range entries {
			name := path.Join(dirpath, e.Name())
			ok, err := path.Match(pat, name)
			if err != nil {
				return nil, fmt.Errorf("invalid embed glob")
			}
			if !ok {
				continue
			}
			if !validEmbedPath(name) || !fileset[name] {
				return nil, fmt.Errorf("embed patterns must match only listed plain files")
			}
			matches[pat] = append(matches[pat], name)
			seen[name] = true
		}
		if len(matches[pat]) == 0 {
			return nil, fmt.Errorf("empty embedded leaf glob")
		}
		sort.Strings(matches[pat])
	}
	if len(seen) != len(fileset) {
		return nil, fmt.Errorf("embed selection does not equal Go's listed assets")
	}
	return matches, nil
}

// The loader and Go compiler require a stable source tree. In our asset
// phase additionally pin each checked inode, bound the reads, and recheck
// observable inventory, identity and metadata before publishing the bytes.
func nativeEmbedAssets(dir string, files []string, patterns map[string]bool) (map[string][]byte, map[string][]string, error) {
	root, err := embedRealRoot(dir)
	if err != nil {
		return nil, nil, err
	}
	defer syscall.Close(root)
	var rootStat syscall.Stat_t
	if err := syscall.Fstat(root, &rootStat); err != nil {
		return nil, nil, fmt.Errorf("cannot check pinned module asset root")
	}
	fileset := map[string]bool{}
	for _, name := range files {
		fileset[name] = true
	}
	ordered := make([]string, 0, len(patterns))
	for pat := range patterns {
		ordered = append(ordered, pat)
	}
	sort.Strings(ordered)
	matches, err := embedInventory(root, fileset, ordered)
	if err != nil {
		return nil, nil, err
	}
	pins := make([]embedPinnedFile, 0, len(files))
	defer func() {
		for _, pin := range pins {
			syscall.Close(pin.fd)
		}
	}()
	total := int64(0)
	for _, name := range files {
		pin, err := embedFileAt(root, name)
		if err != nil {
			return nil, nil, err
		}
		pins = append(pins, pin)
		total += pin.stat.Size
		if total > embedTotalMax {
			return nil, nil, fmt.Errorf("total embed contents exceed byte budget")
		}
	}
	proc, err := embedProcDescriptors()
	if err != nil {
		return nil, nil, err
	}
	defer syscall.Close(proc)
	results := map[string][]byte{}
	for i, name := range files {
		raw, err := embedReadPinned(proc, pins[i])
		if err != nil {
			return nil, nil, err
		}
		results[name] = raw
	}
	checkRoot, err := embedRealRoot(dir)
	if err != nil {
		return nil, nil, err
	}
	defer syscall.Close(checkRoot)
	var current syscall.Stat_t
	if err := syscall.Fstat(checkRoot, &current); err != nil || !embedSameFile(rootStat, current) {
		return nil, nil, fmt.Errorf("module asset root changed during read")
	}
	checked, err := embedInventory(checkRoot, fileset, ordered)
	if err != nil {
		return nil, nil, err
	}
	for _, pat := range ordered {
		if strings.Join(matches[pat], "\x00") != strings.Join(checked[pat], "\x00") {
			return nil, nil, fmt.Errorf("embed asset selection changed during read")
		}
	}
	for i, name := range files {
		now, err := embedFileAt(checkRoot, name)
		if err != nil {
			return nil, nil, err
		}
		syscall.Close(now.fd)
		if !embedSameFile(pins[i].stat, now.stat) {
			return nil, nil, fmt.Errorf("listed embed asset changed during read")
		}
	}
	return results, matches, nil
}
