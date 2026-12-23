package compiler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// The stock testing name/runtime adapter derives its normalization rules
// from the pinned Go library. This is provider source custody, not a
// predicate on an original user/test package's identity or source shape.
var typedIRTestingStockPins = []struct{ Path,Digest string }{
	{"testing/match.go","f28418759ed48c72821b5ecc3700041b74151108557618f50d355ea98a1bbebe"},
	{"testing/testing.go","bb48f8fd36ad46a7d67dfe720dd367a25cdac91739f568830d1b0863ae0255ce"},
	{"strconv/quote.go","6602960ec8777de9926c1d02fbf5cb0828d4aefa38083865f4af17b6892c09a2"},
}

func typedIRTestingProfile(goVersion,goRoot string)([]byte,error){
	if goVersion!="go1.26.3"||runtime.Version()!="go1.26.3"||!filepath.IsAbs(goRoot){
		return nil,fmt.Errorf("typed-ir testing adapter requires actual Go1.26.3 source and translator toolchain")
	}
	for _,pin:=range typedIRTestingStockPins{
		raw,err:=os.ReadFile(filepath.Join(goRoot,"src",filepath.FromSlash(pin.Path)))
		if err!=nil{return nil,err}
		if fmt.Sprintf("%x",sha256.Sum256(raw))!=pin.Digest{return nil,fmt.Errorf("typed-ir testing stock source differs: %s",pin.Path)}
	}
	data,err:=json.MarshalIndent(struct{
		Schema string `json:"schema"`
		GoVersion string `json:"go_version"`
		TranslatorVersion string `json:"translator_go_version"`
		Sources []struct{Path,Digest string} `json:"stock_sources"`
	}{"go2rust-testing-profile/v1",goVersion,runtime.Version(),typedIRTestingStockPins},"","  ")
	if err!=nil{return nil,err}
	return append(data,'\n'),nil
}
