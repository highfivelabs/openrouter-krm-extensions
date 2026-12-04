# Copyright 2026 High Five Labs
# SPDX-License-Identifier: Apache-2.0
"""Write hack/gen/kinds/guardrail-policy-account-*.yaml from the pinned spec.

OpenRouter's workspace-wide (account) guardrail policies are one endpoint,
POST /guardrails/policies/account and PUT/DELETE .../account/{id}, whose
body is a oneOf on policy_type (budget, model_availability, moderation);
Terraform has a resource per type. Each file here is one of them: the
branch's body fields (the spec's schema, its $refs inlined), policy_type
fixed by the calls' body, and the read a find in the list
(GET /guardrails/policies/account answers every policy when neither offset
nor limit is sent; there is no GET of one).

Left out of the fields: floor_reassignment, keep_previous_default_workspaces
and released_floor_workspace_ids, which say how one write moves workspaces
between policies rather than what the policy is (the Terraform provider
v0.3.375 sends none of them either).

    python3 hack/gen/openrouter/derive.py
"""
import os
import sys

import yaml

HERE = os.path.dirname(os.path.abspath(__file__))
SPEC = os.path.join(HERE, "..", "specs", "openrouter.yaml")
OUT = os.path.join(HERE, "..", "kinds")

TYPES = {
    # policy_type: (Terraform type, request schema, sample config)
    "budget": ("openrouter_guardrail_policy_account_budget", "BudgetAccountGuardrailPolicyRequest",
               {"limit_usd": 200, "reset_interval": "monthly", "include_byok_in_budgets": False}),
    "model_availability": ("openrouter_guardrail_policy_account_model_availability",
                           "ModelAvailabilityAccountGuardrailPolicyRequest", {"allowed_providers": ["openai"]}),
    "moderation": ("openrouter_guardrail_policy_account_moderation", "ModerationAccountGuardrailPolicyRequest",
                   {"content_filter_blocks_requests": True}),
}
FIELDS = ["name", "config", "is_default", "workspace_ids", "opted_out_workspace_ids"]
KEEP = {"type", "description", "enum", "format", "items", "properties", "required", "minimum", "maximum",
        "minLength", "maxLength", "minItems", "maxItems", "pattern", "nullable"}


def schema(doc, s, seen=()):
    """s with $refs inlined, OpenAPI 3.1 forms put as a CRD takes them
    (type: [x, "null"] is nullable), and keys a CRD cannot hold left out."""
    if "$ref" in s:
        name = s["$ref"].rsplit("/", 1)[-1]
        if name in seen:
            sys.exit(f"derive.py: {name} refers to itself")
        return schema(doc, doc["components"]["schemas"][name], seen + (name,))
    if "allOf" in s:
        out = {}
        for part in s["allOf"]:
            p = schema(doc, part, seen)
            props = {**out.get("properties", {}), **p.get("properties", {})}
            out = {**out, **p}
            if props:
                out["properties"] = props
        return out
    for key in ("oneOf", "anyOf"):
        if key in s:
            # A nullable value written as anyOf [x, null]; any other union
            # takes any object.
            alts = [a for a in s[key] if a.get("type") != "null"]
            if len(alts) == 1:
                out = schema(doc, alts[0], seen)
                out["nullable"] = True
                if s.get("description"):
                    out["description"] = s["description"]
                return out
            out = {"type": "object", "x-kubernetes-preserve-unknown-fields": True}
            if s.get("description"):
                out["description"] = s["description"]
            return out
    out = {}
    for k, v in s.items():
        if k not in KEEP:
            continue
        if k == "type" and isinstance(v, list):
            rest = [t for t in v if t != "null"]
            v = rest[0] if len(rest) == 1 else "string"
            if "null" in s["type"]:
                out["nullable"] = True
        elif k == "enum":
            if None in v:
                out["nullable"] = True
            v = [e for e in v if e is not None]
        elif k == "items":
            v = schema(doc, v, seen)
        elif k == "properties":
            v = {n: schema(doc, p, seen) for n, p in v.items()}
        out[k] = v
    if out.get("type") == "object" and "properties" not in out and s.get("additionalProperties") not in (None, False):
        add = s["additionalProperties"]
        out["additionalProperties"] = schema(doc, add, seen) if isinstance(add, dict) else {}
    return out


def main():
    doc = yaml.safe_load(open(SPEC))
    for ptype, (tf, req, cfg) in TYPES.items():
        s = doc["components"]["schemas"][req]
        props = s["properties"]
        if props["policy_type"].get("enum") != [ptype]:
            sys.exit(f"derive.py: {req}.policy_type is not [{ptype}]")
        fields = {f: schema(doc, props[f]) for f in FIELDS}
        required = [f for f in s.get("required", []) if f in fields]
        words = tf[len("openrouter_"):].split("_")
        kind = "".join(w.capitalize() for w in words)
        src = {
            "terraform": [tf],
            "kind": kind,
            "group": "guardrail",
            "shape": "crud",
            "envelope": "data",
            "fields": fields,
            "required": required,
            "sample": {"name": f"Example {ptype.replace('_', ' ')} policy", "config": cfg,
                       "workspace_ids": ["0df9e665-d932-5740-b2c7-b52af166bc11"]},
            "serverFields": {"policy_type": ptype, "created_at": "2025-08-24T10:30:00Z",
                             "updated_at": "2025-08-24T15:45:00Z", "workspace_count": 1,
                             "is_synced": False, "is_workspace_default_synced": False},
            "create": {"method": "POST", "path": "/guardrails/policies/account", "body": {"policy_type": ptype}},
            "read": {"method": "GET", "path": "/guardrails/policies/account", "find": {"list": "data", "field": "id"}},
            "update": {"method": "PUT", "path": "/guardrails/policies/account/{id}", "body": {"policy_type": ptype}},
            "delete": {"method": "DELETE", "path": "/guardrails/policies/account/{id}"},
        }
        head = (f"# Generated by hack/gen/openrouter/derive.py from the pinned spec ({req}). DO NOT EDIT.\n"
                f"# A workspace-wide {ptype.replace('_', ' ')} policy: POST /guardrails/policies/account,\n"
                "# found in GET /guardrails/policies/account, PUT and DELETE .../account/{id}.\n")
        name = "guardrail-policy-account-" + ptype.replace("_", "-") + ".yaml"
        with open(os.path.join(OUT, name), "w") as fh:
            fh.write(head + yaml.safe_dump(src, sort_keys=False, width=100))


if __name__ == "__main__":
    main()
