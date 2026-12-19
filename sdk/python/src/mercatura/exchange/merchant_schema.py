# SPDX-License-Identifier: MIT
"""Additive merchant metadata in the existing exchange journal, not wallet custody."""
MERCHANT_SCHEMA=(
    'CREATE TABLE m_merchants (instance TEXT NOT NULL REFERENCES ex_instances(id), id TEXT NOT NULL, identity TEXT NOT NULL, retired INTEGER NOT NULL DEFAULT 0 CHECK(retired IN (0,1)), PRIMARY KEY(instance,id))',
    'CREATE TABLE m_wallets (instance TEXT NOT NULL, merchant TEXT NOT NULL, id TEXT NOT NULL, genesis TEXT NOT NULL, source TEXT NOT NULL UNIQUE, binding TEXT NOT NULL, PRIMARY KEY(instance,merchant,id), FOREIGN KEY(instance,merchant) REFERENCES m_merchants(instance,id))',
    "CREATE TABLE m_allocations (instance TEXT NOT NULL, merchant TEXT NOT NULL, invoice TEXT NOT NULL, order_ref TEXT NOT NULL, wallet TEXT NOT NULL, request TEXT NOT NULL, operation TEXT NOT NULL UNIQUE, token TEXT NOT NULL, reserved_at INTEGER NOT NULL CHECK(reserved_at>=0), state TEXT NOT NULL CHECK(state IN ('CLAIMED','READY','RECONCILIATION_REQUIRED')), PRIMARY KEY(instance,merchant,invoice), UNIQUE(instance,merchant,order_ref), FOREIGN KEY(instance,merchant,wallet) REFERENCES m_wallets(instance,merchant,id))",
    'CREATE TABLE m_addresses (instance TEXT NOT NULL, merchant TEXT NOT NULL, invoice TEXT NOT NULL, genesis TEXT NOT NULL, script TEXT NOT NULL, address TEXT NOT NULL, evidence TEXT NOT NULL, PRIMARY KEY(instance,merchant,invoice), UNIQUE(genesis,script), FOREIGN KEY(instance,merchant,invoice) REFERENCES m_allocations(instance,merchant,invoice))',
    'CREATE TABLE m_invoices (instance TEXT NOT NULL, merchant TEXT NOT NULL, id TEXT NOT NULL, terms TEXT NOT NULL, state TEXT NOT NULL, revision INTEGER NOT NULL DEFAULT 0, PRIMARY KEY(instance,merchant,id), FOREIGN KEY(instance,merchant,id) REFERENCES m_addresses(instance,merchant,invoice))',
    'CREATE TABLE m_receipts (sequence INTEGER PRIMARY KEY AUTOINCREMENT, instance TEXT NOT NULL, merchant TEXT NOT NULL, invoice TEXT NOT NULL, genesis TEXT NOT NULL, txid TEXT NOT NULL, vout INTEGER NOT NULL, units INTEGER NOT NULL CHECK(units>0), script TEXT NOT NULL, original TEXT NOT NULL, observation TEXT NOT NULL, UNIQUE(genesis,txid,vout), FOREIGN KEY(instance,merchant,invoice) REFERENCES m_invoices(instance,merchant,id))',
    'CREATE TABLE m_effects (sequence INTEGER PRIMARY KEY AUTOINCREMENT, instance TEXT NOT NULL, merchant TEXT NOT NULL, invoice TEXT NOT NULL, id TEXT NOT NULL UNIQUE, kind TEXT NOT NULL, details TEXT NOT NULL, FOREIGN KEY(instance,merchant,invoice) REFERENCES m_invoices(instance,merchant,id))',
    'CREATE TABLE m_refunds (instance TEXT NOT NULL, merchant TEXT NOT NULL, id TEXT NOT NULL, invoice TEXT NOT NULL, details TEXT NOT NULL, state TEXT NOT NULL, engine_operation TEXT NOT NULL UNIQUE, PRIMARY KEY(instance,merchant,id), FOREIGN KEY(instance,merchant,invoice) REFERENCES m_invoices(instance,merchant,id))',
    'CREATE TABLE m_outbox (sequence INTEGER PRIMARY KEY AUTOINCREMENT, instance TEXT NOT NULL, merchant TEXT NOT NULL, event TEXT NOT NULL UNIQUE, kind TEXT NOT NULL, body TEXT NOT NULL, published INTEGER NOT NULL DEFAULT 0 CHECK(published IN (0,1)), UNIQUE(instance,merchant,event), FOREIGN KEY(instance,merchant) REFERENCES m_merchants(instance,id))',
    'CREATE TABLE m_delivery (instance TEXT NOT NULL, merchant TEXT NOT NULL, subscription TEXT NOT NULL, event TEXT NOT NULL, state TEXT NOT NULL, attempts INTEGER NOT NULL DEFAULT 0 CHECK(attempts BETWEEN 0 AND 6), details TEXT NOT NULL, PRIMARY KEY(instance,merchant,subscription,event), FOREIGN KEY(instance,merchant,event) REFERENCES m_outbox(instance,merchant,event), FOREIGN KEY(instance,merchant) REFERENCES m_merchants(instance,id))',
    'CREATE TABLE m_checkpoints (instance TEXT NOT NULL, merchant TEXT NOT NULL, name TEXT NOT NULL, revision INTEGER NOT NULL DEFAULT 0, value TEXT NOT NULL, PRIMARY KEY(instance,merchant,name), FOREIGN KEY(instance,merchant) REFERENCES m_merchants(instance,id))',
)
MERCHANT_INDEXES=(
    'CREATE INDEX m_checkpoint_lookup ON m_checkpoints(instance,name,merchant)',
    'CREATE INDEX m_refund_invoice ON m_refunds(instance,merchant,invoice,id)',
    'CREATE INDEX m_receipt_invoice ON m_receipts(instance,merchant,invoice,sequence)',
    'CREATE INDEX m_effect_invoice ON m_effects(instance,merchant,invoice,sequence)',
    'CREATE INDEX m_outbox_scope ON m_outbox(instance,merchant,sequence)',
    'CREATE INDEX m_outbox_pending ON m_outbox(instance,merchant,published,sequence)',
    'CREATE INDEX m_delivery_pending ON m_delivery(instance,merchant,subscription,state,event)',
)
MERCHANT_GUARDS=[]
for table in ('m_wallets','m_addresses','m_effects'):
    for action in ('UPDATE','DELETE'):
        MERCHANT_GUARDS.append(f"CREATE TRIGGER {table}_immutable_{action.lower()} BEFORE {action} ON {table} BEGIN SELECT RAISE(ABORT,'permanent merchant evidence'); END")
