#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Current scoped invoice settlement and liquidity previews; no financial work."""
import json
from sdk8_finance_context import finance_context,ready
from sdk8_core_fixture import durable
from sdk8_live_context import ROOT
from mercatura.addresses import Address
from mercatura.amounts import Amount
from mercatura.errors import FinancialSafetyError
from mercatura.exchange import BatchWithdrawalService,BatchPolicy,LiquidityPolicy
from mercatura.merchant import MerchantPayouts


def main():
    with finance_context() as c:
        ready(c)
        recipients=json.loads((c.root/'finance/refunds-live.json').read_text())
        destinations=tuple(Address.parse(recipients['destination-'+k],c.network) for k in ('standard','group'))
        engine=BatchWithdrawalService(c.registry,accounting=c.accounting,policy=BatchPolicy(maximum_size=4,interval_seconds=0))
        service=MerchantPayouts(c.merchants,'native-shop',engine,allowed_destinations=destinations,liquidity_policy=LiquidityPolicy(Amount(100),Amount(5000),Amount(20000)))
        settlement=service.settlement_preview(c.native_settlement,'native-standard');liquidity=service.balance()
        if settlement.current_eligible_units!=10000 or settlement.required_confirmations!=6 or liquidity.available.units!=15120:raise RuntimeError('distinct merchant settlement/liquidity preview mismatch')
        try:service.settlement_preview(c.rpc_settlement,'rpc-standard')
        except FinancialSafetyError:pass
        else:raise RuntimeError('foreign merchant settlement accepted')
        durable(ROOT/'docs/implementation/sdk8/SDK8_10_READONLY_QUALIFICATION.json',dict(schema_version=1,status='PASS',
            current_scoped_settlement_preview=True,merchant_eligible_base_units='10000',merchant_confirmations=6,
            wallet_available_base_units='15120',settlement_and_wallet_liquidity_are_distinct=True,
            foreign_merchant_rejected=True,new_financial_submissions=0,new_blocks=0,node_state_after_context='STOPPED'))
    print('PASS: current native merchant settlement10000/6confirmations distinct from financewallet15120; foreignmerchant rejected;0financialactions/mining')


if __name__=='__main__':main()
