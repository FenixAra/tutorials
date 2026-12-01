"""Offline check of AWS CLI commands in a shell file (nothing is sent to AWS).

For every line starting with `aws <service> <operation>` it checks, against the
botocore service models, that the operation exists, every --flag is a real
parameter (or a known global/CLI-only flag), and all required parameters are
given. For `file://x.json` arguments it loads the JSON and validates it against
the parameter's shape.

Usage: python verify_cli.py commands.sh
"""
import json
import shlex
import sys
from pathlib import Path

import botocore.session
from botocore.validate import ParamValidator

GLOBAL = {"--query", "--output", "--region", "--profile", "--no-cli-pager", "--debug", "--endpoint-url"}
CUSTOM = {  # high-level CLI commands that are not API operations
    ("sso", "login"), ("configure", "sso"), ("configure", "list"), ("s3", "ls"),
}
# CLI customisations: flags that exist in the CLI but not in the API model
EXTRA = {("cloudtrail", "create-trail"): set(), ("s3api", "create-bucket"): set()}
SERVICE_ALIAS = {"s3api": "s3"}


def cli_name(member):
    out = ""
    for i, ch in enumerate(member):
        if ch.isupper() and i and (not member[i - 1].isupper() or (i + 1 < len(member) and member[i + 1].islower())):
            out += "-"
        out += ch.lower()
    return "--" + out


def logical_lines(text):
    buf = ""
    for line in text.splitlines():
        if line.rstrip().endswith("\\"):
            buf += line.rstrip()[:-1] + " "
            continue
        buf += line
        if buf.strip().startswith("aws "):
            yield buf.strip()
        buf = ""


def main(path):
    sess = botocore.session.get_session()
    base = Path(path).parent
    bad = 0
    for cmd in logical_lines(Path(path).read_text()):
        toks = shlex.split(cmd, comments=True)
        svc, op = toks[1], toks[2]
        if (svc, op) in CUSTOM:
            print(f"skip (CLI only) {svc} {op}")
            continue
        model = sess.get_service_model(SERVICE_ALIAS.get(svc, svc))
        ops = {botocore.xform_name(o).replace("_", "-"): o for o in model.operation_names}
        if op not in ops:
            print(f"BAD op: {svc} {op}"); bad += 1; continue
        opm = model.operation_model(ops[op])
        shape = opm.input_shape
        members = {cli_name(m): m for m in (shape.members if shape else {})}
        # boolean flags appear as --x / --no-x
        for m, s in list(members.items()):
            if shape.members[s].type_name == "boolean":
                members["--no-" + m[2:]] = s
        given = set()
        i = 3
        while i < len(toks):
            t = toks[i]
            if t.startswith("--"):
                if t in GLOBAL:
                    i += 2; continue
                if t not in members:
                    print(f"BAD flag {t} in {svc} {op}"); bad += 1; i += 1; continue
                mname = members[t]
                given.add(mname)
                mshape = shape.members[mname]
                if mshape.type_name == "boolean":
                    i += 1; continue
                val = toks[i + 1] if i + 1 < len(toks) else ""
                if val.startswith("file://"):
                    f = base / val[len("file://"):]
                    data = json.loads(f.read_text())
                    if mshape.type_name == "list" and mshape.member.type_name == "string":
                        data = [f.read_text()]
                    if mshape.type_name == "string" or (mshape.type_name == "list" and mshape.member.type_name == "string"):
                        pass  # e.g. a policy document passed as a string: valid JSON is enough
                    else:
                        r = ParamValidator().validate(data, mshape)
                        if r.has_errors():
                            print(f"BAD json {f.name} for {t}:\n{r.generate_report()}"); bad += 1
                        else:
                            print(f"ok json {f.name} for {svc} {op} {t}")
                i += 2
            else:
                i += 1
        missing = [r for r in (shape.required_members if shape else []) if r not in given]
        if missing:
            print(f"BAD missing {missing} in {svc} {op}"); bad += 1
        else:
            print(f"ok {svc} {op}")
    print("FAILED" if bad else "ALL OK", bad)
    return 1 if bad else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1]))
