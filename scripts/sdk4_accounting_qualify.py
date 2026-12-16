#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Core-backed accounting with an explicitly synthetic external-ledger consumer."""
from sdk4_deposit_qualify import main

if __name__=='__main__':main(qualify_settlement=True,qualify_accounting=True)
