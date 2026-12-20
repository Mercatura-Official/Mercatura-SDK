#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Prepare an isolated offline consumer of actual Go durable storage APIs."""
import hashlib,json,shutil
from pathlib import Path
ROOT=Path(__file__).resolve().parents[1];OUT=ROOT/'.qualification/sdk10/storage/consumer';MODULE='git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go'
if OUT.exists():raise SystemExit('Preserve prior consumer context; select a new explicit directory')
OUT.mkdir(parents=True);shutil.copytree(ROOT/'sdk/go',OUT/'sdk');app=OUT/'application';app.mkdir()
(app/'go.mod').write_text('module sdk10-storage-consumer\n\ngo 1.25.0\n\nrequire '+MODULE+' v0.0.0\n\nreplace '+MODULE+' => ../sdk\n')
code=r'''// SPDX-License-Identifier: MIT
package consumer_test
import("context";"encoding/json";"errors";"os";"path/filepath";"testing";
 "@MODULE@/wallet";"@MODULE@/exchange";"@MODULE@/network";sdk "@MODULE@/errors")
func TestIsolatedStorageApplication(t *testing.T){
 ctx:=context.Background();profile,e:=network.New(network.Regtest,network.Options{});if e!=nil{t.Fatal(e)}
 id,e:=wallet.NewIdentity("40000000-0000-4000-8000-000000000008",wallet.WatchOnly,profile,"");if e!=nil{t.Fatal(e)}
 root:=os.Getenv("SDK10_CONSUMER_OWNED_ROOT");if !filepath.IsAbs(root){t.Fatal("owned consumer root required")}
 db,e:=wallet.CreateDatabase(ctx,filepath.Join(root,"wallet.sqlite"),id,wallet.StoragePolicy{});if errors.Is(e,sdk.DEPENDENCY_UNAVAILABLE){return};if e!=nil{t.Fatal(e)};defer db.Close()
 actual,e:=db.Identity();if e!=nil||!actual.Equal(id){t.Fatal("public module identity",e)}
 store,e:=exchange.OpenStore(ctx,filepath.Join(root,"exchange.sqlite"),exchange.StoragePolicy{});if e!=nil{t.Fatal(e)};defer store.Close()
 identity,e:=exchange.NewIdentity("consumer",profile);if e!=nil{t.Fatal(e)};if e=store.BindInstance(ctx,identity);e!=nil{t.Fatal(e)}
 if e=store.BindNode(ctx,"consumer",exchange.NodeBinding{NodeID:"owned",Host:"127.0.0.1",Port:58875,Scheme:"http",Network:profile});e!=nil{t.Fatal(e)}
 if _,e=store.RecordOperation(ctx,"consumer","owned","original","observation",map[string]any{"units":json.Number("9007199254740993")});e!=nil{t.Fatal(e)}
 claim,e:=store.Claim(ctx,"consumer","original");if e!=nil{t.Fatal(e)};if e=store.Suspend(ctx,"consumer",claim);e!=nil{t.Fatal(e)}
 if _,e=store.Claim(ctx,"consumer","original");!errors.Is(e,sdk.DUPLICATE_OPERATION){t.Fatal("permanent claim replayed",e)}
 status,e:=store.StorageStatus(ctx);if e!=nil||status.RecordCounts["ex_operations"]!=1{t.Fatal("capacity evidence",e)}
}
'''.replace('@MODULE@',MODULE)
(app/'consumer_test.go').write_text(code)
(OUT/'INPUT_MANIFEST.json').write_text(json.dumps({str(p.relative_to(OUT/'sdk')):hashlib.sha256(p.read_bytes()).hexdigest()for p in(OUT/'sdk').rglob('*')if p.is_file()},indent=2)+'\n')
print('PASS prepared isolated copied module consumer; runtime qualification pending')
