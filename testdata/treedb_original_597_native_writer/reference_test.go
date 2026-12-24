package writerfixture

// Native-only fixture support. The writer itself is the authenticated
// original source prefix emitted into writer_test.go. This helper never
// opens a TreeDB reader, writes a value, or invents reference values.
import (
	"bufio"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

const (
	dbDirectoryVariable = "TREEDB_ORIGINAL_WRITER_DB_DIR"
	referenceVariable = "TREEDB_ORIGINAL_WRITER_REFERENCE"
	referenceHeader = "TREEDB_ORIGINAL_597_REFERENCE_V1\t597\n"
)

func canonicalAbsolute(t *testing.T, path string) string {
	t.Helper()
	if path == "" || !filepath.IsAbs(path) || filepath.Clean(path) != path {
		t.Fatalf("missing or noncanonical fixture path: %q", path)
	}
	return path
}

func originalWriterDirectory(t *testing.T) string {
	t.Helper()
	dir := canonicalAbsolute(t, os.Getenv(dbDirectoryVariable))
	actual,err := filepath.EvalSymlinks(dir)
	if err != nil || actual != dir {
		t.Fatalf("different physical original writer directory: %q: %v", dir, err)
	}
	info,err := os.Lstat(dir)
	if err != nil || !info.IsDir() {
		t.Fatalf("original writer directory must be an actual directory: %q: %v", dir, err)
	}
	entries,err := os.ReadDir(dir)
	if err != nil || len(entries) != 0 {
		t.Fatalf("original writer directory must be fresh and empty: %q: %v", dir, err)
	}
	referencePath(t)
	// Deliberate single source substitution: unlike t.TempDir(), this
	// already exclusive directory belongs to the outer fixture freezer;
	// the ordinary original writer still closes its real database.
	return dir
}

func referencePath(t *testing.T) string {
	t.Helper()
	dir := canonicalAbsolute(t, os.Getenv(dbDirectoryVariable))
	dest := canonicalAbsolute(t, os.Getenv(referenceVariable))
	if rel,err := filepath.Rel(dir,dest); err != nil || rel == "." ||
		(rel != ".." && !strings.HasPrefix(rel,".."+string(filepath.Separator))) {
		t.Fatalf("original reference must be separate from database directory: %q", dest)
	}
	parent := filepath.Dir(dest)
	actual,err := filepath.EvalSymlinks(parent)
	if err != nil || actual != parent {
		t.Fatalf("different physical reference parent: %q: %v", parent, err)
	}
	info,err := os.Lstat(parent)
	if err != nil || !info.IsDir() {
		t.Fatalf("missing reference parent directory: %q: %v", parent, err)
	}
	if _,err = os.Lstat(dest); !os.IsNotExist(err) {
		t.Fatalf("reference output must be new: %q: %v", dest, err)
	}
	return dest
}

func emitOriginalWriterReference(t *testing.T, expected map[string][]byte) {
	t.Helper()
	// Independent count/key-census sanity, not a value generator. The
	// record payload below is the original writer's own actual expected
	// map, after exactly its 600 Set and three Delete operations.
	deleted := map[string]bool{
		"alpha/0005":true, "beta/0042":true, "gamma/0199":true,
	}
	if len(expected)!=597 { t.Fatalf("different original live reference size: %d",len(expected)) }
	empty := 0
	keys := make([]string,0,len(expected))
	for _,prefix := range []string{"alpha","beta","gamma"} {
		for i:=0;i<200;i++ {
			key := fmt.Sprintf("%s/%04d",prefix,i)
			value,found := expected[key]
			if deleted[key] {
				if found { t.Fatalf("original reference retains deleted key %q",key) }
				continue
			}
			if !found || value==nil {
				t.Fatalf("missing original key or nil live reference value: %q",key)
			}
			if len(value)==0 { empty++ }
			keys=append(keys,key)
		}
	}
	if len(keys)!=len(expected)||empty!=149 {
		t.Fatalf("different original complete key/non-nil empty reference census: %d/%d",len(keys),empty)
	}
	sort.Strings(keys)
	dest:=referencePath(t)
	f,err:=os.OpenFile(dest,os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600)
	if err!=nil{t.Fatalf("create separate original writer reference: %v",err)}
	out:=bufio.NewWriter(f)
	if _,err=out.WriteString(referenceHeader);err!=nil {
		f.Close()
		t.Fatalf("write original writer reference header: %v",err)
	}
	for _,key:=range keys {
		value:=expected[key]
		marker:=0
		if value==nil{marker=1}
		// Tabs preserve a distinct empty hex-encoded value field.
		// Encode actual bytes, not a textual interpretation of values.
		if _,err=fmt.Fprintf(out,"%s\t%s\t%d\n",hex.EncodeToString([]byte(key)),
			hex.EncodeToString(value),marker);err!=nil{
			f.Close()
			t.Fatalf("write original reference record: %v",err)
		}
	}
	if err=out.Flush();err!=nil{f.Close();t.Fatalf("flush separate original reference: %v",err)}
	if err=f.Sync();err!=nil{f.Close();t.Fatalf("sync separate original reference: %v",err)}
	if err=f.Close();err!=nil{t.Fatalf("close separate original reference: %v",err)}
}
