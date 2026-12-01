"""Lint every policy in policies/ offline with parliament (pip install parliament).

Checks JSON syntax, then runs parliament's auditors (unknown actions, actions
that don't match the resource type, bad condition keys, risky patterns).
"""
import json
from pathlib import Path

import parliament

for f in sorted(Path(__file__).parent.joinpath("policies").glob("*.json")):
    text = f.read_text()
    json.loads(text)
    policy = parliament.analyze_policy_string(
        text, include_community_auditors=True, ignore_private_auditors=True
    )
    print(f"{f.name}: {len(policy.findings)} finding(s)")
    for x in policy.findings:
        print(f"    {x.issue} {x.detail}")
