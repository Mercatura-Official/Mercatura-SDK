#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Transfer exact accepted journal DDL; not an application runtime dependency."""
import hashlib,json,subprocess,sys
from pathlib import Path
root=Path(__file__).resolve().parents[1];sys.path.insert(0,str(root/'sdk/python/src'))
from mercatura.transactions.journal import SubmissionJournal as J
values=[J._operations_schema,J._recovery_schema,J._capacity_schema,*J._auxiliary]
text='// SPDX-License-Identifier: MIT\n// Code generated from accepted Python journal schema3; DO NOT EDIT.\npackage transactions\n\nvar journalSchema=[]string{\n'+''.join(json.dumps(v)+',\n'for v in values)+'}\n\nconst journalSchemaSourceSHA256="'+hashlib.sha256((root/'sdk/python/src/mercatura/transactions/journal.py').read_bytes()).hexdigest()+'"\n'
text=subprocess.check_output([str(root/'.qualification/sdk10/toolchains/go1.27.5/go/bin/gofmt')],input=text,text=True)
p=root/'sdk/go/transactions/journal_schema.go'
if '--check'in sys.argv:assert p.read_text()==text
else:p.write_text(text)
