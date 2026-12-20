// SPDX-License-Identifier: MIT
import fs from 'node:fs';
import assert from 'node:assert/strict';
import {MercaturaError} from '../sdk/typescript/dist/esm/errors.js';
const cases=JSON.parse(fs.readFileSync(new URL('../sdk/go/errors/testdata/interop.json',import.meta.url),'utf8'));
for(const v of cases){const o=v.options,e=new MercaturaError(v.code,'secret-untrusted',{...(o.execution_state===undefined?{}:{executionState:o.execution_state}),...(o.core_rpc_code===undefined?{}:{coreRpcCode:o.core_rpc_code}),...(o.financially_sensitive===undefined?{}:{financiallySensitive:o.financially_sensitive})});assert.deepEqual(e.toJSON(),v.record);}
console.log(`PASS accepted TypeScript verifies ${cases.length} exact Python error records`);
