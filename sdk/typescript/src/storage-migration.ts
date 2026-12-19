// SPDX-License-Identifier: MIT
/** Isolated Node migration program. No Python, network, wallet or signing work. */
import type{StoreSchema}from'./storage-schemas.js';
export interface MigrationInput{readonly filename:string;readonly kind:'wallet'|'exchange';readonly schema:StoreSchema;readonly statements:readonly string[];readonly identity:string|null;readonly policy:{readonly busyTimeoutMs:number;readonly cacheKiB:number;readonly maximumDatabaseBytes:string|null;};}
/** Self-contained after TypeScript emission; only this function is sent to Node. */
export function migrationProgram():void{
 const fs:typeof import('node:fs')=require('node:fs');const crypto:typeof import('node:crypto')=require('node:crypto');const sqlite:typeof import('node:sqlite')=require('node:sqlite');
 let db:import('node:sqlite').DatabaseSync|undefined;
 const bad=(code=5009):never=>{throw Object.assign(new Error('Migration failed'),{sdkCode:code});};
 try{
  const raw=fs.readFileSync(0,'utf8');if(Buffer.byteLength(raw)>4*1024*1024)bad(9008);const input=JSON.parse(raw) as MigrationInput;
  const meta=fs.lstatSync(input.filename);if(!meta.isFile()||meta.isSymbolicLink()||meta.uid!==process.getuid?.()||(meta.mode&0o077)!==0||meta.nlink!==1)bad(9011);
  const schema=input.schema,text=(i:number)=>{const s=input.statements[i];if(typeof s!=='string')return bad();return s;};
  db=new sqlite.DatabaseSync(input.filename,{allowExtension:false,enableDoubleQuotedStringLiterals:false,enableForeignKeyConstraints:true,timeout:input.policy.busyTimeoutMs});
  const after=fs.lstatSync(input.filename);if(meta.dev!==after.dev||meta.ino!==after.ino)bad(9011);
  const prepare=(s:string)=>{const p=db!.prepare(s);p.setReadBigInts(true);return p;};
  type Value=null|string|bigint|Uint8Array;type Row=Record<string,Value>;
  const one=(s:string,values:readonly Value[]=[]):Row|undefined=>prepare(s).get(...values) as Row|undefined;
  const run=(s:string,values:readonly Value[]=[])=>prepare(s).run(...values);
  const exec=(s:string)=>db!.exec(s);
  const scalar=(s:string):bigint=>{const r=one(s);const v=r?Object.values(r)[0]:null;if(typeof v!=='bigint')return bad();return v;};
  const canonical=(v:unknown):string=>{if(v===null)return'null';if(typeof v==='boolean')return v?'true':'false';if(typeof v==='bigint')return v.toString();if(typeof v==='number'){if(!Number.isSafeInteger(v))bad();return String(v);}if(typeof v==='string')return JSON.stringify(v).replace(/[\u007f-\uffff]/g,c=>'\\u'+c.charCodeAt(0).toString(16).padStart(4,'0'));if(Array.isArray(v))return'['+v.map(canonical).join(',')+']';if(v&&typeof v==='object')return'{'+Object.keys(v).sort().map(k=>canonical(k)+':'+canonical((v as Record<string,unknown>)[k])).join(',')+'}';return bad();};
  const digest=(v:unknown)=>crypto.createHash('sha256').update(canonical(v)).digest('hex');
  const name=(sql:string)=>sql.split(' ')[sql.startsWith('CREATE UNIQUE INDEX ')?3:2]!;
  const existing=(type:string|undefined)=>{const result=new Map<string,string>();const p=prepare("SELECT name,sql FROM sqlite_master WHERE sql IS NOT NULL AND name NOT LIKE 'sqlite_%'"+(type===undefined?'':' AND type=?'));for(const row of p.iterate(...(type===undefined?[]:[type]))){if(result.size>=1024||typeof row['name']!=='string'||typeof row['sql']!=='string'||row['sql'].length>65536)bad();result.set(row['name'] as string,row['sql'] as string);}return result;};
  const matches=(actual:Map<string,string>,expected:readonly string[])=>actual.size===expected.length&&expected.every(s=>actual.get(name(s))===s);
  const ensure=(sql:string,replace=false)=>{const kind=sql.split(' ')[1]!.toLowerCase()==='unique'?'index':sql.split(' ')[1]!.toLowerCase(),id=name(sql),old=one('SELECT sql FROM sqlite_master WHERE type=? AND name=?',[kind,id]);if(old===undefined)exec(sql);else if(old['sql']!==sql){if(!replace)bad();exec('DROP '+kind+' '+id);exec(sql);}};
  exec('PRAGMA trusted_schema=OFF; PRAGMA foreign_keys=ON; PRAGMA synchronous=FULL; PRAGMA journal_mode=DELETE; PRAGMA temp_store=FILE; PRAGMA cache_size=-'+input.policy.cacheKiB);
  const pageSize=scalar('PRAGMA page_size'),pageCount=scalar('PRAGMA page_count');const maximum=input.policy.maximumDatabaseBytes===null?4294967294n:BigInt(input.policy.maximumDatabaseBytes)/pageSize;if(pageCount>maximum)bad(9008);exec('PRAGMA max_page_count='+String(maximum<4294967294n?maximum:4294967294n));
  let version=Number(scalar('PRAGMA user_version'));if(input.kind==='wallet'&&version>0&&version<15)exec('PRAGMA foreign_keys=OFF; PRAGMA legacy_alter_table=ON');
  exec('BEGIN IMMEDIATE');version=Number(scalar('PRAGMA user_version'));const application=scalar('PRAGMA application_id');
  if(version<0||version>schema.version||(application!==BigInt(schema.application)&&!(version===0&&application===0n)))bad();
  const finalObjects=schema.objects.map(o=>({...o,sql:text(o.sql)})),finalTables=schema.tables.map(text);
  if(input.kind==='wallet'){
   const recordCursor=(key:string)=>{const row=one('SELECT cursor,revision FROM wallet_checkpoints WHERE name=?',[key]),identity=one('SELECT payload FROM wallet_identity WHERE singleton=1');if(!row||!(row['cursor']instanceof Uint8Array)||row['cursor'].length>16384||typeof row['revision']!=='bigint'||typeof identity?.['payload']!=='string')bad(6008);const revision=Buffer.alloc(8);revision.writeBigUInt64LE(row!['revision'] as bigint);const proof=crypto.createHash('sha256').update('Mercatura/SDK6/SyncCursor/v1\0').update(identity!['payload'] as string,'ascii').update('\0'+key+'\0','ascii').update(revision).update(row!['cursor'] as Uint8Array).digest('hex');run('INSERT INTO wallet_cursor_integrity VALUES(?,?,?) ON CONFLICT(name) DO UPDATE SET digest=excluded.digest,revision=excluded.revision',[key,proof,row!['revision']!]);};
   if(version===0){if(input.identity===null||existing(undefined).size)bad(6008);for(const o of finalObjects)if(o.type==='table')exec(o.sql);for(const o of finalObjects)if(o.type!=='table')exec(o.sql);run("INSERT INTO wallet_sync VALUES(1,'UNSYNCED',-1,NULL,0)");run("INSERT INTO wallet_balance_totals VALUES(1,'0','0','0','0','0','0','0',0)");run("INSERT INTO wallet_checkpoints VALUES('__sdk6_bootstrap',?,1,0)",[Buffer.from(canonical({address_after:0,address_target:0,output_after:0,output_target:0,done:true}))]);const identity=JSON.parse(input.identity!);run('INSERT INTO wallet_identity VALUES(1,?,?)',[identity.wallet_id,input.identity]);}
   else if(version<schema.version){
    const old=schema.history[String(version)];if(!old||!matches(existing(undefined),old.map(text)))bad();
    if(version<15){const v14=schema.history['14'];if(!v14)bad();for(const i of v14!.slice(old!.length))exec(text(i));
     const high=one("SELECT seq FROM sqlite_sequence WHERE name='wallet_addresses'"),max=scalar('SELECT coalesce(max(sequence),0) FROM wallet_addresses');if(max!==0n&&!high||high&&(typeof high['seq']!=='bigint'||high['seq']<max))bad(6008);
     exec('DROP TRIGGER address_no_update; DROP TRIGGER address_no_delete; ALTER TABLE wallet_addresses RENAME TO __sdk7_previous_addresses');const target=finalObjects.find(o=>o.name==='wallet_addresses');if(!target)bad();exec(target!.sql);exec('INSERT INTO wallet_addresses SELECT sequence,record_id,operation,key_sequence,address,script,origin FROM __sdk7_previous_addresses ORDER BY sequence');exec('DROP TABLE __sdk7_previous_addresses');for(const i of v14!){const sql=text(i);if(sql.startsWith('CREATE TRIGGER address_no_'))exec(sql);}
     if(high){const changed=run("UPDATE sqlite_sequence SET seq=? WHERE name='wallet_addresses'",[high['seq']!]);if(changed.changes===0||changed.changes===0n)run("INSERT INTO sqlite_sequence(name,seq) VALUES('wallet_addresses',?)",[high['seq']!]);}
    }
    const now=existing(undefined);for(const type of['table','index','trigger'])for(const o of finalObjects)if(o.type===type&&!now.has(o.name))exec(o.sql);
    if(version<6){if(version<5)run("INSERT INTO wallet_sync VALUES(1,'UNSYNCED',-1,NULL,0)");run("UPDATE wallet_sync SET state='UNSYNCED',revision=revision+1 WHERE singleton=1");run("INSERT INTO wallet_balance_totals VALUES(1,'0','0','0','0','0','0','0',0)");const addresses=scalar('SELECT coalesce(max(sequence),0) FROM wallet_addresses'),outputs=scalar('SELECT coalesce(max(sequence),0) FROM wallet_outputs'),done=addresses===0n&&outputs===0n;run("INSERT INTO wallet_checkpoints VALUES('__sdk6_bootstrap',?,?,0)",[Buffer.from(canonical({address_after:0,address_target:addresses,output_after:0,output_target:outputs,done})),done?1n:0n]);}
   }
   if(!matches(existing(undefined),finalObjects.map(o=>o.sql)))bad();
   const identity=one('SELECT id,payload FROM wallet_identity WHERE singleton=1');if(!identity||typeof identity['payload']!=='string'||identity['payload'].length>4096)bad(6008);if(input.identity!==null&&identity!['payload']!==input.identity)bad(6011);
   if(version<7)for(const key of['__sdk6_bootstrap','__sdk6_chain','__sdk6_reorg','__sdk6_mempool_transaction'])if(one('SELECT 1 FROM wallet_checkpoints WHERE name=?',[key]))recordCursor(key);
  }else{
   const actual=existing('table');if(version===0){if(actual.size)bad();for(const sql of finalTables)exec(sql);}else{const expected=version===schema.version?schema.tables:schema.history[String(version)];if(!expected||!matches(actual,expected.map(text)))bad();for(const sql of finalTables)if(!actual.has(name(sql)))exec(sql);if(version>=6&&version<=10)exec('ALTER TABLE ex_financial_ops ADD COLUMN reconciliation_epoch INTEGER NOT NULL DEFAULT 0');}
   if(!matches(existing('table'),finalTables))bad();
   for(const o of finalObjects)if(o.type==='index')ensure(o.sql);
   const oldNames=new Set(version===0?[]:(schema.history[String(version)]??schema.tables).map(i=>name(text(i))));
   for(const sql of finalTables){const table=name(sql);if(table==='ex_storage_counts')continue;if(version<9||version<schema.version&&!oldNames.has(table))run('INSERT INTO ex_storage_counts VALUES (?,(SELECT count(*) FROM '+table+'))',[table]);else if(!one('SELECT 1 FROM ex_storage_counts WHERE name=?',[table]))bad();}
   for(const o of finalObjects)if(o.type==='trigger'&&o.name.startsWith('ex_count_'))ensure(o.sql);
   if(version<10)run("INSERT INTO ex_event_sequence_guard VALUES (1,0,'READY')");
   if(version<11)run('INSERT INTO ex_wallet_financial_epochs SELECT instance,alias,0 FROM ex_wallets');
   const fields=['incoming','outgoing','credits','network_fees','customer_charges','customer_network','internal_incoming','internal_outgoing','withdrawal_fees','consolidation_fees','treasury_fees'],zero=Object.fromEntries(fields.map(k=>[k,'0']));
   if(version<12)run("INSERT INTO ex_recon_state(instance,alias,phase,cursor,digest,totals) SELECT instance,alias,'UNINITIALIZED','null','',? FROM ex_wallets",[canonical(zero)]);
   if(version<17){for(const row of prepare('SELECT instance,alias,phase,CASE WHEN length(totals)<=16384 THEN totals ELSE NULL END AS totals FROM ex_recon_state').iterate()){
    if(typeof row['totals']!=='string')bad();const totals=JSON.parse(row['totals'] as string) as Record<string,string>;const keys=Object.keys(totals);if(keys.length===fields.length&&fields.every(k=>Object.hasOwn(totals,k)))continue;if(keys.length!==6||!fields.slice(0,6).every(k=>Object.hasOwn(totals,k))||Object.values(totals).some(v=>typeof v!=='string'||!/^\d+$/.test(v)))bad();for(const key of fields)if(!Object.hasOwn(totals,key))totals[key]='0';const phase=row['phase']==='UNINITIALIZED'?'UNINITIALIZED':'DEPOSITS';run("UPDATE ex_recon_state SET phase=?,cursor='null',digest=?,totals=?,processed_revision=-1 WHERE instance=? AND alias=?",[phase,phase==='UNINITIALIZED'?'':digest([row['instance'],row['alias'],phase,null,totals]),canonical(totals),row['instance'] as string,row['alias'] as string]);
   }}
   for(const o of finalObjects)if(o.type==='trigger')ensure(o.sql,version<17&&['ex_recon_wallet','ex_recon_financial_update'].includes(o.name));
   if(version<10){exec('INSERT INTO ex_event_positions(sequence,event,instance) SELECT rowid,id,instance FROM ex_deposit_events ORDER BY rowid');for(const row of prepare('SELECT c.instance,c.id,coalesce(max(p.sequence),0) AS cursor FROM ex_event_consumers c LEFT JOIN ex_event_delivery d ON c.instance=d.instance AND c.id=d.consumer LEFT JOIN ex_event_positions p ON d.event=p.event GROUP BY c.instance,c.id').iterate()){
    const instance=row['instance'] as string,consumer=row['id'] as string,cursor=row['cursor'] as bigint;if(one('SELECT 1 FROM ex_event_positions p LEFT JOIN ex_event_delivery d ON p.instance=d.instance AND p.event=d.event AND d.consumer=? WHERE p.instance=? AND p.sequence<=? AND d.event IS NULL LIMIT 1',[consumer,instance,cursor]))bad();run('INSERT INTO ex_consumer_offsets VALUES (?,?,?,?)',[instance,consumer,cursor,digest([instance,consumer,cursor])]);
   }exec('INSERT INTO ex_replay_pending SELECT d.instance,d.event,p.sequence,count(*) FROM ex_event_delivery d JOIN ex_event_positions p ON d.event=p.event WHERE d.acknowledged=0 GROUP BY d.instance,d.event,p.sequence');}
  }
  if(one('PRAGMA foreign_key_check'))bad(6008);exec('PRAGMA application_id='+schema.application+'; PRAGMA user_version='+schema.version);exec('COMMIT');exec('PRAGMA legacy_alter_table=OFF; PRAGMA foreign_keys=ON');if(scalar('PRAGMA foreign_keys')!==1n)bad();db.close();db=undefined;process.stdout.write('{"ok":true}\n');
 }catch(error){try{db?.exec('ROLLBACK');}catch{}try{db?.close();}catch{}const code=error&&typeof error==='object'&&'sdkCode'in error&&typeof error.sdkCode==='number'?error.sdkCode:9011;process.stdout.write(JSON.stringify({code})+'\n');process.exitCode=1;}
}
