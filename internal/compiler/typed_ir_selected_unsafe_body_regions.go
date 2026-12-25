package compiler

// The fixed v4 generated subset does not emit or replace an original
// unentered unsafe function or method. Reuse the existing actual manual
// omission manifest and complete final unsafe source observer; record
// exact original physical declaration/body/import/selector source only.
// This is not an admission predicate, an ABI grant, or a startup unit.

import (
	"fmt"
	"go/ast"
	"go/types"
	"reflect"
	"sort"
	"strconv"
)

type typedIRSelectedUnsafePhysicalRegion struct {
	GoFile string `json:"go_file"`
	GoSHA256 string `json:"go_sha256"`
	Span IRSpan `json:"span"`
	SHA256 string `json:"sha256"`
}

type typedIRSelectedUnenteredUnsafeBody struct {
	ID string `json:"id"`
	Role string `json:"role"`
	Entry typedIRManualOmissionEntry `json:"entry"`
	Exported bool `json:"exported"`
	Omission int `json:"omission"`
	Declaration typedIRSelectedUnsafePhysicalRegion `json:"declaration"`
	Body typedIRSelectedUnsafePhysicalRegion `json:"body"`
}

type typedIRSelectedUnsafeImportRow struct {
	GoPackage string `json:"go_package"`
	Name string `json:"name"`
	Path typedIRSelectedUnsafePhysicalRegion `json:"path"`
	Import typedIRSelectedUnsafePhysicalRegion `json:"import"`
}

type typedIRSelectedUnsafeSelectorRow struct {
	GoPackage string `json:"go_package"`
	Selector typedIRSelectedUnsafePhysicalRegion `json:"selector"`
	Qualifier typedIRSelectedUnsafePhysicalRegion `json:"qualifier"`
	Member typedIRSelectedUnsafePhysicalRegion `json:"member"`
	QualifierUse typedIRManualUnsafeUse `json:"qualifier_use"`
	MemberUse typedIRManualUnsafeUse `json:"member_use"`
}

type typedIRSelectedUnsafeOwnerRow struct {
	GoPackage string `json:"go_package"`
	GoFiles []string `json:"go_files"`
}

type typedIRSelectedSubsetUnsafeBodySourceReceipt struct {
	Schema string `json:"schema"`
	ManualManifestSHA256 string `json:"manual_manifest_sha256"`
	SubsetUseSHA256 string `json:"selected_subset_use_sha256"`
	ClosedSelectedCommandOnly bool `json:"closed_selected_command_only"`
	Owners []typedIRSelectedUnsafeOwnerRow `json:"owners"`
	OmittedBodies []typedIRSelectedUnenteredUnsafeBody `json:"omitted_bodies"`
	UnsafeImports []typedIRSelectedUnsafeImportRow `json:"unsafe_imports"`
	UnsafeSelectors []typedIRSelectedUnsafeSelectorRow `json:"unsafe_selectors"`
}

// Use the already shared actual token/file/source region checker. In
// particular never derive physical positions from symbol names or
// reinterpret the canonical Go AST as a new checker package.
func typedIRSelectedUnsafePhysical(p *IRProgram,pkg *Package,n ast.Node)(typedIRSelectedUnsafePhysicalRegion,error){
	file,span,digest,err:=typedIRSelectedSourceUseRegion(p,pkg,n)
	if err!=nil{return typedIRSelectedUnsafePhysicalRegion{},err}
	return typedIRSelectedUnsafePhysicalRegion{GoFile:file.Path,GoSHA256:typedIRManualDigest(file.Source),
		Span:span,SHA256:digest},nil
}

func typedIRSelectedUnsafeIn(inner,outer IRSpan)bool{
	return inner.File==outer.File&&inner.File!=0&&inner.Start>=outer.Start&&inner.End<=outer.End&&inner.End>inner.Start
}

func typedIRSelectedUnsafeOmissionID(d *typedIRManualUnsafeOmission)string{
	if d==nil||d.origin==nil||d.pkg==nil||d.pkg.Type==nil||d.origin.Pkg()!=d.pkg.Type||
		d.origin.Origin()!=d.origin||d.origin.Name()!=d.entry.Function||d.pkg.Type.Path()!=d.entry.Package{return ""}
	if d.receiver==nil{
		if d.entry.ReceiverType!=""||d.entry.Pointer{return ""}
		return "go.func/v1:"+d.entry.Package+"#"+d.origin.Name()
	}
	if d.receiver.Pkg()!=d.pkg.Type||d.receiver.Name()!=d.entry.ReceiverType{return ""}
	return "go.method/v1:"+d.entry.Package+"#"+d.receiver.Name()+"."+d.origin.Name()
}

