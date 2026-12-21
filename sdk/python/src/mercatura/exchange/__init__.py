# SPDX-License-Identifier: MIT
"""Core-backed exchange foundation. No automatic financial operations."""
import asyncio
from mercatura.network import _supported_core_version
from mercatura.errors import CompatibilityError,ValidationError
from mercatura.rpc import RPCClient,TypedRPC
from .models import ExchangeIdentity,ExchangePolicy,Operation,OperationClaim,NodeObservation,identifier,network_scope
from .store import SQLiteExchangeStore,ExchangeStore,StoragePolicy


class Exchange:
    def __init__(self,identity: ExchangeIdentity,store: ExchangeStore,rpc: RPCClient,*,node_id,policy=None):
        if type(identity) is not ExchangeIdentity or type(rpc) is not RPCClient:raise ValidationError(4005)
        if rpc.endpoint.wallet is not None or rpc.endpoint.network!=identity.network:raise CompatibilityError(5001)
        self.identity=identity;self.store=store;self.rpc=rpc;self.node_id=identifier(node_id)
        self._owns_store=False
        self.policy=ExchangePolicy() if policy is None else policy
        if type(self.policy) is not ExchangePolicy:raise ValidationError(4005)
        self._endpoint=self._binding()
        store.bind_instance(identity);store.bind_node(identity.instance_id,node_id,self._endpoint)

    @classmethod
    def open(cls,identity,path,rpc,*,node_id,policy=None,store_factory=SQLiteExchangeStore):
        store=store_factory(path)
        try:exchange=cls(identity,store,rpc,node_id=node_id,policy=policy)
        except Exception:store.close();raise
        exchange._owns_store=True
        return exchange

    def _binding(self):
        return dict(scope=network_scope(self.rpc.endpoint.network),host=self.rpc.endpoint.host,
            port=self.rpc.endpoint.port,scheme=self.rpc.endpoint.scheme,wallet=self.rpc.endpoint.wallet)

    def observe(self):
        if self._binding()!=self._endpoint:raise CompatibilityError(5001)
        typed=TypedRPC(self.rpc);chain=typed.chain_info();node=typed.network_info()
        if not _supported_core_version(node.version):raise CompatibilityError(5009)
        return NodeObservation(self.node_id,True,self.rpc.synchronized,chain.best_block_hash,chain.blocks)

    async def observe_async(self):return await asyncio.to_thread(self.observe)

    def record_local_operation(self,operation_id,kind,details):
        return self.store.record_operation(self.identity.instance_id,self.node_id,operation_id,kind,details)

    def close(self):
        if self._owns_store:self.store.close()
    def __enter__(self):return self
    def __exit__(self,*args):self.close()


__all__=['Exchange','ExchangeIdentity','ExchangePolicy','ExchangeStore','SQLiteExchangeStore',
    'Operation','OperationClaim','NodeObservation','StoragePolicy']

from .wallets import WalletRegistry,WalletHealth,ExchangeBalances,UnlockPolicy,BackupEvidence,BackupVerifier,LocalBackupVerifier
__all__+=['WalletRegistry','WalletHealth','ExchangeBalances','UnlockPolicy','BackupEvidence','BackupVerifier','LocalBackupVerifier']

from .addresses import AddressPolicy,AddressAllocation,AddressAllocator
__all__+=['AddressPolicy','AddressAllocation','AddressAllocator']

from .deposits import DepositMonitor
__all__+=['DepositMonitor']

from .settlement import ConfirmationTier,ConfirmationPolicy,SettlementEngine
__all__+=['ConfirmationTier','ConfirmationPolicy','SettlementEngine']

from .accounting import AccountingService,AccountingOperation,ReconciliationReport,IdempotentLedgerConsumer
__all__+=['AccountingService','AccountingOperation','ReconciliationReport','IdempotentLedgerConsumer']

from .withdrawals import WithdrawalService,WithdrawalLimits,WithdrawalObservation,ExternalApprovalPolicy,ExplicitApprovalPolicy
__all__+=['WithdrawalService','WithdrawalLimits','WithdrawalObservation','ExternalApprovalPolicy','ExplicitApprovalPolicy']

from .batches import BatchPolicy,BatchWithdrawalService
from .fees import proportional_allocation
__all__+=['BatchPolicy','BatchWithdrawalService','proportional_allocation']

from .fees import FeePolicy,FeeQuote,FeeMeasurement,FeeManager,allocate_network_fee,compare_fee_outcomes
__all__+=['FeePolicy','FeeQuote','FeeMeasurement','FeeManager','allocate_network_fee','compare_fee_outcomes']

from .mercaweave import MercaWeaveOptimizer,GroupInventory,InputPlan
__all__+=['MercaWeaveOptimizer','GroupInventory','InputPlan']

from .reconciliation import SourceReconciliation,SourceReconciliationState
__all__ += ['SourceReconciliation','SourceReconciliationState']

from .consolidation import ConsolidationPolicy,ConsolidationPreview,ConsolidationPlanner,ConsolidationService
__all__ += ['ConsolidationPolicy','ConsolidationPreview','ConsolidationPlanner','ConsolidationService']

from .treasury import (LiquidityPolicy,LiquidityMonitor,LiquidityObservation,OfflineCustodyManifest,
    ConfiguredOfflineVerifier,OfflineCoreSigner,TreasuryService,TreasuryEnvelope)
__all__ += ['LiquidityPolicy','LiquidityMonitor','LiquidityObservation','OfflineCustodyManifest',
    'ConfiguredOfflineVerifier','OfflineCoreSigner','TreasuryService','TreasuryEnvelope']

from .recovery import RecoveryService,RecoveryReview
__all__ += ['RecoveryService','RecoveryReview']

from .monitoring import MonitoringPolicy,OperationalMonitor,OperationalSnapshot,ExecutionControl
__all__ += ['MonitoringPolicy','OperationalMonitor','OperationalSnapshot','ExecutionControl']
