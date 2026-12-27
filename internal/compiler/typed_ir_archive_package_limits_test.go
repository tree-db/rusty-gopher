package compiler

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestTypedIRExpandedArchiveSourcePackageCountBounds(t *testing.T) {
	for _,tc:=range []struct{limit typedIRArchiveModuleLimit; count int; want bool}{
		{0,0,false},{0,1,true},{0,16,true},{0,17,false},
		{24,0,false},{24,1,true},{24,40,true},{24,41,false},
		{32,40,true},{32,41,false},{25,1,false},
	}{
		if got:=tc.limit.permitsOwnerPackages(tc.count);got!=tc.want{t.Fatalf("owner package count %+v: %v",tc,got)}
	}
	for _,tc:=range []struct{limit typedIRArchiveModuleLimit; count int; want bool}{
		{0,0,false},{0,1,true},{0,128,true},{0,129,false},
		{24,0,false},{24,1,true},{24,192,true},{24,193,false},
		{32,192,true},{32,193,false},{25,1,false},
	}{
		if got:=tc.limit.permitsExternalPackages(tc.count);got!=tc.want{t.Fatalf("aggregate external package count %+v: %v",tc,got)}
	}
}

func TestTypedIRExpandedArchiveSelectedManyOwnerPackages(t *testing.T) {
	if runtime.Version()!="go1.26.3"||(runtime.GOOS!="linux"&&runtime.GOOS!="darwin"){t.Skip("ordinary archive source uses pinned local Go1.26.3 Unix SDK")}
	archiveTestProfile(t)
	// A fresh, tiny, authored source-only graph. Its seven exact modules
	// fit the old module cap, but one owner exceeds the old sixteen-package
	// count and the total external package count exceeds its implied 128.
	// No app is built/run by this test, and no foreign effects are granted.
	v:=archiveTestVariation{
		base:"package base\nfunc Value()int{return 3}\n",
		middle:"package middle\nimport \"example.test/base\"\nfunc Value()int{return base.Value()+1}\n",
	}
	imports:=[]string{"\"example.test/middle\""}
	statements:=[]string{"_=middle.Value()"}
	var requirements []string
	for i,count:=range []int{34,26,26,26,26}{
		modulePath:=fmt.Sprintf("example.test/group%d",i)
		requirements=append(requirements,modulePath+" v1.0.0")
		donor:=archiveTestModule{path:modulePath,language:"1.26.3"}
		for j:=0;j<count;j++{
			pkg:=fmt.Sprintf("p%02d",j)
			alias:=fmt.Sprintf("owner%d_%02d",i,j)
			imports=append(imports,fmt.Sprintf("%s %q",alias,modulePath+"/"+pkg))
			statements=append(statements,"_="+alias+".Value()")
			donor.members=append(donor.members,archiveTestMember{pkg+"/value.go",fmt.Sprintf("package %s\nfunc Value()int{return %d}\n",pkg,j)})
		}
		v.extraModules=append(v.extraModules,donor)
	}
	v.main="package main\nimport (\n"+strings.Join(imports,"\n")+"\n)\nfunc main(){\n"+strings.Join(statements,"\n")+"\n}\n"
	v.mainManifestExtra="\nrequire (\n"+strings.Join(requirements,"\n")+"\n)\n"
	app:=archiveTestMakeFixture(t,v)
	if p,err:=loadTypedIRWithOrdinaryArchiveIntent(app,".","omit","","","",false,nil,"","",true);p!=nil||err==nil||err.Error()!="invalid archived source module selection"{t.Fatalf("default per-owner archive count changed: %v",err)}
	dir,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil{t.Fatal(err)}
	out,report:=filepath.Join(dir,"out"),filepath.Join(dir,"source.json")
	diagnostic,err:=prepareTypedIRDiagnostics(app,out,typedIRDiagnosticOptions{Path:report,Scope:"selected",ArchiveModuleLimit:24})
	if err!=nil{t.Fatal(err)}
	p,err:=loadTypedIRWithOrdinaryArchiveIntent(app,".","omit","","","",false,nil,"","",true,diagnostic)
	if err!=nil{t.Fatal(err)}
	if p.archiveSource==nil||p.archiveSource.moduleLimit!=24||p.archiveSource.graph.moduleLimit!=24||
		len(p.archiveSource.pin.Modules)!=7||len(p.archiveSource.graph.capturedModules)!=7||len(p.archiveSource.origins)!=140||
		diagnostic.archiveAdmission==nil||diagnostic.archiveAdmission.ArchiveModuleLimit!=24||
		diagnostic.archiveAdmission.ExternalModulePins!=7||diagnostic.archiveAdmission.ExternalPackageRows!=140||
		diagnostic.archiveAdmission.SelectedPackageRows<=140||diagnostic.archiveAdmission.SelectedPackageRows>512||
		!diagnostic.archiveAdmission.Complete||!diagnostic.archiveAdmission.TypecheckStarted{
		t.Fatal("incomplete actual expanded owner/package source inventory")
	}
	owners:=map[string]int{"example.test/base":1,"example.test/middle":1,"example.test/group0":34,
		"example.test/group1":26,"example.test/group2":26,"example.test/group3":26,"example.test/group4":26}
	total:=0
	var sharedWork *typedIRArchiveWorkBudget
	for _,module:=range p.archiveSource.pin.Modules{
		count,ok:=owners[module.Path]
		snapshot:=p.archiveSource.graph.capturedModules[module.Path]
		if !ok||len(module.Packages)!=count||snapshot==nil||snapshot.archiveH1!=module.Sum||snapshot.manifest==nil||
			snapshot.manifest.Language!=module.Language||snapshot.work==nil{
			t.Fatalf("different actual expanded selected owner %s",module.Path)
		}
		if sharedWork==nil{sharedWork=snapshot.work}else if snapshot.work!=sharedWork{t.Fatal("expanded selected owners did not share the same work budget")}
		total+=count
		delete(owners,module.Path)
	}
	if len(owners)!=0||total!=140||sharedWork==nil||sharedWork.compressedReads>=8*typedIRArchiveZipMax||sharedWork.retained>=typedIRArchiveSelectedBytesMax||sharedWork.extractedBytes>=8*typedIRArchiveZipMax{t.Fatal("different exact selected external owner roster or unspent actual work budget")}
	if err=p.checkSourceSnapshot();err!=nil{t.Fatalf("fresh independent expanded package graph recertification: %v",err)}
	raw,err:=p.archiveSource.sourceReceipt(p)
	var receipt struct{ ArchiveSourceModuleLimit int; Modules []typedIRArchivedModulePin }
	if err!=nil||json.Unmarshal(raw,&receipt)!=nil||receipt.ArchiveSourceModuleLimit!=24||len(receipt.Modules)!=7{t.Fatalf("expanded owner source receipt missing exact profile: %v",err)}
	if len(p.Compiler.files)!=0{t.Fatal("source-only archive selection wrote generated files")}
	for _,path:=range []string{out,report}{if _,err=os.Lstat(path);!os.IsNotExist(err){t.Fatalf("source-only fixture published %s",path)}}
}