// The selected-function authority is the completed E observer, never
// an entry in this source inventory. Its revalidation also checks all
// original retained source observers and every actual emitted root.
// The explicit v3 manual omission entries remain the only input
// requests; no second manifest, no new effect unit, no graph pruning.
func typedIRSelectedSubsetUnsafeBodyReceipt(p *IRProgram,b *typedIRInstanceBindings,q *typedIRInterfacePlanner)(any,error){
	fail:=func()(any,error){return nil,fmt.Errorf("different final checked generated subset unsafe source body receipt")}
	if p==nil||b==nil||q==nil||b.Program!=p||b.Graph==nil||q.program!=p||
		p.dependencyCapsuleInput==nil||p.dependencyCapsuleInput.plan==nil||
		!p.dependencyCapsuleInput.plan.localV4(){return fail()}
	plan:=p.dependencyCapsuleInput.plan
	d,subset,unsafe:=p.localSourceDisposition,p.selectedSubsetUse,p.manualUnsafeRegions
	if d==nil||d!=plan.localDisposition||subset==nil||subset.program!=p||subset.bindings!=b||
		subset.planner!=q||subset.foreign!=p.selectedSourceDispositions||subset.partition!=p.privateInitializerPartition||
		unsafe==nil||unsafe.program!=p||unsafe.bindings!=b||unsafe.graph!=b.Graph||unsafe.planner!=q||
		unsafe.plan==nil||unsafe.plan!=p.manualPlan||
		!reflect.DeepEqual(unsafe.entries,p.manualPlan.omissions)||len(unsafe.omitted)!=len(unsafe.entries){
		return fail()
	}
	// Revalidate the exact final receipt, not a provisional source
	// declaration list or independent approximation of reachability.
	if err:=unsafe.revalidate();err!=nil{return nil,err}
	subsetSHA,err:=typedIRDependencyCapsuleJSONDigest(subset.checked)
	if err!=nil||!typedIRManualCanonicalDigest(subsetSHA){return fail()}
	out:=typedIRSelectedSubsetUnsafeBodySourceReceipt{
		Schema:"go2rust-selected-subset-unsafe-body-regions/v1",ManualManifestSHA256:unsafe.manifestDigest,
		SubsetUseSHA256:subsetSHA,ClosedSelectedCommandOnly:true,
		Owners:[]typedIRSelectedUnsafeOwnerRow{},OmittedBodies:[]typedIRSelectedUnenteredUnsafeBody{},
		UnsafeImports:[]typedIRSelectedUnsafeImportRow{},UnsafeSelectors:[]typedIRSelectedUnsafeSelectorRow{},
	}
	owners:=map[string]*Package{}
	paths:=make([]string,0,len(plan.localSubsetSpecs()))
	for path:=range plan.localSubsetSpecs(){paths=append(paths,path)}
	sort.Strings(paths)
	for _,path:=range paths{
		pkg:=d.checked(path)
		if pkg==nil||pkg.Type==nil||pkg.Info==nil||pkg.Type.Path()!=path||
			d.roles[path]!=typedIRDependencyCapsuleGeneratedSubset||!d.generated(pkg)||
			!subset.coversOwner(pkg)||b.Graph.packages[pkg.Type]!=pkg||
			p.packageIDs[pkg.Type]==0||p.SourcePackage(p.packageIDs[pkg.Type])!=pkg{
			return fail()
		}
		owners[path]=pkg
	}
	if len(owners)==0{return fail()}

	byOmission:=map[int]typedIRSelectedUnenteredUnsafeBody{}
	byID:=map[string]bool{}
	for j,omission:=range unsafe.omitted{
		if omission==nil||omission.pkg==nil||omission.decl==nil||omission.decl.Body==nil||
			omission.origin==nil||omission.entry!=unsafe.entries[j]{return fail()}
		pkg:=owners[omission.entry.Package]
		if pkg==nil{continue} // earlier ordinary page/CRC/etc. rows retain their existing exact ledger
		if omission.pkg!=pkg||pkg.Info.Defs[omission.decl.Name]!=omission.origin{return fail()}
		decl,err:=typedIRSelectedUnsafePhysical(p,pkg,omission.decl);if err!=nil{return nil,err}
		body,err:=typedIRSelectedUnsafePhysical(p,pkg,omission.decl.Body);if err!=nil{return nil,err}
		id:=typedIRSelectedUnsafeOmissionID(omission)
		if id==""||byID[id]||decl.GoFile!=omission.entry.GoFile||decl.GoSHA256!=omission.entry.GoSHA256||
			decl.Span.File!=omission.file||body.GoFile!=decl.GoFile||body.GoSHA256!=decl.GoSHA256||
			!typedIRSelectedUnsafeIn(body.Span,decl.Span){
			return fail()
		}
		byID[id]=true
		row:=typedIRSelectedUnenteredUnsafeBody{ID:id,Role:"closed_selected_command_only_unentered_unsafe_body",
			Entry:omission.entry,Exported:omission.origin.Exported(),Omission:j+1,Declaration:decl,Body:body}
		out.OmittedBodies=append(out.OmittedBodies,row)
		byOmission[j+1]=row
	}

	// The existing scanner records checker objects separately for an
	// actual qualifier and member. Join all such records of these
	// exact selected owners to the original AST selector and import.
	// Every one is consumed once below. No layout or unsafe execution
	// is inferred from the physical pair.
	wanted:=map[IRSpan]typedIRManualUnsafeUse{}
	for _,use:=range unsafe.uses{
		pkg:=owners[use.Package]
		if pkg==nil{continue}
		if use.Span.File==0||wanted[use.Span].Span.File!=0||
			int(use.Span.File)>=len(p.Files)||p.SourcePackage(p.Files[use.Span.File].Package)!=pkg||
			p.Files[use.Span.File].Path!=use.File||typedIRManualDigest(p.Files[use.Span.File].Source)!=use.GoSHA256||
			use.Span.Start<0||use.Span.End<=use.Span.Start||use.Span.End>len(p.Files[use.Span.File].Source){return fail()}
		wanted[use.Span]=use
	}
	used:=map[IRSpan]bool{}
	bodyUses:=map[int]int{}
	for _,path:=range paths{
		pkg:=owners[path]
		owner:=typedIRSelectedUnsafeOwnerRow{GoPackage:path,GoFiles:[]string{}}
		seenFile:=map[string]bool{}
		for _,file:=range pkg.Files{
			fileID:=p.fileIDs[file]
			if file==nil||fileID==0||int(fileID)>=len(p.Files)||p.Files[fileID].AST!=file||
				p.SourcePackage(p.Files[fileID].Package)!=pkg{return fail()}
			goFile:=p.Files[fileID].Path
			if seenFile[goFile]{return fail()};seenFile[goFile]=true
			owner.GoFiles=append(owner.GoFiles,goFile)

			imports:=map[*types.PkgName]bool{}
			for _,spec:=range file.Imports{
				if spec==nil||spec.Path==nil{return fail()}
				name,err:=strconv.Unquote(spec.Path.Value);if err!=nil{return nil,err}
				if name!="unsafe"{continue}
				obj:=pkg.Info.PkgNameOf(spec)
				// This first selected-subset receipt admits explicit
				// qualified selectors, including named aliases. An
				// unclassified dot import is not a source-use grant.
				if obj==nil||obj.Imported()!=types.Unsafe||obj.Pkg()!=pkg.Type||
					obj.Name()=="_"||obj.Name()=="."||imports[obj]{return fail()}
				imports[obj]=true
				pathRegion,err:=typedIRSelectedUnsafePhysical(p,pkg,spec.Path);if err!=nil{return nil,err}
				fullRegion,err:=typedIRSelectedUnsafePhysical(p,pkg,spec);if err!=nil{return nil,err}
				if pathRegion.Span.File!=fileID||fullRegion.Span.File!=fileID||
					!typedIRSelectedUnsafeIn(pathRegion.Span,fullRegion.Span){return fail()}
				out.UnsafeImports=append(out.UnsafeImports,typedIRSelectedUnsafeImportRow{GoPackage:path,Name:obj.Name(),
					Path:pathRegion,Import:fullRegion})
			}
			seenImport:=map[*types.PkgName]bool{}
			var scanErr error
			ast.Inspect(file,func(n ast.Node)bool{
				if scanErr!=nil{return false}
				sel,ok:=n.(*ast.SelectorExpr)
				if !ok{return true}
				qual,_:=ast.Unparen(sel.X).(*ast.Ident)
				if qual==nil||sel.Sel==nil{return true}
				pn,_:=pkg.Info.Uses[qual].(*types.PkgName)
				if pn==nil||pn.Imported()!=types.Unsafe{return true}
				member:=pkg.Info.Uses[sel.Sel]
				if !imports[pn]||pn.Pkg()!=pkg.Type||member==nil||
					!typedIRManualUnsafeObject(member)||types.Unsafe.Scope().Lookup(member.Name())!=member{
					scanErr=fmt.Errorf("different canonical original selected subset unsafe selector");return false
				}
				whole,err:=typedIRSelectedUnsafePhysical(p,pkg,sel)
				if err!=nil{scanErr=err;return false}
				qr,err:=typedIRSelectedUnsafePhysical(p,pkg,qual)
				if err!=nil{scanErr=err;return false}
				mr,err:=typedIRSelectedUnsafePhysical(p,pkg,sel.Sel)
				if err!=nil{scanErr=err;return false}
				qu,mu:=wanted[qr.Span],wanted[mr.Span]
				if whole.Span.File!=fileID||!typedIRSelectedUnsafeIn(qr.Span,whole.Span)||
					!typedIRSelectedUnsafeIn(mr.Span,whole.Span)||qr.Span.End>mr.Span.Start||
					qu.Span!=qr.Span||mu.Span!=mr.Span||used[qr.Span]||used[mr.Span]||
					qu.Member!="qualifier:"+pn.Name()||mu.Member!=member.Name()||
					qu.Package!=path||mu.Package!=path||qu.File!=goFile||mu.File!=goFile||
					qu.GoSHA256!=whole.GoSHA256||mu.GoSHA256!=whole.GoSHA256||
					qu.Role!=mu.Role||qu.Owner!=mu.Owner||qu.Function!=mu.Function||
					qu.Instance!=mu.Instance||qu.ManualID!=mu.ManualID||qu.Omission!=mu.Omission||
					!typedIRSelectedUnsafeIn(whole.Span,qu.Owner){
					scanErr=fmt.Errorf("different actual checked unsafe qualifier/member region receipt");return false
				}
				switch qu.Role{
				case "omitted_unreached":
					row,ok:=byOmission[qu.Omission]
					if !ok||row.Entry.Package!=path||row.Declaration.Span!=qu.Owner||
						!typedIRSelectedUnsafeIn(whole.Span,row.Body.Span)||
						qu.Function!=0||qu.Instance!=0||qu.ManualID!=0{
						scanErr=fmt.Errorf("different actual closed selected-command-only unentered source body")
						return false
					}
					bodyUses[qu.Omission]++
				case "manual_body","manual_initializer","checked_layout_query":
					if qu.Omission!=0{
						scanErr=fmt.Errorf("different actual represented unsafe source disposition")
						return false
					}
				default:
					scanErr=fmt.Errorf("unclassified actual selected subset unsafe source disposition");return false
				}
				seenImport[pn]=true;used[qr.Span]=true;used[mr.Span]=true
				out.UnsafeSelectors=append(out.UnsafeSelectors,typedIRSelectedUnsafeSelectorRow{
					GoPackage:path,Selector:whole,Qualifier:qr,Member:mr,QualifierUse:qu,MemberUse:mu})
				return true
			})
			if scanErr!=nil{return nil,scanErr}
			for obj:=range imports{if !seenImport[obj]{return fail()}}
		}
		sort.Strings(owner.GoFiles)
		if len(owner.GoFiles)!=len(pkg.Files){return fail()}
		out.Owners=append(out.Owners,owner)
	}
	if len(used)!=len(wanted){return fail()}
	for index:=range byOmission{if bodyUses[index]==0{return fail()}}
	sort.Slice(out.UnsafeImports,func(i,j int)bool{
		a,b:=out.UnsafeImports[i].Path.Span,out.UnsafeImports[j].Path.Span
		if a.File!=b.File{return a.File<b.File};return a.Start<b.Start
	})
	sort.Slice(out.UnsafeSelectors,func(i,j int)bool{
		a,b:=out.UnsafeSelectors[i].Selector.Span,out.UnsafeSelectors[j].Selector.Span
		if a.File!=b.File{return a.File<b.File};return a.Start<b.Start
	})
	return out,nil
}
