package main

import (
 "errors"
 "example.com/relayresourceprobe/relay"
 "example.com/relayresourceprobe/vault"
)

func main(){
 disabled,err:=vault.Start(vault.Options{Base:3,Active:false})
 println("disabled",disabled==nil,errors.Is(err,vault.ErrDisabled),errors.Is(err,vault.ErrStopped))
 var nilVault *vault.Vault
 _,nilErr:=relay.Chain(nilVault,"x")
 nilSeen,nilSeenErr:=relay.SeenEdge(nilVault,1)
 println("nil-owner",nilVault.Shutdown()==nil,errors.Is(nilErr,vault.ErrStopped),nilSeen,errors.Is(nilSeenErr,vault.ErrStopped))
 first,firstErr:=vault.Start(vault.Options{Base:101,Active:true})
 second,secondErr:=vault.Start(vault.Options{Base:113,Active:true})
 alias:=first
 println("owners",firstErr==nil,secondErr==nil,first==alias,first==second)
 original,originalErr:=relay.Chain(alias,"x")
 println("first",originalErr==nil,original!=nil,len(original),cap(original),int(original[0]),int(original[1]))
 original[0]=199
 again,againErr:=relay.Chain(first,"x")
 println("fresh",againErr==nil,int(again[0]),&original[0]==&again[0])
 empty,emptyErr:=relay.Edge(first,1)
 missing,missingErr:=relay.Edge(first,0)
 hasEmpty,hasEmptyErr:=relay.SeenEdge(alias,1)
 hasMissing,hasMissingErr:=relay.SeenEdge(alias,0)
 println("empty-missing",emptyErr==nil,empty!=nil,len(empty),cap(empty),missingErr==nil,missing==nil,hasEmpty,hasEmptyErr==nil,hasMissing,hasMissingErr==nil)
 raw,rawErr:=relay.Edge(alias,2)
 rawSeen,rawSeenErr:=relay.SeenEdge(alias,2)
 println("raw-miss",raw==nil,rawErr==nil,rawSeen,rawSeenErr==nil)
 last,lastErr:=relay.Chain(alias,"y")
 println("last",lastErr==nil,len(last),int(last[0]))
 closed:=first.Shutdown();closedAlias:=alias.Shutdown()
 closedRead,closedErr:=relay.Chain(alias,"x")
 closedSeen,closedSeenErr:=relay.Seen(first,"x")
 println("retired",closed==nil,closedAlias==nil,closedRead==nil,errors.Is(closedErr,vault.ErrStopped),closedSeen,errors.Is(closedSeenErr,vault.ErrStopped))
 remain,remainErr:=relay.Chain(second,"x")
 println("independent",remainErr==nil,int(remain[0]),second.Shutdown()==nil)
 println("root-identity",errors.Is(errors.New("vault stopped"),vault.ErrStopped))
}
