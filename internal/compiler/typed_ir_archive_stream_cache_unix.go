//go:build go1.24 && unix

package compiler

import (
    "fmt"
    "io/fs"
    "os"
    "strings"
)

// Archive-specific streaming reads use exactly the existing confined,
// no-follow inode lookup. No legacy external source read bounds change.
func typedIRArchiveOpenCache(root,rel string,directory bool)(*os.File,os.FileInfo,error){
    if rel=="."||!fs.ValidPath(rel)||strings.ContainsAny(rel,"\\\r\n"){
        return nil,nil,fmt.Errorf("noncanonical archived cache lookup")
    }
    return externalSourceOpenAt(root,rel,directory)
}
