# SPDX-License-Identifier: MIT
"""Per-operation work and infrastructure capacity policy; no lifetime row ceiling."""
from dataclasses import dataclass
from mercatura.errors import ValidationError


@dataclass(frozen=True)
class WalletStoragePolicy:
    cache_kib: int=8192
    page_size: int=128
    maximum_page_size: int=4096
    mutation_batch: int=128
    maximum_transaction_bytes: int=400000
    maximum_database_bytes: int|None=None
    minimum_free_bytes: int=67108864
    warning_used_percent: int=80
    critical_used_percent: int=95
    migration_timeout_seconds: int=120

    def __post_init__(self):
        for value,low,high in [(self.cache_kib,256,1048576),(self.maximum_page_size,1,16384),(self.page_size,1,self.maximum_page_size),(self.mutation_batch,1,16384),(self.minimum_free_bytes,0,2**63-1),(self.maximum_transaction_bytes,1,8388608)]:
            if type(value) is not int or not low<=value<=high:raise ValidationError(4001)
        if self.maximum_database_bytes is not None and (type(self.maximum_database_bytes) is not int or not 1048576<=self.maximum_database_bytes<=2**63-1):raise ValidationError(4001)
        if type(self.warning_used_percent) is not int or type(self.critical_used_percent) is not int or not 0<self.warning_used_percent<self.critical_used_percent<=100:raise ValidationError(4001)
        if type(self.migration_timeout_seconds) is not int or not 1<=self.migration_timeout_seconds<=86400:raise ValidationError(4001)
