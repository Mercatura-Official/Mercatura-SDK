# SPDX-License-Identifier: MIT
"""Stable, secret-safe error identities and conservative execution metadata."""
from enum import Enum, IntEnum
from types import MappingProxyType
from ._registry import REGISTRY_DATA

REGISTRY = MappingProxyType(dict(REGISTRY_DATA))
del REGISTRY_DATA
ErrorCode = IntEnum('ErrorCode', {name: code for code, (name, _) in REGISTRY.items()})


class ExecutionState(str, Enum):
    NOT_SUBMITTED = 'NOT_SUBMITTED'
    REJECTED = 'REJECTED'
    COMPLETED = 'COMPLETED'
    RPC_ERROR = 'RPC_ERROR'
    AMBIGUOUS = 'AMBIGUOUS'


class MercaturaError(Exception):
    """Messages come only from the approved registry, never from remote text.

    The optional untrusted message is discarded. Retry metadata requires explicit
    read-only classification; it does not itself perform or authorize a retry.
    """
    category_constraint = None

    def __init__(self, sdk_code: int, message: str | None = None, *,
                 execution_state: ExecutionState = ExecutionState.AMBIGUOUS,
                 retryable: bool = False, reconciliation_required: bool = False,
                 operation_read_only: bool = False, financially_sensitive: bool = False,
                 core_rpc_code: int | None = None, http_status: int | None = None):
        if isinstance(sdk_code, bool) or not isinstance(sdk_code, int) or sdk_code not in REGISTRY:
            raise ValueError('unknown SDK error code')
        name, category = REGISTRY[sdk_code]
        if self.category_constraint is not None and category != self.category_constraint:
            raise ValueError('exception category does not match registry')
        if not isinstance(execution_state, ExecutionState):
            raise ValueError('explicit execution state required')
        if any(type(v) is not bool for v in (retryable, reconciliation_required, operation_read_only, financially_sensitive)):
            raise ValueError('boolean metadata required')
        if core_rpc_code is not None and (type(core_rpc_code) is not int or not -2**31 <= core_rpc_code < 2**31):
            raise ValueError('invalid Core RPC code')
        if http_status is not None and (type(http_status) is not int or not 100 <= http_status <= 599):
            raise ValueError('invalid HTTP status')
        sensitive = financially_sensitive or category == 'financial_safety'
        if sensitive and execution_state in (ExecutionState.AMBIGUOUS, ExecutionState.RPC_ERROR):
            reconciliation_required = True
        if retryable and (not operation_read_only or sensitive or reconciliation_required or execution_state in (ExecutionState.COMPLETED, ExecutionState.REJECTED)):
            raise ValueError('inconsistent retry metadata')
        self.sdk_code = int(sdk_code)
        self.name, self.category = name, category
        self.execution_state = execution_state
        self.retryable, self.reconciliation_required = retryable, reconciliation_required
        self.core_rpc_code, self.http_status = core_rpc_code, http_status
        super().__init__(name.replace('_', ' ').capitalize())

    def to_dict(self) -> dict:
        # Reconstruct only allowlisted primitives: no raw exception or remote data.
        value = dict(schema_version=1, sdk_code=self.sdk_code, name=self.name,
                     category=self.category, message=str(self), retryable=self.retryable,
                     execution_state=self.execution_state.value,
                     reconciliation_required=self.reconciliation_required)
        if self.core_rpc_code is not None: value['core_rpc_code'] = self.core_rpc_code
        if self.http_status is not None: value['http_status'] = self.http_status
        return value

    def __str__(self):
        return REGISTRY[self.sdk_code][0].replace('_', ' ').capitalize()

    def __repr__(self):
        return f'{type(self).__name__}(sdk_code={self.sdk_code}, execution_state={self.execution_state.value!r})'


class TransportError(MercaturaError): category_constraint = 'transport'
class HTTPError(MercaturaError): category_constraint = 'http_authentication'
class AuthenticationError(HTTPError): pass
class SecurityError(HTTPError): pass
class ProtocolError(MercaturaError): category_constraint = 'protocol'
class ValidationError(MercaturaError, ValueError): category_constraint = 'validation'
class CompatibilityError(MercaturaError): category_constraint = 'compatibility'
class WalletError(MercaturaError): category_constraint = 'wallet_recovery'
class RecoveryError(WalletError): pass
class CryptographyError(MercaturaError): category_constraint = 'cryptography'
class FinancialSafetyError(MercaturaError): category_constraint = 'financial_safety'
class ResourceError(MercaturaError): category_constraint = 'resource_internal'
class InternalError(ResourceError): pass


class CoreRPCError(ProtocolError):
    def __init__(self, core_rpc_code: int, message: str | None = None, *, financially_sensitive: bool = False):
        super().__init__(ErrorCode.CORE_RPC_ERROR, execution_state=ExecutionState.RPC_ERROR,
                         core_rpc_code=core_rpc_code, financially_sensitive=financially_sensitive)

    @property
    def private_broadcast_queue_full(self) -> bool:
        """Core declined admission. Any resubmission requires a new caller decision."""
        return self.core_rpc_code == -37


__all__ = ['MercaturaError', 'TransportError', 'HTTPError', 'AuthenticationError',
           'SecurityError', 'ProtocolError', 'CoreRPCError', 'ValidationError',
           'CompatibilityError', 'WalletError', 'RecoveryError', 'CryptographyError',
           'FinancialSafetyError', 'ResourceError', 'InternalError', 'ExecutionState',
           'ErrorCode', 'REGISTRY']