for table in ('m_merchants','m_allocations','m_invoices','m_receipts','m_refunds','m_outbox'):
    MERCHANT_GUARDS.append(f"CREATE TRIGGER {table}_retain BEFORE DELETE ON {table} BEGIN SELECT RAISE(ABORT,'permanent merchant identity'); END")
MERCHANT_GUARDS += [
    "CREATE TRIGGER m_merchant_identity BEFORE UPDATE OF instance,id,identity ON m_merchants BEGIN SELECT RAISE(ABORT,'immutable merchant'); END",
    "CREATE TRIGGER m_merchant_retired BEFORE UPDATE OF retired ON m_merchants WHEN NEW.retired<OLD.retired BEGIN SELECT RAISE(ABORT,'retired merchant'); END",
    "CREATE TRIGGER m_allocation_terms BEFORE UPDATE OF instance,merchant,invoice,order_ref,wallet,request,operation,token,reserved_at ON m_allocations BEGIN SELECT RAISE(ABORT,'immutable allocation'); END",
    "CREATE TRIGGER m_invoice_terms BEFORE UPDATE OF instance,merchant,id,terms ON m_invoices BEGIN SELECT RAISE(ABORT,'immutable invoice'); END",
    "CREATE TRIGGER m_receipt_terms BEFORE UPDATE OF instance,merchant,invoice,genesis,txid,vout,units,script,original ON m_receipts BEGIN SELECT RAISE(ABORT,'immutable receipt'); END",
    "CREATE TRIGGER m_refund_terms BEFORE UPDATE OF instance,merchant,id,invoice,details,engine_operation ON m_refunds BEGIN SELECT RAISE(ABORT,'immutable refund'); END",
    "CREATE TRIGGER m_outbox_terms BEFORE UPDATE OF instance,merchant,event,kind,body ON m_outbox BEGIN SELECT RAISE(ABORT,'immutable event'); END",
]
MERCHANT_GUARDS=tuple(MERCHANT_GUARDS)

