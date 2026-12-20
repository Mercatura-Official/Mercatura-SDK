#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Prepare an isolated consumer using only the exported Go wallet interfaces."""
import hashlib,json,shutil
from pathlib import Path
ROOT=Path(__file__).resolve().parents[1]
OUT=ROOT/'.qualification/sdk10/wallet/consumer'
MODULE='git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go'
if OUT.exists():raise SystemExit('Preserve prior isolated consumer; select a new explicit context')
OUT.mkdir(parents=True,mode=0o700);shutil.copytree(ROOT/'sdk/go',OUT/'sdk')
app=OUT/'application';app.mkdir(mode=0o700)
(app/'go.mod').write_text('module sdk10-independent-consumer\n\ngo 1.25.0\n\nrequire '+MODULE+' v0.0.0\n\nreplace '+MODULE+' => ../sdk\n')
code=r'''// SPDX-License-Identifier: MIT
package consumer_test
import("bytes";"context";"errors";"fmt";"os";"path/filepath";"testing";
 "@MODULE@/addresses";"@MODULE@/amounts";sdk "@MODULE@/errors";"@MODULE@/identifiers";
 "@MODULE@/native";"@MODULE@/network";"@MODULE@/psbt";"@MODULE@/transactions/wire";"@MODULE@/wallet")
func TestIsolatedIndependentWalletApplication(t *testing.T){
 ctx:=context.Background();profile,e:=network.New(network.Regtest,network.Options{});if e!=nil{t.Fatal(e)}
 amount,e:=amounts.New(9007199254740993);if e!=nil||amount.Units()!=9007199254740993{t.Fatal("exact public amount",e)}
 if !native.Available(){
  if _,e=native.Open(ctx,native.Config{});!errors.Is(e,sdk.DEPENDENCY_UNAVAILABLE){t.Fatal(e)}
  var empty wallet.Encrypted;if _,e=empty.Database();!errors.Is(e,sdk.WALLET_NOT_LOADED){t.Fatal(e)}
  return
 }
 root:=os.Getenv("SDK10_CONSUMER_OWNED_ROOT");if !filepath.IsAbs(root){t.Fatal("owned persistent directory required")}
 library,e:=native.Open(ctx,native.Config{Path:os.Getenv("SDK10_WALLET_NATIVE_LIBRARY")});if e!=nil{t.Fatal(e)};defer library.Close()
 password:=[]byte("owned isolated synthetic offline fixture password")
 owned,e:=wallet.CreateEncrypted(ctx,filepath.Join(root,"offline.sqlite"),profile,password,library,wallet.OfflineSigner,wallet.EncryptedOptions{});if e!=nil{t.Fatal(e)}
 database,e:=owned.Database();if e!=nil{t.Fatal(e)};manager,e:=wallet.NewAddressManager(database,owned);if e!=nil{t.Fatal(e)}
 if _,e=manager.Allocate(ctx,"locked",wallet.DeriveOptions{});!errors.Is(e,sdk.WALLET_LOCKED){t.Fatal("creation unlocked",e)}
 if e=owned.Unlock(ctx,password);e!=nil{t.Fatal(e)}
 receive,e:=manager.Allocate(ctx,"receive",wallet.DeriveOptions{});if e!=nil{t.Fatal(e)}
 again,e:=manager.Allocate(ctx,"receive",wallet.DeriveOptions{});if e!=nil||again.RecordID!=receive.RecordID{t.Fatal("permanent issuance",e)}
 address,e:=addresses.Parse(receive.Address,profile);if e!=nil{t.Fatal(e)}
 foreign,e:=identifiers.ParseTransactionID(fmt.Sprintf("%064x",123));if e!=nil{t.Fatal(e)}
 input,_:=wire.NewInput(identifiers.Outpoint{Transaction:foreign},0xffffffff,nil,nil)
 funded,_:=amounts.New(10000);output,_:=wire.NewRecipient(address,funded)
 previous,e:=wire.Unsigned(profile,[]wire.Input{input},[]wire.Recipient{output},0);if e!=nil{t.Fatal(e)}
 destination,_:=addresses.New(profile,2,bytes.Repeat([]byte{91},32));units,_:=amounts.New(4997);recipient,_:=wire.NewRecipient(destination,units)
 spend,_:=wire.NewInput(identifiers.Outpoint{Transaction:previous.ID()},0xffffffff,nil,nil)
 unsigned,e:=wire.Unsigned(profile,[]wire.Input{spend},[]wire.Recipient{recipient,recipient},0);if e!=nil{t.Fatal(e)}
 container,e:=psbt.PrepareStandard(unsigned,[]wire.Transaction{previous},nil);if e!=nil{t.Fatal(e)}
 maximum,_:=amounts.New(100);rate,_:=amounts.NewFeeRate(1,100);limits,_:=amounts.NewFeeLimits(maximum,rate)
 controller,e:=wallet.NewPSBTController(database,owned);if e!=nil{t.Fatal(e)}
 ticket,e:=controller.Approve(ctx,"explicit-offline",container,[]wire.Recipient{recipient,recipient},wallet.PSBTApproveOptions{Limits:limits},true);if e!=nil{t.Fatal(e)}
 signed,e:=controller.Sign(ctx,ticket,true,false);if e!=nil{t.Fatal(e)}
 raw,e:=signed.FinalizeStandard(ctx,library,profile,psbt.FinalizeOptions{Limits:limits});if e!=nil{t.Fatal(e)}
 state,e:=wallet.NewStateStore(database);if e!=nil{t.Fatal(e)};evidence,found,e:=state.SignedEvidence(ctx,ticket.Operation);if e!=nil||!found||!bytes.Equal(raw,evidence.Raw()){t.Fatal("exact signed evidence",e)}
 receipt,e:=wallet.CreateBackup(ctx,owned,filepath.Join(root,"wallet.backup"),password,wallet.BackupOptions{},true);if e!=nil{t.Fatal(e)}
 restored,e:=wallet.RestoreBackup(ctx,receipt.Path,filepath.Join(root,"restored"),password,profile,library,wallet.RestoreBackupOptions{},true);if e!=nil{t.Fatal(e)}
 reopened,e:=wallet.OpenDatabase(ctx,filepath.Join(restored,"wallet.sqlite"),wallet.StoragePolicy{});if e!=nil{t.Fatal(e)}
 custody,e:=wallet.OpenEncrypted(ctx,reopened,library,wallet.EncryptedOptions{});if e!=nil{t.Fatal(e)}
 if e=custody.Unlock(ctx,password);e!=nil{t.Fatal(e)}
 if _,e=custody.Derive(ctx,"must-hold",wallet.DeriveOptions{});!errors.Is(e,sdk.ACCOUNTING_INCOMPLETE){t.Fatal("restore readiness",e)}
 if e=custody.Close();e!=nil{t.Fatal(e)};if e=owned.Close();e!=nil{t.Fatal(e)}
 if library.Resources().LiveHandles!=0{t.Fatal("application leaked native custody")}
}
'''.replace('@MODULE@',MODULE)
(app/'consumer_test.go').write_text(code)
(OUT/'INPUT_MANIFEST.json').write_text(json.dumps({str(p.relative_to(OUT/'sdk')):hashlib.sha256(p.read_bytes()).hexdigest()for p in(OUT/'sdk').rglob('*')if p.is_file()},indent=2)+'\n')
print('PASS isolated module consumer prepared; execution pending')
