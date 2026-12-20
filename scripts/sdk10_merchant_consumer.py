#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Isolated copied-module consumer. Reference-language tools never enter runtime."""
import datetime,hashlib,json,os,shutil,subprocess
from pathlib import Path
ROOT=Path(__file__).resolve().parents[1];OUT=ROOT/'.qualification/sdk10/merchant/consumer-attempt1';MODULE='git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go'
MAIN=r'''package main
import("context";"fmt";"os";"path/filepath";"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/addresses";"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/amounts";"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/exchange";"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/merchant";"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/network")
func run()error{
 ctx:=context.Background();profile,e:=network.New(network.Regtest,network.Options{});if e!=nil{return e};a,e:=addresses.New(profile,2,make([]byte,32));if e!=nil{return e};value,e:=amounts.Parse("90071992547409.93");if e!=nil{return e};uri,e:=merchant.NewPaymentURI(a,&value,"owned isolated consumer","MercaWeave groups require original ownership",[]string{"amount"});if e!=nil{return e};parsed,e:=merchant.ParsePaymentURI(uri.Text(),profile);if e!=nil{return e};exact,present:=parsed.Amount();if !present||exact.Units()!=9007199254740993{return fmt.Errorf("exact consumer amount changed")}
 if len(os.Args)>1&&os.Args[1]=="storage"{
  if len(os.Args)!=3{return fmt.Errorf("owned runtime directory required")};dir,e:=os.MkdirTemp(os.Args[2],"owned-runtime-");if e!=nil{return e};owner,e:=exchange.OpenStore(ctx,filepath.Join(dir,"exchange.sqlite"),exchange.StoragePolicy{});if e!=nil{return e};defer owner.Close();identity,e:=exchange.NewIdentity("owned-isolated-consumer",profile);if e!=nil{return e};store,e:=merchant.NewStore(ctx,owner,identity);if e!=nil{return e};if e=store.Register(ctx,"public-merchant",nil,true);e!=nil{return e};binding,e:=merchant.NewWalletBinding("watch",profile,merchant.WatchOnlyWallet,"public-original-owner",[]string{"monitor"});if e!=nil{return e};if e=store.BindWallet(ctx,"public-merchant",binding,true);e!=nil{return e};processor,e:=merchant.NewProcessor(store,"owned-gateway");if e!=nil{return e};if _,e=processor.Configure(ctx,"public-merchant",merchant.ProcessorPolicy{Mode:merchant.WatchOnlyGateway},true);e!=nil{return e};if _,e=processor.AssignWallet(ctx,"public-merchant","watch",[]string{"monitor"},true);e!=nil{return e};admin,e:=merchant.NewAccessAdmin(processor);if e!=nil{return e};client,e:=admin.Grant(ctx,"public-merchant","reader","original-grant",[]merchant.Permission{merchant.Read},true);if e!=nil{return e};invoices,e:=client.Invoices(ctx,"",1);if e!=nil||len(invoices)!=0{return fmt.Errorf("isolated public read failed: %w",e)};if e=admin.Revoke(ctx,"public-merchant","reader","original-grant",true);e!=nil{return e};if _,e=client.Invoices(ctx,"",1);e==nil{return fmt.Errorf("revoked isolated grant accepted")}
 }
 fmt.Println("PASS isolated Go merchant consumer; exact URI/public scopes; no application subprocesses or financial action");return nil
}
func main(){if e:=run();e!=nil{fmt.Fprintln(os.Stderr,e);os.Exit(1)}}
'''
def sha(path):return hashlib.sha256(path.read_bytes()).hexdigest()
def main():
 OUT.mkdir(mode=0o700,parents=True,exist_ok=False);shutil.copytree(ROOT/'sdk/go',OUT/'sdk');(OUT/'main.go').write_text(MAIN);(OUT/'go.mod').write_text('module owned.mercatura/merchant-consumer\n\ngo 1.25.0\n\nrequire '+MODULE+' v0.0.0\n\nreplace '+MODULE+' => ./sdk\n')
 inputs={str(p.relative_to(ROOT)):sha(p)for p in sorted((ROOT/'sdk/go').rglob('*'))if p.is_file()};(OUT/'INPUT_MANIFEST.json').write_text(json.dumps(inputs,indent=2,sort_keys=True)+'\n')
 for cgo in ('1','0'):
  env={**os.environ,'CGO_ENABLED':cgo,'GOPROXY':'off','GOSUMDB':'off','GOWORK':'off'};binary=OUT/('consumer-cgo'+cgo)
  with (OUT/('build-cgo'+cgo+'.log')).open('w')as stream:subprocess.run([str(ROOT/'scripts/sdk10_go.sh'),'build','-C',str(OUT),'-o',str(binary),'.'],env=env,check=True,stdout=stream,stderr=subprocess.STDOUT)
  args=[str(binary)]+(['storage',str(OUT)]if cgo=='1'else[])
  with (OUT/('execution-cgo'+cgo+'.log')).open('w')as stream:subprocess.run(args,env={**env,'PATH':'/nonexistent'},check=True,stdout=stream,stderr=subprocess.STDOUT)
 with (OUT/'module-cgo0.jsonl').open('w')as stream:subprocess.run([str(ROOT/'scripts/sdk10_go.sh'),'test','-C',str(OUT/'sdk'),'-json','./...'],env={**os.environ,'CGO_ENABLED':'0','GOPROXY':'off','GOSUMDB':'off','GOWORK':'off'},check=True,stdout=stream,stderr=subprocess.STDOUT)
 (OUT/'RESULT.json').write_text(json.dumps(dict(status='PASS',utc=datetime.datetime.now(datetime.timezone.utc).isoformat(),module=MODULE,source_files=len(inputs),cgo1_runtime='SQLite scopes/revocation and exact URI',cgo0_runtime='exact URI/public metadata with no native operation',application_path='/nonexistent',runtime_subprocess_dependencies=[],native_installation_claim='Existing required native library remains explicit; no engine is bundled or dynamically installed by consumer',external_go_modules=[]),indent=2)+'\n');print('PASS isolated current copied-module Go merchant consumers CGO1/0')
if __name__=='__main__':main()
