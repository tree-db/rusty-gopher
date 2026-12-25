package compiler

// Explicit selected local source disposition for the fixed dependency
// capsule. The original ordinary checker reads every selected local Go
// file once, with one canonical package identity. Source-only ownership
// excludes a body from IR registration; it is not permission to call it,
// omit its startup effects, or claim a generated counterpart.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/types"
	"go/token"
	"go/version"
	"path/filepath"
	"reflect"
	"strconv"
)

const (
	typedIRLocalGenerated = "generated"
	typedIRLocalSourceOnly = "source_only"
)

type typedIRDependencyCapsuleLocalFile struct {
	ast *ast.File
	path, version string
	raw []byte
}

type typedIRDependencyCapsuleLocalOwner struct {
	row *typedIRSelectedListPackage
	pkg *Package
	info *types.Info
	checked *types.Package
	files []typedIRDependencyCapsuleLocalFile
	imports []*types.Package
}

type typedIRDependencyCapsuleLocalDisposition struct {
	selection *typedIRDependencyCapsuleSelection
	roles map[string]string
	subsetSchema bool
	roleSHA string
	loader *typedIRLoader
	compiler *Compiler
	fset *token.FileSet
	owners map[string]*typedIRDependencyCapsuleLocalOwner
}

func (d *typedIRDependencyCapsuleLocalDisposition) roleDigest() (string,error) {
	raw,err:=json.Marshal(struct{
		SelectionSHA string
		Roles map[string]string
		SubsetSchema bool `json:",omitempty"`
	}{d.selection.receiptSHA,d.roles,d.subsetSchema})
	if err!=nil{return "",err}
	return typedIRManualDigest(raw),nil
}

func (d *typedIRDependencyCapsuleLocalDisposition) validateRoles() error {
	if d==nil||d.selection==nil||d.roles==nil {
		return fmt.Errorf("missing explicit selected local source disposition")
	}
	if err:=d.selection.revalidate();err!=nil{return err}
	count,subsets:=0,0
	for i:=range d.selection.rows {
		row:=&d.selection.rows[i]
		if !typedIRDependencyCapsuleLocal(row) {continue}
		count++
		role,ok:=d.roles[row.ImportPath]
		if !ok||(role!=typedIRLocalGenerated&&role!=typedIRLocalSourceOnly&&
			(!d.subsetSchema||role!=typedIRDependencyCapsuleGeneratedSubset)) {
			return fmt.Errorf("missing exact local source disposition: %s",row.ImportPath)
		}
		if row.ImportPath==d.selection.main&&role!=typedIRLocalGenerated {
			return fmt.Errorf("actual command source must remain generated")
		}
		// First ordinary fixed-profile scope has no cgo-generated Go
		// files or embedded assets, even for a source-only owner.
		if len(row.CgoFiles)+len(row.EmbedFiles)+len(row.EmbedPatterns)!=0 {
			return fmt.Errorf("local source disposition outside ordinary selected source profile: %s",row.ImportPath)
		}
		foreign:=len(row.HFiles)+len(row.CFiles)+len(row.CXXFiles)+len(row.MFiles)+len(row.FFiles)+len(row.SwigFiles)+len(row.SwigCXXFiles)+len(row.SysoFiles)
		if role==typedIRLocalGenerated&&len(row.SFiles)+foreign!=0 {
			return fmt.Errorf("generated local package has selected foreign code: %s",row.ImportPath)
		}
		if role==typedIRDependencyCapsuleGeneratedSubset {
			subsets++
			if !d.subsetSchema||row.ImportPath==d.selection.main||len(row.SFiles)==0||foreign!=0 {
				return fmt.Errorf("different explicit generated local subset foreign roster: %s",row.ImportPath)
			}
		}
		dir,err:=filepath.EvalSymlinks(row.Dir)
		if err!=nil||dir!=row.Dir||!filepath.IsAbs(dir)||!in(d.selection.root,dir)||
			len(row.GoFiles)==0||len(row.GoFiles)!=len(row.CompiledGoFiles) {
			return fmt.Errorf("different actual selected local source files: %s",row.ImportPath)
		}
		names:=map[string]bool{}
		for _,name:=range row.GoFiles {
			rel,err:=typedIRDependencyCapsulePhysicalName(dir,name,false)
			if err!=nil||!typedIRExternalSourceName(rel)||names[rel] {
				return fmt.Errorf("invalid actual local selected source name: %s",row.ImportPath)
			}
			names[rel]=true
		}
		for _,name:=range row.CompiledGoFiles {
			rel,err:=typedIRDependencyCapsulePhysicalName(dir,name,true)
			if err!=nil||!names[rel] {
				return fmt.Errorf("different actual local compiled source name: %s",row.ImportPath)
			}
			delete(names,rel)
		}
		if len(names)!=0{return fmt.Errorf("incomplete actual local compiled source set: %s",row.ImportPath)}
	}
	if count==0||len(d.roles)!=count||d.roles[d.selection.main]!=typedIRLocalGenerated||d.subsetSchema!=(subsets>0) {
		return fmt.Errorf("different complete selected local disposition roster")
	}
	digest,err:=d.roleDigest()
	if err!=nil{return err}
	if d.roleSHA!=""&&d.roleSHA!=digest{return fmt.Errorf("selected local disposition changed")}
	return nil
}

