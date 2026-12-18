# SPDX-License-Identifier: MIT
"""Bounded secret-safe operational observations and explicit execution control."""
import asyncio
from collections.abc import Mapping
from dataclasses import dataclass,field
import json
import threading
import time
from mercatura.errors import FinancialSafetyError,ValidationError,ResourceError,MercaturaError
from mercatura.rpc.models import freeze
from .models import identifier


@dataclass(frozen=True)
class MonitoringPolicy:
    maximum_backlog_sample: int=100
    stale_monitor_seconds: int=600
    pending_warning_records: int=100
    latency_warning_microseconds: int=5000000
    def __post_init__(self):
        for value in (self.maximum_backlog_sample,self.stale_monitor_seconds,self.pending_warning_records,self.latency_warning_microseconds):
            if type(value) is not int or not 1<=value<2**63:raise ValidationError(4005)
        if self.maximum_backlog_sample>4096 or self.pending_warning_records>self.maximum_backlog_sample:raise ValidationError(4005)


@dataclass(frozen=True)
class OperationalSnapshot:
    value: object=field(repr=False)
    financially_ready: bool=field(default=False,init=False)
    def to_dict(self):
        return json.loads(self.to_json())
    def to_json(self):
        def plain(v):
            if hasattr(v,'items'):return {k:plain(child) for k,child in v.items()}
            if type(v) in (tuple,list):return [plain(child) for child in v]
            return v
        return json.dumps(plain(self.value),sort_keys=True,separators=(',',':'),allow_nan=False)


class ExecutionControl:
    """Explicit durable barrier; other financial readiness gates remain independent."""
    def __init__(self,exchange):
        self.store=exchange.store;self.instance=exchange.identity.instance_id
    def status(self):return freeze(self.store.execution_control(self.instance))
    def suspend(self,operation_id,*,actor,reason='OPERATOR_REQUEST',authorize=False):
        if authorize is not True:raise FinancialSafetyError(8001)
        return freeze(self.store.set_execution_suspension(self.instance,identifier(operation_id),True,actor=actor,reason=reason))
    def resume(self,operation_id,*,actor,expected_generation,authorize=False):
        if authorize is not True:raise FinancialSafetyError(8001)
        return freeze(self.store.set_execution_suspension(self.instance,identifier(operation_id),False,
            actor=actor,reason='OPERATOR_REQUEST',expected_generation=expected_generation))


