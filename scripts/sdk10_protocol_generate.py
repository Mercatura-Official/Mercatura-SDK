#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Generate exact embedded reference; --check verifies frozen input identity."""
import hashlib,sys,json
from pathlib import Path
root=Path(__file__).resolve().parents[1]
p=root/'specifications/PROTOCOL_CONSTANTS.json';raw=p.read_text()
assert '`'not in raw
text='// SPDX-License-Identifier: MIT\n// Code generated from specifications/PROTOCOL_CONSTANTS.json; DO NOT EDIT.\npackage reference\n\nconst SHA256 = "'+hashlib.sha256(p.read_bytes()).hexdigest()+'"\nconst JSON = `'+raw+'`\n'
data=json.loads(raw)
outputs={root/'sdk/go/internal/reference/protocol.go':text,
 root/'sdk/go/amounts/constants.go':'// SPDX-License-Identifier: MIT\n// Code generated from specifications/PROTOCOL_CONSTANTS.json; DO NOT EDIT.\npackage amounts\n\n// MaxMoney bounds individual amounts and transaction totals, not lifetime supply.\nconst MaxMoney int64 = '+data['currency']['max_money_base_units']+'\n',
 root/'sdk/go/addresses/constants.go':'// SPDX-License-Identifier: MIT\n// Code generated from specifications/PROTOCOL_CONSTANTS.json; DO NOT EDIT.\npackage addresses\n\nconst charset = "'+data['address_encoding']['charset']+'"\nconst checksumConstant uint32 = '+str(data['address_encoding']['bech32m_checksum_constant'])+'\n'}
for out,text in outputs.items():
 if '--check'in sys.argv: assert out.read_text()==text,str(out)
 else:out.write_text(text)
