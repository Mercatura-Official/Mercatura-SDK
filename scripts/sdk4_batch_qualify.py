#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Source/Core batched qualification including single-withdrawal regression."""
from sdk4_deposit_qualify import main

if __name__=='__main__':main(qualify_settlement=True,qualify_withdrawals=True,qualify_batches=True)
