package compiler

// Additional selected package-startup custody for the private seeded
// math/rand owner, independent of its existing arithmetic/runtime asset
// producer. The current rngSource/Rand scope never calls the global
// generator, distribution tables or GODEBUG methods.

import (
    "crypto/sha256"
    "fmt"
    "os"
    "path/filepath"
)

func authenticateTypedIRSeededRandStartup(profile *typedIRStockProfile)error{
    if profile==nil||profile.GoVersion!="go1.26.3"||profile.GoOS!="linux"||profile.GoArch!="amd64"||
        !filepath.IsAbs(profile.GoRoot){return fmt.Errorf("seeded rand startup lacks the actual pinned stock profile")}
    m,ok:=profile.packages["math/rand"]
    if !ok||!m.Standard||!m.Goroot||m.ImportPath!="math/rand"||!filepath.IsAbs(m.Dir){
        return fmt.Errorf("seeded rand startup lacks selected stock package metadata")
    }
    root,err:=filepath.EvalSymlinks(profile.GoRoot);if err!=nil{return err}
    expectedDir:=filepath.Join(root,"src","math","rand")
    actualDir,err:=filepath.EvalSymlinks(m.Dir);if err!=nil{return err}
    // The ignored gen_cooked.go is not selected production source.
    if actualDir!=expectedDir||len(m.GoFiles)!=5||len(m.CgoFiles)+len(m.SFiles)+len(m.CFiles)+
        len(m.CXXFiles)+len(m.MFiles)+len(m.FFiles)+len(m.SwigFiles)+len(m.SwigCXXFiles)+len(m.SysoFiles)+
        len(m.EmbedFiles)+len(m.EmbedPatterns)!=0{return fmt.Errorf("seeded rand selected production inventory differs")}
    pins:=map[string]string{
        "exp.go":"e3837671076ec0432cf4347c4154f87c88c15b2e2b6a739690a68e2749807889",
        "normal.go":"d8f4450a14b03bd0ec939eb4b127e199d9d78ba3d07c4ad0a65ac493dfa1c62a",
        "rand.go":"a57f58bcc4baa4ac71fb09a6f2a8ce525f6f097d7b9c7ea61f206bcfd910aa39",
        "rng.go":"e301d938fe5dbe4ef5ff52f31de68d2547c3ab50da5c95bb21c49ea983a817ab",
        "zipf.go":"87f102ccb820854fb6b7e2b86f78fe793de8fd79adc2bd316c082daf70267326",
    }
    for _,name:=range m.GoFiles{
        digest,ok:=pins[name];if !ok{return fmt.Errorf("unexpected selected seeded rand source %s",name)}
        path:=filepath.Join(expectedDir,name)
        info,err:=os.Lstat(path);if err!=nil||!info.Mode().IsRegular(){return fmt.Errorf("seeded rand source not regular: %s",name)}
        data,err:=os.ReadFile(path)
        if err!=nil||fmt.Sprintf("%x",sha256.Sum256(data))!=digest{return fmt.Errorf("seeded rand stock startup source differs: %s",name)}
        delete(pins,name)
    }
    if len(pins)!=0{return fmt.Errorf("seeded rand missing selected stock source")}
    // The selected package globals are zero atomic storage, constant
    // distribution/seed tables, and two private godebug.New values.
    // The pinned New body allocates Setting state without reading or
    // registering the environment/metrics; the private seeded API never
    // accesses those globals. No global random behavior is admitted.
    debug,ok:=profile.packages["internal/godebug"]
    if !ok||!debug.Standard||!debug.Goroot{return fmt.Errorf("seeded rand lacks selected actual godebug metadata")}
    debugDir,err:=filepath.EvalSymlinks(debug.Dir);if err!=nil||debugDir!=filepath.Join(root,"src","internal","godebug"){
        return fmt.Errorf("seeded rand stock godebug directory differs")
    }
    selected:=false
    for _,name:=range debug.GoFiles{if name=="godebug.go"{selected=true}}
    if !selected{return fmt.Errorf("seeded rand stock godebug New source not selected")}
    data,err:=os.ReadFile(filepath.Join(debugDir,"godebug.go"))
    if err!=nil||fmt.Sprintf("%x",sha256.Sum256(data))!="cd492e76ae63872ac4310fc09b2e097229588dbf114d14d713be3f027b0233c8"{
        return fmt.Errorf("seeded rand stock godebug New source differs")
    }
    return nil
}
