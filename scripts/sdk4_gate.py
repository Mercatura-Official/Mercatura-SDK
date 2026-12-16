#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Accumulated SDK3/SDK4 units and preserved historical/Core integrity."""
import subprocess
import sys
from sdk3_gate import integrity,ROOT


def main():
    subprocess.run([sys.executable,'-m','unittest','discover','-s','sdk/python/tests','-q'],cwd=ROOT,check=True)
    integrity()
    subprocess.run([sys.executable,'scripts/sdk3_completion_validate.py'],cwd=ROOT,check=True)


if __name__=='__main__':main()