class OperationalMonitor:
    """No executor, automatic alert action or financial mutation is installed.

    Snapshots contain only SDK-selected numeric/boolean metrics and fixed alerts.
    Structured JSON can be sent to an operator's existing logger/metrics adapter.
    No remote strings, identities, addresses, credentials or exception text escape.
    """
    def __init__(self,accounting,*,policy=None,liquidity=None):
        self.accounting=accounting;self.registry=accounting.registry;self.exchange=self.registry.exchange
        self.store=accounting.store;self.alias=accounting.alias;self.instance=accounting.instance
        self.policy=MonitoringPolicy() if policy is None else policy
        if type(self.policy) is not MonitoringPolicy or self.policy.maximum_backlog_sample>self.store.policy.maximum_page_size:raise ValidationError(4005)
        if liquidity is not None and (liquidity.registry is not self.registry or liquidity.alias!=self.alias):raise ValidationError(4005)
        self.liquidity=liquidity;self._lock=threading.Lock();self._closed=False
    def _collect(self):
        started=time.perf_counter_ns();metrics={};alerts=[];errors=[]
        def observe(name,operation):
            try:return operation()
            except Exception as error:
                alerts.append(name+'_UNAVAILABLE');errors.append(error.sdk_code if isinstance(error,MercaturaError) else 0)
                return None
        node=observe('CORE',self.exchange.observe)
        metrics['core_connected']=node is not None and node.connected
        metrics['core_synchronized']=node is not None and node.synchronized
        if node is not None:metrics['core_height']=node.height
        health=observe('WALLET',lambda:self.registry.health(self.alias))
        metrics['wallet_monitoring_ready']=health is not None and health.monitoring_ready
        metrics['wallet_withdrawal_ready']=health is not None and health.withdrawal_ready
        if health is not None:
            metrics['native_recovery_ready']=health.core_signer_ready
            metrics['backup_verified']=health.backup_status=='HASH_VERIFIED'
            caps=getattr(health,'capabilities',{})
            recovery=caps.get('mercaweave_recovery',{}) if isinstance(caps,Mapping) else {}
            pq=caps.get('pq_capabilities',{}) if isinstance(caps,Mapping) else {}
            metrics['mercaweave_available']=isinstance(pq,Mapping) and pq.get('mercaweave_available') is True
            metrics['mercaweave_recovery_ready']=(health.core_signer_ready and isinstance(recovery,Mapping)
                and recovery.get('status')=='complete' and recovery.get('error')==''
                and all(recovery.get(k) is False for k in ('authentication_pending','authentication_failed','catchup_pending','catchup_in_progress')))
            if metrics['mercaweave_available'] and not metrics['mercaweave_recovery_ready']:alerts.append('MERCAWEAVE_RECOVERY_REQUIRED')
        monitor=observe('DEPOSIT_MONITOR',lambda:self.store.monitor(self.instance,self.alias))
        metrics['deposit_monitor_ready']=monitor is not None and monitor['status']=='READY'
        checkpoint=observe('EVENT_CHECKPOINT',lambda:self.accounting.monitor.events.checkpoint)
        if checkpoint is not None:
            stamp=checkpoint.value.get('updated_at')
            if type(stamp) is int and stamp<=int(time.time()):
                metrics['monitor_observation_age_seconds']=int(time.time())-stamp
                if metrics['monitor_observation_age_seconds']>self.policy.stale_monitor_seconds:alerts.append('MONITOR_STALE')
            else:alerts.append('MONITOR_TIME_UNKNOWN')
        else:alerts.append('MONITOR_CHECKPOINT_MISSING')
        backlog=observe('BACKLOG',lambda:self.store.operational_backlog(self.instance,self.alias,self.policy.maximum_backlog_sample))
        if backlog is not None:
            for state,label in (('PENDING','pending'),('RECONCILIATION_REQUIRED','held')):
                value=backlog[state];metrics[label+'_sample_records']=value['sampled_records'];metrics[label+'_sample_truncated']=value['truncated']
                metrics[label+'_withdrawal_sample_records']=sum(value['by_kind'].get(k,0) for k in ('WITHDRAWAL','WITHDRAWAL_BATCH','TREASURY_OUT','TREASURY_IN','INTERNAL_TRANSFER'))
            if metrics['pending_sample_records']>=self.policy.pending_warning_records:alerts.append('PENDING_BACKLOG')
        hold=observe('FINANCIAL_HOLD',lambda:self.store.financial_hold_exists(self.instance,self.alias))
        journal=observe('JOURNAL_HOLD',self.registry.journal.has_unresolved)
        control=observe('EXECUTION_CONTROL',lambda:self.store.execution_control(self.instance))
        metrics['financial_hold']=hold is not False;metrics['journal_hold']=journal is not False
        metrics['execution_suspended']=control is None or control['suspended']
        if control is not None:metrics['execution_control_generation']=control['generation']
        storage=observe('STORAGE',self.store.storage_status)
        if storage is not None:
            for source,target in (('database_bytes','storage_database_bytes'),('filesystem_free_bytes','storage_free_bytes'),
                    ('used_percent','storage_used_percent'),('failed_transactions','storage_failures'),
                    ('unacknowledged_events','unacknowledged_events')):metrics[target]=storage[source]
            metrics['storage_last_transaction_microseconds']=int(storage['last_transaction_seconds']*1000000)
            metrics['storage_record_count']=sum(storage['record_counts'].values())
            if storage['status']!='OK':alerts.append('STORAGE_'+storage['status'])
        if self.liquidity is not None:
            liquidity=observe('LIQUIDITY',self.liquidity.observe)
            if liquidity is not None:
                if liquidity.available is not None:metrics['hot_available_base_units']=liquidity.available.units
                metrics['hot_available_is_lower_bound']=not liquidity.complete
                if liquidity.status!='WITHIN_TARGET_RANGE':alerts.append('LIQUIDITY_'+(liquidity.status if liquidity.status in ('REPLENISHMENT_REQUIRED','EXCESS_BALANCE','READINESS_REQUIRED','CANDIDATE_LOWER_BOUND') else 'STATUS_UNKNOWN'))
        if not all(metrics[k] for k in ('core_connected','core_synchronized','wallet_monitoring_ready','wallet_withdrawal_ready','deposit_monitor_ready')):alerts.append('READINESS_REQUIRED')
        if metrics['financial_hold'] or metrics['journal_hold']:alerts.append('RECONCILIATION_REQUIRED')
        if metrics['execution_suspended']:alerts.append('EXECUTION_SUSPENDED')
        metrics['collection_microseconds']=(time.perf_counter_ns()-started)//1000
        if metrics['collection_microseconds']>self.policy.latency_warning_microseconds:alerts.append('COLLECTION_SLOW')
        critical=bool(errors) or any(v in alerts for v in ('READINESS_REQUIRED','RECONCILIATION_REQUIRED','EXECUTION_SUSPENDED','STORAGE_CRITICAL'))
        return OperationalSnapshot(freeze(dict(schema_version=1,status='CRITICAL' if critical else 'WARNING' if alerts else 'OK',
            observed_at=int(time.time()),metrics=metrics,alerts=sorted(set(alerts)),error_codes=errors,
            sampling='Bounded backlog observations; truncated samples are lower bounds, not exact queue sizes',financial_authorization=False)))
    def _acquire(self):
        if self._closed or not self._lock.acquire(blocking=False):raise ResourceError(9011)
        if self._closed:self._lock.release();raise ResourceError(9011)
    def collect(self):
        self._acquire()
        try:return self._collect()
        finally:self._lock.release()
    async def collect_async(self):
        self._acquire()  # Reject concurrent calls before enqueuing executor work.
        def run():
            try:return self._collect()
            finally:self._lock.release()
        task=asyncio.create_task(asyncio.to_thread(run))
        # A cancelled observer must not release exclusion while its RPC is running.
        return await asyncio.shield(task)
    def close(self):self._closed=True  # Shared Core/storage resources remain caller-owned.
