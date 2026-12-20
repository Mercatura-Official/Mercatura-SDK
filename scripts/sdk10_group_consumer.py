#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Prepare a fresh isolated public Go MercaWeave consumer; no application helpers."""
import hashlib,json,shutil
from pathlib import Path
ROOT=Path(__file__).resolve().parents[1]
OUT=ROOT/'.qualification/sdk10/mercaweave/consumer'
MODULE='git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go'
if OUT.exists():raise SystemExit('Preserve prior consumer; select a new qualification context')
OUT.mkdir(parents=True,mode=0o700);shutil.copytree(ROOT/'sdk/go',OUT/'sdk')
app=OUT/'application';app.mkdir(mode=0o700)
(app/'go.mod').write_text('module sdk10-group-consumer\n\ngo 1.25.0\n\nrequire '+MODULE+' v0.0.0\n\nreplace '+MODULE+' => ../sdk\n')
code=r'''// SPDX-License-Identifier: MIT
package consumer_test
import("bytes";"context";"errors";"fmt";"os";"path/filepath";"testing";
 "@MODULE@/addresses";"@MODULE@/amounts";sdk "@MODULE@/errors";"@MODULE@/identifiers";
 "@MODULE@/native";"@MODULE@/network";"@MODULE@/mercaweave";"@MODULE@/psbt";"@MODULE@/transactions/wire";"@MODULE@/wallet")
func TestIsolatedPublicMercaWeaveApplication(t *testing.T){
 ctx:=context.Background();profile,e:=network.New(network.Regtest,network.Options{MercaWeave:&network.Activation{Scheduled:true,Height:0}});if e!=nil{t.Fatal(e)}
 exact,e:=amounts.New(9007199254740993);if e!=nil||exact.Units()!=9007199254740993{t.Fatal("exact amount",e)}
 member,e:=mercaweave.NewMember(0,bytes.Repeat([]byte{1},1952),bytes.Repeat([]byte{2},32));if e!=nil||member.InputIndex()!=0{t.Fatal(e)}
 if !native.Available(){if _,e=native.Open(ctx,native.Config{});!errors.Is(e,sdk.DEPENDENCY_UNAVAILABLE){t.Fatal(e)};return}
 root:=os.Getenv("SDK10_CONSUMER_OWNED_ROOT");if !filepath.IsAbs(root){t.Fatal("owned persistent directory required")}
 library,e:=native.Open(ctx,native.Config{Path:os.Getenv("SDK10_WALLET_NATIVE_LIBRARY")});if e!=nil{t.Fatal(e)};defer library.Close()
 password:=[]byte("owned isolated group password");owned,e:=wallet.CreateEncrypted(ctx,filepath.Join(root,"offline.sqlite"),profile,password,library,wallet.OfflineSigner,wallet.EncryptedOptions{});if e!=nil{t.Fatal(e)}
 database,e:=owned.Database();if e!=nil{t.Fatal(e)};groups,e:=wallet.NewGroupManager(database,wallet.GroupManagerOptions{Wallet:owned});if e!=nil{t.Fatal(e)}
 if _,e=groups.Create(ctx,"locked",wallet.GroupCreateOptions{Authorize:true});!errors.Is(e,sdk.WALLET_LOCKED){t.Fatal("creation unlocked",e)}
 if e=owned.Unlock(ctx,password);e!=nil{t.Fatal(e)};group,e:=groups.Create(ctx,"original-group",wallet.GroupCreateOptions{Authorize:true});if e!=nil{t.Fatal(e)}
 manager,e:=wallet.NewGroupAddressManager(groups);if e!=nil{t.Fatal(e)};a,e:=manager.Allocate(ctx,"original-customer-a",group,true);if e!=nil{t.Fatal(e)};b,e:=manager.Allocate(ctx,"original-customer-b",group,true);if e!=nil{t.Fatal(e)}
 again,e:=manager.Allocate(ctx,"original-customer-a",group,true);if e!=nil||again.Record().RecordID!=a.Record().RecordID{t.Fatal("permanent group issuance",e)}
 previous:=make([]wire.Transaction,2);inputs:=make([]wire.Input,2);members:=make([]mercaweave.Member,2)
 for i,receive:=range []wallet.GroupAddress{a,b}{address,e:=addresses.Parse(receive.Address(),profile);if e!=nil{t.Fatal(e)};foreign,_:=identifiers.ParseTransactionID(fmt.Sprintf("%064x",800+i));input,_:=wire.NewInput(identifiers.Outpoint{Transaction:foreign},0xffffffff,nil,nil);funded,_:=amounts.New(10000);output,_:=wire.NewRecipient(address,funded);previous[i],e=wire.Unsigned(profile,[]wire.Input{input},[]wire.Recipient{output},0);if e!=nil{t.Fatal(e)};inputs[i],e=wire.NewInput(identifiers.Outpoint{Transaction:previous[i].ID()},0xffffffff,nil,nil);if e!=nil{t.Fatal(e)};members[i],e=mercaweave.NewMember(uint32(i),group.Record().PublicKey,receive.Nonce());if e!=nil{t.Fatal(e)}}
 destination,_:=addresses.New(profile,2,bytes.Repeat([]byte{0x74},32));units,_:=amounts.New(9997);recipient,_:=wire.NewRecipient(destination,units);unsigned,e:=wire.Unsigned(profile,inputs,[]wire.Recipient{recipient,recipient},0);if e!=nil{t.Fatal(e)}
 container,e:=psbt.PrepareGrouped(unsigned,previous,members,[][]byte{nil,nil});if e!=nil{t.Fatal(e)}
 maximum,_:=amounts.New(100);rate,_:=amounts.NewFeeRate(1,100);limits,_:=amounts.NewFeeLimits(maximum,rate);controller,e:=wallet.NewGroupPSBTController(groups,100);if e!=nil{t.Fatal(e)}
 ticket,e:=controller.Approve(ctx,"explicit-group-offline",container,[]wire.Recipient{recipient,recipient},wallet.PSBTApproveOptions{Limits:limits},true);if e!=nil{t.Fatal(e)}
 signed,e:=controller.Sign(ctx,ticket,true,false);if e!=nil{t.Fatal(e)};raw,e:=signed.FinalizeGrouped(ctx,library,profile,100,psbt.FinalizeOptions{Limits:limits});if e!=nil{t.Fatal(e)}
 state,e:=wallet.NewStateStore(database);if e!=nil{t.Fatal(e)};evidence,found,e:=state.SignedEvidence(ctx,ticket.Operation);if e!=nil||!found||!bytes.Equal(raw,evidence.Raw()){t.Fatal("original group evidence",e)}
 records,e:=groups.PublicRecords(ctx,true);if e!=nil||len(records.Entries())!=64{t.Fatal(e)};if e=records.VerifyPublic(ctx,library);e!=nil{t.Fatal(e)}
 receipt,e:=wallet.CreateBackup(ctx,owned,filepath.Join(root,"group.backup"),password,wallet.BackupOptions{},true);if e!=nil{t.Fatal(e)}
 restored,e:=wallet.RestoreBackup(ctx,receipt.Path,filepath.Join(root,"restored"),password,profile,library,wallet.RestoreBackupOptions{},true);if e!=nil{t.Fatal(e)};db,e:=wallet.OpenDatabase(ctx,filepath.Join(restored,"wallet.sqlite"),wallet.StoragePolicy{});if e!=nil{t.Fatal(e)};custody,e:=wallet.OpenEncrypted(ctx,db,library,wallet.EncryptedOptions{});if e!=nil{t.Fatal(e)};if e=custody.Unlock(ctx,password);e!=nil{t.Fatal(e)};recovered,e:=wallet.NewGroupManager(db,wallet.GroupManagerOptions{Wallet:custody});if e!=nil{t.Fatal(e)}
 if _,e=recovered.Create(ctx,"held",wallet.GroupCreateOptions{Authorize:true});!errors.Is(e,sdk.ACCOUNTING_INCOMPLETE){t.Fatal("restore granted issuance",e)}
 if e=custody.Close();e!=nil{t.Fatal(e)};if e=owned.Close();e!=nil{t.Fatal(e)};if library.Resources().LiveHandles!=0{t.Fatal("consumer leaked native custody")}
}
'''.replace('@MODULE@',MODULE)
(app/'consumer_test.go').write_text(code)
(OUT/'INPUT_MANIFEST.json').write_text(json.dumps({str(p.relative_to(OUT/'sdk')):hashlib.sha256(p.read_bytes()).hexdigest()for p in(OUT/'sdk').rglob('*')if p.is_file()},indent=2,sort_keys=True)+'\n')
print('PASS isolated copied Go group module/public consumer prepared; runtime qualification pending')