func prepareTypedIRDependencyCapsuleLocalDisposition(selection *typedIRDependencyCapsuleSelection,
	roles map[string]string)(*typedIRDependencyCapsuleLocalDisposition,error) {
	return prepareTypedIRDependencyCapsuleLocalDispositionVersion(selection,roles,false)
}

func prepareTypedIRDependencyCapsuleLocalDispositionVersion(selection *typedIRDependencyCapsuleSelection,
	roles map[string]string,subsetSchema bool)(*typedIRDependencyCapsuleLocalDisposition,error) {
	d:=&typedIRDependencyCapsuleLocalDisposition{selection:selection,roles:map[string]string{},subsetSchema:subsetSchema}
	for path,role:=range roles {d.roles[path]=role}
	if err:=d.validateRoles();err!=nil{return nil,err}
	digest,err:=d.roleDigest()
	if err!=nil{return nil,err};d.roleSHA=digest
	return d,nil
}

// This predicate is used before body registration, but after the complete
// role and selected source metadata checks above. No nonlocal package or
// unspecified local path qualifies for the source-only exception.
func (d *typedIRDependencyCapsuleLocalDisposition) sourceOnly(path string) bool {
	return d!=nil&&d.selection!=nil&&typedIRDependencyCapsuleLocal(d.selection.byPath[path])&&
		d.roles[path]==typedIRLocalSourceOnly
}

// Capture exactly the original local checker owners, not alternate export
// package objects. The existing loader must have checked every selected
// local package, including source-only owners, before this capture.
func (d *typedIRDependencyCapsuleLocalDisposition) capture(l *typedIRLoader)(map[string]*typedIRDependencyCapsuleLocalOwner,error) {
	if err:=d.validateRoles();err!=nil{return nil,err}
	if l==nil||l.c==nil||l.c.fs==nil||l.c.root!=d.selection.root||
		l.capsuleSelection!=d.selection||l.capsulePlan==nil||l.capsulePlan.localV4()!=d.subsetSchema||l.externalSource!=nil||
		len(l.logical)!=0||len(l.c.pkgs)!=len(d.roles) {
		return nil,fmt.Errorf("different actual ordinary local source checker graph")
	}
	out:=map[string]*typedIRDependencyCapsuleLocalOwner{}
	seenAST:=map[*ast.File]bool{}
	seenChecked:=map[*types.Package]bool{}
	for i:=range d.selection.rows {
		row:=&d.selection.rows[i]
		if !typedIRDependencyCapsuleLocal(row){continue}
		path:=row.ImportPath
		pkg:=l.c.pkgs[path]
		if pkg==nil||pkg.State!=2||pkg.Info==nil||pkg.Type==nil||!pkg.Type.Complete()||
			pkg.Type.Path()!=path||pkg.Type.Name()!=row.Name||seenChecked[pkg.Type]||
			!reflect.DeepEqual(pkg.GoPackage,row.GoPackage)||len(pkg.Files)!=len(row.GoFiles) {
			return nil,fmt.Errorf("different actual checked local package owner: %s",path)
		}
		seenChecked[pkg.Type]=true
		owner:=&typedIRDependencyCapsuleLocalOwner{row:row,pkg:pkg,info:pkg.Info,checked:pkg.Type}
		expected,err:=typedIRDependencyCapsuleDirect(row)
		if err!=nil{return nil,err}
		canonical:=map[string]*types.Package{}
		for _,dep:=range expected {
			actual,err:=l.check(dep)
			if err!=nil{return nil,err}
			if actual==nil||actual.Path()!=dep||!actual.Complete() {
				return nil,fmt.Errorf("different actual canonical local source import: %s",dep)
			}
			// A local dependency must use precisely its one local source
			// checker object even across the generated/source-only cut.
			if typedIRDependencyCapsuleLocal(d.selection.byPath[dep]) {
				local:=l.c.pkgs[dep]
				if local==nil||local.State!=2||local.Type!=actual {
					return nil,fmt.Errorf("different canonical selected local import: %s",dep)
				}
			}
			canonical[dep]=actual
			owner.imports=append(owner.imports,actual)
		}
		checkedImports:=map[*types.Package]bool{}
		for _,actual:=range pkg.Type.Imports() {
			if actual==nil||canonical[actual.Path()]!=actual||checkedImports[actual] {
				return nil,fmt.Errorf("different exact checked local source import census: %s",path)
			}
			checkedImports[actual]=true
		}
		if len(checkedImports)!=len(canonical) {
			return nil,fmt.Errorf("incomplete exact checked local source import census: %s",path)
		}
		sourceImports:=map[string]bool{}
		usedMap:=map[string]bool{}
		for j,file:=range pkg.Files {
			if file==nil||file.Name==nil||file.Name.Name!=row.Name||seenAST[file] {
				return nil,fmt.Errorf("different actual checked local source AST: %s",path)
			}
			seenAST[file]=true
			physical:=filepath.Join(row.Dir,row.GoFiles[j])
			tf:=l.c.fs.File(file.Pos())
			raw,ok:=l.captured[file]
			fileVersion:=pkg.Info.FileVersions[file]
			if !ok||tf==nil||tf.Name()!=physical||tf.Size()!=len(raw)||
				!version.IsValid(fileVersion)||!in(d.selection.root,physical) {
				return nil,fmt.Errorf("different actual local physical parser input: %s",physical)
			}
			live,err:=typedIRDependencyCapsuleRegular(physical)
			if err!=nil||!bytes.Equal(live,raw) {
				return nil,fmt.Errorf("changed actual local physical parser bytes: %s",physical)
			}
			owner.files=append(owner.files,typedIRDependencyCapsuleLocalFile{
				ast:file,path:physical,version:fileVersion,raw:append([]byte(nil),raw...),
			})
			for _,im:=range file.Imports {
				if im==nil||im.Path==nil{return nil,fmt.Errorf("missing original local import syntax: %s",path)}
				original,err:=strconv.Unquote(im.Path.Value)
				if err!=nil{return nil,err}
				dep:=original
				if mapped:=row.ImportMap[dep];mapped!="" {usedMap[dep]=true;dep=mapped}
				obj:=pkg.Info.PkgNameOf(im)
				if obj==nil||obj.Pkg()!=pkg.Type||canonical[dep]==nil||obj.Imported()!=canonical[dep] {
					return nil,fmt.Errorf("different checked physical local import owner: %s",path)
				}
				sourceImports[dep]=true
			}
		}
		if len(sourceImports)!=len(canonical)||len(usedMap)!=len(row.ImportMap) {
			return nil,fmt.Errorf("different physical local direct source import census: %s",path)
		}
		out[path]=owner
	}
	if len(out)!=len(d.roles)||len(seenAST)!=len(l.captured) {
		return nil,fmt.Errorf("different complete actual local checker source inventory")
	}
	return out,nil
}

