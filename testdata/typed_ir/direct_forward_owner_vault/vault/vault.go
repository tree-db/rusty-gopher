package vault

import "errors"

var ErrStopped = errors.New("vault stopped")
var ErrDisabled = errors.New("vault disabled")

type Options struct {
 Base byte
 Active bool
}

type Vault struct {
 rows [][]byte
 stopped bool
}

func Start(opts Options) (*Vault, error) {
 if !opts.Active { return nil, ErrDisabled }
 return &Vault{rows: [][]byte{{opts.Base,opts.Base+1},{},{opts.Base+2}}}, nil
}

func (v *Vault) Fetch(key []byte) ([]byte,error) {
 if v==nil || v.stopped { return nil, ErrStopped }
 index:=-1
 if key!=nil {
  if len(key)==0 {index=1} else if len(key)==1 && key[0]=='x' {index=0} else if len(key)==1 && key[0]=='y' {index=2}
 }
 if index<0{return nil,nil}
 row:=v.rows[index]
 out:=make([]byte,len(row))
 copy(out,row)
 return out,nil
}
func (v *Vault) Contains(key []byte) (bool,error) {
 if v==nil || v.stopped {return false,ErrStopped}
 if key==nil{return false,nil}
 return len(key)==0 || len(key)==1&&(key[0]=='x'||key[0]=='y'),nil
}
func (v *Vault) Shutdown() error {
 if v==nil||v.stopped{return nil}
 v.stopped=true
 return nil
}
