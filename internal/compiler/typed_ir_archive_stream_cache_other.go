//go:build !go1.24 || !unix

package compiler

import (
    "errors"
    "os"
)

func typedIRArchiveOpenCache(_, _ string,_ bool)(*os.File,os.FileInfo,error){
    return nil,nil,errors.New("confined archived module cache access requires Go 1.24+ on Unix")
}