MERCHANT_SCHEMA_V18=MERCHANT_SCHEMA
MERCHANT_ACCOUNTING_SCHEMA=(
    "CREATE TABLE m_totals (instance TEXT NOT NULL, merchant TEXT NOT NULL, invoice TEXT NOT NULL, observed TEXT NOT NULL DEFAULT '0', confirmed TEXT NOT NULL DEFAULT '0', accounted TEXT NOT NULL DEFAULT '0', unknown INTEGER NOT NULL DEFAULT 0 CHECK(typeof(unknown)='integer' AND unknown>=0), PRIMARY KEY(instance,merchant,invoice), FOREIGN KEY(instance,merchant,invoice) REFERENCES m_invoices(instance,merchant,id))",
    "CREATE TABLE m_receipt_projections (receipt INTEGER PRIMARY KEY REFERENCES m_receipts(sequence), source TEXT NOT NULL, proven INTEGER NOT NULL CHECK(proven IN (0,1)), confirmed TEXT NOT NULL, unknown INTEGER NOT NULL CHECK(unknown IN (0,1)), tip TEXT)",
)
MERCHANT_SCHEMA=MERCHANT_SCHEMA_V18+MERCHANT_ACCOUNTING_SCHEMA
MERCHANT_GUARDS=MERCHANT_GUARDS+(
    "CREATE TRIGGER m_outbox_sequence_immutable BEFORE UPDATE OF sequence ON m_outbox BEGIN SELECT RAISE(ABORT,'permanent merchant event sequence'); END",
    "CREATE TRIGGER m_projection_retain BEFORE DELETE ON m_receipt_projections BEGIN SELECT RAISE(ABORT,'permanent receipt projection'); END",
)

MERCHANT_INDEXES=MERCHANT_INDEXES+(
    'CREATE INDEX m_projection_unknown ON m_receipt_projections(source,unknown,receipt)',
)

MERCHANT_SCHEMA_V19=MERCHANT_SCHEMA
MERCHANT_SETTLEMENT_SCHEMA=(
    "CREATE TABLE m_settlements (receipt INTEGER PRIMARY KEY REFERENCES m_receipts(sequence), source TEXT NOT NULL, required_height INTEGER CHECK(required_height IS NULL OR required_height>=0), eligible INTEGER NOT NULL CHECK(eligible IN (0,1)), state TEXT NOT NULL, revision INTEGER NOT NULL CHECK(revision>=0), evidence TEXT NOT NULL)",
    "CREATE TABLE m_settlement_work (receipt INTEGER PRIMARY KEY REFERENCES m_receipts(sequence), source TEXT NOT NULL)",
    "CREATE TABLE m_settlement_totals (instance TEXT NOT NULL, merchant TEXT NOT NULL, invoice TEXT NOT NULL, units TEXT NOT NULL, PRIMARY KEY(instance,merchant,invoice), FOREIGN KEY(instance,merchant,invoice) REFERENCES m_invoices(instance,merchant,id))",
)
MERCHANT_SCHEMA=MERCHANT_SCHEMA_V19+MERCHANT_SETTLEMENT_SCHEMA
MERCHANT_INDEXES=MERCHANT_INDEXES+(
    'CREATE INDEX m_projection_source ON m_receipt_projections(source,receipt)',
    'CREATE INDEX m_settlement_queue ON m_settlement_work(source,receipt)',
    'CREATE INDEX m_settlement_due ON m_settlements(source,eligible,required_height,receipt)',
)
MERCHANT_GUARDS=MERCHANT_GUARDS+(
    "CREATE TRIGGER m_settlement_identity BEFORE UPDATE OF receipt,source ON m_settlements BEGIN SELECT RAISE(ABORT,'permanent settlement identity'); END",
    "CREATE TRIGGER m_settlement_retain BEFORE DELETE ON m_settlements BEGIN SELECT RAISE(ABORT,'permanent settlement evidence'); END",
    "CREATE TRIGGER m_settlement_totals_retain BEFORE DELETE ON m_settlement_totals BEGIN SELECT RAISE(ABORT,'permanent settlement projection'); END",
)

