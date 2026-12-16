# SPDX-License-Identifier: MIT
"""Fresh Core-backed financial readiness; missing evidence always fails closed."""
from dataclasses import dataclass
from mercatura.errors import FinancialSafetyError,ExecutionState
from mercatura.rpc.models import hash_identifier


@dataclass(frozen=True)
class WalletReadiness:
    ready: bool
    reasons: tuple[str,...]
    observed_tip: str | None

    @classmethod
    def evaluate(cls,chain,wallet,*,mercaweave=False):
        reasons=[]
        if type(chain) is not dict or type(wallet) is not dict:return cls(False,('missing_evidence',),None)
        tip=chain.get('bestblockhash')
        try:tip=hash_identifier(tip)
        except ValueError:tip=None
        height=chain.get('blocks')
        if tip is None or type(height) is not int or height<0 or chain.get('initialblockdownload') is not False or type(chain.get('headers')) is not int or height!=chain['headers']:
            reasons.append('chain_not_synchronized')
        processed=wallet.get('lastprocessedblock')
        if type(processed) is not dict or processed.get('hash')!=tip or type(processed.get('height')) is not int or processed['height']!=height:
            reasons.append('wallet_not_synchronized')
        if wallet.get('private_keys_enabled') is not True or wallet.get('scanning') is not False:
            reasons.append('signer_unavailable')
        if wallet.get('accounting_complete') is not True:reasons.append('accounting_incomplete')
        for name in ('pq_group_authentication_pending','pq_group_catchup_pending','pq_recovery_pending'):
            if wallet.get(name) is not False:reasons.append(name)
        if wallet.get('pq_group_catchup_error')!='':reasons.append('recovery_error')
        recovery=wallet.get('mercaweave_recovery')
        if (type(recovery) is not dict or recovery.get('status')!='complete' or recovery.get('error')!=''
                or any(recovery.get(k) is not False for k in ('authentication_pending','authentication_failed','catchup_pending','catchup_in_progress'))):
            reasons.append('recovery_incomplete')
        capabilities=wallet.get('pq_capabilities')
        if (type(capabilities) is not dict or capabilities.get('native_wallet_initialized') is not True
                or capabilities.get('locked') is not False or capabilities.get('signature_algorithm')!='ML-DSA-65'
                or capabilities.get('standard_pq_available') is not True or capabilities.get('standard_pq_requires_unlock') is not False):
            reasons.append('pq_signer_unavailable')
        if mercaweave and (type(capabilities) is not dict or capabilities.get('mercaweave_active') is not True
                or capabilities.get('mercaweave_available') is not True or capabilities.get('mercaweave_requires_unlock') is not False):
            reasons.append('mercaweave_unavailable')
        return cls(not reasons,tuple(reasons),tip)


def require_ready(rpc,*,mercaweave=False):
    if rpc.endpoint.wallet is None:raise FinancialSafetyError(8011,execution_state=ExecutionState.NOT_SUBMITTED)
    chain=rpc.call('getblockchaininfo');wallet=rpc.call('getwalletinfo')
    result=WalletReadiness.evaluate(chain,wallet,mercaweave=mercaweave)
    # Multi-call observation is not atomic. Detect ordinary concurrent chain changes.
    if not result.ready or rpc.call('getbestblockhash')!=result.observed_tip:
        raise FinancialSafetyError(8011,execution_state=ExecutionState.NOT_SUBMITTED)
    return result
