package compiler

import (
	"crypto/sha256"
	"fmt"
	"path/filepath"
)

// The independent original donor notice belongs to an actually emitted
// authenticated production leaf, not a selected test's name, comments,
// module-cache version string, or merely an import spelling. The explicit
// closed owner profile has already retained the actual parser bytes;
// ordinary translation of unrelated packages is untouched.
func(c *Compiler) carryPinnedDequeNotice()error{
	const owner="github.com/gammazero/deque"
	const output="licenses/external/github.com/gammazero/deque@v1.0.0/LICENSE"
	const sourceSHA="9f7e0dd21fc2a69768efff10bc0047557d2282bd6524c1e63e0260717d5a15cd"
	q:=c.preparedScalarSliceOwner
	if q==nil||q.p==nil||q.p.Type==nil||q.p.ImportPath!=owner||q.p.Type.Path()!=owner||
		q.p.Module==nil||!q.p.Module.Main||q.p.Module.Dir!=c.root||q.p.Dir!=c.root{return nil}
	var match *Entry
	for i:=range c.manifest{
		row:=&c.manifest[i]
		if row.Package==owner&&row.Role=="production"&&row.Go=="deque.go"&&row.SHA256==sourceSHA{
			if match!=nil{return fmt.Errorf("ambiguous pinned Deque source manifest")}
			match=row
		}
	}
	if match==nil{return nil}
	if data,present:=c.files[match.Rust];match.Rust==""||!present||len(data)==0{
		return fmt.Errorf("complete pinned Deque production source must have an emitted physical leaf")
	}
	raw,ok:=c.parsedOriginalInputs[filepath.Join(c.root,"deque.go")]
	if !ok||len(raw)!=11723||fmt.Sprintf("%x",sha256.Sum256(raw))!=sourceSHA{
		return fmt.Errorf("pinned Deque source lacks the actual authenticated parser bytes")
	}
	if physical,err:=filepath.EvalSymlinks(c.root);err!=nil||physical!=c.root{
		return fmt.Errorf("pinned Deque notice requires its own physical module root")
	}
	license,err:=readPinnedZyedidiaFile(filepath.Join(c.root,"LICENSE"),
		"33b7614d6cb1f09eb73b72656228375212267f74ea4719768dc8aef5aad288a7",1073)
	if err!=nil{return err}
	if _,exists:=c.files[output];exists{return fmt.Errorf("pinned Deque notice output path occupied")}
	c.files[output]=license
	return nil
}