MERCHANT_SCHEMA_V20=MERCHANT_SCHEMA
MERCHANT_HANDLING_SCHEMA=(
    "CREATE TABLE m_invoice_handling (instance TEXT NOT NULL, merchant TEXT NOT NULL, invoice TEXT NOT NULL, policy TEXT NOT NULL, PRIMARY KEY(instance,merchant,invoice), FOREIGN KEY(instance,merchant,invoice) REFERENCES m_invoices(instance,merchant,id))",
    "CREATE TABLE m_receipt_activity (receipt INTEGER PRIMARY KEY REFERENCES m_receipts(sequence), source TEXT NOT NULL, active TEXT NOT NULL, late INTEGER NOT NULL CHECK(late IN (0,1)))",
    "CREATE TABLE m_invoice_activity (instance TEXT NOT NULL, merchant TEXT NOT NULL, invoice TEXT NOT NULL, active TEXT NOT NULL, late_active TEXT NOT NULL, ever_late TEXT NOT NULL, PRIMARY KEY(instance,merchant,invoice), FOREIGN KEY(instance,merchant,invoice) REFERENCES m_invoices(instance,merchant,id))",
)
MERCHANT_SCHEMA=MERCHANT_SCHEMA_V20+MERCHANT_HANDLING_SCHEMA
MERCHANT_GUARDS=MERCHANT_GUARDS+(
    "CREATE TRIGGER m_handling_immutable_update BEFORE UPDATE ON m_invoice_handling BEGIN SELECT RAISE(ABORT,'immutable invoice handling policy'); END",
    "CREATE TRIGGER m_handling_retain BEFORE DELETE ON m_invoice_handling BEGIN SELECT RAISE(ABORT,'permanent invoice handling policy'); END",
    "CREATE TRIGGER m_activity_identity BEFORE UPDATE OF receipt,source,late ON m_receipt_activity BEGIN SELECT RAISE(ABORT,'immutable receipt activity identity'); END",
    "CREATE TRIGGER m_activity_retain BEFORE DELETE ON m_receipt_activity BEGIN SELECT RAISE(ABORT,'permanent receipt activity'); END",
    "CREATE TRIGGER m_invoice_activity_retain BEFORE DELETE ON m_invoice_activity BEGIN SELECT RAISE(ABORT,'permanent invoice activity'); END",
)

MERCHANT_SCHEMA_V21=MERCHANT_SCHEMA
MERCHANT_NOTIFICATION_SCHEMA=(
    "CREATE TABLE m_notification_inbox (sequence INTEGER PRIMARY KEY AUTOINCREMENT, instance TEXT NOT NULL, merchant TEXT NOT NULL, sender TEXT NOT NULL, event TEXT NOT NULL, body BLOB NOT NULL CHECK(typeof(body)='blob' AND length(body)<=262144), first_seen INTEGER NOT NULL CHECK(first_seen>=0), latest_timestamp TEXT NOT NULL, state TEXT NOT NULL CHECK(state IN ('PENDING','ACKED')), UNIQUE(instance,merchant,sender,event), FOREIGN KEY(instance,merchant) REFERENCES m_merchants(instance,id))",
)
MERCHANT_SCHEMA=MERCHANT_SCHEMA_V21+MERCHANT_NOTIFICATION_SCHEMA
MERCHANT_INDEXES=MERCHANT_INDEXES+(
    'CREATE INDEX m_notification_pending ON m_notification_inbox(instance,merchant,sender,state,sequence)',
)
MERCHANT_GUARDS=MERCHANT_GUARDS+(
    "CREATE TRIGGER m_notification_identity BEFORE UPDATE OF sequence,instance,merchant,sender,event,body,first_seen ON m_notification_inbox BEGIN SELECT RAISE(ABORT,'permanent notification identity'); END",
    "CREATE TRIGGER m_notification_retain BEFORE DELETE ON m_notification_inbox BEGIN SELECT RAISE(ABORT,'permanent notification evidence'); END",
    "CREATE TRIGGER m_notification_ack BEFORE UPDATE OF state ON m_notification_inbox WHEN OLD.state='ACKED' AND NEW.state!='ACKED' BEGIN SELECT RAISE(ABORT,'permanent notification acknowledgement'); END",
)
