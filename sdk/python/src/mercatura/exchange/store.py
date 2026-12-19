# SPDX-License-Identifier: MIT
"""Versioned exchange records, deliberately separate from customer trading ledgers."""
from contextlib import contextmanager
from dataclasses import dataclass
import shutil
import hashlib
import json
import os
from pathlib import Path
import sqlite3
import stat
import threading
import time
from typing import Protocol
import uuid
from mercatura.errors import FinancialSafetyError,ResourceError,CompatibilityError,ValidationError
from .models import ExchangeIdentity,Operation,OperationClaim,canonical,identifier,network_scope
from .merchant_schema import MERCHANT_SCHEMA,MERCHANT_SCHEMA_V18,MERCHANT_ACCOUNTING_SCHEMA,MERCHANT_SETTLEMENT_SCHEMA,MERCHANT_HANDLING_SCHEMA,MERCHANT_NOTIFICATION_SCHEMA,MERCHANT_INDEXES,MERCHANT_GUARDS

APPLICATION_ID=0x4d455843
SCHEMA_VERSION=22


@dataclass(frozen=True)
class StoragePolicy:
    """Local operational budgets; no default lifetime record or database-size ceiling.

    Legacy materializing queries fail rather than silently truncate. Use keyset pages
    for historical export. Optional record quotas are operator-owned capacity policy.
    """
    page_size: int=256
    maximum_page_size: int=4096
    maximum_materialized: int=4096
    maximum_pending_events: int=4096
    maximum_batch_queue: int=4096
    maximum_database_bytes: int|None=None
    minimum_free_bytes: int=67108864
    warning_used_percent: int=80
    critical_used_percent: int=95
    busy_timeout_ms: int=5000
    cache_kib: int=8192
    maximum_instances: int=1000
    maximum_nodes_per_instance: int=100
    maximum_wallets_per_instance: int|None=None
    maximum_consumers_per_instance: int|None=None
    record_quotas: tuple=()

    def __post_init__(self):
        for value in (self.page_size,self.maximum_page_size,self.maximum_materialized,self.maximum_pending_events,self.maximum_batch_queue,self.maximum_instances,self.maximum_nodes_per_instance):
            if type(value) is not int or not 1<=value<=65536:raise ValidationError(4005)
        for value in (self.maximum_wallets_per_instance,self.maximum_consumers_per_instance):
            if value is not None and (type(value) is not int or not 1<=value<2**63):raise ValidationError(4005)
        if self.page_size>self.maximum_page_size:raise ValidationError(4005)
        if self.maximum_database_bytes is not None and (type(self.maximum_database_bytes) is not int or not 1048576<=self.maximum_database_bytes<=2**63-1):raise ValidationError(4005)
        if type(self.minimum_free_bytes) is not int or self.minimum_free_bytes<0:raise ValidationError(4005)
        if not (type(self.warning_used_percent) is int and type(self.critical_used_percent) is int and 0<self.warning_used_percent<self.critical_used_percent<=100):raise ValidationError(4005)
        if type(self.busy_timeout_ms) is not int or not 0<=self.busy_timeout_ms<=60000:raise ValidationError(4005)
        if type(self.cache_kib) is not int or not 256<=self.cache_kib<=1048576:raise ValidationError(4005)
        if type(self.record_quotas) is not tuple:raise ValidationError(4005)
        seen=set()
        for entry in self.record_quotas:
            if type(entry) is not tuple or len(entry)!=2:raise ValidationError(4005)
            name,limit=entry
            if name not in ('ex_operations','ex_allocations','ex_allocation_requests','ex_deposits','ex_financial_ops') or name in seen or type(limit) is not int or limit<1:raise ValidationError(4005)
            seen.add(name)


class ExchangeStore(Protocol):
    def bind_instance(self,identity):...
    def bind_node(self,instance_id,node_id,endpoint):...
    def record_operation(self,instance_id,node_id,operation_id,kind,details):...
    def operation(self,instance_id,operation_id):...
    def claim(self,instance_id,operation_id):...
    def suspend(self,instance_id,claim):...
    def complete_local(self,instance_id,claim):...
    def history(self,instance_id,operation_id):...
    def bind_wallet(self,instance_id,alias,node_id,wallet,anchor,roles,custody):...
    def wallets(self,instance_id,alias=None):...
    def record_backup(self,instance_id,alias,evidence):...
    def allocation(self,instance,request):...
    def customer_allocation(self,instance,customer):...
    def preallocation_request(self,instance,request,details):...
    def reserve_allocation(self,instance,request,details,label):...
    def associate_allocation(self,instance,allocation,address,script,groups):...
    def plan_allocation_backup(self,instance,allocation,plan):...
    def finish_allocation(self,instance,allocation,backup):...
    def assigned_scripts(self,instance,alias):...
    def bind_monitor(self,instance,alias,policy):...
    def monitor(self,instance,alias):...
    def update_monitor(self,instance,alias,**kwargs):...
    def recognize_deposit(self,instance,alias,allocation,txid,vout,units,coinbase,observation):...
    def deposits(self,instance,alias,txid=None):...
    def deposit_events(self,instance,limit=100):...
    def bind_settlement_policy(self,instance,alias,policy):...
    def record_settlements(self,instance,alias,evaluations,tip):...
    def settlements(self,instance,alias):...
    def begin_settlement_work(self,instance,alias):...
    def settlement_work_state(self,instance,alias):...
    def advance_settlement_work(self,instance,alias,tip,maximum_rows,evaluate):...
    def flush_settlement_notice(self,instance,alias):...
    def suspend_settlements(self,instance,alias):...
    def bind_withdrawal_settings(self,instance,settings):...
    def verify_withdrawal_claim(self,row,claim,expected):...
    def withdrawal(self,instance,operation):...
    def authorize_withdrawal(self,instance,operation,approved):...
    def claim_withdrawal(self,instance,operation):...
    def reserve_withdrawal(self,instance,claim,candidates,required,aggregate_limit):...
    def transition_withdrawal(self,instance,claim,expected,current,**updates):...
    def hold_withdrawal(self,instance,claim):...
    def cancel_withdrawal(self,instance,claim):...
    def bind_batch_policy(self,instance,policy):...
    def revise_batch_policy(self,instance,node,operation,expected,policy):...
    def enqueue_batch(self,instance,operation,priority):...
    def queued_batches(self,instance,alias):...
    def create_batch(self,instance,batch,alias,details,approved,member_digests):...
    def verify_batch_membership(self,instance,batch,approved):...
    def unreserved_candidates(self,genesis,candidates):...
    def record_batch_selection(self,instance,batch,evidence):...
    def member_batch(self,instance,operation):...
    def batch_selection(self,instance,batch):...
    def batch_member_rows(self,instance,batch):...
    def accounting_gate(self,instance,alias):...
    def financial_reversal_receipt(self,instance,operation,receipt):...
    def financial_operations(self,instance,alias):...
    def record_financial_operation(self,instance,alias,operation,kind,details,customer_charge=0):...
    def credit_request(self,instance,alias,operation,deposit,details):...
    def financial_receipt(self,instance,operation,receipt,*,reconciliation_ready=False):...
    def record_accounting_report(self,instance,alias,report,**evidence):...
    def subscribe_accounting(self,instance,consumer):...
    def accounting_events(self,instance,consumer,limit=100):...
    def acknowledge_accounting(self,instance,consumer,event):...
    def acknowledge_accounting_batch(self,instance,consumer,events):...
    def storage_status(self):...
    def page(self,kind,instance,alias=None,*,after=None,limit=None):...
    def financial_operation(self,instance,operation):...
    def financial_hold_exists(self,instance,alias):...
    def confirm_withdrawal_observation(self,instance,claim,state):...
    def settlement(self,instance,alias,txid,vout):...
    def begin_source_reconciliation(self,instance,alias):...
    def advance_source_reconciliation(self,instance,alias,maximum_rows,contribution):...
    def source_reconciliation_state(self,instance,alias):...
    def protect_internal_destination(self,instance,alias,destination):...
    def authorize_internal_transfer(self,instance,operation,approved):...
    def observe_internal_receipt(self,instance,claim,txid,observation):...
    def consolidation_deadline(self,instance,alias):...
    def due_consolidations(self,instance,alias,now,limit=64):...
    def execution_control(self,instance):...
    def set_execution_suspension(self,instance,operation,suspended,*,actor,reason,expected_generation=None):...
    def require_execution_enabled(self,instance):...
    def operational_backlog(self,instance,alias,limit=100):...
    def recover_submission_claim(self,instance,row):...
    def recovery_page(self,instance,alias,after='',limit=100):...
    def bind_custody_profile(self,instance,record,verification):...
    def custody_profile(self,instance,custody_id):...
    def authorize_treasury(self,instance,operation,approved):...
    def reserve_exact_inputs(self,instance,claim,candidates,aggregate_limit):...
    def record_treasury_receipt(self,instance,claim,proof):...
    def begin_history(self,instance,alias):...
    def history_state(self,instance,alias):...
    def history_claim(self,instance,alias,*,seconds=120):...
    def history_release(self,instance,alias,token):...
    def history_save(self,instance,alias,token,revision,value):...
    def history_contains(self,instance,alias,txid):...
    def history_page(self,instance,alias,**kwargs):...
    def history_observe(self,instance,alias,token,txid,observation,block_height,watch,outputs):...
    def history_match_addresses(self,instance,alias,token,*,limit=128,height):...
    def history_ready(self,instance,alias,core_count):...
    def history_target(self,instance,alias):...
    def advance_core_audit(self,instance,alias,*,maximum_rows=128):...
    def close(self):...


