#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Qualify staged withdrawals on the shared disposable Core/deposit fixture."""
from sdk4_deposit_qualify import main

if __name__=='__main__':main(qualify_settlement=True,qualify_withdrawals=True)
