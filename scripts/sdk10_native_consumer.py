#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Prepare an isolated offline Go module consumer; never execute financial work."""
import hashlib,json,shutil
from pathlib import Path
ROOT=Path(__file__).resolve().parents[1]
OUT=ROOT/'.qualification/sdk10/native/consumer'
MODULE='git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go'
def main():
 if OUT.exists():raise SystemExit('Preserve prior consumer evidence: choose a new context explicitly')
 OUT.mkdir(parents=True)
 shutil.copytree(ROOT/'sdk/go',OUT/'sdk')
 consumer=OUT/'application';consumer.mkdir()
 (consumer/'go.mod').write_text('module sdk10-native-consumer\n\ngo 1.25.0\n\nrequire '+MODULE+' v0.0.0\n\nreplace '+MODULE+' => ../sdk\n')
 code=r'''// SPDX-License-Identifier: MIT
package consumer_test
import(
 "bytes"
 "context"
 "errors"
 "os"
 "testing"
 crypto "@MODULE@/crypto"
 sdk "@MODULE@/errors"
 "@MODULE@/native"
 "@MODULE@/network"
 "@MODULE@/rpc"
)
func TestIsolatedPublicNativeConsumer(t *testing.T){
 if !native.Available(){
  if _,e:=crypto.Open(context.Background(),crypto.Config{});!errors.Is(e,sdk.DEPENDENCY_UNAVAILABLE){t.Fatal(e)}
  return
 }
 l,e:=crypto.Open(context.Background(),crypto.Config{Path:os.Getenv("SDK10_NATIVE_TEST_LIBRARY")});if e!=nil{t.Fatal(e)};defer l.Close()
 seed,e:=l.GenerateMasterSeed(context.Background(),crypto.SecretOptions{});if e!=nil{t.Fatal(e)};defer seed.Close()
 profile,e:=network.New(network.Regtest,network.Options{});if e!=nil{t.Fatal(e)}
 genesis,e:=crypto.GenesisFromNetwork(profile);if e!=nil{t.Fatal(e)}
 secret,public,e:=seed.DeriveMercaWeave(context.Background(),genesis,0,0,0,crypto.SecretOptions{});if e!=nil{t.Fatal(e)};defer secret.Close();defer public.Close()
 nonce,e:=seed.AddressNonce(context.Background(),genesis,0,0,0,0);if e!=nil{t.Fatal(e)}
 commitment,e:=public.MercaWeaveCommitment(context.Background(),genesis,nonce);if e!=nil||len(commitment)!=32{t.Fatal(e)}
 message:=[]byte("owned external Go consumer");signature,e:=secret.Sign(context.Background(),message,nil);if e!=nil{t.Fatal(e)}
 if ok,e:=public.Verify(context.Background(),message,signature,nil);e!=nil||!ok{t.Fatal(e)}
 record,e:=seed.ExportPortable(context.Background(),genesis,crypto.PortableSeed,&crypto.SeedMetadata{},true);if e!=nil{t.Fatal(e)}
 restored,_,e:=l.ImportPortable(context.Background(),record,genesis,crypto.PortableSeed,crypto.SecretOptions{});if e!=nil{t.Fatal(e)};defer restored.Close()
 restoredRecord,e:=restored.ExportPortable(context.Background(),genesis,crypto.PortableSeed,&crypto.SeedMetadata{},true);if e!=nil||!bytes.Equal(record,restoredRecord){t.Fatal(e)}
}
func TestRPCOnlyPublicConsumer(t *testing.T){
 credentials,e:=rpc.NewCredentials("owned-consumer","synthetic-test-password");if e!=nil{t.Fatal(e)}
 if _,e=rpc.StaticCredentials(credentials);e!=nil{t.Fatal(e)}
 var client *rpc.Client;if client.FinanciallyReady(){t.Fatal("zero transport grants authority")}
 var seed native.MasterSeed;if e=seed.Close();e!=nil{t.Fatal(e)}
}
'''.replace('@MODULE@',MODULE)
 (consumer/'consumer_test.go').write_text(code)
 files={str(p.relative_to(OUT/'sdk')):hashlib.sha256(p.read_bytes()).hexdigest()for p in(OUT/'sdk').rglob('*')if p.is_file()}
 (OUT/'INPUT_MANIFEST.json').write_text(json.dumps(files,indent=2)+'\n')
 print('PASS prepared isolated copied module and public native/RPC consumers; execution pending')
if __name__=='__main__':main()