class SQLiteExchangeStore:
    _schema_v1=(
        'CREATE TABLE ex_instances (id TEXT PRIMARY KEY, identity TEXT NOT NULL)',
        'CREATE TABLE ex_nodes (instance TEXT NOT NULL REFERENCES ex_instances(id), node TEXT NOT NULL, endpoint TEXT NOT NULL, PRIMARY KEY(instance,node))',
        'CREATE TABLE ex_operations (instance TEXT NOT NULL, id TEXT NOT NULL, node TEXT NOT NULL, kind TEXT NOT NULL, details TEXT NOT NULL, state TEXT NOT NULL, owner TEXT, PRIMARY KEY(instance,id), FOREIGN KEY(instance,node) REFERENCES ex_nodes(instance,node))',
        'CREATE TABLE ex_history (sequence INTEGER PRIMARY KEY, instance TEXT NOT NULL, operation TEXT NOT NULL, previous TEXT, current TEXT NOT NULL, timestamp INTEGER NOT NULL, FOREIGN KEY(instance,operation) REFERENCES ex_operations(instance,id))',
    )
    _schema_v2=_schema_v1+(
        'CREATE TABLE ex_wallets (instance TEXT NOT NULL, alias TEXT NOT NULL, node TEXT NOT NULL, wallet TEXT NOT NULL, anchor TEXT NOT NULL, roles TEXT NOT NULL, custody TEXT NOT NULL, endpoint TEXT NOT NULL, backup TEXT, PRIMARY KEY(instance,alias), UNIQUE(endpoint,wallet), FOREIGN KEY(instance,node) REFERENCES ex_nodes(instance,node))',
    )
    _schema_v3=_schema_v2+(
        'CREATE TABLE ex_allocations (instance TEXT NOT NULL, id TEXT NOT NULL, alias TEXT NOT NULL, customer TEXT, policy TEXT NOT NULL, label TEXT NOT NULL, state TEXT NOT NULL, genesis TEXT NOT NULL, script TEXT, address TEXT, groups TEXT, backup TEXT, PRIMARY KEY(instance,id), UNIQUE(genesis,script), FOREIGN KEY(instance,alias) REFERENCES ex_wallets(instance,alias))',
        'CREATE TABLE ex_allocation_requests (instance TEXT NOT NULL, id TEXT NOT NULL, details TEXT NOT NULL, target TEXT, PRIMARY KEY(instance,id), FOREIGN KEY(instance,target) REFERENCES ex_allocations(instance,id))',
        'CREATE TABLE ex_customer_addresses (instance TEXT NOT NULL, customer TEXT NOT NULL, allocation TEXT NOT NULL, PRIMARY KEY(instance,customer), FOREIGN KEY(instance,allocation) REFERENCES ex_allocations(instance,id))',
    )
    _schema_v4=_schema_v3+(
        'CREATE TABLE ex_monitors (instance TEXT NOT NULL, alias TEXT NOT NULL, policy TEXT NOT NULL, status TEXT NOT NULL, tip TEXT, scan_digest TEXT, scan_after TEXT NOT NULL, PRIMARY KEY(instance,alias), FOREIGN KEY(instance,alias) REFERENCES ex_wallets(instance,alias))',
        'CREATE TABLE ex_deposits (instance TEXT NOT NULL, genesis TEXT NOT NULL, txid TEXT NOT NULL, vout INTEGER NOT NULL, alias TEXT NOT NULL, allocation TEXT NOT NULL, units INTEGER NOT NULL, coinbase INTEGER NOT NULL, observation TEXT NOT NULL, PRIMARY KEY(genesis,txid,vout), FOREIGN KEY(instance,allocation) REFERENCES ex_allocations(instance,id))',
        'CREATE TABLE ex_deposit_events (id TEXT PRIMARY KEY, instance TEXT NOT NULL, genesis TEXT NOT NULL, txid TEXT NOT NULL, vout INTEGER NOT NULL, kind TEXT NOT NULL, payload TEXT NOT NULL, acknowledged INTEGER NOT NULL DEFAULT 0, FOREIGN KEY(genesis,txid,vout) REFERENCES ex_deposits(genesis,txid,vout))',
    )
    _schema_v5=_schema_v4+(
        'CREATE TABLE ex_settlement_policies (instance TEXT NOT NULL, alias TEXT NOT NULL, policy TEXT NOT NULL, PRIMARY KEY(instance,alias), FOREIGN KEY(instance,alias) REFERENCES ex_monitors(instance,alias))',
        'CREATE TABLE ex_settlements (instance TEXT NOT NULL, genesis TEXT NOT NULL, txid TEXT NOT NULL, vout INTEGER NOT NULL, evaluation TEXT NOT NULL, tip TEXT, PRIMARY KEY(instance,genesis,txid,vout), FOREIGN KEY(genesis,txid,vout) REFERENCES ex_deposits(genesis,txid,vout))',
    )
    _schema_v6=_schema_v5+(
        'CREATE TABLE ex_financial_ops (instance TEXT NOT NULL, id TEXT NOT NULL, alias TEXT NOT NULL, kind TEXT NOT NULL, details TEXT NOT NULL, state TEXT NOT NULL, receipt TEXT, txid TEXT, network_fee INTEGER NOT NULL DEFAULT 0, customer_charge INTEGER NOT NULL DEFAULT 0, PRIMARY KEY(instance,id), FOREIGN KEY(instance,alias) REFERENCES ex_wallets(instance,alias))',
        'CREATE TABLE ex_credit_requests (instance TEXT NOT NULL, genesis TEXT NOT NULL, txid TEXT NOT NULL, vout INTEGER NOT NULL, operation TEXT NOT NULL, PRIMARY KEY(genesis,txid,vout), FOREIGN KEY(instance,operation) REFERENCES ex_financial_ops(instance,id), FOREIGN KEY(genesis,txid,vout) REFERENCES ex_deposits(genesis,txid,vout))',
        'CREATE TABLE ex_credit_aliases (instance TEXT NOT NULL, id TEXT NOT NULL, operation TEXT NOT NULL, PRIMARY KEY(instance,id), FOREIGN KEY(instance,operation) REFERENCES ex_financial_ops(instance,id))',
        'CREATE TABLE ex_accounting_gates (instance TEXT NOT NULL, alias TEXT NOT NULL, status TEXT NOT NULL, report TEXT NOT NULL, PRIMARY KEY(instance,alias), FOREIGN KEY(instance,alias) REFERENCES ex_wallets(instance,alias))',
        'CREATE TABLE ex_event_consumers (instance TEXT NOT NULL REFERENCES ex_instances(id), id TEXT NOT NULL, PRIMARY KEY(instance,id))',
        'CREATE TABLE ex_event_delivery (instance TEXT NOT NULL, consumer TEXT NOT NULL, event TEXT NOT NULL REFERENCES ex_deposit_events(id), acknowledged INTEGER NOT NULL DEFAULT 0, PRIMARY KEY(instance,consumer,event), FOREIGN KEY(instance,consumer) REFERENCES ex_event_consumers(instance,id))',
    )
    _schema_v7=_schema_v6+(
        'CREATE TABLE ex_withdrawal_settings (instance TEXT PRIMARY KEY REFERENCES ex_instances(id), settings TEXT NOT NULL)',
        'CREATE TABLE ex_withdrawals (instance TEXT NOT NULL, operation TEXT NOT NULL, approved TEXT NOT NULL, state TEXT NOT NULL, owner TEXT, inputs TEXT, reserved_units INTEGER NOT NULL DEFAULT 0, raw TEXT, fee INTEGER, change_position INTEGER, mapping TEXT, txid TEXT, wtxid TEXT, submission TEXT, PRIMARY KEY(instance,operation), FOREIGN KEY(instance,operation) REFERENCES ex_financial_ops(instance,id))',
        'CREATE TABLE ex_input_reservations (genesis TEXT NOT NULL, txid TEXT NOT NULL, vout INTEGER NOT NULL, instance TEXT NOT NULL, operation TEXT NOT NULL, PRIMARY KEY(genesis,txid,vout), FOREIGN KEY(instance,operation) REFERENCES ex_withdrawals(instance,operation))',
        'CREATE TABLE ex_withdrawal_history (sequence INTEGER PRIMARY KEY, instance TEXT NOT NULL, operation TEXT NOT NULL, previous TEXT, current TEXT NOT NULL, timestamp INTEGER NOT NULL, FOREIGN KEY(instance,operation) REFERENCES ex_withdrawals(instance,operation))',
    )
    _schema_v8=_schema_v7+(
        'CREATE TABLE ex_batch_members (instance TEXT NOT NULL, operation TEXT NOT NULL, batch TEXT NOT NULL, PRIMARY KEY(instance,operation), FOREIGN KEY(instance,operation) REFERENCES ex_withdrawals(instance,operation), FOREIGN KEY(instance,batch) REFERENCES ex_withdrawals(instance,operation))',
        'CREATE TABLE ex_batch_queue (instance TEXT NOT NULL, operation TEXT NOT NULL, priority INTEGER NOT NULL, created INTEGER NOT NULL, PRIMARY KEY(instance,operation), FOREIGN KEY(instance,operation) REFERENCES ex_withdrawals(instance,operation))',
        'CREATE TABLE ex_batch_policy (instance TEXT PRIMARY KEY REFERENCES ex_instances(id), policy TEXT NOT NULL)',
        'CREATE TABLE ex_batch_selection (instance TEXT NOT NULL, batch TEXT NOT NULL, evidence TEXT NOT NULL, PRIMARY KEY(instance,batch), FOREIGN KEY(instance,batch) REFERENCES ex_withdrawals(instance,operation))',
    )
    _schema_v9=_schema_v8+(
        'CREATE TABLE ex_storage_counts (name TEXT PRIMARY KEY, records INTEGER NOT NULL CHECK(records>=0))',
    )
    _schema_v10=_schema_v9+(
        "CREATE TABLE ex_event_sequence_guard (id INTEGER PRIMARY KEY CHECK(id=1), high_water INTEGER NOT NULL CHECK(high_water>=0), status TEXT NOT NULL CHECK(status IN ('READY','RECONCILIATION_REQUIRED')))",
        'CREATE TABLE ex_event_positions (sequence INTEGER PRIMARY KEY AUTOINCREMENT CHECK(sequence>0), event TEXT NOT NULL UNIQUE REFERENCES ex_deposit_events(id), instance TEXT NOT NULL REFERENCES ex_instances(id))',
        'CREATE TABLE ex_consumer_offsets (instance TEXT NOT NULL, consumer TEXT NOT NULL, cursor INTEGER NOT NULL CHECK(cursor>=0), digest TEXT NOT NULL, PRIMARY KEY(instance,consumer), FOREIGN KEY(instance,consumer) REFERENCES ex_event_consumers(instance,id))',
        'CREATE TABLE ex_replay_pending (instance TEXT NOT NULL, event TEXT NOT NULL REFERENCES ex_deposit_events(id), event_sequence INTEGER NOT NULL, deliveries INTEGER NOT NULL CHECK(deliveries>0), PRIMARY KEY(instance,event), UNIQUE(instance,event_sequence))',
    )
    _schema_v11=tuple(statement.replace(', PRIMARY KEY(instance,id)',', reconciliation_epoch INTEGER NOT NULL DEFAULT 0, PRIMARY KEY(instance,id)') if statement.startswith('CREATE TABLE ex_financial_ops ') else statement for statement in _schema_v10)+(
        "CREATE TABLE ex_wallet_financial_epochs (instance TEXT NOT NULL, alias TEXT NOT NULL, epoch INTEGER NOT NULL CHECK(epoch>=0 AND typeof(epoch)='integer'), PRIMARY KEY(instance,alias), FOREIGN KEY(instance,alias) REFERENCES ex_wallets(instance,alias))",
    )
    _schema_v12=_schema_v11+(
        "CREATE TABLE ex_recon_state (instance TEXT NOT NULL, alias TEXT NOT NULL, revision INTEGER NOT NULL DEFAULT 0, pending INTEGER NOT NULL DEFAULT 0 CHECK(pending>=0), phase TEXT NOT NULL CHECK(phase IN ('UNINITIALIZED','DEPOSITS','FINANCIAL','COMPLETE')), cursor TEXT NOT NULL, digest TEXT NOT NULL, totals TEXT NOT NULL, processed_revision INTEGER NOT NULL DEFAULT -1, PRIMARY KEY(instance,alias), FOREIGN KEY(instance,alias) REFERENCES ex_wallets(instance,alias))",
        "CREATE TABLE ex_recon_work (sequence INTEGER PRIMARY KEY AUTOINCREMENT CHECK(sequence>0), instance TEXT NOT NULL, alias TEXT NOT NULL, kind TEXT NOT NULL CHECK(kind IN ('deposit','financial')), reference TEXT NOT NULL, revision INTEGER NOT NULL, UNIQUE(instance,alias,kind,reference), FOREIGN KEY(instance,alias) REFERENCES ex_recon_state(instance,alias))",
        'CREATE TABLE ex_recon_items (instance TEXT NOT NULL, alias TEXT NOT NULL, kind TEXT NOT NULL, reference TEXT NOT NULL, contribution TEXT NOT NULL, txid TEXT, PRIMARY KEY(instance,alias,kind,reference), FOREIGN KEY(instance,alias) REFERENCES ex_recon_state(instance,alias))',
        'CREATE TABLE ex_recon_txrefs (instance TEXT NOT NULL, alias TEXT NOT NULL, txid TEXT NOT NULL, references_count INTEGER NOT NULL CHECK(references_count>0), PRIMARY KEY(instance,alias,txid), FOREIGN KEY(instance,alias) REFERENCES ex_recon_state(instance,alias))',
    )
    _schema_v13=_schema_v12+(
        'CREATE TABLE ex_internal_anchors (genesis TEXT NOT NULL, script TEXT NOT NULL, instance TEXT NOT NULL, alias TEXT NOT NULL, address TEXT NOT NULL, PRIMARY KEY(genesis,script), UNIQUE(instance,alias), FOREIGN KEY(instance,alias) REFERENCES ex_wallets(instance,alias))',
        "CREATE TABLE ex_consolidation_jobs (instance TEXT NOT NULL, operation TEXT NOT NULL, alias TEXT NOT NULL, not_before INTEGER NOT NULL CHECK(typeof(not_before)='integer' AND not_before>=0), pending INTEGER NOT NULL CHECK(pending IN (0,1)), PRIMARY KEY(instance,operation), FOREIGN KEY(instance,operation) REFERENCES ex_withdrawals(instance,operation), FOREIGN KEY(instance,alias) REFERENCES ex_wallets(instance,alias))",
    )
    _schema_v14=_schema_v13+(
        'CREATE TABLE ex_custody_profiles (instance TEXT NOT NULL, id TEXT NOT NULL, digest TEXT NOT NULL, record TEXT NOT NULL, verification TEXT NOT NULL, active INTEGER NOT NULL CHECK(active IN (0,1)), PRIMARY KEY(instance,id,digest), FOREIGN KEY(instance) REFERENCES ex_instances(id))',
        'CREATE TABLE ex_custody_addresses (genesis TEXT NOT NULL, script TEXT NOT NULL, instance TEXT NOT NULL, owner_anchor TEXT NOT NULL, address TEXT NOT NULL, PRIMARY KEY(genesis,script), FOREIGN KEY(instance) REFERENCES ex_instances(id))',
    )
    _schema_v15=_schema_v14+(
        "CREATE TABLE ex_execution_controls (instance TEXT PRIMARY KEY REFERENCES ex_instances(id), suspended INTEGER NOT NULL CHECK(suspended IN (0,1)), generation INTEGER NOT NULL CHECK(typeof(generation)='integer' AND generation>0), reason TEXT NOT NULL, actor TEXT NOT NULL, changed_at INTEGER NOT NULL)",
        'CREATE TABLE ex_execution_actions (instance TEXT NOT NULL REFERENCES ex_instances(id), operation TEXT NOT NULL, details TEXT NOT NULL, generation INTEGER NOT NULL, PRIMARY KEY(instance,operation), UNIQUE(instance,generation))',
    )
    _schema_v16=_schema_v15+(
        "CREATE TABLE ex_settlement_jobs (instance TEXT NOT NULL, alias TEXT NOT NULL, phase TEXT NOT NULL CHECK(phase IN ('BOOTSTRAP','COMPLETE')), cursor TEXT NOT NULL, digest TEXT NOT NULL, pending INTEGER NOT NULL DEFAULT 0 CHECK(typeof(pending)='integer' AND pending>=0), notice_pending INTEGER NOT NULL DEFAULT 0 CHECK(notice_pending IN (0,1)), PRIMARY KEY(instance,alias), FOREIGN KEY(instance,alias) REFERENCES ex_wallets(instance,alias))",
        'CREATE TABLE ex_settlement_queue (sequence INTEGER PRIMARY KEY AUTOINCREMENT, instance TEXT NOT NULL, alias TEXT NOT NULL, genesis TEXT NOT NULL, txid TEXT NOT NULL, vout INTEGER NOT NULL, UNIQUE(instance,genesis,txid,vout), FOREIGN KEY(instance,alias) REFERENCES ex_settlement_jobs(instance,alias), FOREIGN KEY(genesis,txid,vout) REFERENCES ex_deposits(genesis,txid,vout))',
    )
    _schema=_schema_v16+(
        'CREATE TABLE ex_history_state (instance TEXT NOT NULL, alias TEXT NOT NULL, revision INTEGER NOT NULL, value TEXT NOT NULL, digest TEXT NOT NULL, known INTEGER NOT NULL DEFAULT 0, count_digest TEXT NOT NULL, owner TEXT, lease INTEGER NOT NULL DEFAULT 0, PRIMARY KEY(instance,alias), FOREIGN KEY(instance,alias) REFERENCES ex_wallets(instance,alias))',
        'CREATE TABLE ex_history_transactions (instance TEXT NOT NULL, alias TEXT NOT NULL, txid TEXT NOT NULL, observation TEXT NOT NULL, block_height INTEGER, watch INTEGER NOT NULL CHECK(watch IN (0,1)), status TEXT NOT NULL, PRIMARY KEY(instance,alias,txid), FOREIGN KEY(instance,alias) REFERENCES ex_history_state(instance,alias))',
        'CREATE TABLE ex_history_outputs (instance TEXT NOT NULL, alias TEXT NOT NULL, txid TEXT NOT NULL, vout INTEGER NOT NULL, script TEXT NOT NULL, units INTEGER NOT NULL, coinbase INTEGER NOT NULL, PRIMARY KEY(instance,alias,txid,vout), FOREIGN KEY(instance,alias,txid) REFERENCES ex_history_transactions(instance,alias,txid))',
        "CREATE TABLE ex_history_addresses (sequence INTEGER PRIMARY KEY AUTOINCREMENT, instance TEXT NOT NULL, alias TEXT NOT NULL, allocation TEXT NOT NULL, after_txid TEXT NOT NULL DEFAULT '', after_vout INTEGER NOT NULL DEFAULT -1, UNIQUE(instance,allocation), FOREIGN KEY(instance,allocation) REFERENCES ex_allocations(instance,id))",
        'CREATE TABLE ex_core_audit_state (instance TEXT NOT NULL, alias TEXT NOT NULL, value TEXT NOT NULL, digest TEXT NOT NULL, pending INTEGER NOT NULL DEFAULT 0 CHECK(pending>=0), PRIMARY KEY(instance,alias), FOREIGN KEY(instance,alias) REFERENCES ex_history_state(instance,alias))',
        'CREATE TABLE ex_core_audit_items (instance TEXT NOT NULL, alias TEXT NOT NULL, txid TEXT NOT NULL, status TEXT NOT NULL, PRIMARY KEY(instance,alias,txid), FOREIGN KEY(instance,alias) REFERENCES ex_core_audit_state(instance,alias))',
        'CREATE TABLE ex_core_audit_work (sequence INTEGER PRIMARY KEY AUTOINCREMENT, instance TEXT NOT NULL, alias TEXT NOT NULL, txid TEXT NOT NULL, UNIQUE(instance,alias,txid), FOREIGN KEY(instance,alias) REFERENCES ex_core_audit_state(instance,alias))',
    )
    _schema_v17=_schema
    _schema_v18=_schema_v17+MERCHANT_SCHEMA_V18
    _schema_v19=_schema_v18+MERCHANT_ACCOUNTING_SCHEMA
    _schema_v20=_schema_v19+MERCHANT_SETTLEMENT_SCHEMA
    _schema_v21=_schema_v20+MERCHANT_HANDLING_SCHEMA
    _schema=_schema_v21+MERCHANT_NOTIFICATION_SCHEMA
    _indexes=(
        'CREATE INDEX ex_core_audit_status ON ex_core_audit_items(instance,alias,status,txid)',
        'CREATE INDEX ex_core_audit_order ON ex_core_audit_work(instance,alias,sequence)',
        'CREATE INDEX ex_history_watch ON ex_history_transactions(instance,alias,watch,txid)',
        'CREATE INDEX ex_history_height ON ex_history_transactions(instance,alias,block_height,txid)',
        'CREATE INDEX ex_history_status ON ex_history_transactions(instance,alias,status,txid)',
        'CREATE INDEX ex_history_output_script ON ex_history_outputs(instance,alias,script,txid,vout)',
        'CREATE INDEX ex_history_address_order ON ex_history_addresses(instance,alias,sequence)',
        "CREATE INDEX ex_allocation_unready ON ex_allocations(instance,alias) WHERE customer IS NOT NULL AND script IS NOT NULL AND state!='READY'",
        'CREATE INDEX ex_settlement_queue_order ON ex_settlement_queue(instance,alias,sequence)',
        'CREATE UNIQUE INDEX ex_custody_current ON ex_custody_profiles(instance,id) WHERE active=1',
        "CREATE INDEX ex_treasury_unverified ON ex_financial_ops(instance,alias,id) WHERE kind IN ('TREASURY_OUT','TREASURY_IN') AND txid IS NOT NULL AND receipt IS NULL",
        "CREATE INDEX ex_submission_pending ON ex_withdrawals(instance,operation) WHERE state='SUBMISSION_PREPARED'",
        "CREATE INDEX ex_internal_unverified ON ex_financial_ops(instance,alias,id) WHERE kind='INTERNAL_TRANSFER' AND txid IS NOT NULL AND receipt IS NULL",
        'CREATE INDEX ex_consolidation_due ON ex_consolidation_jobs(instance,alias,not_before,operation) WHERE pending=1',
        'CREATE INDEX ex_consolidation_history ON ex_consolidation_jobs(instance,alias,not_before,operation)',
        'CREATE INDEX ex_recon_work_order ON ex_recon_work(instance,alias,sequence)',
        'CREATE INDEX ex_recon_item_txid ON ex_recon_items(instance,alias,txid)',
        "CREATE INDEX ex_financial_held_epoch ON ex_financial_ops(instance,alias,reconciliation_epoch,id) WHERE state IN ('PENDING','SETTLED')",
        'CREATE INDEX ex_event_sequence ON ex_event_positions(instance,sequence)',
        'CREATE INDEX ex_cursor_boundary ON ex_consumer_offsets(cursor)',
        'CREATE INDEX ex_consumer_cursor ON ex_consumer_offsets(instance,cursor)',
        'CREATE INDEX ex_delivery_pending ON ex_event_delivery(instance,consumer,acknowledged,event)',
        'CREATE INDEX ex_allocation_pool ON ex_allocations(instance,alias,policy,state,id) WHERE customer IS NULL',
        'CREATE INDEX ex_allocation_wallet ON ex_allocations(instance,alias,id)',
        'CREATE INDEX ex_deposit_wallet ON ex_deposits(instance,alias,txid,vout)',
        'CREATE INDEX ex_financial_wallet ON ex_financial_ops(instance,alias,id)',
        'CREATE INDEX ex_financial_state ON ex_financial_ops(instance,alias,state,id)',
        'CREATE INDEX ex_financial_txid ON ex_financial_ops(instance,alias,txid)',
        'CREATE INDEX ex_pending_global ON ex_deposit_events(acknowledged,instance)',
        'CREATE INDEX ex_pending_events ON ex_deposit_events(instance,acknowledged)',
        'CREATE INDEX ex_event_instance ON ex_deposit_events(instance)',
        'CREATE INDEX ex_delivery_event ON ex_event_delivery(instance,event,acknowledged)',
        'CREATE INDEX ex_history_operation ON ex_history(instance,operation,sequence)',
        'CREATE INDEX ex_withdrawal_history_operation ON ex_withdrawal_history(instance,operation,sequence)',
        'CREATE INDEX ex_batch_container ON ex_batch_members(instance,batch,operation)',
        'CREATE INDEX ex_reserved_funds ON ex_withdrawals(instance,reserved_units) WHERE reserved_units>0',
        'CREATE INDEX ex_credit_operation ON ex_credit_requests(instance,operation)',
    )

    def __init__(self,path,*,policy=None):
        self.policy=StoragePolicy() if policy is None else policy
        if type(self.policy) is not StoragePolicy:raise ValidationError(4005)
        self._failures=0;self._transactions=0;self._last_seconds=0;self._maximum_seconds=0
        self._event_checks=False
        self._lock=threading.RLock();self._closed=False;self._db=None
        try:
            path=Path(path).absolute();parent=path.parent;meta=parent.lstat()
            if os.name!='posix' or not stat.S_ISDIR(meta.st_mode) or meta.st_uid!=os.getuid() or meta.st_mode&0o077:raise ResourceError(9011)
            try:fd=os.open(path,os.O_CREAT|os.O_EXCL|os.O_WRONLY,0o600)
            except FileExistsError:
                meta=path.lstat()
                if not stat.S_ISREG(meta.st_mode) or meta.st_uid!=os.getuid() or meta.st_mode&0o077:raise ResourceError(9011) from None
            else:
                try:os.fsync(fd)
                finally:os.close(fd)
                fd=os.open(parent,os.O_RDONLY)
                try:os.fsync(fd)
                finally:os.close(fd)
            self._path=path
            self._db=sqlite3.connect(path,timeout=self.policy.busy_timeout_ms/1000,check_same_thread=False)
            self._db.execute('PRAGMA cache_size=-'+str(self.policy.cache_kib))
            self._db.execute('PRAGMA temp_store=FILE')
            self._db.execute('PRAGMA trusted_schema=OFF');self._db.execute('PRAGMA foreign_keys=ON')
            self._db.execute('PRAGMA synchronous=FULL')
            with self._atomic() as db:
                application=db.execute('PRAGMA application_id').fetchone()[0]
                version=db.execute('PRAGMA user_version').fetchone()[0]
                tables=dict(db.execute("SELECT name,sql FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'"))
                if application not in (0,APPLICATION_ID) or version not in (0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,SCHEMA_VERSION) or (application==0 and (version!=0 or tables)):
                    raise CompatibilityError(5009)
                if version==0:
                    for statement in self._schema:db.execute(statement)
                    db.execute('PRAGMA application_id='+str(APPLICATION_ID))
                    db.execute('PRAGMA user_version='+str(SCHEMA_VERSION))
                elif version==1:
                    if tables!={statement.split()[2]:statement for statement in self._schema_v1}:raise CompatibilityError(5009)
                    for statement in self._schema[len(self._schema_v1):]:db.execute(statement)
                    db.execute('PRAGMA user_version='+str(SCHEMA_VERSION))
                elif version==2:
                    if tables!={statement.split()[2]:statement for statement in self._schema_v2}:raise CompatibilityError(5009)
                    for statement in self._schema[len(self._schema_v2):]:db.execute(statement)
                    db.execute('PRAGMA user_version='+str(SCHEMA_VERSION))
                elif version==3:
                    if tables!={statement.split()[2]:statement for statement in self._schema_v3}:raise CompatibilityError(5009)
                    for statement in self._schema[len(self._schema_v3):]:db.execute(statement)
                    db.execute('PRAGMA user_version='+str(SCHEMA_VERSION))
                elif version==4:
                    if tables!={statement.split()[2]:statement for statement in self._schema_v4}:raise CompatibilityError(5009)
                    for statement in self._schema[len(self._schema_v4):]:db.execute(statement)
                    db.execute('PRAGMA user_version='+str(SCHEMA_VERSION))
                elif version==5:
                    if tables!={statement.split()[2]:statement for statement in self._schema_v5}:raise CompatibilityError(5009)
                    for statement in self._schema[len(self._schema_v5):]:db.execute(statement)
                    db.execute('PRAGMA user_version='+str(SCHEMA_VERSION))
                elif version==6:
                    if tables!={statement.split()[2]:statement for statement in self._schema_v6}:raise CompatibilityError(5009)
                    for statement in self._schema[len(self._schema_v6):]:db.execute(statement)
                    db.execute('PRAGMA user_version='+str(SCHEMA_VERSION))
                elif version==7:
                    if tables!={statement.split()[2]:statement for statement in self._schema_v7}:raise CompatibilityError(5009)
                    for statement in self._schema[len(self._schema_v7):]:db.execute(statement)
                    db.execute('PRAGMA user_version='+str(SCHEMA_VERSION))
                elif version==8:
                    if tables!={statement.split()[2]:statement for statement in self._schema_v8}:raise CompatibilityError(5009)
                    for statement in self._schema[len(self._schema_v8):]:db.execute(statement)
                    db.execute('PRAGMA user_version='+str(SCHEMA_VERSION))
                elif version==9:
                    if tables!={statement.split()[2]:statement for statement in self._schema_v9}:raise CompatibilityError(5009)
                    for statement in self._schema[len(self._schema_v9):]:db.execute(statement)
                    db.execute('PRAGMA user_version='+str(SCHEMA_VERSION))
                elif version==10:
                    if tables!={statement.split()[2]:statement for statement in self._schema_v10}:raise CompatibilityError(5009)
                    for statement in self._schema[len(self._schema_v10):]:db.execute(statement)
                    db.execute('PRAGMA user_version='+str(SCHEMA_VERSION))
                elif version==11:
                    if tables!={statement.split()[2]:statement for statement in self._schema_v11}:raise CompatibilityError(5009)
                    for statement in self._schema[len(self._schema_v11):]:db.execute(statement)
                    db.execute('PRAGMA user_version='+str(SCHEMA_VERSION))
                elif version==12:
                    if tables!={statement.split()[2]:statement for statement in self._schema_v12}:raise CompatibilityError(5009)
                    for statement in self._schema[len(self._schema_v12):]:db.execute(statement)
                    db.execute('PRAGMA user_version='+str(SCHEMA_VERSION))
                elif version==13:
                    if tables!={statement.split()[2]:statement for statement in self._schema_v13}:raise CompatibilityError(5009)
                    for statement in self._schema[len(self._schema_v13):]:db.execute(statement)
                    db.execute('PRAGMA user_version='+str(SCHEMA_VERSION))
                elif version==14:
                    if tables!={statement.split()[2]:statement for statement in self._schema_v14}:raise CompatibilityError(5009)
                    for statement in self._schema[len(self._schema_v14):]:db.execute(statement)
                    db.execute('PRAGMA user_version='+str(SCHEMA_VERSION))
                elif version==15:
                    if tables!={statement.split()[2]:statement for statement in self._schema_v15}:raise CompatibilityError(5009)
                    for statement in self._schema[len(self._schema_v15):]:db.execute(statement)
                    db.execute('PRAGMA user_version='+str(SCHEMA_VERSION))
                elif version==16:
                    if tables!={statement.split()[2]:statement for statement in self._schema_v16}:raise CompatibilityError(5009)
                    for statement in self._schema[len(self._schema_v16):]:db.execute(statement)
                    db.execute('PRAGMA user_version='+str(SCHEMA_VERSION))
                elif version==17:
                    if tables!={statement.split()[2]:statement for statement in self._schema_v17}:raise CompatibilityError(5009)
                    for statement in MERCHANT_SCHEMA:db.execute(statement)
                    db.execute('PRAGMA user_version='+str(SCHEMA_VERSION))
                elif version==18:
                    if tables!={statement.split()[2]:statement for statement in self._schema_v18}:raise CompatibilityError(5009)
                    for statement in MERCHANT_ACCOUNTING_SCHEMA+MERCHANT_SETTLEMENT_SCHEMA+MERCHANT_HANDLING_SCHEMA+MERCHANT_NOTIFICATION_SCHEMA:db.execute(statement)
                    db.execute('PRAGMA user_version='+str(SCHEMA_VERSION))
                elif version==19:
                    if tables!={statement.split()[2]:statement for statement in self._schema_v19}:raise CompatibilityError(5009)
                    for statement in MERCHANT_SETTLEMENT_SCHEMA+MERCHANT_HANDLING_SCHEMA+MERCHANT_NOTIFICATION_SCHEMA:db.execute(statement)
                    db.execute('PRAGMA user_version='+str(SCHEMA_VERSION))
                elif version==20:
                    if tables!={statement.split()[2]:statement for statement in self._schema_v20}:raise CompatibilityError(5009)
                    for statement in MERCHANT_HANDLING_SCHEMA+MERCHANT_NOTIFICATION_SCHEMA:db.execute(statement)
                    db.execute('PRAGMA user_version='+str(SCHEMA_VERSION))
                elif version==21:
                    if tables!={statement.split()[2]:statement for statement in self._schema_v21}:raise CompatibilityError(5009)
                    for statement in MERCHANT_NOTIFICATION_SCHEMA:db.execute(statement)
                    db.execute('PRAGMA user_version='+str(SCHEMA_VERSION))
                elif version!=SCHEMA_VERSION:raise CompatibilityError(5009)
                if 6<=version<=10:db.execute('ALTER TABLE ex_financial_ops ADD COLUMN reconciliation_epoch INTEGER NOT NULL DEFAULT 0')
                if db.execute('PRAGMA application_id').fetchone()[0]!=APPLICATION_ID:raise CompatibilityError(5009)
                actual=dict(db.execute("SELECT name,sql FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'"))
                if actual!={statement.split()[2]:statement for statement in self._schema}:raise CompatibilityError(5009)
                for statement in self._indexes+MERCHANT_INDEXES:
                    name=statement.split()[3] if statement.startswith('CREATE UNIQUE INDEX ') else statement.split()[2]
                    old=db.execute("SELECT sql FROM sqlite_master WHERE type='index' AND name=?",(name,)).fetchone()
                    if old is None:db.execute(statement)
                    elif old!=(statement,):raise CompatibilityError(5009)
                previous_schemas={0:(),1:self._schema_v1,2:self._schema_v2,3:self._schema_v3,4:self._schema_v4,5:self._schema_v5,6:self._schema_v6,7:self._schema_v7,8:self._schema_v8,9:self._schema_v9,10:self._schema_v10,11:self._schema_v11,12:self._schema_v12,13:self._schema_v13,14:self._schema_v14,15:self._schema_v15,16:self._schema_v16,17:self._schema_v17,18:self._schema_v18,19:self._schema_v19,20:self._schema_v20,21:self._schema_v21,22:self._schema}
                previous_names={statement.split()[2] for statement in previous_schemas[version]}
                for statement in self._schema:
                    name=statement.split()[2]
                    if name=='ex_storage_counts':continue
                    if version<9 or (version<SCHEMA_VERSION and name not in previous_names):
                        db.execute('INSERT INTO ex_storage_counts VALUES (?,(SELECT count(*) FROM '+name+'))',(name,))
                    elif db.execute('SELECT 1 FROM ex_storage_counts WHERE name=?',(name,)).fetchone() is None:raise CompatibilityError(5009)
                    for action,delta in (('INSERT','+1'),('DELETE','-1')):
                        trigger='ex_count_'+name+'_'+action.lower()
                        sql='CREATE TRIGGER '+trigger+' AFTER '+action+' ON '+name+" BEGIN UPDATE ex_storage_counts SET records=records"+delta+" WHERE name='"+name+"'; END"
                        old=db.execute("SELECT sql FROM sqlite_master WHERE type='trigger' AND name=?",(trigger,)).fetchone()
                        if old is None:db.execute(sql)
                        elif old!=(sql,):raise CompatibilityError(5009)
                for sql in MERCHANT_GUARDS:
                    name=sql.split()[2]
                    old=db.execute("SELECT sql FROM sqlite_master WHERE type='trigger' AND name=?",(name,)).fetchone()
                    if old is None:db.execute(sql)
                    elif old!=(sql,):raise CompatibilityError(5009)
                if version<10:db.execute("INSERT INTO ex_event_sequence_guard VALUES (1,0,'READY')")
                sequence_triggers=(
                    "CREATE TRIGGER ex_sequence_no_update BEFORE UPDATE ON ex_event_positions BEGIN SELECT RAISE(ABORT,'immutable event sequence'); END",
                    "CREATE TRIGGER ex_sequence_no_delete BEFORE DELETE ON ex_event_positions BEGIN SELECT RAISE(ABORT,'retained event sequence'); END",
                    "CREATE TRIGGER ex_sequence_allocate AFTER INSERT ON ex_event_positions BEGIN SELECT CASE WHEN NEW.sequence<=(SELECT high_water FROM ex_event_sequence_guard WHERE id=1) OR NEW.instance!=(SELECT instance FROM ex_deposit_events WHERE id=NEW.event) THEN RAISE(ABORT,'invalid event sequence') END; UPDATE ex_event_sequence_guard SET high_water=NEW.sequence WHERE id=1; END",
                    "CREATE TRIGGER ex_guard_no_delete BEFORE DELETE ON ex_event_sequence_guard BEGIN SELECT RAISE(ABORT,'retained sequence guard'); END",
                    "CREATE TRIGGER ex_guard_monotonic BEFORE UPDATE OF high_water ON ex_event_sequence_guard WHEN NEW.high_water<OLD.high_water BEGIN SELECT RAISE(ABORT,'invalid sequence high water'); END",
                )
                for sql in sequence_triggers:
                    name=sql.split()[2]
                    prior=db.execute("SELECT sql FROM sqlite_master WHERE type='trigger' AND name=?",(name,)).fetchone()
                    if prior is None:db.execute(sql)
                    elif prior!=(sql,):raise CompatibilityError(5009)
                if version<11:db.execute('INSERT INTO ex_wallet_financial_epochs SELECT instance,alias,0 FROM ex_wallets')
                financial_guards=(
                    "CREATE TRIGGER ex_wallet_insert_financial_epoch AFTER INSERT ON ex_wallets BEGIN INSERT INTO ex_wallet_financial_epochs VALUES (NEW.instance,NEW.alias,0); END",
                    "CREATE TRIGGER ex_financial_epoch_no_delete BEFORE DELETE ON ex_wallet_financial_epochs BEGIN SELECT RAISE(ABORT,'retained financial hold'); END",
                    "CREATE TRIGGER ex_financial_epoch_monotonic BEFORE UPDATE OF epoch ON ex_wallet_financial_epochs WHEN NEW.epoch<OLD.epoch BEGIN SELECT RAISE(ABORT,'invalid financial hold'); END",
                )
                for sql in financial_guards:
                    name=sql.split()[2]
                    prior=db.execute("SELECT sql FROM sqlite_master WHERE type='trigger' AND name=?",(name,)).fetchone()
                    if prior is None:db.execute(sql)
                    elif prior!=(sql,):raise CompatibilityError(5009)
                epoch_trigger="CREATE TRIGGER ex_financial_insert_epoch AFTER INSERT ON ex_financial_ops BEGIN UPDATE ex_financial_ops SET reconciliation_epoch=coalesce((SELECT epoch FROM ex_wallet_financial_epochs WHERE instance=NEW.instance AND alias=NEW.alias),0) WHERE instance=NEW.instance AND id=NEW.id; END"
                prior=db.execute("SELECT sql FROM sqlite_master WHERE type='trigger' AND name='ex_financial_insert_epoch'").fetchone()
                if prior is None:db.execute(epoch_trigger)
                elif prior!=(epoch_trigger,):raise CompatibilityError(5009)
                from .reconciliation import ZERO
                zero_sql=ZERO.replace("'","''")
                if version<12:db.execute("INSERT INTO ex_recon_state(instance,alias,phase,cursor,digest,totals) SELECT instance,alias,'UNINITIALIZED','null','','"+zero_sql+"' FROM ex_wallets")
                if version<17:
                    from .reconciliation import FIELDS,OLD_FIELDS
                    for inst,wal,phase,raw in db.execute('SELECT instance,alias,phase,totals FROM ex_recon_state'):
                        totals=json.loads(raw)
                        if set(totals)==set(FIELDS):continue
                        if set(totals)!=set(OLD_FIELDS):raise CompatibilityError(5009)
                        totals.update({key:'0' for key in FIELDS if key not in totals})
                        target='UNINITIALIZED' if phase=='UNINITIALIZED' else 'DEPOSITS'
                        digest='' if target=='UNINITIALIZED' else self._recon_digest(inst,wal,target,None,totals)
                        db.execute('UPDATE ex_recon_state SET phase=?,cursor=\'null\',digest=?,totals=?,processed_revision=-1 WHERE instance=? AND alias=?',(target,digest,canonical(totals),inst,wal))
                recon_triggers=[
                    "CREATE TRIGGER ex_recon_wallet AFTER INSERT ON ex_wallets BEGIN INSERT INTO ex_recon_state(instance,alias,phase,cursor,digest,totals) VALUES (NEW.instance,NEW.alias,'UNINITIALIZED','null','','"+zero_sql+"'); END",
                    'CREATE TRIGGER ex_recon_pending_insert AFTER INSERT ON ex_recon_work BEGIN UPDATE ex_recon_state SET pending=pending+1 WHERE instance=NEW.instance AND alias=NEW.alias; END',
                    'CREATE TRIGGER ex_recon_pending_delete AFTER DELETE ON ex_recon_work BEGIN UPDATE ex_recon_state SET pending=pending-1 WHERE instance=OLD.instance AND alias=OLD.alias; END',
                    "CREATE TRIGGER ex_internal_anchor_no_delete BEFORE DELETE ON ex_internal_anchors BEGIN SELECT RAISE(ABORT,'retained internal destination'); END",
                    "CREATE TRIGGER ex_internal_anchor_no_update BEFORE UPDATE ON ex_internal_anchors BEGIN SELECT RAISE(ABORT,'immutable internal destination'); END",
                    "CREATE TRIGGER ex_internal_anchor_excludes_deposit BEFORE INSERT ON ex_internal_anchors WHEN EXISTS(SELECT 1 FROM ex_allocations WHERE genesis=NEW.genesis AND script=NEW.script) BEGIN SELECT RAISE(ABORT,'deposit identity already assigned'); END",
                    "CREATE TRIGGER ex_allocation_excludes_internal_insert BEFORE INSERT ON ex_allocations WHEN EXISTS(SELECT 1 FROM ex_internal_anchors WHERE genesis=NEW.genesis AND script=NEW.script) BEGIN SELECT RAISE(ABORT,'internal destination already assigned'); END",
                    "CREATE TRIGGER ex_allocation_excludes_internal_update BEFORE UPDATE OF genesis,script ON ex_allocations WHEN EXISTS(SELECT 1 FROM ex_internal_anchors WHERE genesis=NEW.genesis AND script=NEW.script) BEGIN SELECT RAISE(ABORT,'internal destination already assigned'); END",
                    "CREATE TRIGGER ex_consolidation_job_no_delete BEFORE DELETE ON ex_consolidation_jobs BEGIN SELECT RAISE(ABORT,'retained consolidation schedule'); END",
                    "CREATE TRIGGER ex_consolidation_job_immutable BEFORE UPDATE OF instance,operation,alias,not_before ON ex_consolidation_jobs BEGIN SELECT RAISE(ABORT,'immutable consolidation schedule'); END",
                    "CREATE TRIGGER ex_consolidation_job_no_requeue BEFORE UPDATE OF pending ON ex_consolidation_jobs WHEN NEW.pending>OLD.pending BEGIN SELECT RAISE(ABORT,'one-time consolidation claim'); END",
                    "CREATE TRIGGER ex_consolidation_claim AFTER UPDATE OF state ON ex_withdrawals WHEN NEW.state!='AUTHORIZED' BEGIN UPDATE ex_consolidation_jobs SET pending=0 WHERE instance=NEW.instance AND operation=NEW.operation; END",
                    "CREATE TRIGGER ex_custody_address_no_delete BEFORE DELETE ON ex_custody_addresses BEGIN SELECT RAISE(ABORT,'retained custody identity'); END",
                    "CREATE TRIGGER ex_custody_address_no_update BEFORE UPDATE ON ex_custody_addresses BEGIN SELECT RAISE(ABORT,'immutable custody identity'); END",
                    "CREATE TRIGGER ex_custody_profile_no_delete BEFORE DELETE ON ex_custody_profiles BEGIN SELECT RAISE(ABORT,'retained custody profile'); END",
                    "CREATE TRIGGER ex_custody_profile_immutable BEFORE UPDATE OF instance,id,digest,record,verification ON ex_custody_profiles BEGIN SELECT RAISE(ABORT,'immutable custody profile'); END",
                    "CREATE TRIGGER ex_custody_excludes_deposit BEFORE INSERT ON ex_custody_addresses WHEN EXISTS(SELECT 1 FROM ex_allocations WHERE genesis=NEW.genesis AND script=NEW.script) OR EXISTS(SELECT 1 FROM ex_internal_anchors WHERE genesis=NEW.genesis AND script=NEW.script) BEGIN SELECT RAISE(ABORT,'online identity already assigned'); END",
                    "CREATE TRIGGER ex_allocation_excludes_custody_insert BEFORE INSERT ON ex_allocations WHEN EXISTS(SELECT 1 FROM ex_custody_addresses WHERE genesis=NEW.genesis AND script=NEW.script) BEGIN SELECT RAISE(ABORT,'custody identity already assigned'); END",
                    "CREATE TRIGGER ex_allocation_excludes_custody_update BEFORE UPDATE OF genesis,script ON ex_allocations WHEN EXISTS(SELECT 1 FROM ex_custody_addresses WHERE genesis=NEW.genesis AND script=NEW.script) BEGIN SELECT RAISE(ABORT,'custody identity already assigned'); END",
                    "CREATE TRIGGER ex_internal_excludes_custody BEFORE INSERT ON ex_internal_anchors WHEN EXISTS(SELECT 1 FROM ex_custody_addresses WHERE genesis=NEW.genesis AND script=NEW.script) BEGIN SELECT RAISE(ABORT,'custody identity already assigned'); END",
                ]
                recon_triggers.extend([
                    "CREATE TRIGGER ex_execution_control_no_delete BEFORE DELETE ON ex_execution_controls BEGIN SELECT RAISE(ABORT,'retained execution barrier'); END",
                    "CREATE TRIGGER ex_execution_control_generation BEFORE UPDATE OF generation ON ex_execution_controls WHEN NEW.generation!=OLD.generation+1 BEGIN SELECT RAISE(ABORT,'monotonic barrier generation'); END",
                    "CREATE TRIGGER ex_execution_action_no_delete BEFORE DELETE ON ex_execution_actions BEGIN SELECT RAISE(ABORT,'retained execution action'); END",
                    "CREATE TRIGGER ex_execution_action_no_update BEFORE UPDATE ON ex_execution_actions BEGIN SELECT RAISE(ABORT,'immutable execution action'); END",
                ])
                recon_triggers.extend([
                    'CREATE TRIGGER ex_settlement_pending_insert AFTER INSERT ON ex_settlement_queue BEGIN UPDATE ex_settlement_jobs SET pending=pending+1 WHERE instance=NEW.instance AND alias=NEW.alias; END',
                    'CREATE TRIGGER ex_settlement_pending_delete AFTER DELETE ON ex_settlement_queue BEGIN UPDATE ex_settlement_jobs SET pending=pending-1 WHERE instance=OLD.instance AND alias=OLD.alias; END',
                ])
                for action,suffix in (('INSERT','insert'),('UPDATE OF observation','update')):
                    recon_triggers.append("CREATE TRIGGER ex_settlement_enqueue_"+suffix+" AFTER "+action+" ON ex_deposits WHEN EXISTS(SELECT 1 FROM ex_settlement_jobs WHERE instance=NEW.instance AND alias=NEW.alias) BEGIN INSERT INTO ex_settlement_queue(instance,alias,genesis,txid,vout) VALUES (NEW.instance,NEW.alias,NEW.genesis,NEW.txid,NEW.vout) ON CONFLICT(instance,genesis,txid,vout) DO NOTHING; END")
                for action,suffix in (('INSERT','insert'),('UPDATE OF customer,state,script','update')):
                    recon_triggers.append("CREATE TRIGGER ex_history_address_"+suffix+" AFTER "+action+" ON ex_allocations WHEN NEW.customer IS NOT NULL AND NEW.script IS NOT NULL AND EXISTS(SELECT 1 FROM ex_history_state WHERE instance=NEW.instance AND alias=NEW.alias) BEGIN INSERT INTO ex_history_addresses(instance,alias,allocation) VALUES (NEW.instance,NEW.alias,NEW.id) ON CONFLICT(instance,allocation) DO NOTHING; END")
                recon_triggers.extend([
                    'CREATE TRIGGER ex_core_work_insert AFTER INSERT ON ex_core_audit_work BEGIN UPDATE ex_core_audit_state SET pending=pending+1 WHERE instance=NEW.instance AND alias=NEW.alias; END',
                    'CREATE TRIGGER ex_core_work_delete AFTER DELETE ON ex_core_audit_work BEGIN UPDATE ex_core_audit_state SET pending=pending-1 WHERE instance=OLD.instance AND alias=OLD.alias; END',
                ])
                for action,suffix,condition in (('INSERT','insert','1'),('UPDATE','update','NEW.observation!=OLD.observation OR NEW.block_height IS NOT OLD.block_height')):
                    recon_triggers.append("CREATE TRIGGER ex_core_dirty_"+suffix+" AFTER "+action+" ON ex_history_transactions WHEN "+condition+" BEGIN INSERT INTO ex_core_audit_work(instance,alias,txid) VALUES (NEW.instance,NEW.alias,NEW.txid) ON CONFLICT(instance,alias,txid) DO NOTHING; END")
                for action,suffix,prefix in (('INSERT','insert','NEW'),('DELETE','delete','OLD')):
                    recon_triggers.append("CREATE TRIGGER ex_core_ref_"+suffix+" AFTER "+action+" ON ex_recon_txrefs WHEN EXISTS(SELECT 1 FROM ex_core_audit_state WHERE instance="+prefix+".instance AND alias="+prefix+".alias) BEGIN INSERT INTO ex_core_audit_work(instance,alias,txid) VALUES ("+prefix+".instance,"+prefix+".alias,"+prefix+".txid) ON CONFLICT(instance,alias,txid) DO NOTHING; END")
                for table,kind,reference,columns in (
                    ('ex_deposits','deposit',"NEW.genesis||':'||NEW.txid||':'||NEW.vout",'observation,units'),
                    ('ex_financial_ops','financial','NEW.id','txid,network_fee,customer_charge,details,kind,receipt'),
                ):
                    for action in ('INSERT','UPDATE OF '+columns):
                        name='ex_recon_'+kind+'_'+('insert' if action=='INSERT' else 'update')
                        recon_triggers.append("CREATE TRIGGER "+name+" AFTER "+action+" ON "+table+" WHEN (SELECT phase FROM ex_recon_state WHERE instance=NEW.instance AND alias=NEW.alias)!='UNINITIALIZED' BEGIN UPDATE ex_recon_state SET revision=revision+1 WHERE instance=NEW.instance AND alias=NEW.alias; INSERT INTO ex_recon_work(instance,alias,kind,reference,revision) VALUES (NEW.instance,NEW.alias,'"+kind+"',"+reference+",(SELECT revision FROM ex_recon_state WHERE instance=NEW.instance AND alias=NEW.alias)) ON CONFLICT(instance,alias,kind,reference) DO UPDATE SET revision=excluded.revision; END")
                for sql in recon_triggers:
                    name=sql.split()[2]
                    prior=db.execute("SELECT sql FROM sqlite_master WHERE type='trigger' AND name=?",(name,)).fetchone()
                    if prior is None:db.execute(sql)
                    elif prior!=(sql,):
                        if version<17 and name in ('ex_recon_wallet','ex_recon_financial_update'):
                            db.execute('DROP TRIGGER '+name);db.execute(sql)
                        else:raise CompatibilityError(5009)
                position_trigger='CREATE TRIGGER ex_event_position AFTER INSERT ON ex_deposit_events BEGIN INSERT INTO ex_event_positions(event,instance) VALUES (NEW.id,NEW.instance); END'
                prior=db.execute("SELECT sql FROM sqlite_master WHERE type='trigger' AND name='ex_event_position'").fetchone()
                if prior is None:db.execute(position_trigger)
                elif prior!=(position_trigger,):raise CompatibilityError(5009)
                if version<10:
                    db.execute('INSERT INTO ex_event_positions(sequence,event,instance) SELECT rowid,id,instance FROM ex_deposit_events ORDER BY rowid')
                    # Old delivery always selected an oldest-first prefix. Verify the
                    # prefix before adopting its maximum as a durable continuation.
                    offsets=db.execute("SELECT c.instance,c.id,coalesce(max(p.sequence),0) FROM ex_event_consumers c LEFT JOIN ex_event_delivery d ON c.instance=d.instance AND c.id=d.consumer LEFT JOIN ex_event_positions p ON d.event=p.event GROUP BY c.instance,c.id").fetchall()
                    for instance,consumer,cursor in offsets:
                        gap=db.execute('SELECT 1 FROM ex_event_positions p LEFT JOIN ex_event_delivery d ON p.instance=d.instance AND p.event=d.event AND d.consumer=? WHERE p.instance=? AND p.sequence<=? AND d.event IS NULL LIMIT 1',(consumer,instance,cursor)).fetchone()
                        if gap:raise CompatibilityError(5009)
                        db.execute('INSERT INTO ex_consumer_offsets VALUES (?,?,?,?)',(instance,consumer,cursor,self._cursor_digest(instance,consumer,cursor)))
                    db.execute('INSERT INTO ex_replay_pending SELECT d.instance,d.event,p.sequence,count(*) FROM ex_event_delivery d JOIN ex_event_positions p ON d.event=p.event WHERE d.acknowledged=0 GROUP BY d.instance,d.event,p.sequence')
            self._db.execute('PRAGMA journal_mode=DELETE')
            size=self._db.execute('PRAGMA page_size').fetchone()[0]
            pages=self._db.execute('PRAGMA page_count').fetchone()[0]
            maximum=4294967294 if self.policy.maximum_database_bytes is None else min(4294967294,self.policy.maximum_database_bytes//size)
            if pages>maximum:raise ResourceError(9011)
            self._db.execute('PRAGMA max_page_count='+str(maximum))
            self._event_checks=True
            with self._atomic():pass
        except Exception as error:
            if self._db is not None:self._db.close()
            self._closed=True
            if isinstance(error,(ResourceError,CompatibilityError,FinancialSafetyError)):raise
            raise ResourceError(9011) from None

    @contextmanager
    def _atomic(self):
        with self._lock:
            if self._closed:raise ResourceError(9011)
            started=time.monotonic()
            try:
                if shutil.disk_usage(self._path.parent).free<self.policy.minimum_free_bytes:
                    self._failures+=1
                    raise ResourceError(9011)
                with self._db:
                    self._db.execute('BEGIN IMMEDIATE')
                    if self._event_checks and not self._event_integrity(self._db):
                        self._db.execute("UPDATE ex_event_sequence_guard SET status='RECONCILIATION_REQUIRED' WHERE id=1")
                        self._db.commit()
                        raise FinancialSafetyError(8011)
                    yield self._db
            except sqlite3.Error:
                self._failures+=1
                raise ResourceError(9011) from None
            finally:
                self._last_seconds=time.monotonic()-started;self._transactions+=1
                self._maximum_seconds=max(self._maximum_seconds,self._last_seconds)

    @contextmanager
    def _read(self):
        """Short read transaction; never upgrade to a write or hold across pages."""
        with self._lock:
            if self._closed:raise ResourceError(9011)
            started=time.monotonic()
            try:
                with self._db:
                    self._db.execute('BEGIN')
                    if self._event_checks and not self._event_integrity(self._db):raise FinancialSafetyError(8011)
                    yield self._db
            except sqlite3.Error:
                self._failures+=1
                raise ResourceError(9011) from None
            finally:
                self._last_seconds=time.monotonic()-started;self._transactions+=1
                self._maximum_seconds=max(self._maximum_seconds,self._last_seconds)

    @staticmethod
    def _cursor_digest(instance,consumer,cursor):
        # Accidental-corruption detection, not authentication against a database owner.
        return hashlib.sha256(canonical([instance,consumer,cursor]).encode()).hexdigest()

    def _consumer_cursor(self,db,instance,consumer):
        row=db.execute('SELECT cursor,digest FROM ex_consumer_offsets WHERE instance=? AND consumer=?',(instance,consumer)).fetchone()
        if row is None:raise CompatibilityError(5009)
        if type(row[0]) is not int or row[0]<0 or row[1]!=self._cursor_digest(instance,consumer,row[0]):raise FinancialSafetyError(8011)
        return row

    @staticmethod
    def _event_integrity(db):
        # Constant-size metadata and indexed boundary probes. Full historical mapping
        # validation belongs to the separately checkpointed audit, not every call.
        counts=dict(db.execute("SELECT name,records FROM ex_storage_counts WHERE name IN ('ex_deposit_events','ex_event_positions','ex_event_consumers','ex_consumer_offsets','ex_wallets','ex_wallet_financial_epochs')"))
        if set(counts)!=set(('ex_deposit_events','ex_event_positions','ex_event_consumers','ex_consumer_offsets','ex_wallets','ex_wallet_financial_epochs')):return False
        if counts.get('ex_deposit_events')!=counts.get('ex_event_positions') or counts.get('ex_event_consumers')!=counts.get('ex_consumer_offsets'):return False
        if counts['ex_wallets']!=counts['ex_wallet_financial_epochs']:return False
        guard=db.execute('SELECT high_water,status FROM ex_event_sequence_guard WHERE id=1').fetchone()
        maximum=db.execute('SELECT coalesce(max(sequence),0) FROM ex_event_positions').fetchone()[0]
        minimum=db.execute('SELECT min(sequence) FROM ex_event_positions').fetchone()[0]
        if guard is None or guard[1]!='READY' or guard[0]!=maximum or (minimum is not None and minimum<=0):return False
        allocated=db.execute("SELECT seq FROM sqlite_sequence WHERE name='ex_event_positions'").fetchone()
        if allocated is None and maximum!=0:return False
        if allocated is not None and (type(allocated[0]) is not int or allocated[0]<maximum):return False
        return db.execute('SELECT 1 FROM ex_consumer_offsets WHERE cursor>? LIMIT 1',(maximum,)).fetchone() is None

    def _capacity(self,db,table):
        limit=dict(self.policy.record_quotas).get(table)
        if limit is not None and db.execute('SELECT records FROM ex_storage_counts WHERE name=?',(table,)).fetchone()[0]>=limit:
            self._failures+=1
            raise ResourceError(9011)
        if shutil.disk_usage(self._path.parent).free<self.policy.minimum_free_bytes:
            self._failures+=1
            raise ResourceError(9011)

    @staticmethod
    def _execution_control(db,instance):
        if db.execute('SELECT 1 FROM ex_instances WHERE id=?',(instance,)).fetchone() is None:raise FinancialSafetyError(8011)
        row=db.execute('SELECT suspended,generation,reason,actor,changed_at FROM ex_execution_controls WHERE instance=?',(instance,)).fetchone()
        if row is None:
            if db.execute('SELECT 1 FROM ex_execution_actions WHERE instance=? LIMIT 1',(instance,)).fetchone():raise FinancialSafetyError(8011)
            return dict(suspended=False,generation=0,reason=None,actor=None,changed_at=None)
        suspended,generation,reason,actor,changed=row
        proof=db.execute('SELECT details FROM ex_execution_actions WHERE instance=? AND generation=?',(instance,generation)).fetchone()
        if suspended not in (0,1) or type(generation) is not int or generation<=0 or proof is None:raise FinancialSafetyError(8011)
        try:details=json.loads(proof[0])
        except (ValueError,TypeError):raise FinancialSafetyError(8011) from None
        if (type(details) is not dict or type(details.get('suspended')) is not bool or details['suspended']!=bool(suspended)
                or details.get('reason')!=reason or details.get('actor')!=actor):raise FinancialSafetyError(8011)
        return dict(suspended=bool(suspended),generation=generation,reason=reason,actor=actor,changed_at=changed)

    @classmethod
    def _require_execution_enabled(cls,db,instance):
        if cls._execution_control(db,instance)['suspended']:raise FinancialSafetyError(8011)

    def execution_control(self,instance):
        identifier(instance)
        with self._read() as db:return self._execution_control(db,instance)

    def require_execution_enabled(self,instance):
        identifier(instance)
        with self._read() as db:self._require_execution_enabled(db,instance)

    def set_execution_suspension(self,instance,operation,suspended,*,actor,reason,expected_generation=None):
        identifier(instance);identifier(operation);identifier(actor)
        if (type(suspended) is not bool or reason not in ('OPERATOR_REQUEST','SECURITY','STORAGE','RECONCILIATION','SHUTDOWN')
                or expected_generation is not None and (type(expected_generation) is not int or not 0<=expected_generation<2**63-1)
                or not suspended and expected_generation is None):raise ValidationError(4005)
        details=canonical(dict(suspended=suspended,actor=actor,reason=reason,expected_generation=expected_generation))
        with self._atomic() as db:
            current=self._execution_control(db,instance)
            previous=db.execute('SELECT details FROM ex_execution_actions WHERE instance=? AND operation=?',(instance,operation)).fetchone()
            if previous is not None:
                if previous!=(details,):raise FinancialSafetyError(8009)
                return current  # Replaying an old resume never overrides a later suspension.
            if expected_generation is not None and current['generation']!=expected_generation:raise FinancialSafetyError(8009)
            generation=current['generation']+1
            if generation>=2**63:raise ResourceError(9011)
            db.execute('INSERT INTO ex_execution_actions VALUES (?,?,?,?)',(instance,operation,details,generation))
            db.execute('INSERT INTO ex_execution_controls VALUES (?,?,?,?,?,?) ON CONFLICT(instance) DO UPDATE SET suspended=excluded.suspended,generation=excluded.generation,reason=excluded.reason,actor=excluded.actor,changed_at=excluded.changed_at',
                (instance,int(suspended),generation,reason,actor,int(time.time())))
            return self._execution_control(db,instance)

    def operational_backlog(self,instance,alias,limit=100):
        identifier(instance);identifier(alias)
        if type(limit) is not int or not 1<=limit<=self.policy.maximum_page_size:raise ValidationError(4005)
        result={}
        with self._read() as db:
            for state in ('PENDING','RECONCILIATION_REQUIRED'):
                rows=db.execute('SELECT kind FROM ex_financial_ops INDEXED BY ex_financial_state WHERE instance=? AND alias=? AND state=? ORDER BY id LIMIT ?',(instance,alias,state,limit+1)).fetchall()
                counts={}
                for (kind,) in rows[:limit]:counts[kind]=counts.get(kind,0)+1
                result[state]=dict(sampled_records=min(len(rows),limit),truncated=len(rows)>limit,by_kind=counts)
        return result

    def storage_status(self):
        """No secrets/identifiers; counts are transactional, latencies connection-local.

        Filesystem availability is advisory: another process can consume it later.
        SQLite FULL/IOERR still causes transaction rollback and a sanitized failure.
        """
        with self._read() as db:
            page_size=db.execute('PRAGMA page_size').fetchone()[0]
            pages=db.execute('PRAGMA page_count').fetchone()[0]
            free_pages=db.execute('PRAGMA freelist_count').fetchone()[0]
            maximum_pages=db.execute('PRAGMA max_page_count').fetchone()[0]
            counts=dict(db.execute('SELECT name,records FROM ex_storage_counts ORDER BY name'))
            pending=db.execute('SELECT count(*) FROM ex_deposit_events WHERE acknowledged=0').fetchone()[0]
            backlog=dict(db.execute("SELECT status,count(*) FROM ex_monitors GROUP BY status"))
        disk=shutil.disk_usage(self._path.parent)
        allocated=pages*page_size
        percent=100*allocated//self.policy.maximum_database_bytes if self.policy.maximum_database_bytes else 100*(disk.total-disk.free)//disk.total
        quota_utilization={name:100*counts[name]//limit for name,limit in self.policy.record_quotas}
        utilization=max([percent,*quota_utilization.values()])
        status='CRITICAL' if utilization>=self.policy.critical_used_percent or disk.free<self.policy.minimum_free_bytes else ('WARNING' if utilization>=self.policy.warning_used_percent else 'OK')
        return dict(schema_version=SCHEMA_VERSION,status=status,database_bytes=allocated,free_database_bytes=free_pages*page_size,
            filesystem_free_bytes=disk.free,configured_maximum_bytes=self.policy.maximum_database_bytes,
            sqlite_maximum_bytes=maximum_pages*page_size,used_percent=percent,record_counts=counts,record_quota_used_percent=quota_utilization,
            unacknowledged_events=pending,monitor_backlog=backlog,failed_transactions=self._failures,
            transactions=self._transactions,last_transaction_seconds=self._last_seconds,maximum_transaction_seconds=self._maximum_seconds,
            page_size=self.policy.page_size,maximum_page_size=self.policy.maximum_page_size,
            maximum_materialized=self.policy.maximum_materialized,cache_kib=self.policy.cache_kib,
            archival='RETAIN_ALL; no deletion, pruning or completed archive backend')

    def page(self,kind,instance,alias=None,*,after=None,limit=None):
        """Indexed keyset page. Last row's cursor resumes without OFFSET.

        Each page is a separate read snapshot. Financial reconciliation must use a
        durable generation/revision protocol; this export primitive alone does not
        certify a consistent multi-page financial snapshot. Concurrent inserts with
        earlier keys appear on a subsequent complete scan, not necessarily this scan.
        """
        identifier(instance)
        if alias is not None:identifier(alias)
        limit=self.policy.page_size if limit is None else limit
        if type(limit) is not int or not 1<=limit<=self.policy.maximum_page_size:raise ValidationError(4005)
        definitions={
            'wallet_bindings':('ex_wallets',('alias',),'alias,node,wallet,anchor,roles,custody,backup',None),
            'accounting_consumers':('ex_event_consumers',('id',),'id',None),
            'operations':('ex_operations',('id',),'id,node,kind,details,state,owner',None),
            'allocations':('ex_allocations',('id',),'id,alias,customer,policy,label,state,genesis,script,address,groups,backup','alias'),
            'deposits':('ex_deposits',('txid','vout'),'txid,vout,genesis,alias,allocation,units,coinbase,observation','alias'),
            'financial_operations':('ex_financial_ops',('id',),'id,alias,kind,details,state,receipt,txid,network_fee,customer_charge','alias'),
        }
        if kind not in definitions:raise ValidationError(4005)
        table,keys,columns,wallet_column=definitions[kind]
        if wallet_column is not None and alias is None:raise ValidationError(4005)
        if wallet_column is None and alias is not None:raise ValidationError(4005)
        sql='SELECT '+columns+' FROM '+table+' WHERE instance=?';params=[instance]
        if wallet_column:sql+=' AND '+wallet_column+'=?';params.append(alias)
        if after is not None:
            if type(after) is not tuple or len(after)!=len(keys):raise ValidationError(4005)
            if type(after[0]) is not str or len(after[0])>128:raise ValidationError(4005)
            if len(keys)==2 and (type(after[1]) is not int or after[1]<0):raise ValidationError(4005)
            sql+=' AND ('+','.join(keys)+')>('+','.join('?' for _ in keys)+')';params.extend(after)
        sql+=' ORDER BY '+','.join(keys)+' LIMIT ?';params.append(limit)
        with self._read() as db:
            result=[]
            for row in db.execute(sql,params):
                value=dict(zip(columns.split(','),row));value['cursor']=tuple(value[key] for key in keys)
                result.append(value)
            return tuple(result)

    def financial_operation(self,instance,operation):
        with self._read() as db:return self._financial_row(db,instance,operation)

    def bind_instance(self,identity):
        if type(identity) is not ExchangeIdentity:raise ValidationError(4005)
        payload=canonical(network_scope(identity.network))
        with self._atomic() as db:
            row=db.execute('SELECT identity FROM ex_instances WHERE id=?',(identity.instance_id,)).fetchone()
            if row and row[0]!=payload:raise CompatibilityError(5001)
            if row is None and db.execute('SELECT count(*) FROM ex_instances').fetchone()[0]>=self.policy.maximum_instances:raise ResourceError(9011)
            db.execute('INSERT OR IGNORE INTO ex_instances VALUES (?,?)',(identity.instance_id,payload))

    def bind_node(self,instance_id,node_id,endpoint):
        identifier(instance_id);identifier(node_id);payload=canonical(endpoint)
        if (type(endpoint) is not dict or set(endpoint)!=set(('scope','host','port','scheme','wallet'))
                or type(endpoint['host']) is not str or not 1<=len(endpoint['host'])<=253
                or type(endpoint['port']) is not int or not 1<=endpoint['port']<=65535
                or endpoint['scheme'] not in ('http','https') or endpoint['wallet'] is not None):raise ValidationError(4005)
        with self._atomic() as db:
            instance=db.execute('SELECT identity FROM ex_instances WHERE id=?',(instance_id,)).fetchone()
            if instance is None or instance[0]!=canonical(endpoint['scope']):raise CompatibilityError(5001)
            row=db.execute('SELECT endpoint FROM ex_nodes WHERE instance=? AND node=?',(instance_id,node_id)).fetchone()
            if row and row[0]!=payload:raise CompatibilityError(5001)
            if row is None and db.execute('SELECT count(*) FROM ex_nodes WHERE instance=?',(instance_id,)).fetchone()[0]>=self.policy.maximum_nodes_per_instance:raise ResourceError(9011)
            db.execute('INSERT OR IGNORE INTO ex_nodes VALUES (?,?,?)',(instance_id,node_id,payload))

    def record_operation(self,instance_id,node_id,operation_id,kind,details):
        for value in (instance_id,node_id,operation_id):identifier(value)
        if kind not in ('configuration','observation'):raise CompatibilityError(5009)
        payload=canonical(details)
        with self._atomic() as db:
            row=db.execute('SELECT id,node,kind,state,details FROM ex_operations WHERE instance=? AND id=?',(instance_id,operation_id)).fetchone()
            if row:
                if row[1]!=node_id or row[2]!=kind or row[4]!=payload:raise FinancialSafetyError(8009)
                return Operation.from_row(row)
            self._capacity(db,'ex_operations')
            db.execute("INSERT INTO ex_operations VALUES (?,?,?,?,?,'REQUESTED',NULL)",(instance_id,operation_id,node_id,kind,payload))
            db.execute("INSERT INTO ex_history(instance,operation,previous,current,timestamp) VALUES (?,?,NULL,'REQUESTED',?)",(instance_id,operation_id,int(time.time())))
            return Operation(operation_id,node_id,kind,'REQUESTED',Operation.from_row((operation_id,node_id,kind,'REQUESTED',payload)).details)

    def operation(self,instance_id,operation_id):
        with self._read() as db:
            row=db.execute('SELECT id,node,kind,state,details FROM ex_operations WHERE instance=? AND id=?',(instance_id,operation_id)).fetchone()
            return None if row is None else Operation.from_row(row)

    def claim(self,instance_id,operation_id):
        token=uuid.uuid4().hex;owner=hashlib.sha256(token.encode()).hexdigest()
        with self._atomic() as db:
            if db.execute("UPDATE ex_operations SET state='CLAIMED',owner=? WHERE instance=? AND id=? AND state='REQUESTED'",(owner,instance_id,operation_id)).rowcount!=1:raise FinancialSafetyError(8009)
            db.execute("INSERT INTO ex_history(instance,operation,previous,current,timestamp) VALUES (?,?,'REQUESTED','CLAIMED',?)",(instance_id,operation_id,int(time.time())))
        return OperationClaim(operation_id,token)

    def _finish(self,instance_id,claim,state):
        if type(claim) is not OperationClaim:raise ValidationError(4005)
        owner=hashlib.sha256(claim.token.encode()).hexdigest()
        with self._atomic() as db:
            if db.execute("UPDATE ex_operations SET state=? WHERE instance=? AND id=? AND state='CLAIMED' AND owner=?",(state,instance_id,claim.operation_id,owner)).rowcount!=1:raise FinancialSafetyError(8009)
            db.execute("INSERT INTO ex_history(instance,operation,previous,current,timestamp) VALUES (?,?,'CLAIMED',?,?)",(instance_id,claim.operation_id,state,int(time.time())))

    def suspend(self,instance_id,claim):self._finish(instance_id,claim,'RECONCILIATION_REQUIRED')
    def complete_local(self,instance_id,claim):self._finish(instance_id,claim,'COMPLETED')

    def history(self,instance_id,operation_id):
        with self._read() as db:return tuple(db.execute('SELECT previous,current,timestamp FROM ex_history WHERE instance=? AND operation=? ORDER BY sequence',(instance_id,operation_id)))

    def bind_wallet(self,instance_id,alias,node_id,wallet,anchor,roles,custody):
        for value in (instance_id,alias,node_id):identifier(value)
        from mercatura.wallet import _name
        _name(wallet)
        if type(anchor) is not str or len(anchor)>90 or type(roles) is not tuple or not roles or any(r not in ('deposit','hot','cold','monitoring') for r in roles):raise ValidationError(4005)
        if custody not in ('online_signer','watch_only','separately_controlled_online'):raise ValidationError(4005)
        payload=canonical(sorted(set(roles)))
        with self._atomic() as db:
            endpoint=db.execute('SELECT endpoint FROM ex_nodes WHERE instance=? AND node=?',(instance_id,node_id)).fetchone()
            if endpoint is None:raise CompatibilityError(5001)
            expected=(node_id,wallet,anchor,payload,custody,endpoint[0])
            existing=db.execute('SELECT node,wallet,anchor,roles,custody,endpoint FROM ex_wallets WHERE instance=? AND alias=?',(instance_id,alias)).fetchone()
            if existing is not None:
                if existing!=expected:raise FinancialSafetyError(8009)
                return
            if self.policy.maximum_wallets_per_instance is not None and db.execute('SELECT count(*) FROM ex_wallets WHERE instance=?',(instance_id,)).fetchone()[0]>=self.policy.maximum_wallets_per_instance:raise ResourceError(9011)
            try:db.execute('INSERT INTO ex_wallets VALUES (?,?,?,?,?,?,?,?,NULL)',(instance_id,alias,*expected))
            except sqlite3.IntegrityError:raise FinancialSafetyError(8009) from None

    def wallets(self,instance_id,alias=None):
        with self._read() as db:
            sql='SELECT alias,node,wallet,anchor,roles,custody,backup FROM ex_wallets WHERE instance=?'
            params=[instance_id]
            if alias is not None:sql+=' AND alias=?';params.append(alias)
            rows=db.execute(sql+' ORDER BY alias LIMIT ?',(*params,self.policy.maximum_materialized+1)).fetchall()
            if len(rows)>self.policy.maximum_materialized:raise ResourceError(9011)
            return tuple(dict(alias=r[0],node_id=r[1],wallet=r[2],anchor=r[3],roles=tuple(json.loads(r[4])),custody=r[5],backup=None if r[6] is None else json.loads(r[6])) for r in rows)

    def record_backup(self,instance_id,alias,evidence):
        payload=canonical(evidence)
        with self._atomic() as db:
            if db.execute('UPDATE ex_wallets SET backup=? WHERE instance=? AND alias=?',(payload,instance_id,alias)).rowcount!=1:raise CompatibilityError(5009)

    @staticmethod
    def _allocation_row(db,instance,allocation):
        row=db.execute('SELECT id,alias,customer,policy,label,state,genesis,script,address,groups,backup FROM ex_allocations WHERE instance=? AND id=?',(instance,allocation)).fetchone()
        if row is None:return None
        result=dict(zip(('id','alias','customer','policy','label','state','genesis','script','address','groups','backup'),row))
        for name in ('groups','backup'):result[name]=None if result[name] is None else json.loads(result[name])
        return result

    def allocation(self,instance,request):
        with self._read() as db:
            row=db.execute('SELECT target FROM ex_allocation_requests WHERE instance=? AND id=?',(instance,request)).fetchone()
            return None if row is None or row[0] is None else self._allocation_row(db,instance,row[0])

    def preallocation_request(self,instance,request,details):
        payload=canonical(details)
        with self._atomic() as db:
            old=db.execute('SELECT details,target FROM ex_allocation_requests WHERE instance=? AND id=?',(instance,request)).fetchone()
            if old is not None:
                if old!=(payload,None):raise FinancialSafetyError(8009)
                return
            self._capacity(db,'ex_allocation_requests')
            db.execute('INSERT INTO ex_allocation_requests VALUES (?,?,?,NULL)',(instance,request,payload))

    def reserve_allocation(self,instance,request,details,label):
        payload=canonical(details);alias=details['alias'];customer=details['customer'];policy=details['policy']
        with self._atomic() as db:
            prior=db.execute('SELECT details,target FROM ex_allocation_requests WHERE instance=? AND id=?',(instance,request)).fetchone()
            if prior is not None:
                if prior[0]!=payload or prior[1] is None:raise FinancialSafetyError(8009)
                return self._allocation_row(db,instance,prior[1]),False
            wallet=db.execute('SELECT node FROM ex_wallets WHERE instance=? AND alias=?',(instance,alias)).fetchone()
            if wallet is None or wallet[0]!=details['node']:raise CompatibilityError(5001)
            self._capacity(db,'ex_allocation_requests')
            current=None
            if customer is not None:
                previous=db.execute('SELECT allocation FROM ex_customer_addresses WHERE instance=? AND customer=?',(instance,customer)).fetchone()
                if previous:current=self._allocation_row(db,instance,previous[0])
                if current and current['state']!='READY':raise FinancialSafetyError(8008)
                if current and not details['rotate']:
                    if current['alias']!=alias or current['policy']!=policy:raise FinancialSafetyError(8009)
                    db.execute('INSERT INTO ex_allocation_requests VALUES (?,?,?,?)',(instance,request,payload,current['id']))
                    return current,False
            if details['use_preallocated']:
                row=db.execute("SELECT id FROM ex_allocations WHERE instance=? AND alias=? AND policy=? AND customer IS NULL AND state='READY' ORDER BY id LIMIT 1",(instance,alias,policy)).fetchone()
                if row is None:raise ResourceError(9008)
                target=row[0]
                if customer is None:raise ValidationError(4005)
                if db.execute('UPDATE ex_allocations SET customer=? WHERE instance=? AND id=? AND customer IS NULL',(customer,instance,target)).rowcount!=1:raise FinancialSafetyError(8009)
            else:
                self._capacity(db,'ex_allocations')
                scope=db.execute('SELECT identity FROM ex_instances WHERE id=?',(instance,)).fetchone()
                if scope is None:raise CompatibilityError(5001)
                target=request;genesis=json.loads(scope[0])['genesis']
                db.execute("INSERT INTO ex_allocations VALUES (?,?,?,?,?,?,'RESERVED',?,NULL,NULL,NULL,NULL)",(instance,target,alias,customer,policy,label,genesis))
            db.execute('INSERT INTO ex_allocation_requests VALUES (?,?,?,?)',(instance,request,payload,target))
            if customer is not None:db.execute('INSERT INTO ex_customer_addresses VALUES (?,?,?) ON CONFLICT(instance,customer) DO UPDATE SET allocation=excluded.allocation',(instance,customer,target))
            return self._allocation_row(db,instance,target),not details['use_preallocated']

    def associate_allocation(self,instance,allocation,address,script,groups):
        payload=canonical(groups)
        with self._atomic() as db:
            old=self._allocation_row(db,instance,allocation)
            if old is None:raise FinancialSafetyError(8008)
            if db.execute('SELECT 1 FROM ex_internal_anchors WHERE genesis=? AND script=?',(old['genesis'],script)).fetchone():raise FinancialSafetyError(8009)
            if old['address'] is not None:
                if (old['address'],old['script'],canonical(old['groups']))!=(address,script,payload):raise FinancialSafetyError(8009)
                return
            try:db.execute("UPDATE ex_allocations SET address=?,script=?,groups=?,state='GENERATED' WHERE instance=? AND id=? AND state='RESERVED'",(address,script,payload,instance,allocation))
            except sqlite3.IntegrityError:raise FinancialSafetyError(8009) from None

    def protect_internal_destination(self,instance,alias,destination):
        """Permanently exclude an owned registered anchor from deposit allocation.

        The financial service must first reverify wallet ownership with Core. This
        local transaction reserves identity only: it authorizes no spending and
        records no customer deposit, credit or transfer receipt.
        """
        from mercatura.addresses import Address
        identifier(instance);identifier(alias)
        if type(destination) is not Address or destination.witness_version!=2:raise ValidationError(4005)
        genesis=destination.network.genesis_hash;script=destination.script_pub_key.hex()
        with self._atomic() as db:
            identity=db.execute('SELECT identity FROM ex_instances WHERE id=?',(instance,)).fetchone()
            wallet=db.execute('SELECT anchor,roles FROM ex_wallets WHERE instance=? AND alias=?',(instance,alias)).fetchone()
            if (identity!=(canonical(network_scope(destination.network)),) or wallet is None
                    or wallet[0]!=destination.text or not set(json.loads(wallet[1]))&{'hot','cold'}):raise CompatibilityError(5001)
            if db.execute('SELECT 1 FROM ex_allocations WHERE genesis=? AND script=?',(genesis,script)).fetchone():raise FinancialSafetyError(8009)
            old=db.execute('SELECT genesis,script,instance,alias,address FROM ex_internal_anchors WHERE genesis=? AND script=?',(genesis,script)).fetchone()
            expected=(genesis,script,instance,alias,destination.text)
            if old is not None:
                if old!=expected:raise FinancialSafetyError(8009)
                return
            db.execute('INSERT INTO ex_internal_anchors VALUES (?,?,?,?,?)',expected)

    def bind_custody_profile(self,instance,record,verification):
        from mercatura.addresses import Address
        from mercatura.network import Network,network_parameters
        identifier(instance);custody=identifier(record['custody_id']);payload=canonical(record)
        digest=hashlib.sha256(payload.encode()).hexdigest()
        if verification.get('status')!='OPERATOR_VERIFIED_OFFLINE' or verification.get('manifest_digest')!=digest:raise FinancialSafetyError(8011)
        # Parsing uses the supplied qualified scope's public address network; the
        # full activation/challenge identity is separately matched to the instance.
        profile=network_parameters(Network(record['scope']['network']))
        addresses=[Address.parse(text,profile) for text in record['addresses']]
        if not 1<=len(addresses)<=1000:raise ValidationError(4005)
        with self._atomic() as db:
            if db.execute('SELECT identity FROM ex_instances WHERE id=?',(instance,)).fetchone()!=(canonical(record['scope']),):raise CompatibilityError(5001)
            current=db.execute('SELECT digest,record,verification FROM ex_custody_profiles WHERE instance=? AND id=? AND active=1',(instance,custody)).fetchone()
            identity=db.execute('SELECT record FROM ex_custody_profiles WHERE instance=? AND id=? LIMIT 1',(instance,custody)).fetchone()
            if identity and json.loads(identity[0])['owner_anchor']!=record['owner_anchor']:raise FinancialSafetyError(8009)
            if current and current[0]==digest:
                if current[1]!=payload or current[2]!=canonical(verification):raise FinancialSafetyError(8009)
                return
            if current and json.loads(current[1])['owner_anchor']!=record['owner_anchor']:raise FinancialSafetyError(8009)
            active_limit=1000 if self.policy.maximum_wallets_per_instance is None else self.policy.maximum_wallets_per_instance
            if current is None and db.execute('SELECT count(*) FROM ex_custody_profiles WHERE instance=? AND active=1',(instance,)).fetchone()[0]>=active_limit:raise ResourceError(9011)
            for address in addresses:
                scope=(record['scope']['genesis'],address.script_pub_key.hex())
                old=db.execute('SELECT instance,owner_anchor,address FROM ex_custody_addresses WHERE genesis=? AND script=?',scope).fetchone()
                expected=(instance,record['owner_anchor'],address.text)
                if old is not None:
                    if old!=expected:raise FinancialSafetyError(8009)
                else:db.execute('INSERT INTO ex_custody_addresses VALUES (?,?,?,?,?)',(*scope,*expected))
            db.execute('UPDATE ex_custody_profiles SET active=0 WHERE instance=? AND id=? AND active=1',(instance,custody))
            db.execute('INSERT INTO ex_custody_profiles VALUES (?,?,?,?,?,1)',(instance,custody,digest,payload,canonical(verification)))

    def custody_profile(self,instance,custody_id):
        with self._read() as db:
            row=db.execute('SELECT record,verification,digest FROM ex_custody_profiles WHERE instance=? AND id=? AND active=1',(instance,custody_id)).fetchone()
            return None if row is None else dict(record=json.loads(row[0]),verification=json.loads(row[1]),digest=row[2])

    def authorize_treasury(self,instance,operation,approved):
        from mercatura.amounts import Amount
        identifier(operation);alias=identifier(approved['wallet_alias']);payload=canonical(approved)
        direction=approved.get('direction');purpose=approved.get('purpose')
        if direction not in ('HOT_TO_COLD','COLD_TO_HOT') or purpose!=('TREASURY_OUT' if direction=='HOT_TO_COLD' else 'TREASURY_IN'):raise ValidationError(4005)
        if Amount(approved['units']).units==0 or type(approved.get('customer_charge')) is not int or approved['customer_charge']!=0:raise ValidationError(4005)
        details={k:approved[k] for k in ('purpose','direction','custody_id','manifest_digest','genesis','node','wallet_alias','destination','script','units','maximum_network_fee')}
        with self._atomic() as db:
            profile=db.execute('SELECT digest FROM ex_custody_profiles WHERE instance=? AND id=? AND active=1',(instance,approved['custody_id'])).fetchone()
            if profile!=(approved['manifest_digest'],):raise FinancialSafetyError(8011)
            old=self._financial_row(db,instance,operation);row=self._withdrawal_row(db,instance,operation)
            if old is not None:
                if old['kind']!=purpose or old['alias']!=alias or canonical(old['details'])!=canonical(details) or row is None or canonical(row['approved'])!=payload:raise FinancialSafetyError(8009)
                return row
            if db.execute('SELECT 1 FROM ex_credit_aliases WHERE instance=? AND id=?',(instance,operation)).fetchone():raise FinancialSafetyError(8009)
            self._capacity(db,'ex_financial_ops')
            db.execute("INSERT INTO ex_financial_ops(instance,id,alias,kind,details,state) VALUES (?,?,?,?,?,'PENDING')",(instance,operation,alias,purpose,canonical(details)))
            db.execute("INSERT INTO ex_withdrawals(instance,operation,approved,state) VALUES (?,?,?,'AUTHORIZED')",(instance,operation,payload))
            self._withdrawal_history(db,instance,operation,None,'AUTHORIZED')
            return self._withdrawal_row(db,instance,operation)

    def reserve_exact_inputs(self,instance,claim,candidates,aggregate_limit):
        from mercatura.amounts import Amount,checked_total
        from mercatura.blockchain.utxo import OutPoint
        if (type(candidates) is not list or not 1<=len(candidates)<=1000 or type(aggregate_limit) is not int
                or aggregate_limit<=0 or any(type(v) is not dict or set(v)!={'txid','vout','units','script'} for v in candidates)):raise ValidationError(4005)
        points=[OutPoint(v['txid'],v['vout']) for v in candidates]
        if len(set(points))!=len(points):raise FinancialSafetyError(8005)
        total=checked_total(Amount(v['units']) for v in candidates).units
        with self._atomic() as db:
            self._require_execution_enabled(db,instance)
            row=self._withdrawal_row(db,instance,claim.operation_id);self._withdrawal_owner(row,claim,('CLAIMED',))
            if row['approved']['purpose']!='TREASURY_IN' or total<row['approved']['units']:raise FinancialSafetyError(8006)
            required=row['approved']['units']+row['approved']['maximum_network_fee']
            if db.execute('SELECT coalesce(sum(reserved_units),0) FROM ex_withdrawals WHERE instance=? AND reserved_units>0',(instance,)).fetchone()[0]+required>aggregate_limit:raise FinancialSafetyError(8007)
            for value in candidates:
                point=(row['approved']['genesis'],value['txid'],value['vout'])
                if db.execute('SELECT 1 FROM ex_input_reservations WHERE genesis=? AND txid=? AND vout=?',point).fetchone():raise FinancialSafetyError(8005)
                db.execute('INSERT INTO ex_input_reservations VALUES (?,?,?,?,?)',(*point,instance,claim.operation_id))
            db.execute("UPDATE ex_withdrawals SET state='RESERVED',inputs=?,reserved_units=? WHERE instance=? AND operation=?",(canonical(candidates),required,instance,claim.operation_id))
            self._withdrawal_history(db,instance,claim.operation_id,'CLAIMED','RESERVED')
            return self._withdrawal_row(db,instance,claim.operation_id)

    def record_treasury_receipt(self,instance,claim,proof):
        from mercatura.rpc.models import hash_identifier
        hash_identifier(proof.get('txid'));hash_identifier(proof.get('tip'))
        count=proof.get('confirmations')
        if type(count) is not int or count<0 or proof.get('status')!=('CONFIRMED' if count else 'UNCONFIRMED'):raise FinancialSafetyError(8008)
        with self._atomic() as db:
            row=self._withdrawal_row(db,instance,claim.operation_id);self._withdrawal_owner(row,claim,('SUBMISSION_PREPARED','SUBMITTED','CONFIRMED','RECONCILIATION_REQUIRED'))
            if row['approved'].get('purpose') not in ('TREASURY_OUT','TREASURY_IN') or proof.get('txid')!=row['txid'] or proof.get('units')!=row['approved']['units'] or proof.get('script')!=row['approved']['script']:raise FinancialSafetyError(8006)
            if row['mapping']!=[dict(operation_id=claim.operation_id,vout=proof.get('vout'),units=proof['units'],script=proof['script'])]:raise FinancialSafetyError(8006)
            db.execute('UPDATE ex_financial_ops SET receipt=? WHERE instance=? AND id=?',(canonical(proof),instance,claim.operation_id))
            # Queue receipt-only changes in the existing source accumulator.
            db.execute('UPDATE ex_financial_ops SET txid=txid WHERE instance=? AND id=?',(instance,claim.operation_id))
            self._release_financial_epoch(db,instance,claim.operation_id)

    def finish_allocation(self,instance,allocation,backup):
        with self._atomic() as db:
            if db.execute("UPDATE ex_allocations SET state='READY',backup=? WHERE instance=? AND id=? AND state='GENERATED'",(canonical(backup),instance,allocation)).rowcount!=1:raise FinancialSafetyError(8008)

    def customer_allocation(self,instance,customer):
        with self._read() as db:
            row=db.execute('SELECT allocation FROM ex_customer_addresses WHERE instance=? AND customer=?',(instance,customer)).fetchone()
            return None if row is None else self._allocation_row(db,instance,row[0])

    def plan_allocation_backup(self,instance,allocation,plan):
        with self._atomic() as db:
            old=self._allocation_row(db,instance,allocation)
            if old is None or old['state']!='GENERATED':raise FinancialSafetyError(8008)
            if old['backup'] is not None:
                if old['backup']!=plan:raise FinancialSafetyError(8009)
                return
            db.execute('UPDATE ex_allocations SET backup=? WHERE instance=? AND id=?',(canonical(plan),instance,allocation))

    def assigned_scripts(self,instance,alias):
        with self._read() as db:
            rows=db.execute('SELECT id,customer,script,state FROM ex_allocations WHERE instance=? AND alias=? AND customer IS NOT NULL AND script IS NOT NULL ORDER BY id LIMIT ?',(instance,alias,self.policy.maximum_materialized+1)).fetchall()
            if len(rows)>self.policy.maximum_materialized:raise ResourceError(9011)
            return tuple(dict(id=r[0],customer=r[1],script=r[2],state=r[3]) for r in rows)

    def bind_monitor(self,instance,alias,policy):
        payload=canonical(policy)
        with self._atomic() as db:
            row=db.execute('SELECT policy FROM ex_monitors WHERE instance=? AND alias=?',(instance,alias)).fetchone()
            if row and row[0]!=payload:raise FinancialSafetyError(8009)
            db.execute("INSERT OR IGNORE INTO ex_monitors VALUES (?,?,?,'RECONCILING',NULL,NULL,'')",(instance,alias,payload))

    def monitor(self,instance,alias):
        with self._read() as db:
            row=db.execute('SELECT status,tip,scan_digest,scan_after FROM ex_monitors WHERE instance=? AND alias=?',(instance,alias)).fetchone()
            if row is None:raise CompatibilityError(5009)
            return dict(zip(('status','tip','scan_digest','scan_after'),row))

    def update_monitor(self,instance,alias,*,status,tip=None,scan_digest=None,scan_after=''):
        if status not in ('READY','RECONCILING','RECONCILIATION_REQUIRED'):raise ValidationError(4005)
        with self._atomic() as db:
            if db.execute('UPDATE ex_monitors SET status=?,tip=?,scan_digest=?,scan_after=? WHERE instance=? AND alias=?',(status,tip,scan_digest,scan_after,instance,alias)).rowcount!=1:raise CompatibilityError(5009)

    def recognize_deposit(self,instance,alias,allocation,txid,vout,units,coinbase,observation):
        with self._atomic() as db:self._recognize_deposit(db,instance,alias,allocation,txid,vout,units,coinbase,observation)

    def _recognize_deposit(self,db,instance,alias,allocation,txid,vout,units,coinbase,observation):
        from mercatura.rpc.models import hash_identifier
        from mercatura.amounts import Amount
        hash_identifier(txid);Amount(units)
        if type(vout) is not int or not 0<=vout<=100000 or type(coinbase) is not bool:raise ValidationError(4005)
        payload=canonical(observation)
        owner=self._allocation_row(db,instance,allocation)
        if owner is None or owner['alias']!=alias or owner['customer'] is None:raise CompatibilityError(5001)
        genesis=owner['genesis']
        prior=db.execute('SELECT instance,alias,allocation,units,coinbase,observation FROM ex_deposits WHERE genesis=? AND txid=? AND vout=?',(genesis,txid,vout)).fetchone()
        immutable=(instance,alias,allocation,units,int(coinbase))
        if prior is not None:
            if prior[:5]!=immutable:raise FinancialSafetyError(8009)
            if prior[5]==payload:return
            db.execute('UPDATE ex_deposits SET observation=? WHERE genesis=? AND txid=? AND vout=?',(payload,genesis,txid,vout));kind='DEPOSIT_STATUS_CHANGED'
        else:
            self._capacity(db,'ex_deposits')
            db.execute('INSERT INTO ex_deposits VALUES (?,?,?,?,?,?,?,?,?)',(instance,genesis,txid,vout,alias,allocation,units,int(coinbase),payload));kind='DEPOSIT_DETECTED'
        if db.execute('SELECT count(*) FROM ex_deposit_events WHERE instance=? AND acknowledged=0',(instance,)).fetchone()[0]>=self.policy.maximum_pending_events:raise ResourceError(9011)
        event=dict(genesis=genesis,txid=txid,vout=vout,allocation=allocation,customer=owner['customer'],units=units,coinbase=coinbase,observation=observation)
        db.execute('INSERT INTO ex_deposit_events(id,instance,genesis,txid,vout,kind,payload) VALUES (?,?,?,?,?,?,?)',(uuid.uuid4().hex,instance,genesis,txid,vout,kind,canonical(event)))

    def deposits(self,instance,alias,txid=None):
        with self._read() as db:
            rows=db.execute('SELECT genesis,txid,vout,allocation,units,coinbase,observation FROM ex_deposits WHERE instance=? AND alias=?'+(' AND txid=?' if txid is not None else '')+' ORDER BY txid,vout LIMIT ?',(instance,alias,*(() if txid is None else (txid,)),self.policy.maximum_materialized+1)).fetchall()
            if len(rows)>self.policy.maximum_materialized:raise ResourceError(9011)
            return tuple(dict(genesis=r[0],txid=r[1],vout=r[2],allocation=r[3],units=r[4],coinbase=bool(r[5]),observation=json.loads(r[6])) for r in rows)

    def deposit_events(self,instance,limit=100):
        if type(limit) is not int or not 1<=limit<=1000:raise ValidationError(4005)
        with self._read() as db:
            cursor=db.execute('SELECT min(cursor) FROM ex_consumer_offsets WHERE instance=?',(instance,)).fetchone()[0]
            rows=list(db.execute('SELECT p.sequence,e.id,e.kind,e.payload FROM ex_deposit_events e JOIN ex_event_positions p ON e.id=p.event WHERE e.instance=? AND e.acknowledged=0 ORDER BY p.sequence LIMIT ?',(instance,limit)))
            if cursor is not None:
                rows.extend(db.execute('SELECT p.sequence,e.id,e.kind,e.payload FROM ex_event_positions p JOIN ex_deposit_events e ON p.event=e.id WHERE p.instance=? AND p.sequence>? ORDER BY p.sequence LIMIT ?',(instance,cursor,limit)))
            rows.extend(db.execute('SELECT p.event_sequence,e.id,e.kind,e.payload FROM ex_replay_pending p JOIN ex_deposit_events e ON p.event=e.id WHERE p.instance=? ORDER BY p.event_sequence LIMIT ?',(instance,limit)))
            unique={row[0]:row for row in rows}
            return tuple(dict(event_id=row[1],sequence=row[0],kind=row[2],payload=json.loads(row[3])) for row in sorted(unique.values())[:limit])

    @staticmethod
    def _settlement_digest(instance,alias,phase,cursor):
        return hashlib.sha256(canonical([instance,alias,phase,cursor]).encode()).hexdigest()

    @classmethod
    def _settlement_work(cls,db,instance,alias):
        row=db.execute('SELECT phase,cursor,digest,pending,notice_pending FROM ex_settlement_jobs WHERE instance=? AND alias=?',(instance,alias)).fetchone()
        if row is None:return None
        try:
            phase,raw,digest,pending,notice=row;cursor=json.loads(raw)
            if phase not in ('BOOTSTRAP','COMPLETE') or type(pending) is not int or pending<0 or notice not in (0,1):raise ValueError()
            if cursor is not None:
                from mercatura.rpc.models import hash_identifier
                if phase!='BOOTSTRAP' or type(cursor) is not list or len(cursor)!=2 or type(cursor[1]) is not int or cursor[1]<0:raise ValueError()
                hash_identifier(cursor[0])
            if digest!=cls._settlement_digest(instance,alias,phase,cursor):raise ValueError()
            exists=db.execute('SELECT 1 FROM ex_settlement_queue WHERE instance=? AND alias=? LIMIT 1',(instance,alias)).fetchone() is not None
            if (pending>0)!=exists:raise ValueError()
        except (ValueError,TypeError,KeyError,ValidationError):raise FinancialSafetyError(8011) from None
        return dict(phase=phase,cursor=cursor,pending=pending,notice_pending=bool(notice),complete=phase=='COMPLETE' and pending==0 and not notice)

    @classmethod
    def _settlement_blocked(cls,db,instance,alias):
        state=cls._settlement_work(db,instance,alias)
        return state is not None and not state['complete']

    def begin_settlement_work(self,instance,alias):
        with self._atomic() as db:
            if self._settlement_work(db,instance,alias) is None:
                db.execute("INSERT INTO ex_settlement_jobs(instance,alias,phase,cursor,digest) VALUES (?,?,'BOOTSTRAP','null',?)",(instance,alias,self._settlement_digest(instance,alias,'BOOTSTRAP',None)))

    def settlement_work_state(self,instance,alias):
        with self._read() as db:
            state=self._settlement_work(db,instance,alias)
            if state is None:raise FinancialSafetyError(8011)
            return state

    def advance_settlement_work(self,instance,alias,tip,maximum_rows,evaluate):
        if type(maximum_rows) is not int or not 1<=maximum_rows<=self.policy.maximum_page_size:raise ValidationError(4005)
        with self._atomic() as db:
            if db.execute('SELECT status,tip FROM ex_monitors WHERE instance=? AND alias=?',(instance,alias)).fetchone()!=('READY',tip):raise FinancialSafetyError(8011)
            state=self._settlement_work(db,instance,alias)
            if state is None:raise FinancialSafetyError(8011)
            phase=state['phase'];cursor=state['cursor'];processed=0
            def apply(row):
                genesis,txid,vout,units,coinbase,observation=row
                result=evaluate(dict(genesis=genesis,txid=txid,vout=vout,units=units,coinbase=bool(coinbase),observation=json.loads(observation)))
                self._settlement(db,instance,alias,result,tip)
                db.execute('DELETE FROM ex_settlement_queue WHERE instance=? AND genesis=? AND txid=? AND vout=?',(instance,genesis,txid,vout))
            if phase=='BOOTSTRAP':
                condition='' if cursor is None else ' AND (txid,vout)>(?,?)'
                rows=db.execute('SELECT genesis,txid,vout,units,coinbase,observation FROM ex_deposits WHERE instance=? AND alias=?'+condition+' ORDER BY txid,vout LIMIT ?',(instance,alias,*(() if cursor is None else cursor),maximum_rows)).fetchall()
                for row in rows:apply(row)
                processed=len(rows)
                if len(rows)<maximum_rows:phase='COMPLETE';cursor=None
                else:cursor=[rows[-1][1],rows[-1][2]]
            if phase=='COMPLETE' and processed<maximum_rows:
                rows=db.execute('SELECT d.genesis,d.txid,d.vout,d.units,d.coinbase,d.observation FROM ex_settlement_queue q INDEXED BY ex_settlement_queue_order JOIN ex_deposits d ON d.genesis=q.genesis AND d.txid=q.txid AND d.vout=q.vout WHERE q.instance=? AND q.alias=? ORDER BY q.sequence LIMIT ?',(instance,alias,maximum_rows-processed)).fetchall()
                for row in rows:apply(row)
                processed+=len(rows)
            db.execute('UPDATE ex_settlement_jobs SET phase=?,cursor=?,digest=? WHERE instance=? AND alias=?',(phase,canonical(cursor),self._settlement_digest(instance,alias,phase,cursor),instance,alias))
            result=self._settlement_work(db,instance,alias)
            if not result['complete']:db.execute("UPDATE ex_monitors SET status='RECONCILING' WHERE instance=? AND alias=?",(instance,alias))
            return dict(result,processed=processed)

    def bind_settlement_policy(self,instance,alias,policy):
        payload=canonical(policy)
        with self._atomic() as db:
            old=db.execute('SELECT policy FROM ex_settlement_policies WHERE instance=? AND alias=?',(instance,alias)).fetchone()
            if old and old[0]!=payload:raise FinancialSafetyError(8009)
            db.execute('INSERT OR IGNORE INTO ex_settlement_policies VALUES (?,?,?)',(instance,alias,payload))

    def _settlement(self,db,instance,alias,evaluation,tip):
        genesis=evaluation['genesis'];txid=evaluation['txid'];vout=evaluation['vout']
        deposit=db.execute('SELECT allocation,units,coinbase FROM ex_deposits WHERE instance=? AND alias=? AND genesis=? AND txid=? AND vout=?',(instance,alias,genesis,txid,vout)).fetchone()
        if deposit is None or evaluation['units']!=deposit[1] or evaluation['coinbase']!=bool(deposit[2]):raise FinancialSafetyError(8009)
        old=db.execute('SELECT evaluation FROM ex_settlements WHERE instance=? AND genesis=? AND txid=? AND vout=?',(instance,genesis,txid,vout)).fetchone()
        payload=canonical(evaluation)
        if not evaluation['eligible']:
            db.execute("UPDATE ex_financial_ops SET state='RECONCILIATION_REQUIRED' WHERE instance=? AND id=(SELECT operation FROM ex_credit_requests WHERE instance=? AND genesis=? AND txid=? AND vout=?) AND state IN ('PENDING','SETTLED')",(instance,instance,genesis,txid,vout))
        if old and old[0]==payload:
            db.execute('UPDATE ex_settlements SET tip=? WHERE instance=? AND genesis=? AND txid=? AND vout=?',(tip,instance,genesis,txid,vout));return
        if db.execute('SELECT count(*) FROM ex_deposit_events WHERE instance=? AND acknowledged=0',(instance,)).fetchone()[0]>=self.policy.maximum_pending_events:raise ResourceError(9011)
        db.execute('INSERT INTO ex_settlements VALUES (?,?,?,?,?,?) ON CONFLICT(instance,genesis,txid,vout) DO UPDATE SET evaluation=excluded.evaluation,tip=excluded.tip',(instance,genesis,txid,vout,payload,tip))
        kind='DEPOSIT_ELIGIBILITY_REVOKED' if old and json.loads(old[0])['eligible'] and not evaluation['eligible'] else 'DEPOSIT_ELIGIBILITY_CHANGED'
        db.execute('INSERT INTO ex_deposit_events(id,instance,genesis,txid,vout,kind,payload) VALUES (?,?,?,?,?,?,?)',(uuid.uuid4().hex,instance,genesis,txid,vout,kind,payload))

    def record_settlements(self,instance,alias,evaluations,tip):
        if type(evaluations) is not list or len(evaluations)>self.policy.maximum_page_size:raise ValidationError(4005)
        with self._atomic() as db:
            monitor=db.execute('SELECT status,tip FROM ex_monitors WHERE instance=? AND alias=?',(instance,alias)).fetchone()
            if monitor!=('READY',tip):raise FinancialSafetyError(8011)
            for evaluation in evaluations:self._settlement(db,instance,alias,evaluation,tip)

    def settlements(self,instance,alias):
        with self._read() as db:
            rows=db.execute('SELECT s.evaluation,s.tip FROM ex_settlements s JOIN ex_deposits d ON s.instance=d.instance AND s.genesis=d.genesis AND s.txid=d.txid AND s.vout=d.vout WHERE s.instance=? AND d.alias=? ORDER BY s.txid,s.vout LIMIT ?',(instance,alias,self.policy.maximum_materialized+1)).fetchall()
            if len(rows)>self.policy.maximum_materialized:raise ResourceError(9011)
            monitor=db.execute('SELECT status FROM ex_monitors WHERE instance=? AND alias=?',(instance,alias)).fetchone()
            values=[]
            for row in rows:
                value=dict(**json.loads(row[0]),observed_tip=row[1])
                if monitor!=('READY',) or self._settlement_blocked(db,instance,alias):value.update(state='SUSPENDED',eligible=False)
                values.append(value)
            return tuple(values)

    def suspend_settlements(self,instance,alias):
        # The durable wallet gate makes all eligibility reads fail closed without
        # materializing/re-writing lifetime history. Per-deposit changes remain in
        # the bounded work queue and produce normal durable eligibility events.
        with self._atomic() as db:
            prior=db.execute('SELECT status FROM ex_monitors WHERE instance=? AND alias=?',(instance,alias)).fetchone()
            db.execute("UPDATE ex_monitors SET status='RECONCILIATION_REQUIRED' WHERE instance=? AND alias=?",(instance,alias))
            db.execute("INSERT OR IGNORE INTO ex_settlement_jobs(instance,alias,phase,cursor,digest) VALUES (?,?,'BOOTSTRAP','null',?)",(instance,alias,self._settlement_digest(instance,alias,'BOOTSTRAP',None)))
            if prior!=('RECONCILIATION_REQUIRED',):db.execute('UPDATE ex_settlement_jobs SET notice_pending=1 WHERE instance=? AND alias=?',(instance,alias))
        # The gate is already durable even if the bounded outbox is full. The
        # pending notification survives and is retried as non-financial work.
        self.flush_settlement_notice(instance,alias)

    def flush_settlement_notice(self,instance,alias):
        with self._atomic() as db:
            row=db.execute('SELECT notice_pending FROM ex_settlement_jobs WHERE instance=? AND alias=?',(instance,alias)).fetchone()
            if row is None or row==(0,):return
            if row!=(1,):raise FinancialSafetyError(8011)
            anchor=db.execute('SELECT genesis,txid,vout FROM ex_deposits WHERE instance=? AND alias=? ORDER BY txid,vout LIMIT 1',(instance,alias)).fetchone()
            if anchor is not None:
                if db.execute('SELECT count(*) FROM ex_deposit_events WHERE instance=? AND acknowledged=0',(instance,)).fetchone()[0]>=self.policy.maximum_pending_events:raise ResourceError(9011)
                payload=canonical(dict(wallet_alias=alias,scope='ALL_WALLET_DEPOSITS',reconciliation_required=True,
                    anchor_is_routing_only=True,automatic_fund_recovery=False))
                db.execute("INSERT INTO ex_deposit_events(id,instance,genesis,txid,vout,kind,payload) VALUES (?,?,?,?,?,'WALLET_SETTLEMENT_SUSPENDED',?)",(uuid.uuid4().hex,instance,*anchor,payload))
            db.execute('UPDATE ex_settlement_jobs SET notice_pending=0 WHERE instance=? AND alias=?',(instance,alias))

    @staticmethod
    def _financial_row(db,instance,operation):
        row=db.execute('SELECT id,alias,kind,details,state,receipt,txid,network_fee,customer_charge,reconciliation_epoch FROM ex_financial_ops WHERE instance=? AND id=?',(instance,operation)).fetchone()
        if row is None:return None
        epoch=db.execute('SELECT epoch FROM ex_wallet_financial_epochs WHERE instance=? AND alias=?',(instance,row[1])).fetchone()
        if epoch is None or type(row[9]) is not int or row[9]<0 or row[9]>epoch[0]:raise FinancialSafetyError(8011)
        state='RECONCILIATION_REQUIRED' if epoch is not None and row[9]<epoch[0] and row[4] in ('PENDING','SETTLED') else row[4]
        return dict(operation_id=row[0],alias=row[1],kind=row[2],details=json.loads(row[3]),state=state,receipt=None if row[5] is None else json.loads(row[5]),txid=row[6],network_fee=row[7],customer_charge=row[8])

    def financial_operations(self,instance,alias):
        with self._read() as db:
            rows=db.execute('SELECT id FROM ex_financial_ops WHERE instance=? AND alias=? ORDER BY id LIMIT ?',(instance,alias,self.policy.maximum_materialized+1)).fetchall()
            if len(rows)>self.policy.maximum_materialized:raise ResourceError(9011)
            return tuple(self._financial_row(db,instance,row[0]) for row in rows)

    def record_financial_operation(self,instance,alias,operation,kind,details,customer_charge=0):
        identifier(operation);payload=canonical(details)
        if kind not in ('DEPOSIT_CREDIT','WITHDRAWAL','WITHDRAWAL_BATCH'):raise ValidationError(4005)
        with self._atomic() as db:
            old=self._financial_row(db,instance,operation)
            if old:
                if old['alias']!=alias or old['kind']!=kind or canonical(old['details'])!=payload or old['customer_charge']!=customer_charge:raise FinancialSafetyError(8009)
                return old
            if db.execute('SELECT 1 FROM ex_credit_aliases WHERE instance=? AND id=?',(instance,operation)).fetchone():raise FinancialSafetyError(8009)
            self._capacity(db,'ex_financial_ops')
            db.execute("INSERT INTO ex_financial_ops(instance,id,alias,kind,details,state,customer_charge) VALUES (?,?,?,?,?,'PENDING',?)",(instance,operation,alias,kind,payload,customer_charge))
            return self._financial_row(db,instance,operation)

    @staticmethod
    def _internal_receipt_id(instance,operation):
        return 'sdk4-internal-'+hashlib.sha256(canonical([instance,operation]).encode()).hexdigest()

    def authorize_internal_transfer(self,instance,operation,approved):
        """Atomic local intent only; caller must verify Core identity and approvals."""
        from mercatura.amounts import Amount
        identifier(instance);identifier(operation);payload=canonical(approved)
        source=identifier(approved['wallet_alias']);target=identifier(approved['target_alias'])
        if (approved.get('purpose')!='CONSOLIDATION' or type(approved.get('customer_charge')) is not int
                or approved['customer_charge']!=0 or Amount(approved['units']).units==0):raise ValidationError(4005)
        details={key:approved[key] for key in ('purpose','genesis','node','wallet_alias','target_alias','destination','script','units','maximum_network_fee')}
        intents=[(operation,source,'INTERNAL_TRANSFER',details)]
        if source!=target:
            intents.append((self._internal_receipt_id(instance,operation),target,'INTERNAL_RECEIPT',dict(source_operation=operation,source_alias=source,target_alias=target,genesis=approved['genesis'],units=approved['units'],script=approved['script'])))
        with self._atomic() as db:
            anchor=db.execute('SELECT instance,alias,address FROM ex_internal_anchors WHERE genesis=? AND script=?',(approved['genesis'],approved['script'])).fetchone()
            if anchor!=(instance,target,approved['destination']):raise FinancialSafetyError(8009)
            prior=self._withdrawal_row(db,instance,operation)
            if prior is not None and canonical(prior['approved'])!=payload:raise FinancialSafetyError(8009)
            scheduled=approved.get('scheduled',False)
            if type(scheduled) is not bool:raise ValidationError(4005)
            if scheduled:
                deadline=approved.get('not_before');interval=approved.get('schedule_interval_seconds')
                if type(deadline) is not int or not 0<=deadline<2**63 or type(interval) is not int or not 0<=interval<=31536000:raise ValidationError(4005)
                job=db.execute('SELECT alias,not_before FROM ex_consolidation_jobs WHERE instance=? AND operation=?',(instance,operation)).fetchone()
                if prior is not None:
                    if job!=(source,deadline):raise FinancialSafetyError(8011)
                else:
                    latest=db.execute('SELECT not_before FROM ex_consolidation_jobs WHERE instance=? AND alias=? ORDER BY not_before DESC LIMIT 1',(instance,source)).fetchone()
                    if latest is not None and deadline<latest[0]+interval:raise FinancialSafetyError(8009)
                    if db.execute('SELECT count(*) FROM ex_consolidation_jobs INDEXED BY ex_consolidation_due WHERE instance=? AND alias=? AND pending=1',(instance,source)).fetchone()[0]>=self.policy.maximum_batch_queue:raise ResourceError(9011)
            for identity,alias,kind,terms in intents:
                old=self._financial_row(db,instance,identity)
                if old is not None:
                    if old['alias']!=alias or old['kind']!=kind or canonical(old['details'])!=canonical(terms) or old['customer_charge']!=0:raise FinancialSafetyError(8009)
                elif prior is not None:raise FinancialSafetyError(8011)
                else:
                    if db.execute('SELECT 1 FROM ex_credit_aliases WHERE instance=? AND id=?',(instance,identity)).fetchone():raise FinancialSafetyError(8009)
                    self._capacity(db,'ex_financial_ops')
                    proof=canonical(dict(same_wallet=True)) if kind=='INTERNAL_TRANSFER' and source==target else None
                    db.execute("INSERT INTO ex_financial_ops(instance,id,alias,kind,details,state,receipt) VALUES (?,?,?,?,?,'PENDING',?)",(instance,identity,alias,kind,canonical(terms),proof))
            if prior is not None:return prior
            db.execute("INSERT INTO ex_withdrawals(instance,operation,approved,state) VALUES (?,?,?,'AUTHORIZED')",(instance,operation,payload))
            if scheduled:db.execute('INSERT INTO ex_consolidation_jobs VALUES (?,?,?,?,1)',(instance,operation,source,deadline))
            self._withdrawal_history(db,instance,operation,None,'AUTHORIZED')
            return self._withdrawal_row(db,instance,operation)

    def consolidation_deadline(self,instance,alias):
        with self._read() as db:
            row=db.execute('SELECT not_before FROM ex_consolidation_jobs WHERE instance=? AND alias=? ORDER BY not_before DESC LIMIT 1',(instance,alias)).fetchone()
            return None if row is None else row[0]

    def due_consolidations(self,instance,alias,now,limit=64):
        if type(now) is not int or not 0<=now<2**63 or type(limit) is not int or not 1<=limit<=self.policy.maximum_page_size:raise ValidationError(4005)
        with self._read() as db:
            return tuple(row[0] for row in db.execute('SELECT operation FROM ex_consolidation_jobs INDEXED BY ex_consolidation_due WHERE instance=? AND alias=? AND pending=1 AND not_before<=? ORDER BY not_before,operation LIMIT ?',(instance,alias,now,limit)))

    def observe_internal_receipt(self,instance,claim,txid,observation):
        """Persist an independently Core-verified internal receipt, never a credit."""
        from mercatura.amounts import Amount
        from mercatura.rpc.models import hash_identifier
        if type(claim) is not OperationClaim:raise FinancialSafetyError(8009)
        operation=identifier(claim.operation_id);hash_identifier(txid);payload=canonical(observation)
        count=observation.get('confirmations')
        if (type(count) is not int or count<0 or observation.get('status')!=('CONFIRMED' if count else 'UNCONFIRMED')
                or observation.get('active_chain') is not bool(count)):raise FinancialSafetyError(8008)
        with self._atomic() as db:
            source=self._financial_row(db,instance,operation);row=self._withdrawal_row(db,instance,operation)
            self._withdrawal_owner(row,claim,('SUBMITTED','CONFIRMED','RECONCILIATION_REQUIRED'))
            if (source is None or source['kind']!='INTERNAL_TRANSFER' or row is None or row['txid']!=txid
                    or row['submission'] is None or row['state'] not in ('SUBMITTED','CONFIRMED','RECONCILIATION_REQUIRED')):raise FinancialSafetyError(8009)
            approved=row['approved'];alias=approved['target_alias']
            if Amount(observation['units']).units!=approved['units'] or observation.get('script')!=approved['script']:raise FinancialSafetyError(8006)
            expected=dict(operation_id=operation,vout=observation.get('vout'),units=approved['units'],script=approved['script'])
            if row['mapping']!=[expected]:raise FinancialSafetyError(8006)
            if alias==source['alias']:return
            target=self._internal_receipt_id(instance,operation);receipt=self._financial_row(db,instance,target)
            if (receipt is None or receipt['alias']!=alias or receipt['kind']!='INTERNAL_RECEIPT'
                    or receipt['details'].get('source_operation')!=operation):raise FinancialSafetyError(8011)
            if receipt['txid'] not in (None,txid):raise FinancialSafetyError(8009)
            state='SETTLED' if count else 'PENDING'
            if (receipt['txid']==txid and canonical(receipt['receipt'])==payload and receipt['state']==state
                    and canonical(source['receipt'])==payload):return
            # Updating txid also enqueues status-only receipt changes in the existing
            # durable source accumulator, including when the txid itself is unchanged.
            db.execute('UPDATE ex_financial_ops SET txid=?,receipt=?,state=? WHERE instance=? AND id=?',
                (txid,payload,state,instance,target))
            db.execute('UPDATE ex_financial_ops SET receipt=? WHERE instance=? AND id=?',(payload,instance,operation))
            self._release_financial_epoch(db,instance,target)

    def credit_request(self,instance,alias,operation,deposit,details):
        identifier(operation)
        with self._atomic() as db:
            genesis,txid,vout=(deposit[k] for k in ('genesis','txid','vout'))
            existing_alias=db.execute('SELECT operation FROM ex_credit_aliases WHERE instance=? AND id=?',(instance,operation)).fetchone()
            old_credit=db.execute('SELECT operation FROM ex_credit_requests WHERE genesis=? AND txid=? AND vout=?',(genesis,txid,vout)).fetchone()
            if existing_alias and (not old_credit or old_credit[0]!=existing_alias[0]):raise FinancialSafetyError(8009)
            if old_credit:
                old=self._financial_row(db,instance,old_credit[0])
                if old is None or old['alias']!=alias or canonical(old['details'])!=canonical(details):raise FinancialSafetyError(8009)
                occupied=self._financial_row(db,instance,operation)
                if occupied and occupied['operation_id']!=old_credit[0]:raise FinancialSafetyError(8009)
                db.execute('INSERT OR IGNORE INTO ex_credit_aliases VALUES (?,?,?)',(instance,operation,old_credit[0]))
                return old
            if self._financial_row(db,instance,operation) is not None:raise FinancialSafetyError(8009)
            policy=db.execute('SELECT evaluation FROM ex_settlements WHERE instance=? AND genesis=? AND txid=? AND vout=?',(instance,genesis,txid,vout)).fetchone()
            monitor=db.execute('SELECT status FROM ex_monitors WHERE instance=? AND alias=?',(instance,alias)).fetchone()
            gate=db.execute('SELECT status FROM ex_accounting_gates WHERE instance=? AND alias=?',(instance,alias)).fetchone()
            if self._settlement_blocked(db,instance,alias) or not policy or json.loads(policy[0]).get('eligible') is not True or monitor!=('READY',) or gate!=('READY',):raise FinancialSafetyError(8011)
            self._capacity(db,'ex_financial_ops')
            if db.execute('SELECT count(*) FROM ex_deposit_events WHERE instance=? AND acknowledged=0',(instance,)).fetchone()[0]>=self.policy.maximum_pending_events:raise ResourceError(9011)
            db.execute("INSERT INTO ex_financial_ops(instance,id,alias,kind,details,state) VALUES (?,?,?,'DEPOSIT_CREDIT',?,'PENDING')",(instance,operation,alias,canonical(details)))
            db.execute('INSERT INTO ex_credit_requests VALUES (?,?,?,?,?)',(instance,genesis,txid,vout,operation))
            db.execute('INSERT INTO ex_credit_aliases VALUES (?,?,?)',(instance,operation,operation))
            db.execute("INSERT INTO ex_deposit_events(id,instance,genesis,txid,vout,kind,payload) VALUES (?,?,?,?,?,'CREDIT_REQUESTED',?)",(uuid.uuid4().hex,instance,genesis,txid,vout,canonical(dict(operation_id=operation,**details))))
            return self._financial_row(db,instance,operation)

    def financial_receipt(self,instance,operation,receipt,*,reconciliation_ready=False):
        payload=canonical(receipt)
        with self._atomic() as db:
            alias=db.execute('SELECT operation FROM ex_credit_aliases WHERE instance=? AND id=?',(instance,operation)).fetchone()
            operation=alias[0] if alias else operation
            old=self._financial_row(db,instance,operation)
            if old is None or old['kind']!='DEPOSIT_CREDIT':raise FinancialSafetyError(8009)
            if old['receipt'] is not None:
                if canonical({k:v for k,v in old['receipt'].items() if k!='reversal'})!=payload:raise FinancialSafetyError(8009)
                return old
            if receipt['units']!=old['details']['units']:raise FinancialSafetyError(8006)
            gate=db.execute('SELECT status FROM ex_accounting_gates WHERE instance=? AND alias=?',(instance,old['alias'])).fetchone()
            d=old['details'];eligibility=db.execute('SELECT evaluation FROM ex_settlements WHERE instance=? AND genesis=? AND txid=? AND vout=?',(instance,d['genesis'],d['txid'],d['vout'])).fetchone()
            monitor=db.execute('SELECT status FROM ex_monitors WHERE instance=? AND alias=?',(instance,old['alias'])).fetchone()
            state='SETTLED' if not self._settlement_blocked(db,instance,old['alias']) and reconciliation_ready is True and monitor==('READY',) and gate==('READY',) and eligibility and json.loads(eligibility[0])['eligible'] and old['state']=='PENDING' else 'RECONCILIATION_REQUIRED'
            db.execute('UPDATE ex_financial_ops SET receipt=?,state=? WHERE instance=? AND id=?',(payload,state,instance,operation))
            return self._financial_row(db,instance,operation)

    def financial_reversal_receipt(self,instance,operation,receipt):
        payload=canonical(receipt)
        with self._atomic() as db:
            alias=db.execute('SELECT operation FROM ex_credit_aliases WHERE instance=? AND id=?',(instance,operation)).fetchone()
            operation=alias[0] if alias else operation
            old=self._financial_row(db,instance,operation)
            if old is None or old['kind']!='DEPOSIT_CREDIT' or old['receipt'] is None:raise FinancialSafetyError(8009)
            if receipt['units']!=old['details']['units']:raise FinancialSafetyError(8006)
            if 'reversal' in old['receipt']:
                if canonical(old['receipt']['reversal'])!=payload:raise FinancialSafetyError(8009)
                return old
            db.execute("UPDATE ex_financial_ops SET receipt=?,state='REVERSED' WHERE instance=? AND id=?",(canonical(dict(old['receipt'],reversal=receipt)),instance,operation))
            return self._financial_row(db,instance,operation)

    def record_accounting_report(self,instance,alias,report,*,source_revision=None,history_revision=None):
        payload=canonical(report);status=report['status']
        if status not in ('READY','RECONCILING','RECONCILIATION_REQUIRED'):raise ValidationError(4005)
        with self._atomic() as db:
            if status=='READY' and source_revision is not None:
                source=self._recon_load(db,instance,alias);history=self._history_load(db,instance,alias);audit=self._core_audit_load(db,instance,alias)
                if (not source['local_complete'] or source['revision']!=source_revision or history['revision']!=history_revision
                        or history['known']!=report.get('native_core_txcount')
                        or self._settlement_blocked(db,instance,alias) or not audit['complete']
                        or any(audit['value'][k] for k in ('unexpected','missing','unknown'))
                        or db.execute('SELECT status,tip FROM ex_monitors WHERE instance=? AND alias=?',(instance,alias)).fetchone()!=('READY',report['tip'])):raise FinancialSafetyError(8011)
            db.execute('INSERT INTO ex_accounting_gates VALUES (?,?,?,?) ON CONFLICT(instance,alias) DO UPDATE SET status=excluded.status,report=excluded.report',(instance,alias,status,payload))
            if status=='RECONCILIATION_REQUIRED':
                # A durable range barrier preserves existing per-operation holds
                # without rewriting all historical operation rows in this transaction.
                db.execute('INSERT INTO ex_wallet_financial_epochs VALUES (?,?,1) ON CONFLICT(instance,alias) DO UPDATE SET epoch=epoch+1',(instance,alias))

    def financial_hold_exists(self,instance,alias):
        with self._read() as db:
            if self._settlement_blocked(db,instance,alias):return True
            if db.execute("SELECT 1 FROM ex_withdrawals INDEXED BY ex_submission_pending WHERE instance=? AND state='SUBMISSION_PREPARED' LIMIT 1",(instance,)).fetchone():return True
            # Publication and target receipt commit are separate boundaries. The
            # retained source proof stays NULL until target verification succeeds,
            # so even a failed attempt to write a hold cannot release new spending.
            if db.execute("SELECT 1 FROM ex_financial_ops INDEXED BY ex_internal_unverified WHERE instance=? AND alias=? AND kind='INTERNAL_TRANSFER' AND txid IS NOT NULL AND receipt IS NULL LIMIT 1",(instance,alias)).fetchone():return True
            if db.execute("SELECT 1 FROM ex_financial_ops INDEXED BY ex_treasury_unverified WHERE instance=? AND alias=? AND kind IN ('TREASURY_OUT','TREASURY_IN') AND txid IS NOT NULL AND receipt IS NULL LIMIT 1",(instance,alias)).fetchone():return True
            if db.execute("SELECT 1 FROM ex_financial_ops WHERE instance=? AND alias=? AND state='RECONCILIATION_REQUIRED' LIMIT 1",(instance,alias)).fetchone():return True
            epoch=db.execute('SELECT epoch FROM ex_wallet_financial_epochs WHERE instance=? AND alias=?',(instance,alias)).fetchone()
            return bool(epoch and db.execute("SELECT 1 FROM ex_financial_ops WHERE instance=? AND alias=? AND reconciliation_epoch<? AND state IN ('PENDING','SETTLED') LIMIT 1",(instance,alias,epoch[0])).fetchone())

    @staticmethod
    def _release_financial_epoch(db,instance,operation):
        # Called only alongside the existing verified submitted/confirmed transition.
        db.execute('UPDATE ex_financial_ops SET reconciliation_epoch=coalesce((SELECT epoch FROM ex_wallet_financial_epochs e WHERE e.instance=ex_financial_ops.instance AND e.alias=ex_financial_ops.alias),0) WHERE instance=? AND id=?',(instance,operation))

    def settlement(self,instance,alias,txid,vout):
        with self._read() as db:
            row=db.execute('SELECT s.evaluation,s.tip FROM ex_settlements s JOIN ex_deposits d ON s.genesis=d.genesis AND s.txid=d.txid AND s.vout=d.vout WHERE s.instance=? AND d.instance=? AND d.alias=? AND s.txid=? AND s.vout=?',(instance,instance,alias,txid,vout)).fetchone()
            if row is None:return None
            value=dict(**json.loads(row[0]),observed_tip=row[1])
            if db.execute('SELECT status FROM ex_monitors WHERE instance=? AND alias=?',(instance,alias)).fetchone()!=('READY',) or self._settlement_blocked(db,instance,alias):value.update(state='SUSPENDED',eligible=False)
            return value

    def subscribe_accounting(self,instance,consumer):
        identifier(consumer)
        with self._atomic() as db:
            if db.execute('SELECT 1 FROM ex_event_consumers WHERE instance=? AND id=?',(instance,consumer)).fetchone():return
            if self.policy.maximum_consumers_per_instance is not None and db.execute('SELECT count(*) FROM ex_event_consumers WHERE instance=?',(instance,)).fetchone()[0]>=self.policy.maximum_consumers_per_instance:raise ResourceError(9011)
            db.execute('INSERT INTO ex_event_consumers VALUES (?,?)',(instance,consumer))
            db.execute('INSERT INTO ex_consumer_offsets VALUES (?,?,0,?)',(instance,consumer,self._cursor_digest(instance,consumer,0)))

    def accounting_events(self,instance,consumer,limit=100):
        if type(limit) is not int or not 1<=limit<=1000:raise ValidationError(4005)
        with self._atomic() as db:
            cursor=self._consumer_cursor(db,instance,consumer)
            pending=db.execute('SELECT p.sequence,e.id,e.kind,e.payload FROM ex_event_delivery d JOIN ex_deposit_events e ON d.event=e.id JOIN ex_event_positions p ON e.id=p.event WHERE d.instance=? AND d.consumer=? AND d.acknowledged=0 ORDER BY p.sequence LIMIT ?',(instance,consumer,limit)).fetchall()
            if pending:return tuple(dict(event_id=r[1],sequence=r[0],kind=r[2],payload=json.loads(r[3]),replay=True) for r in pending)
            rows=db.execute('SELECT p.sequence,e.id,e.kind,e.payload FROM ex_event_positions p JOIN ex_deposit_events e ON p.event=e.id WHERE p.instance=? AND p.sequence>? ORDER BY p.sequence LIMIT ?',(instance,cursor[0],limit)).fetchall()
            for row in rows:
                db.execute('INSERT INTO ex_event_delivery(instance,consumer,event) VALUES (?,?,?)',(instance,consumer,row[1]))
                db.execute('INSERT INTO ex_replay_pending VALUES (?,?,?,1) ON CONFLICT(instance,event) DO UPDATE SET deliveries=deliveries+1',(instance,row[1],row[0]))
            if rows:db.execute('UPDATE ex_consumer_offsets SET cursor=?,digest=? WHERE instance=? AND consumer=?',(rows[-1][0],self._cursor_digest(instance,consumer,rows[-1][0]),instance,consumer))
            return tuple(dict(event_id=r[1],sequence=r[0],kind=r[2],payload=json.loads(r[3]),replay=False) for r in rows)

    def acknowledge_accounting(self,instance,consumer,event):
        return self.acknowledge_accounting_batch(instance,consumer,(event,))

    def acknowledge_accounting_batch(self,instance,consumer,events):
        if type(events) is not tuple or not 1<=len(events)<=self.policy.maximum_page_size:raise ValidationError(4005)
        for event in events:identifier(event)
        if len(set(events))!=len(events):raise ValidationError(4005)
        with self._atomic() as db:
            self._consumer_cursor(db,instance,consumer)
            for event in events:self._acknowledge_event(db,instance,consumer,event)

    @staticmethod
    def _acknowledge_event(db,instance,consumer,event):
        delivery=db.execute('SELECT acknowledged FROM ex_event_delivery WHERE instance=? AND consumer=? AND event=?',(instance,consumer,event)).fetchone()
        if delivery is None:raise FinancialSafetyError(8009)
        if delivery==(1,):return
        db.execute('UPDATE ex_event_delivery SET acknowledged=1 WHERE instance=? AND consumer=? AND event=?',(instance,consumer,event))
        count=db.execute('SELECT deliveries FROM ex_replay_pending WHERE instance=? AND event=?',(instance,event)).fetchone()
        if count is None:raise FinancialSafetyError(8008)
        if count==(1,):db.execute('DELETE FROM ex_replay_pending WHERE instance=? AND event=?',(instance,event))
        else:db.execute('UPDATE ex_replay_pending SET deliveries=deliveries-1 WHERE instance=? AND event=?',(instance,event))
        outstanding=db.execute('SELECT 1 FROM ex_event_consumers c LEFT JOIN ex_event_delivery d ON c.instance=d.instance AND c.id=d.consumer AND d.event=? WHERE c.instance=? AND (d.acknowledged IS NULL OR d.acknowledged=0) LIMIT 1',(event,instance)).fetchone()
        if outstanding is None:db.execute('UPDATE ex_deposit_events SET acknowledged=1 WHERE instance=? AND id=?',(instance,event))


    @staticmethod
    def _withdrawal_row(db,instance,operation):
        row=db.execute('SELECT operation,approved,state,owner,inputs,reserved_units,raw,fee,change_position,mapping,txid,wtxid,submission FROM ex_withdrawals WHERE instance=? AND operation=?',(instance,operation)).fetchone()
        if row is None:return None
        result=dict(zip(('operation_id','approved','state','owner','inputs','reserved_units','raw','fee','change_position','mapping','txid','wtxid','submission'),row))
        for name in ('approved','inputs','mapping'):result[name]=None if result[name] is None else json.loads(result[name])
        return result

    def withdrawal(self,instance,operation):
        with self._read() as db:return self._withdrawal_row(db,instance,operation)

    @staticmethod
    def _withdrawal_history(db,instance,operation,previous,current):
        db.execute('INSERT INTO ex_withdrawal_history(instance,operation,previous,current,timestamp) VALUES (?,?,?,?,?)',(instance,operation,previous,current,int(time.time())))

    @staticmethod
    def _withdrawal_owner(row,claim,expected):
        if type(claim) is not OperationClaim or row is None or row['operation_id']!=claim.operation_id or row['state'] not in expected or row['owner']!=hashlib.sha256(claim.token.encode()).hexdigest():raise FinancialSafetyError(8009)

    def bind_withdrawal_settings(self,instance,settings):
        payload=canonical(settings)
        with self._atomic() as db:
            old=db.execute('SELECT settings FROM ex_withdrawal_settings WHERE instance=?',(instance,)).fetchone()
            if old and old[0]!=payload:raise FinancialSafetyError(8009)
            db.execute('INSERT OR IGNORE INTO ex_withdrawal_settings VALUES (?,?)',(instance,payload))

    def verify_withdrawal_claim(self,row,claim,expected):
        self._withdrawal_owner(row,claim,expected)

    def authorize_withdrawal(self,instance,operation,approved):
        payload=canonical(approved)
        with self._atomic() as db:
            financial=self._financial_row(db,instance,operation)
            if financial is None or financial['kind'] not in ('WITHDRAWAL','WITHDRAWAL_BATCH') or financial['state']!='PENDING':raise FinancialSafetyError(8009)
            prior=self._withdrawal_row(db,instance,operation)
            if prior:
                if canonical(prior['approved'])!=payload:raise FinancialSafetyError(8009)
                return prior
            db.execute("INSERT INTO ex_withdrawals(instance,operation,approved,state) VALUES (?,?,?,'AUTHORIZED')",(instance,operation,payload))
            self._withdrawal_history(db,instance,operation,None,'AUTHORIZED')
            return self._withdrawal_row(db,instance,operation)

    def claim_withdrawal(self,instance,operation):
        token=uuid.uuid4().hex
        with self._atomic() as db:
            self._require_execution_enabled(db,instance)
            if db.execute("UPDATE ex_withdrawals SET state='CLAIMED',owner=? WHERE instance=? AND operation=? AND state='AUTHORIZED'",(hashlib.sha256(token.encode()).hexdigest(),instance,operation)).rowcount!=1:raise FinancialSafetyError(8009)
            self._withdrawal_history(db,instance,operation,'AUTHORIZED','CLAIMED')
            return OperationClaim(operation,token)

    def reserve_withdrawal(self,instance,claim,candidates,required,aggregate_limit):
        if type(required) is not int or required<=0 or type(aggregate_limit) is not int or aggregate_limit<required or type(candidates) is not list or len(candidates)>1000:raise ValidationError(4005)
        from mercatura.amounts import Amount
        from mercatura.blockchain.utxo import OutPoint
        from mercatura.rpc.models import hex_bytes
        points=set()
        for candidate in candidates:
            if type(candidate) is not dict or set(candidate)!=set(('txid','vout','units','script')):raise ValidationError(4005)
            point=OutPoint(candidate['txid'],candidate['vout']);Amount(candidate['units'])
            if candidate['units']==0 or point in points or len(hex_bytes(candidate['script'],maximum_bytes=34))!=34:raise ValidationError(4005)
            points.add(point)
        with self._atomic() as db:
            self._require_execution_enabled(db,instance)
            row=self._withdrawal_row(db,instance,claim.operation_id);self._withdrawal_owner(row,claim,('CLAIMED',))
            if db.execute('SELECT coalesce(sum(reserved_units),0) FROM ex_withdrawals WHERE instance=? AND reserved_units>0',(instance,)).fetchone()[0]+required>aggregate_limit:raise FinancialSafetyError(8007)
            genesis=row['approved']['genesis'];selected=[];total=0;seen=set()
            for candidate in sorted(candidates,key=lambda c:(-c['units'],c['txid'],c['vout'])):
                point=(candidate['txid'],candidate['vout'])
                if point in seen:raise FinancialSafetyError(8005)
                seen.add(point)
                if db.execute('SELECT 1 FROM ex_custody_addresses WHERE genesis=? AND script=?',(genesis,candidate['script'])).fetchone():continue
                if db.execute('SELECT 1 FROM ex_input_reservations WHERE genesis=? AND txid=? AND vout=?',(genesis,*point)).fetchone():continue
                selected.append(candidate);total+=candidate['units']
                if total>=required:break
            if total<required:raise FinancialSafetyError(8006)
            for candidate in selected:db.execute('INSERT INTO ex_input_reservations VALUES (?,?,?,?,?)',(genesis,candidate['txid'],candidate['vout'],instance,claim.operation_id))
            db.execute("UPDATE ex_withdrawals SET state='RESERVED',inputs=?,reserved_units=? WHERE instance=? AND operation=?",(canonical(selected),required,instance,claim.operation_id))
            self._withdrawal_history(db,instance,claim.operation_id,'CLAIMED','RESERVED')
            return self._withdrawal_row(db,instance,claim.operation_id)

    def transition_withdrawal(self,instance,claim,expected,current,**updates):
        allowed={('RESERVED','CONSTRUCTED'),('CONSTRUCTED','FUNDED'),('FUNDED','SIGNED'),('SIGNED','VALIDATED'),('VALIDATED','SUBMISSION_PREPARED'),('SUBMISSION_PREPARED','SUBMITTED'),('SUBMITTED','CONFIRMED'),('RECONCILIATION_REQUIRED','SUBMITTED'),('RECONCILIATION_REQUIRED','CONFIRMED'),('SUBMISSION_PREPARED','CONFIRMED')}
        if any((state,current) not in allowed for state in expected) or not set(updates)<=set(('raw','fee','change_position','mapping','txid','wtxid','submission')):raise ValidationError(4005)
        with self._atomic() as db:
            if current not in ('SUBMITTED','CONFIRMED'):self._require_execution_enabled(db,instance)
            row=self._withdrawal_row(db,instance,claim.operation_id);self._withdrawal_owner(row,claim,expected)
            assignments=['state=?'];values=[current]
            for name,value in updates.items():assignments.append(name+'=?');values.append(canonical(value) if name=='mapping' else value)
            db.execute('UPDATE ex_withdrawals SET '+','.join(assignments)+' WHERE instance=? AND operation=?',(*values,instance,claim.operation_id))
            self._withdrawal_history(db,instance,claim.operation_id,row['state'],current)
            if current in ('SUBMITTED','CONFIRMED'):
                db.execute("UPDATE ex_financial_ops SET txid=?,network_fee=?,state=? WHERE instance=? AND id=?",(updates.get('txid',row['txid']),updates.get('fee',row['fee']),'SETTLED' if current=='CONFIRMED' else 'PENDING',instance,claim.operation_id))
                self._release_financial_epoch(db,instance,claim.operation_id)
            if current=='CONFIRMED':db.execute('UPDATE ex_withdrawals SET reserved_units=0 WHERE instance=? AND operation=?',(instance,claim.operation_id))
            self._sync_batch_members(db,instance,claim.operation_id,current)
            return self._withdrawal_row(db,instance,claim.operation_id)

    def confirm_withdrawal_observation(self,instance,claim,state):
        """Refresh an unchanged state only after the engine verifies its original.

        Accounting epochs can hold a previously confirmed/submitted transaction
        without changing its withdrawal state. Keep bytes, claims, reservations
        and transition history intact while recording that fresh verification.
        """
        if state not in ('SUBMITTED','CONFIRMED'):raise ValidationError(4005)
        with self._atomic() as db:
            row=self._withdrawal_row(db,instance,claim.operation_id)
            self._withdrawal_owner(row,claim,(state,))
            if row['submission'] is None or row['txid'] is None or row['raw'] is None:raise FinancialSafetyError(8008)
            self._release_financial_epoch(db,instance,claim.operation_id)
            for (operation,) in db.execute('SELECT operation FROM ex_batch_members WHERE instance=? AND batch=?',(instance,claim.operation_id)).fetchall():
                self._release_financial_epoch(db,instance,operation)
            return row

    def hold_withdrawal(self,instance,claim):
        with self._atomic() as db:
            row=self._withdrawal_row(db,instance,claim.operation_id)
            self._withdrawal_owner(row,claim,('CLAIMED','RESERVED','CONSTRUCTED','FUNDED','SIGNED','VALIDATED','SUBMISSION_PREPARED','SUBMITTED','CONFIRMED','RECONCILIATION_REQUIRED'))
            if row['state']!='RECONCILIATION_REQUIRED':
                db.execute("UPDATE ex_withdrawals SET state='RECONCILIATION_REQUIRED' WHERE instance=? AND operation=?",(instance,claim.operation_id))
                self._withdrawal_history(db,instance,claim.operation_id,row['state'],'RECONCILIATION_REQUIRED')
            db.execute("UPDATE ex_financial_ops SET state='RECONCILIATION_REQUIRED' WHERE instance=? AND id=?",(instance,claim.operation_id))
            self._sync_batch_members(db,instance,claim.operation_id,'RECONCILIATION_REQUIRED')

    def recovery_page(self,instance,alias,after='',limit=100):
        """Bounded keyset review of financial identities, never execution proof."""
        identifier(instance);identifier(alias)
        if after!='':identifier(after)
        if type(limit) is not int or not 1<=limit<=self.policy.maximum_page_size:raise ValidationError(4005)
        with self._read() as db:
            rows=db.execute('''SELECT f.id,f.kind,f.state,w.state,w.txid,w.submission IS NOT NULL,
                w.raw IS NOT NULL,w.owner IS NOT NULL,coalesce(w.reserved_units,0)
                FROM ex_financial_ops AS f INDEXED BY ex_financial_wallet
                LEFT JOIN ex_withdrawals AS w ON w.instance=f.instance AND w.operation=f.id
                WHERE f.instance=? AND f.alias=? AND f.id>? ORDER BY f.id LIMIT ?''',(instance,alias,after,limit+1)).fetchall()
            return dict(records=[dict(zip(('operation_id','kind','financial_state','execution_state','txid',
                'submission_evidence_present','signed_artifact_present','worker_claim_present','reserved_units'),row)) for row in rows[:limit]],
                next_after=rows[limit-1][0] if len(rows)>limit else None)

    def recover_submission_claim(self,instance,row):
        """Rotate ownership into reconciliation only; never re-enable submission."""
        token=uuid.uuid4().hex;operation=row['operation_id']
        if row['state'] not in ('SUBMISSION_PREPARED','SUBMITTED','CONFIRMED','RECONCILIATION_REQUIRED') or any(row.get(k) is None for k in ('submission','txid','wtxid','raw','owner')):raise FinancialSafetyError(8008)
        with self._atomic() as db:
            changed=db.execute("UPDATE ex_withdrawals SET owner=?,state='RECONCILIATION_REQUIRED' WHERE instance=? AND operation=? AND owner=? AND state=? AND txid=? AND wtxid=? AND submission=? AND raw=?",
                (hashlib.sha256(token.encode()).hexdigest(),instance,operation,row['owner'],row['state'],row['txid'],row['wtxid'],row['submission'],row['raw'])).rowcount
            if changed!=1:raise FinancialSafetyError(8009)
            self._withdrawal_history(db,instance,operation,row['state'],'RECONCILIATION_REQUIRED')
            db.execute("UPDATE ex_financial_ops SET state='RECONCILIATION_REQUIRED' WHERE instance=? AND id=?",(instance,operation))
            self._sync_batch_members(db,instance,operation,'RECONCILIATION_REQUIRED')
            return OperationClaim(operation,token)

    def cancel_withdrawal(self,instance,claim):
        with self._atomic() as db:
            row=self._withdrawal_row(db,instance,claim.operation_id)
            self._withdrawal_owner(row,claim,('CLAIMED','RESERVED','CONSTRUCTED','FUNDED','SIGNED','VALIDATED'))
            if row['submission'] is not None:raise FinancialSafetyError(8008)
            db.execute("UPDATE ex_withdrawals SET state='CANCELLED',reserved_units=0 WHERE instance=? AND operation=?",(instance,claim.operation_id))
            db.execute('DELETE FROM ex_input_reservations WHERE instance=? AND operation=?',(instance,claim.operation_id))
            db.execute("UPDATE ex_financial_ops SET state='CANCELLED' WHERE instance=? AND id=?",(instance,claim.operation_id))
            if row['approved'].get('purpose')=='CONSOLIDATION' and row['approved']['wallet_alias']!=row['approved']['target_alias']:
                receipt=self._internal_receipt_id(instance,claim.operation_id)
                target=self._financial_row(db,instance,receipt)
                if target is None or target['kind']!='INTERNAL_RECEIPT' or target['txid'] is not None:raise FinancialSafetyError(8008)
                db.execute("UPDATE ex_financial_ops SET state='CANCELLED' WHERE instance=? AND id=?",(instance,receipt))
            self._withdrawal_history(db,instance,claim.operation_id,row['state'],'CANCELLED')
            members=db.execute('SELECT operation FROM ex_batch_members WHERE instance=? AND batch=?',(instance,claim.operation_id)).fetchall()
            for member in members:
                db.execute("UPDATE ex_withdrawals SET state='AUTHORIZED' WHERE instance=? AND operation=?",(instance,member[0]))
                self._withdrawal_history(db,instance,member[0],'BATCHED','AUTHORIZED')
            db.execute('DELETE FROM ex_batch_members WHERE instance=? AND batch=?',(instance,claim.operation_id))

    def accounting_gate(self,instance,alias):
        with self._read() as db:
            row=db.execute('SELECT status,report FROM ex_accounting_gates WHERE instance=? AND alias=?',(instance,alias)).fetchone()
            return None if row is None else dict(status=row[0],report=json.loads(row[1]))

    @staticmethod
    def _batch_policy_normalized(value):
        result=json.loads(value) if type(value) is str else dict(value)
        result.setdefault('maximum_weight',400000)
        return result

    def bind_batch_policy(self,instance,policy):
        payload=canonical(policy)
        with self._atomic() as db:
            old=db.execute('SELECT policy FROM ex_batch_policy WHERE instance=?',(instance,)).fetchone()
            if old and self._batch_policy_normalized(old[0])!=self._batch_policy_normalized(policy):raise FinancialSafetyError(8009)
            db.execute('INSERT OR IGNORE INTO ex_batch_policy VALUES (?,?)',(instance,payload))

    def revise_batch_policy(self,instance,node,operation,expected,policy):
        identifier(operation)
        details=canonical(dict(kind='batch_policy_revision',previous=expected,current=policy))
        with self._atomic() as db:
            prior=db.execute('SELECT node,kind,details,state FROM ex_operations WHERE instance=? AND id=?',(instance,operation)).fetchone()
            old=db.execute('SELECT policy FROM ex_batch_policy WHERE instance=?',(instance,)).fetchone()
            if prior:
                recorded=json.loads(prior[2])
                if (prior[0]!=node or prior[1]!='configuration' or prior[3]!='COMPLETED' or recorded.get('kind')!='batch_policy_revision'
                        or self._batch_policy_normalized(recorded['current'])!=self._batch_policy_normalized(policy)
                        or self._batch_policy_normalized(expected) not in (self._batch_policy_normalized(recorded['previous']),self._batch_policy_normalized(recorded['current']))
                        or old is None or self._batch_policy_normalized(old[0])!=self._batch_policy_normalized(policy)):raise FinancialSafetyError(8009)
                return
            if old is None or self._batch_policy_normalized(old[0])!=self._batch_policy_normalized(expected):raise FinancialSafetyError(8009)
            if db.execute("SELECT 1 FROM ex_withdrawals w JOIN ex_financial_ops f ON w.instance=f.instance AND w.operation=f.id WHERE w.instance=? AND f.kind='WITHDRAWAL_BATCH' AND w.state NOT IN ('CONFIRMED','CANCELLED') LIMIT 1",(instance,)).fetchone():raise FinancialSafetyError(8008)
            self._capacity(db,'ex_operations')
            db.execute('UPDATE ex_batch_policy SET policy=? WHERE instance=?',(canonical(policy),instance))
            db.execute("INSERT INTO ex_operations(instance,id,node,kind,details,state) VALUES (?,?,?,'configuration',?,'COMPLETED')",(instance,operation,node,details))
            db.execute("INSERT INTO ex_history(instance,operation,previous,current,timestamp) VALUES (?,?,NULL,'COMPLETED',?)",(instance,operation,int(time.time())))

    def enqueue_batch(self,instance,operation,priority):
        if type(priority) is not int or priority not in (0,1):raise ValidationError(4005)
        with self._atomic() as db:
            row=self._withdrawal_row(db,instance,operation)
            if row is None or row['state']!='AUTHORIZED' or 'members' in row['approved']:raise FinancialSafetyError(8009)
            old=db.execute('SELECT priority FROM ex_batch_queue WHERE instance=? AND operation=?',(instance,operation)).fetchone()
            if old:
                if old[0]!=priority:raise FinancialSafetyError(8009)
                return
            if db.execute('SELECT count(*) FROM ex_batch_queue WHERE instance=?',(instance,)).fetchone()[0]>=self.policy.maximum_batch_queue:raise ResourceError(9011)
            db.execute('INSERT INTO ex_batch_queue VALUES (?,?,?,?)',(instance,operation,priority,int(time.time())))

    def queued_batches(self,instance,alias):
        with self._read() as db:
            return tuple(dict(operation_id=r[0],priority=r[1],created=r[2]) for r in db.execute("SELECT q.operation,q.priority,q.created FROM ex_batch_queue q JOIN ex_withdrawals w ON q.instance=w.instance AND q.operation=w.operation JOIN ex_financial_ops f ON w.instance=f.instance AND w.operation=f.id WHERE q.instance=? AND f.alias=? AND w.state='AUTHORIZED' AND f.state='PENDING' ORDER BY q.priority DESC,q.created,q.operation LIMIT 4096",(instance,alias)))

    def create_batch(self,instance,batch,alias,details,approved,member_digests):
        identifier(batch);payload=canonical(approved);detail_payload=canonical(details)
        if (not 1<=len(member_digests)<=500 or batch in member_digests
                or set(member_digests)!={m['operation_id'] for m in approved['members']}
                or len(member_digests)!=len(approved['members'])):raise ValidationError(4005)
        with self._atomic() as db:
            prior=self._withdrawal_row(db,instance,batch)
            if prior:
                if canonical(prior['approved'])!=payload:raise FinancialSafetyError(8009)
                self._verify_batch_membership(db,instance,batch,approved)
                return prior
            if self._financial_row(db,instance,batch) or db.execute('SELECT 1 FROM ex_credit_aliases WHERE instance=? AND id=?',(instance,batch)).fetchone():raise FinancialSafetyError(8009)
            self._capacity(db,'ex_financial_ops')
            for operation,digest in member_digests.items():
                member=self._withdrawal_row(db,instance,operation);financial=self._financial_row(db,instance,operation)
                if (member is None or member['state']!='AUTHORIZED' or 'members' in member['approved']
                        or hashlib.sha256(canonical(member['approved']).encode()).hexdigest()!=digest
                        or financial['state']!='PENDING' or financial['kind']!='WITHDRAWAL' or financial['alias']!=alias
                        or db.execute('SELECT 1 FROM ex_batch_members WHERE instance=? AND operation=?',(instance,operation)).fetchone()):raise FinancialSafetyError(8009)
            db.execute("INSERT INTO ex_financial_ops(instance,id,alias,kind,details,state) VALUES (?,?,?,'WITHDRAWAL_BATCH',?,'PENDING')",(instance,batch,alias,detail_payload))
            db.execute("INSERT INTO ex_withdrawals(instance,operation,approved,state) VALUES (?,?,?,'AUTHORIZED')",(instance,batch,payload))
            self._withdrawal_history(db,instance,batch,None,'AUTHORIZED')
            for operation in member_digests:
                db.execute('INSERT INTO ex_batch_members VALUES (?,?,?)',(instance,operation,batch))
                db.execute("UPDATE ex_withdrawals SET state='BATCHED' WHERE instance=? AND operation=?",(instance,operation))
                db.execute('DELETE FROM ex_batch_queue WHERE instance=? AND operation=?',(instance,operation))
                self._withdrawal_history(db,instance,operation,'AUTHORIZED','BATCHED')
            self._verify_batch_membership(db,instance,batch,approved)
            return self._withdrawal_row(db,instance,batch)

    def _verify_batch_membership(self,db,instance,batch,approved):
        members={r[0] for r in db.execute('SELECT operation FROM ex_batch_members WHERE instance=? AND batch=?',(instance,batch))}
        if members!={m['operation_id'] for m in approved['members']}:raise FinancialSafetyError(8009)
        rows=[]
        for descriptor in approved['members']:
            row=self._withdrawal_row(db,instance,descriptor['operation_id'])
            if row is None or hashlib.sha256(canonical(row['approved']).encode()).hexdigest()!=descriptor['approval_digest']:raise FinancialSafetyError(8009)
            original=row['approved']
            if 'fee_policy' in descriptor:
                from .fees import approved_fee_policy
                if descriptor['fee_policy']!=approved_fee_policy(original).to_dict():raise FinancialSafetyError(8009)
            if any(descriptor[key]!=original[key] for key in ('units','destination','script','maximum_network_fee','maximum_rate')):raise FinancialSafetyError(8009)
            if any(original[key]!=approved[key] for key in ('genesis','node','wallet_alias','scope','change')):raise FinancialSafetyError(8009)
            rows.append(row)
        return rows

    def verify_batch_membership(self,instance,batch,approved):
        with self._atomic() as db:return self._verify_batch_membership(db,instance,batch,approved)

    def unreserved_candidates(self,genesis,candidates):
        with self._read() as db:
            return [c for c in candidates if not db.execute('SELECT 1 FROM ex_input_reservations WHERE genesis=? AND txid=? AND vout=?',(genesis,c['txid'],c['vout'])).fetchone()
                and not db.execute('SELECT 1 FROM ex_custody_addresses WHERE genesis=? AND script=?',(genesis,c['script'])).fetchone()]

    def record_batch_selection(self,instance,batch,evidence):
        payload=canonical(evidence)
        with self._atomic() as db:
            db.execute('INSERT INTO ex_batch_selection VALUES (?,?,?) ON CONFLICT(instance,batch) DO UPDATE SET evidence=excluded.evidence',(instance,batch,payload))

    def member_batch(self,instance,operation):
        with self._read() as db:
            row=db.execute('SELECT batch FROM ex_batch_members WHERE instance=? AND operation=?',(instance,operation)).fetchone()
            return None if row is None else row[0]

    def batch_selection(self,instance,batch):
        with self._read() as db:
            row=db.execute('SELECT evidence FROM ex_batch_selection WHERE instance=? AND batch=?',(instance,batch)).fetchone()
            return None if row is None else json.loads(row[0])

    def batch_member_rows(self,instance,batch):
        with self._read() as db:
            return tuple(self._withdrawal_row(db,instance,r[0]) for r in db.execute('SELECT operation FROM ex_batch_members WHERE instance=? AND batch=? ORDER BY operation',(instance,batch)).fetchall())

    def _sync_batch_members(self,db,instance,batch,state):
        members=db.execute('SELECT operation FROM ex_batch_members WHERE instance=? AND batch=?',(instance,batch)).fetchall()
        if not members:return
        row=self._withdrawal_row(db,instance,batch)
        if state not in ('SUBMITTED','CONFIRMED','RECONCILIATION_REQUIRED'):return
        from .fees import allocate_network_fee
        from mercatura.amounts import Amount
        weights={m['operation_id']:Amount(m['units']) for m in row['approved']['members']}
        shares=allocate_network_fee(Amount(row['fee'] or 0),row['approved']['members'],row['approved'].get('fee_allocation','proportional'))
        mapped={entry['operation_id']:entry for entry in (row['mapping'] or ())}
        if any(shares[m['operation_id']].units>m['maximum_network_fee'] for m in row['approved']['members']):raise FinancialSafetyError(8007)
        for member in members:
            operation=member[0];before=self._withdrawal_row(db,instance,operation)
            mapping=[] if operation not in mapped else [mapped[operation]]
            db.execute('UPDATE ex_withdrawals SET state=?,txid=?,wtxid=?,submission=?,mapping=?,fee=? WHERE instance=? AND operation=?',(state,row['txid'],row['wtxid'],row['submission'],canonical(mapping),shares[operation].units,instance,operation))
            self._withdrawal_history(db,instance,operation,before['state'],state)
            if state in ('SUBMITTED','CONFIRMED'):
                db.execute('UPDATE ex_financial_ops SET state=?,txid=?,network_fee=? WHERE instance=? AND id=?',('SETTLED' if state=='CONFIRMED' else 'PENDING',row['txid'],shares[operation].units,instance,operation))
                self._release_financial_epoch(db,instance,operation)
            else:db.execute("UPDATE ex_financial_ops SET state='RECONCILIATION_REQUIRED' WHERE instance=? AND id=?",(instance,operation))

    @staticmethod
    def _recon_digest(instance,alias,phase,cursor,totals):
        return hashlib.sha256(canonical([instance,alias,phase,cursor,totals]).encode()).hexdigest()

    def _recon_load(self,db,instance,alias):
        from .reconciliation import FIELDS,ZERO
        row=db.execute('SELECT revision,pending,phase,cursor,digest,totals,processed_revision FROM ex_recon_state WHERE instance=? AND alias=?',(instance,alias)).fetchone()
        if row is None:raise FinancialSafetyError(8011)
        try:
            revision,pending,phase,encoded,digest,raw,processed=row
            cursor=json.loads(encoded);totals=json.loads(raw)
            if type(revision) is not int or revision<0 or type(pending) is not int or pending<0 or type(processed) is not int or not -1<=processed<=revision:raise ValueError()
            if set(totals)!=set(FIELDS):raise ValueError()
            if any(type(v) is not str or not 1<=len(v)<=128 or not v.isascii() or not v.isdecimal() for v in totals.values()):raise ValueError()
            if phase=='UNINITIALIZED':
                if cursor is not None or digest!='' or totals!=json.loads(ZERO):raise ValueError()
            elif phase=='DEPOSITS':
                if cursor is not None:
                    if type(cursor) is not list or len(cursor)!=2 or type(cursor[1]) is not int or cursor[1]<0:raise ValueError()
                    from mercatura.rpc.models import hash_identifier
                    hash_identifier(cursor[0])
            elif phase=='FINANCIAL':
                if cursor is not None:identifier(cursor)
            elif phase!='COMPLETE' or cursor is not None:raise ValueError()
            if phase!='UNINITIALIZED' and digest!=self._recon_digest(instance,alias,phase,cursor,totals):raise ValueError()
        except (ValueError,TypeError,KeyError,ValidationError):raise FinancialSafetyError(8011) from None
        exists=db.execute('SELECT 1 FROM ex_recon_work WHERE instance=? AND alias=? LIMIT 1',(instance,alias)).fetchone() is not None
        if (pending>0)!=exists:raise FinancialSafetyError(8011)
        return dict(revision=revision,pending=pending,phase=phase,cursor=cursor,totals=totals,processed_revision=processed,
            local_complete=phase=='COMPLETE' and pending==0 and processed==revision)

    def begin_source_reconciliation(self,instance,alias):
        with self._atomic() as db:
            state=self._recon_load(db,instance,alias)
            if state['phase']=='UNINITIALIZED':
                digest=self._recon_digest(instance,alias,'DEPOSITS',None,state['totals'])
                db.execute("UPDATE ex_recon_state SET phase='DEPOSITS',digest=? WHERE instance=? AND alias=?",(digest,instance,alias))

    def source_reconciliation_state(self,instance,alias):
        with self._read() as db:return self._recon_load(db,instance,alias)

    @staticmethod
    def _recon_enqueue(db,instance,alias,kind,reference,revision):
        db.execute('INSERT INTO ex_recon_work(instance,alias,kind,reference,revision) VALUES (?,?,?,?,?) ON CONFLICT(instance,alias,kind,reference) DO UPDATE SET revision=max(revision,excluded.revision)',(instance,alias,kind,reference,revision))

    def advance_source_reconciliation(self,instance,alias,maximum_rows,contribute):
        # contribute is the SDK's bounded pure classifier: no RPC or external effects.
        if type(maximum_rows) is not int or not 1<=maximum_rows<=self.policy.maximum_page_size:raise ValidationError(4005)
        from .reconciliation import FIELDS
        with self._atomic() as db:
            state=self._recon_load(db,instance,alias);phase=state['phase'];cursor=state['cursor']
            if phase=='UNINITIALIZED':raise FinancialSafetyError(8011)
            if state['local_complete']:return state
            if phase=='DEPOSITS':
                condition='' if cursor is None else ' AND (txid,vout)>(?,?)'
                rows=db.execute('SELECT genesis,txid,vout FROM ex_deposits WHERE instance=? AND alias=?'+condition+' ORDER BY txid,vout LIMIT ?',(instance,alias,*(() if cursor is None else cursor),maximum_rows)).fetchall()
                for genesis,txid,vout in rows:self._recon_enqueue(db,instance,alias,'deposit',genesis+':'+txid+':'+str(vout),state['revision'])
                cursor=None if len(rows)<maximum_rows else [rows[-1][1],rows[-1][2]]
                if len(rows)<maximum_rows:phase='FINANCIAL'
            elif phase=='FINANCIAL':
                condition='' if cursor is None else ' AND id>?'
                rows=db.execute('SELECT id FROM ex_financial_ops WHERE instance=? AND alias=?'+condition+' ORDER BY id LIMIT ?',(instance,alias,*(() if cursor is None else (cursor,)),maximum_rows)).fetchall()
                for row in rows:self._recon_enqueue(db,instance,alias,'financial',row[0],state['revision'])
                cursor=None if len(rows)<maximum_rows else rows[-1][0]
                if len(rows)<maximum_rows:phase='COMPLETE'
            totals={key:int(value) for key,value in state['totals'].items()}
            jobs=db.execute('SELECT sequence,kind,reference,revision FROM ex_recon_work WHERE instance=? AND alias=? ORDER BY sequence LIMIT ?',(instance,alias,maximum_rows)).fetchall()
            for sequence,kind,reference,revision in jobs:
                if type(revision) is not int or not 0<=revision<=state['revision']:raise FinancialSafetyError(8011)
                approved=None
                if kind=='deposit':
                    try:genesis,txid,vout=reference.split(':');vout=int(vout)
                    except (ValueError,TypeError):raise FinancialSafetyError(8011) from None
                    row=db.execute('SELECT units,observation FROM ex_deposits WHERE instance=? AND alias=? AND genesis=? AND txid=? AND vout=?',(instance,alias,genesis,txid,vout)).fetchone()
                    if row is None:raise FinancialSafetyError(8011)
                    record=dict(units=row[0],observation=json.loads(row[1]),txid=txid)
                elif kind=='financial':
                    record=self._financial_row(db,instance,reference)
                    if record is None or record['alias']!=alias:raise FinancialSafetyError(8011)
                    if record['kind']=='WITHDRAWAL' and record['txid'] is not None:
                        withdrawal=self._withdrawal_row(db,instance,reference)
                        approved=None if withdrawal is None else withdrawal['approved']
                else:raise FinancialSafetyError(8011)
                values,txid=contribute(kind,record,approved)
                if set(values)!=set(FIELDS) or any(type(value) is not int or value<0 or len(str(value))>128 for value in values.values()):raise FinancialSafetyError(8011)
                old=db.execute('SELECT contribution,txid FROM ex_recon_items WHERE instance=? AND alias=? AND kind=? AND reference=?',(instance,alias,kind,reference)).fetchone()
                from .reconciliation import OLD_FIELDS
                raw_previous={} if old is None else json.loads(old[0])
                if old is not None and set(raw_previous) not in (set(FIELDS),set(OLD_FIELDS)):raise FinancialSafetyError(8011)
                previous={key:int(raw_previous.get(key,'0')) for key in FIELDS}
                for key in FIELDS:
                    totals[key]+=values[key]-previous[key]
                    if totals[key]<0 or len(str(totals[key]))>128:raise FinancialSafetyError(8011)
                oldtx=None if old is None else old[1]
                if oldtx!=txid:
                    if oldtx is not None:
                        count=db.execute('SELECT references_count FROM ex_recon_txrefs WHERE instance=? AND alias=? AND txid=?',(instance,alias,oldtx)).fetchone()
                        if count is None:raise FinancialSafetyError(8011)
                        if count==(1,):db.execute('DELETE FROM ex_recon_txrefs WHERE instance=? AND alias=? AND txid=?',(instance,alias,oldtx))
                        else:db.execute('UPDATE ex_recon_txrefs SET references_count=references_count-1 WHERE instance=? AND alias=? AND txid=?',(instance,alias,oldtx))
                    if txid is not None:db.execute('INSERT INTO ex_recon_txrefs VALUES (?,?,?,1) ON CONFLICT(instance,alias,txid) DO UPDATE SET references_count=references_count+1',(instance,alias,txid))
                payload=canonical({key:str(value) for key,value in values.items()})
                db.execute('INSERT INTO ex_recon_items VALUES (?,?,?,?,?,?) ON CONFLICT(instance,alias,kind,reference) DO UPDATE SET contribution=excluded.contribution,txid=excluded.txid',(instance,alias,kind,reference,payload,txid))
                db.execute('DELETE FROM ex_recon_work WHERE sequence=?',(sequence,))
            encoded_totals={key:str(value) for key,value in totals.items()}
            digest=self._recon_digest(instance,alias,phase,cursor,encoded_totals)
            db.execute('UPDATE ex_recon_state SET phase=?,cursor=?,digest=?,totals=? WHERE instance=? AND alias=?',(phase,canonical(cursor),digest,canonical(encoded_totals),instance,alias))
            db.execute("UPDATE ex_recon_state SET processed_revision=revision WHERE instance=? AND alias=? AND phase='COMPLETE' AND pending=0",(instance,alias))
            return self._recon_load(db,instance,alias)

    @staticmethod
    def _history_digest(instance,alias,value):
        return hashlib.sha256(canonical([instance,alias,value]).encode()).hexdigest()

    def begin_history(self,instance,alias):
        from .history import initial_history
        value=initial_history()
        with self._atomic() as db:
            existing=db.execute('SELECT 1 FROM ex_history_state WHERE instance=? AND alias=?',(instance,alias)).fetchone()
            if existing:
                if db.execute('SELECT 1 FROM ex_core_audit_state WHERE instance=? AND alias=?',(instance,alias)).fetchone() is None:raise FinancialSafetyError(8011)
                return
            db.execute('INSERT INTO ex_history_state(instance,alias,revision,value,digest,count_digest) VALUES (?,?,0,?,?,?)',
                (instance,alias,canonical(value),self._history_digest(instance,alias,value),self._history_digest(instance,alias,0)))
            audit=dict(phase='BOOTSTRAP',cursor='',unexpected=0,missing=0,unknown=0)
            db.execute('INSERT INTO ex_core_audit_state(instance,alias,value,digest) VALUES (?,?,?,?)',(instance,alias,canonical(audit),self._history_digest(instance,alias,audit)))

    def _history_load(self,db,instance,alias):
        from .history import validate_history
        row=db.execute('SELECT revision,value,digest,known,count_digest FROM ex_history_state WHERE instance=? AND alias=?',(instance,alias)).fetchone()
        if row is None:raise FinancialSafetyError(8011)
        revision,raw,digest,known,count_digest=row
        try:value=json.loads(raw);validate_history(value)
        except (ValueError,TypeError,KeyError,ValidationError):raise FinancialSafetyError(8011) from None
        if (type(revision) is not int or revision<0 or type(known) is not int or known<0
                or digest!=self._history_digest(instance,alias,value) or count_digest!=self._history_digest(instance,alias,known)):raise FinancialSafetyError(8011)
        exists=db.execute('SELECT 1 FROM ex_history_transactions WHERE instance=? AND alias=? LIMIT 1',(instance,alias)).fetchone() is not None
        if (known>0)!=exists:raise FinancialSafetyError(8011)
        return dict(value=value,revision=revision,known=known)

    def history_target(self,instance,alias):
        with self._read() as db:
            row=db.execute('SELECT policy FROM ex_settlement_policies WHERE instance=? AND alias=?',(instance,alias)).fetchone()
            policy={} if row is None else json.loads(row[0])
            return max([policy.get('confirmations',24),*(tier['confirmations'] for tier in policy.get('tiers',[]))])

    def history_state(self,instance,alias):
        with self._read() as db:return self._history_load(db,instance,alias)

    def history_claim(self,instance,alias,*,seconds=120):
        # Expiry applies ONLY to read-only monitoring work, never financial claims.
        if type(seconds) is not int or not 1<=seconds<=3600:raise ValidationError(4005)
        token=uuid.uuid4().hex
        with self._atomic() as db:
            self._history_load(db,instance,alias)
            if db.execute('UPDATE ex_history_state SET owner=?,lease=? WHERE instance=? AND alias=? AND (owner IS NULL OR lease<?)',
                    (token,int(time.time())+seconds,instance,alias,int(time.time()))).rowcount!=1:raise ResourceError(9011)
        return token

    @staticmethod
    def _history_owner(db,instance,alias,token):
        row=db.execute('SELECT owner,lease FROM ex_history_state WHERE instance=? AND alias=?',(instance,alias)).fetchone()
        if row is None or row[0]!=token or row[1]<int(time.time()):raise ResourceError(9011)

    def history_release(self,instance,alias,token):
        with self._atomic() as db:db.execute('UPDATE ex_history_state SET owner=NULL,lease=0 WHERE instance=? AND alias=? AND owner=?',(instance,alias,token))

    def history_save(self,instance,alias,token,revision,value):
        from .history import validate_history
        validate_history(value)
        with self._atomic() as db:
            self._history_owner(db,instance,alias,token)
            if db.execute('UPDATE ex_history_state SET value=?,digest=?,revision=revision+1,lease=? WHERE instance=? AND alias=? AND revision=?',
                    (canonical(value),self._history_digest(instance,alias,value),int(time.time())+120,instance,alias,revision)).rowcount!=1:raise ResourceError(9011)

    def history_contains(self,instance,alias,txid):
        with self._read() as db:return db.execute('SELECT 1 FROM ex_history_transactions WHERE instance=? AND alias=? AND txid=?',(instance,alias,txid)).fetchone() is not None

    def history_page(self,instance,alias,*,kind='all',after='',limit=128,ancestor=None):
        if type(limit) is not int or not 1<=limit<=self.policy.maximum_page_size:raise ValidationError(4005)
        with self._read() as db:
            if kind=='affected':
                if type(ancestor) is not int or ancestor<0 or type(after) is not list or len(after)!=2:raise ValidationError(4005)
                if type(after[0]) is not int or after[0]<-1:raise ValidationError(4005)
                if after[1]!='':
                    from mercatura.rpc.models import hash_identifier
                    hash_identifier(after[1])
                # A separate constant height predicate makes SQLite seek from the
                # ancestor on every page, then filter the already-visited prefix.
                # One composite lower bound seeks directly to the durable cursor.
                lower=max((ancestor,'f'*64),tuple(after))
                return tuple(dict(txid=r[0],cursor=[r[1],r[0]]) for r in db.execute('SELECT txid,block_height FROM ex_history_transactions INDEXED BY ex_history_height WHERE instance=? AND alias=? AND (block_height,txid)>(?,?) ORDER BY block_height,txid LIMIT ?',
                    (instance,alias,*lower,limit)))
            if kind not in ('all','watch'):raise ValidationError(4005)
            condition=' AND watch=1' if kind=='watch' else ''
            return tuple(dict(txid=r[0],cursor=r[0]) for r in db.execute('SELECT txid FROM ex_history_transactions WHERE instance=? AND alias=?'+condition+' AND txid>? ORDER BY txid LIMIT ?',(instance,alias,after,limit)))

    def history_observe(self,instance,alias,token,txid,observation,block_height,watch,outputs):
        from mercatura.rpc.models import hash_identifier,hex_bytes
        from mercatura.amounts import Amount
        hash_identifier(txid);payload=canonical(observation)
        if type(watch) is not bool or type(outputs) is not list or len(outputs)>10000:raise ValidationError(4005)
        if block_height is not None and (type(block_height) is not int or block_height<0):raise ValidationError(4005)
        for value in outputs:
            if type(value['vout']) is not int or not 0<=value['vout']<2**32:raise ValidationError(4005)
            Amount(value['units']);hex_bytes(value['script'],maximum_bytes=34)
        with self._atomic() as db:
            self._history_owner(db,instance,alias,token);state=self._history_load(db,instance,alias)
            existing=db.execute('SELECT observation FROM ex_history_transactions WHERE instance=? AND alias=? AND txid=?',(instance,alias,txid)).fetchone()
            db.execute('INSERT INTO ex_history_transactions VALUES (?,?,?,?,?,?,?) ON CONFLICT(instance,alias,txid) DO UPDATE SET observation=excluded.observation,block_height=excluded.block_height,watch=excluded.watch,status=excluded.status',
                (instance,alias,txid,payload,block_height,int(watch),observation['status']))
            if existing is None:
                count=state['known']+1
                db.execute('UPDATE ex_history_state SET known=?,count_digest=? WHERE instance=? AND alias=?',(count,self._history_digest(instance,alias,count),instance,alias))
            genesis=json.loads(db.execute('SELECT identity FROM ex_instances WHERE id=?',(instance,)).fetchone()[0])['genesis']
            if not outputs and existing is not None and observation['status']=='UNKNOWN':
                outputs=[dict(vout=r[0],script=r[1],units=r[2],coinbase=bool(r[3])) for r in db.execute('SELECT vout,script,units,coinbase FROM ex_history_outputs WHERE instance=? AND alias=? AND txid=? ORDER BY vout LIMIT 10001',(instance,alias,txid))]
                if len(outputs)>10000:raise ResourceError(9011)
            for value in outputs:
                expected=(value['script'],value['units'],int(value['coinbase']))
                old=db.execute('SELECT script,units,coinbase FROM ex_history_outputs WHERE instance=? AND alias=? AND txid=? AND vout=?',(instance,alias,txid,value['vout'])).fetchone()
                if old is not None and old!=expected:raise FinancialSafetyError(8009)
                if old is None:db.execute('INSERT INTO ex_history_outputs VALUES (?,?,?,?,?,?,?)',(instance,alias,txid,value['vout'],*expected))
                owner=db.execute('SELECT id FROM ex_allocations WHERE genesis=? AND script=? AND instance=? AND alias=? AND customer IS NOT NULL',(genesis,value['script'],instance,alias)).fetchone()
                if owner:self._recognize_deposit(db,instance,alias,owner[0],txid,value['vout'],value['units'],value['coinbase'],observation)
            db.execute('UPDATE ex_history_state SET lease=? WHERE instance=? AND alias=?',(int(time.time())+120,instance,alias))

    def history_match_addresses(self,instance,alias,token,*,limit=128,height):
        if type(limit) is not int or not 1<=limit<=self.policy.maximum_page_size:raise ValidationError(4005)
        with self._atomic() as db:
            self._history_owner(db,instance,alias,token)
            work=db.execute('SELECT sequence,allocation,after_txid,after_vout FROM ex_history_addresses WHERE instance=? AND alias=? ORDER BY sequence LIMIT 1',(instance,alias)).fetchone()
            if work is None:return True
            sequence,allocation,after_txid,after_vout=work;owner=self._allocation_row(db,instance,allocation)
            if owner is None or owner['state']!='READY':return False
            rows=db.execute('SELECT o.txid,o.vout,o.units,o.coinbase,t.observation,t.block_height FROM ex_history_outputs o INDEXED BY ex_history_output_script JOIN ex_history_transactions t ON t.instance=o.instance AND t.alias=o.alias AND t.txid=o.txid WHERE o.instance=? AND o.alias=? AND o.script=? AND (o.txid,o.vout)>(?,?) ORDER BY o.txid,o.vout LIMIT ?',
                (instance,alias,owner['script'],after_txid,after_vout,limit)).fetchall()
            for txid,vout,units,coinbase,raw,block_height in rows:
                observed=json.loads(raw)
                if observed['status']=='CONFIRMED' and block_height is not None:observed['confirmations']=height-block_height+1
                self._recognize_deposit(db,instance,alias,allocation,txid,vout,units,bool(coinbase),observed)
            if len(rows)<limit:db.execute('DELETE FROM ex_history_addresses WHERE sequence=?',(sequence,))
            else:db.execute('UPDATE ex_history_addresses SET after_txid=?,after_vout=? WHERE sequence=?',(rows[-1][0],rows[-1][1],sequence))
            return db.execute('SELECT 1 FROM ex_history_addresses WHERE instance=? AND alias=? LIMIT 1',(instance,alias)).fetchone() is None

    def history_ready(self,instance,alias,core_count):
        with self._read() as db:
            state=self._history_load(db,instance,alias)
            return (state['value']['phase']=='HEAD' and state['value']['reorg_ancestor'] is None
                and state['value']['event_work'] is None and state['known']==core_count
                and db.execute('SELECT 1 FROM ex_history_addresses WHERE instance=? AND alias=? LIMIT 1',(instance,alias)).fetchone() is None
                and db.execute("SELECT 1 FROM ex_history_transactions WHERE instance=? AND alias=? AND status='UNKNOWN' LIMIT 1",(instance,alias)).fetchone() is None
                and db.execute("SELECT 1 FROM ex_allocations INDEXED BY ex_allocation_unready WHERE instance=? AND alias=? AND customer IS NOT NULL AND script IS NOT NULL AND state!='READY' LIMIT 1",(instance,alias)).fetchone() is None)

    def _core_audit_load(self,db,instance,alias):
        row=db.execute('SELECT value,digest,pending FROM ex_core_audit_state WHERE instance=? AND alias=?',(instance,alias)).fetchone()
        if row is None:raise FinancialSafetyError(8011)
        try:
            raw,digest,pending=row;value=json.loads(raw)
            if set(value)!={'phase','cursor','unexpected','missing','unknown'} or value['phase'] not in ('BOOTSTRAP','COMPLETE'):raise ValueError()
            if value['cursor']!='':
                from mercatura.rpc.models import hash_identifier
                hash_identifier(value['cursor'])
            if any(type(value[k]) is not int or value[k]<0 for k in ('unexpected','missing','unknown')):raise ValueError()
            if type(pending) is not int or pending<0 or digest!=self._history_digest(instance,alias,value):raise ValueError()
            exists=db.execute('SELECT 1 FROM ex_core_audit_work WHERE instance=? AND alias=? LIMIT 1',(instance,alias)).fetchone() is not None
            if (pending>0)!=exists:raise ValueError()
        except (ValueError,TypeError,KeyError,ValidationError):raise FinancialSafetyError(8011) from None
        return dict(value=value,pending=pending,complete=value['phase']=='COMPLETE' and pending==0)

    def advance_core_audit(self,instance,alias,*,maximum_rows=128):
        if type(maximum_rows) is not int or not 1<=maximum_rows<=self.policy.maximum_page_size:raise ValidationError(4005)
        with self._atomic() as db:
            state=self._core_audit_load(db,instance,alias);value=state['value']
            if value['phase']=='BOOTSTRAP':
                rows=db.execute('SELECT txid FROM ex_recon_txrefs WHERE instance=? AND alias=? AND txid>? ORDER BY txid LIMIT ?',(instance,alias,value['cursor'],maximum_rows)).fetchall()
                for (txid,) in rows:db.execute('INSERT INTO ex_core_audit_work(instance,alias,txid) VALUES (?,?,?) ON CONFLICT(instance,alias,txid) DO NOTHING',(instance,alias,txid))
                if len(rows)<maximum_rows:value['phase']='COMPLETE';value['cursor']=''
                else:value['cursor']=rows[-1][0]
            work=db.execute('SELECT sequence,txid FROM ex_core_audit_work WHERE instance=? AND alias=? ORDER BY sequence LIMIT ?',(instance,alias,maximum_rows)).fetchall()
            for sequence,txid in work:
                native=db.execute('SELECT status FROM ex_history_transactions WHERE instance=? AND alias=? AND txid=?',(instance,alias,txid)).fetchone()
                reference=db.execute('SELECT 1 FROM ex_recon_txrefs WHERE instance=? AND alias=? AND txid=?',(instance,alias,txid)).fetchone()
                status='UNKNOWN' if native==('UNKNOWN',) else 'UNEXPECTED' if native is not None and reference is None else 'MISSING' if native is None and reference is not None else 'KNOWN'
                old=db.execute('SELECT status FROM ex_core_audit_items WHERE instance=? AND alias=? AND txid=?',(instance,alias,txid)).fetchone()
                if old and old[0] not in ('KNOWN','UNEXPECTED','MISSING','UNKNOWN'):raise FinancialSafetyError(8011)
                if old and old[0]!='KNOWN':value[old[0].lower()]-=1
                if status!='KNOWN':value[status.lower()]+=1
                if any(value[k]<0 for k in ('unexpected','missing','unknown')):raise FinancialSafetyError(8011)
                db.execute('INSERT INTO ex_core_audit_items VALUES (?,?,?,?) ON CONFLICT(instance,alias,txid) DO UPDATE SET status=excluded.status',(instance,alias,txid,status))
                db.execute('DELETE FROM ex_core_audit_work WHERE sequence=?',(sequence,))
            db.execute('UPDATE ex_core_audit_state SET value=?,digest=? WHERE instance=? AND alias=?',(canonical(value),self._history_digest(instance,alias,value),instance,alias))
            result=self._core_audit_load(db,instance,alias)
            examples={status.lower():tuple(r[0] for r in db.execute('SELECT txid FROM ex_core_audit_items WHERE instance=? AND alias=? AND status=? ORDER BY txid LIMIT 128',(instance,alias,status))) for status in ('UNEXPECTED','MISSING','UNKNOWN')}
            return dict(result,samples=examples)

    def close(self):
        with self._lock:
            if not self._closed:self._db.close();self._closed=True
    def __enter__(self):return self
    def __exit__(self,*args):self.close()
