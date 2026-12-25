package relay

import "example.com/relayresourceprobe/vault"

func Read(v *vault.Vault,key string)([]byte,error){
 alias:=v
 return alias.Fetch([]byte(key))
}
func Chain(v *vault.Vault,key string)([]byte,error){
 return Read(v,key)
}
func Edge(v *vault.Vault,which int)([]byte,error){
 if which==0{return v.Fetch(nil)}
 if which==1{return v.Fetch([]byte{})}
 return v.Fetch([]byte{0xff,0})
}
func Seen(v *vault.Vault,key string)(bool,error){
 return v.Contains([]byte(key))
}
func SeenEdge(v *vault.Vault,which int)(bool,error){
 if which==0{return v.Contains(nil)}
 if which==1{return v.Contains([]byte{})}
 return v.Contains([]byte{0xff,0})
}