func (d *typedIRDependencyCapsuleLocalDisposition) bindChecked(l *typedIRLoader) error {
	if d==nil||d.loader!=nil||d.owners!=nil||!typedIRManualCanonicalDigest(d.roleSHA) {
		return fmt.Errorf("local checked source disposition must be bound once")
	}
	owners,err:=d.capture(l)
	if err!=nil{return err}
	d.loader,d.compiler,d.fset,d.owners=l,l.c,l.c.fs,owners
	return nil
}

func (d *typedIRDependencyCapsuleLocalDisposition) checked(path string) *Package {
	if d==nil||d.loader==nil||d.loader.c==nil||d.owners==nil{return nil}
	o:=d.owners[path]
	if o==nil||d.loader.c.pkgs[path]!=o.pkg||o.pkg==nil||o.pkg.Info!=o.info||o.pkg.Type!=o.checked {
		return nil
	}
	return o.pkg
}

// Only the actual previously bound generated package objects enter the
// ordinary program registry. Callers revalidate the complete roster;
// a false result is not a permission to skip an unknown package.
func (d *typedIRDependencyCapsuleLocalDisposition) generated(pkg *Package) bool {
	return d!=nil&&pkg!=nil&&(d.roles[pkg.ImportPath]==typedIRLocalGenerated||
		d.subsetSchema&&d.roles[pkg.ImportPath]==typedIRDependencyCapsuleGeneratedSubset)&&d.checked(pkg.ImportPath)==pkg
}

func (d *typedIRDependencyCapsuleLocalDisposition) revalidate() error {
	if d==nil||d.loader==nil||d.compiler==nil||d.loader.c!=d.compiler||d.fset==nil||d.compiler.fs!=d.fset||d.owners==nil||!typedIRManualCanonicalDigest(d.roleSHA) {
		return fmt.Errorf("missing bound local source disposition")
	}
	current,err:=d.capture(d.loader)
	if err!=nil{return err}
	if len(current)!=len(d.owners){return fmt.Errorf("different bound local source owner roster")}
	for path,now:=range current {
		old:=d.owners[path]
		if old==nil||old.row!=now.row||old.pkg!=now.pkg||old.info!=now.info||old.checked!=now.checked||
			len(old.files)!=len(now.files)||len(old.imports)!=len(now.imports) {
			return fmt.Errorf("changed actual bound local source owner: %s",path)
		}
		for j,f:=range now.files {
			prior:=old.files[j]
			if prior.ast!=f.ast||prior.path!=f.path||prior.version!=f.version||!bytes.Equal(prior.raw,f.raw) {
				return fmt.Errorf("changed actual bound local source file: %s",f.path)
			}
		}
		for j,dep:=range now.imports {
			if old.imports[j]!=dep{return fmt.Errorf("changed actual bound local direct import: %s",path)}
		}
	}
	return nil
}
