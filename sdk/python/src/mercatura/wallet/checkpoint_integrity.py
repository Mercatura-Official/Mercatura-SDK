# SPDX-License-Identifier: MIT
"""Atomic accidental-corruption detection, not protection from a compromised host."""
import hashlib
from mercatura.errors import WalletError


def digest(identity_payload,name,payload,revision):
    if type(identity_payload) is not str or len(identity_payload)>4096 or type(name) is not str or len(name)>128 or type(payload) is not bytes or len(payload)>16384 or type(revision) is not int or not 0<=revision<2**63:raise WalletError(6008)
    return hashlib.sha256(b'Mercatura/SDK6/SyncCursor/v1\0'+identity_payload.encode('ascii')+b'\0'+name.encode('ascii')+b'\0'+revision.to_bytes(8,'little')+payload).hexdigest()


def record(db,name):
    row=db.execute("SELECT CASE WHEN typeof(cursor)='blob' AND length(cursor)<=16384 THEN cursor ELSE NULL END,revision FROM wallet_checkpoints WHERE name=?",(name,)).fetchone()
    if row is None:raise WalletError(6008)
    identity=db.execute("SELECT CASE WHEN typeof(payload)='text' AND length(payload)<=4096 THEN payload ELSE NULL END FROM wallet_identity WHERE singleton=1").fetchone()
    if identity is None:raise WalletError(6008)
    checksum=digest(identity[0],name,row[0],row[1])
    db.execute('INSERT INTO wallet_cursor_integrity VALUES(?,?,?) ON CONFLICT(name) DO UPDATE SET digest=excluded.digest,revision=excluded.revision',(name,checksum,row[1]))


def verify(db,name,payload,revision):
    proof=db.execute("SELECT CASE WHEN typeof(digest)='text' AND length(digest)=64 THEN digest ELSE NULL END,revision FROM wallet_cursor_integrity WHERE name=?",(name,)).fetchone()
    identity=db.execute("SELECT CASE WHEN typeof(payload)='text' AND length(payload)<=4096 THEN payload ELSE NULL END FROM wallet_identity WHERE singleton=1").fetchone()
    if identity is None or proof!=(digest(identity[0],name,payload,revision),revision):raise WalletError(6008)
