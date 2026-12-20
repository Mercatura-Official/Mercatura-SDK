#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Generate cgo dispatch only from the unchanged reviewed native ABI; no crypto."""
import hashlib,json,re,sys,subprocess
from pathlib import Path
ROOT=Path(__file__).resolve().parents[1]
HEADER=ROOT/'native/include/mercatura/mercatura.h';ABI=ROOT/'docs/implementation/sdk7/SDK7_CURRENT_ABI.json';OUT=ROOT/'sdk/go/native'
def generate():
 raw=HEADER.read_bytes();assert hashlib.sha256(raw).hexdigest()=='8a3a8561a8ca3288279d343ac4aef0668ccb2e81ac4a246a231fff18f74f5137'
 functions=json.loads(ABI.read_text())['functions'];assert len(functions)==48
 for f in functions:assert f"{f['return_type']} {f['name']}({f['parameters']})"in raw.decode()
 caps={f['name']:f.get('requires_capability',32 if f['name']=='mca_master_seed_keypair'else 0)for f in functions}
 h=['// Code generated from SDK7_CURRENT_ABI.json; DO NOT EDIT.','// SPDX-License-Identifier: MIT','#ifndef MCA_GO_BRIDGE_H','#define MCA_GO_BRIDGE_H','#include "mercatura.h"','#include <stdlib.h>','#include <string.h>','#include <dlfcn.h>',
 'typedef struct m_go_library {void *object;']
 for f in functions:h.append(f"  {f['return_type']} (*{f['name']})({f['parameters']});")
 h+=['} m_go_library;', 'typedef union {mca_master_seed_t *seed;mca_secret_key_t *secret;mca_public_key_t *public_key;mca_wallet_key_t *wallet;} m_go_created;',
 'typedef struct {uintptr_t handles[2];m_go_created created[2];const uint8_t *input[4];size_t length[4];uint32_t number[5],result_number[3];uint8_t *output;size_t capacity,written;uint8_t metadata[12];} m_go_request;',
 'static uintptr_t m_go_created_id(m_go_request *r,int index,int kind){switch(kind){case 1:return(uintptr_t)r->created[index].seed;case 2:return(uintptr_t)r->created[index].secret;case 3:return(uintptr_t)r->created[index].public_key;case 4:return(uintptr_t)r->created[index].wallet;default:return 0;}}',
 'static void m_go_clear(void *p,size_t n){if(p){volatile unsigned char *v=p;while(n--)*v++=0;}}',
 'static void m_go_free(void *p,size_t n){if(p){m_go_clear(p,n);free(p);}}',
 'static void *m_go_copy(const void *p,size_t n){if(!n)return NULL;void *copy=malloc(n);if(copy)memcpy(copy,p,n);return copy;}',
 'static m_go_request *m_go_request_new(void){return calloc(1,sizeof(m_go_request));}',
 'static void m_go_request_free(m_go_request *r){if(!r)return;for(size_t i=0;i<4;i++)m_go_free((void*)r->input[i],r->length[i]);m_go_free(r->output,r->capacity);m_go_free(r,sizeof(*r));}',
 'static void m_go_close(m_go_library *l){if(l){if(l->object)dlclose(l->object);m_go_free(l,sizeof(*l));}}',
 'static m_go_library *m_go_open(const char *path,uint32_t *status){m_go_library *l=calloc(1,sizeof(*l));if(!l){*status=9007;return NULL;}l->object=dlopen(path,RTLD_NOW|RTLD_LOCAL);if(!l->object){*status=7001;m_go_close(l);return NULL;}']
 for f in functions:h.append(f'  {{void *symbol=dlsym(l->object,"{f["name"]}");_Static_assert(sizeof(symbol)==sizeof(l->{f["name"]}),"POSIX function-pointer representation required");memcpy(&l->{f["name"]},&symbol,sizeof(symbol));}}')
 h+=['  if(!l->mca_get_abi_version||!l->mca_get_capabilities||!l->mca_get_library_version||l->mca_get_abi_version()!=65536){*status=5007;m_go_close(l);return NULL;}','  uint64_t caps=l->mca_get_capabilities();']
 for f in functions:
  cap=caps[f['name']];cond=f'((caps&UINT64_C({cap}))==UINT64_C({cap}))&&'if cap else''
  h.append(f'  if({cond}!l->{f["name"]}){{*status=5007;m_go_close(l);return NULL;}}')
 h+=['  const char *version=l->mca_get_library_version();if(!version||!strnlen(version,129)||strnlen(version,129)>128){*status=5007;m_go_close(l);return NULL;}','  *status=0;return l;}','static uint32_t m_go_abi(m_go_library *l){return l->mca_get_abi_version();}','static uint64_t m_go_capabilities(m_go_library *l){return l->mca_get_capabilities();}','static const char *m_go_version(m_go_library *l){return l->mca_get_library_version();}','static uint32_t m_go_dispatch(m_go_library *l,int op,m_go_request *r){switch(op){']
 go=['// SPDX-License-Identifier: MIT','// Code generated from SDK7_CURRENT_ABI.json; DO NOT EDIT.','package native','type operation uint8','const (']
 for index,f in enumerate(functions):
  name=f['name'];go.append(f' op_{name} operation = {index+1}')
  if name.startswith('mca_get_')and name!='mca_get_domain':continue
  args=[];inp=-1;handle=created=num=result_num=0
  for parameter in f['parameters'].split(','):
   parameter=parameter.strip();kind,param=re.fullmatch(r'(.*?)\s+(\w+)',parameter).groups();kind=kind.strip()
   if 'mca_'in kind and '**'in kind:
    member={'mca_master_seed_t**':'seed','mca_secret_key_t**':'secret','mca_public_key_t**':'public_key','mca_wallet_key_t**':'wallet'}[kind]
    args.append(f'&r->created[{created}].{member}');created+=1
   elif 'mca_'in kind and '*'in kind:args.append(f'({kind})r->handles[{handle}]');handle+=1
   elif kind=='const uint8_t*':inp+=1;args.append(f'r->input[{inp}]')
   elif kind=='uint8_t*':args.append('r->metadata'if param=='metadata'else'r->output')
   elif kind=='uint32_t*':args.append(f'&r->result_number[{result_num}]');result_num+=1
   elif kind=='size_t*':args.append('&r->written')
   elif kind=='uint32_t':args.append(f'r->number[{num}]');num+=1
   elif kind=='size_t':
    if param=='metadata_capacity':args.append('sizeof(r->metadata)')
    elif param in ('capacity','output_length'):args.append('r->capacity')
    elif inp>=0:args.append(f'r->length[{inp}]')
    else:args.append('r->capacity')
   elif parameter=='void':pass
   else:raise RuntimeError(parameter)
  assert inp<4 and handle<=2 and created<=2 and num<=5 and result_num<=3
  call=f'l->{name}('+','.join(args)+')'
  expression=call+';return 0;'if f['return_type']=='void'else'return '+call+';'
  h.append(f'case {index+1}:if(!l->{name})return 5004;{expression}')
 h+=['default:return 5004;}}','#endif','']
 go+=[')','var operationInputKinds=map[operation][]kind{']
 for f in functions:
  kinds=[]
  for parameter in f['parameters'].split(','):
   match=re.match(r'const (mca_(?:master_seed|secret_key|public_key|wallet_key)_t)\* ',parameter.strip())
   if match:kinds.append({'mca_master_seed_t':'seedKind','mca_secret_key_t':'secretKind','mca_public_key_t':'publicKind','mca_wallet_key_t':'walletKind'}[match[1]])
  if kinds:go.append(' op_'+f['name']+': {'+','.join(kinds)+'},')
 go+=['}','var operationOutputKinds=map[operation][]kind{']
 for f in functions:
  kinds=[]
  for parameter in f['parameters'].split(','):
   match=re.match(r'(mca_(?:master_seed|secret_key|public_key|wallet_key)_t)\*\* ',parameter.strip())
   if match:kinds.append({'mca_master_seed_t':'seedKind','mca_secret_key_t':'secretKind','mca_public_key_t':'publicKind','mca_wallet_key_t':'walletKind'}[match[1]])
  if kinds:go.append(' op_'+f['name']+': {'+','.join(kinds)+'},')
 go+=['}','']
 go_bytes=subprocess.run([str(ROOT/'.qualification/sdk10/toolchains/go1.27.5/go/bin/gofmt')],input=('\n'.join(go)).encode(),capture_output=True,check=True).stdout
 products={OUT/'mercatura.h':raw,OUT/'bridge.h':('\n'.join(h)).encode(),OUT/'operations.go':go_bytes}
 for p,data in products.items():
  if '--check'in sys.argv:assert p.read_bytes()==data,str(p)
  else:p.write_bytes(data)
 print('PASS reviewed48-entry cgo dispatch/header projection; no native source or artifact changes')
if __name__=='__main__':generate()
