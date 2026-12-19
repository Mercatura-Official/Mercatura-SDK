#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""Required integrated group+submission-journal restoration, no new transaction."""
import json
from sdk7_group_recovery_live_qualify import qualify,FIXTURE


if __name__=='__main__':
    try:
        source=FIXTURE/'sdk7-recovery-live/restored/wallet.sqlite'
        if json.loads((FIXTURE/'sdk7-active-custody.json').read_text())['wallet']!=str(source):raise RuntimeError('Active source custody changed')
        qualify(stage_name='sdk7-journal-recovery-live',source=source,source_password=b'isolated-sdk7-recovery-password',expected_height=112,expected_units=1937,journal_path=FIXTURE/'sdk7-submission-live/submission.sqlite',expected_intents=2,report_name='SDK7_17_JOURNAL_RECOVERY_QUALIFICATION.json',restore_password=b'isolated-sdk7-integrated-recovery-password')
    except Exception as error:
        print('FAIL journal recovery:',type(error).__name__,'SDK',getattr(error,'sdk_code',None))
        if type(error) is RuntimeError:print('Reason:',str(error)[:160])
        raise SystemExit(1)
