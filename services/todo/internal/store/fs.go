package store

import "io/fs"

// mustSub returns the sub-folder of an embedded file system. The folder is
// fixed at compile time, so an error is a programming mistake.
func mustSub(f fs.FS, dir string) fs.FS {
	sub, err := fs.Sub(f, dir)
	if err != nil {
		panic(err)
	}
	return sub
}
