#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Fresh isolated public Go exchange consumer; no application subprocess helper."""
import hashlib,json,shutil
from pathlib import Path
ROOT=Path(__file__).resolve().parents[1];OUT=ROOT/'.qualification/sdk10/exchange/consumer'
MODULE='git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go'
if OUT.exists():raise SystemExit('Preserve previous consumer context')
OUT.mkdir(mode=0o700,parents=True);shutil.copytree(ROOT/'sdk/go',OUT/'sdk')
app=OUT/'application';app.mkdir(mode=0o700)
(app/'go.mod').write_text('module sdk10-exchange-consumer\n\ngo 1.25.0\n\nrequire '+MODULE+' v0.0.0\n\nreplace '+MODULE+' => ../sdk\n')
code=r'''// SPDX-License-Identifier: MIT
package consumer_test
import("context";"encoding/json";"errors";"os";"path/filepath";"testing";
 "@MODULE@/amounts";sdk "@MODULE@/errors";"@MODULE@/events";"@MODULE@/exchange";"@MODULE@/network";"@MODULE@/rpc")
func TestIsolatedPublicExchangeApplication(t *testing.T){
 ctx:=context.Background();profile,e:=network.New(network.Regtest,network.Options{MercaWeave:&network.Activation{Scheduled:true,Height:0}});if e!=nil{t.Fatal(e)}
 policy,e:=(exchange.ConfirmationPolicy{}).Record();if e!=nil||policy["confirmations"]!=int64(24){t.Fatal(e)}
 units,_:=amounts.New(9007199254740993);fee,_:=amounts.New(5);members:=[]exchange.FeeMember{{OperationID:"a",Amount:units},{OperationID:"b",Amount:units},{OperationID:"c",Amount:units}};shares,e:=exchange.AllocateNetworkFee(fee,members,"equal");if e!=nil||shares["a"].Units()!=2||shares["b"].Units()!=2||shares["c"].Units()!=1{t.Fatal(e)}
 identity,e:=exchange.NewIdentity("isolated-exchange",profile);if e!=nil{t.Fatal(e)};root:=os.Getenv("SDK10_CONSUMER_OWNED_ROOT");if !filepath.IsAbs(root){t.Fatal("persistent private fixture required")}
 store,e:=exchange.OpenStore(ctx,filepath.Join(root,"exchange.sqlite"),exchange.StoragePolicy{});if errors.Is(e,sdk.DEPENDENCY_UNAVAILABLE){return};if e!=nil{t.Fatal(e)};defer store.Close()
 if e=store.BindInstance(ctx,identity);e!=nil{t.Fatal(e)};if e=store.BindNode(ctx,identity.InstanceID(),exchange.NodeBinding{NodeID:"owned-node",Host:"127.0.0.1",Port:58875,Scheme:"http",Network:profile});e!=nil{t.Fatal(e)}
 op,e:=store.RecordOperation(ctx,identity.InstanceID(),"owned-node","local-original","observation",map[string]any{"exact_units":units.Units()});if e!=nil||op.State()!="REQUESTED"{t.Fatal(e)}
 claim,e:=store.Claim(ctx,identity.InstanceID(),op.ID());if e!=nil{t.Fatal(e)};if _,e=store.Claim(ctx,identity.InstanceID(),op.ID());!errors.Is(e,sdk.DUPLICATE_OPERATION){t.Fatal("duplicate operation",e)};if e=store.CompleteLocal(ctx,identity.InstanceID(),claim);e!=nil{t.Fatal(e)}
 endpoint,e:=rpc.NewEndpoint(profile,rpc.EndpointOptions{PrivateTunnel:true});if e!=nil{t.Fatal(e)};stream,e:=events.StreamIdentity(endpoint,"owned-source","owned-stream");if e!=nil{t.Fatal(e)};eventPath:=filepath.Join(root,"events.sqlite");eventStore,e:=events.OpenStore(ctx,eventPath,stream,events.StoragePolicy{});if e!=nil{t.Fatal(e)}
 if e=eventStore.Subscribe(ctx,"first");e!=nil{t.Fatal(e)};if e=eventStore.Subscribe(ctx,"second");e!=nil{t.Fatal(e)};snapshot,e:=eventStore.Snapshot(ctx);if e!=nil{t.Fatal(e)};if e=eventStore.Commit(ctx,snapshot,[]events.PendingEvent{{Type:"BLOCK_CONNECTED",Payload:map[string]any{"exact_units":json.Number("9007199254740993"),"height":1}}});e!=nil{t.Fatal(e)};original,e:=eventStore.Read(ctx,"first",1);if e!=nil||len(original)!=1{t.Fatal(e)};if e=eventStore.Close();e!=nil{t.Fatal(e)}
 reopened,e:=events.OpenStore(ctx,eventPath,stream,events.StoragePolicy{});if e!=nil{t.Fatal(e)};defer reopened.Close();again,e:=reopened.Read(ctx,"first",1);if e!=nil||len(again)!=1||!again[0].Replay||again[0].ID!=original[0].ID||string(again[0].ExactBody())!=string(original[0].ExactBody()){t.Fatal("original restart event",e)};payload,e:=again[0].Payload();if e!=nil||payload["exact_units"]!=json.Number("9007199254740993"){t.Fatal("exact integer",e)};if e=reopened.Acknowledge(ctx,"first",again[0].Sequence);e!=nil{t.Fatal(e)};other,e:=reopened.Read(ctx,"second",1);if e!=nil||len(other)!=1{t.Fatal("independent consumer",e)}
}
'''.replace('@MODULE@',MODULE)
(app/'consumer_test.go').write_text(code)
(OUT/'INPUT_MANIFEST.json').write_text(json.dumps({str(p.relative_to(OUT/'sdk')):hashlib.sha256(p.read_bytes()).hexdigest()for p in(OUT/'sdk').rglob('*')if p.is_file()},indent=2,sort_keys=True)+'\n')
print('PASS isolated copied module and public exchange/event consumer prepared; execution pending')
