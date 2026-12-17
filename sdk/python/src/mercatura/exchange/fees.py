# SPDX-License-Identifier: MIT
"""Exact allocation used by batches; payout and service charges remain separate."""
from mercatura.amounts import Amount,checked_total
from mercatura.errors import ValidationError
from .models import identifier


def proportional_allocation(total,weights):
    if type(total) is not Amount or type(weights) is not dict or not 1<=len(weights)<=1000:raise ValidationError(4005)
    for operation,amount in weights.items():
        identifier(operation)
        if type(amount) is not Amount or amount.units==0:raise ValidationError(4005)
    denominator=checked_total(weights.values()).units
    floors={operation:total.units*amount.units//denominator for operation,amount in weights.items()}
    remainders=sorted(weights,key=lambda operation:(-(total.units*weights[operation].units%denominator),operation))
    for operation in remainders[:total.units-sum(floors.values())]:floors[operation]+=1
    return {operation:Amount(floors[operation]) for operation in sorted(floors)}
