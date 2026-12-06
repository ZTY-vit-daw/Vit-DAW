#!/usr/bin/env python3
"""473 PRESET-LIB-KEYS-1: build the CODEX XML->param-face mapping table from
the mapping probe results (offline, read-only inputs).

The mapping table is the Leg W apply input: it lists every census parameter
whose XML position is EVIDENCE-PINNED (unique value position in the reference
vector), with the normalization rule for discrete params
(normalized = real_world / (num_steps - 1)). Continuous parameters are
withheld offline: their real-world range oracle does not exist on disk (the
466 census exposes only normalized 0..1) and must be established live
(value_text round-trip probing through set_plugin_param) in Phase 2.

Withheld disclosure follows the 467 aliases_withheld pattern: the device
applies ONLY the mapped subset and records every withheld parameter per
candidate — never a silent partial apply.

Inputs (read-only):
  --probe        mapping_probe.json (presetlib473_mapping_probe.py output)
  --census       466 waves_matrix_paramsurface_codex.json
Output:
  --out          codex_param_mapping.v1.json
Exit codes: 0 table written; 2 environment (inputs missing / no anchors).
"""
from __future__ import annotations

import argparse
import json
import re
import sys
from pathlib import Path
from typing import Any, Dict, List

SCHEMA = "presetlib473.codex_param_mapping.v1"
NUMBERED_ID_RE = re.compile(r"^\d+$")
EXIT_OK = 0
EXIT_ENV = 2


def main() -> int:
    parser = argparse.ArgumentParser(
        description="473 build CODEX mapping table from probe anchors")
    parser.add_argument("--probe", required=True)
    parser.add_argument("--census", required=True)
    parser.add_argument("--out", required=True)
    args = parser.parse_args()

    probe_path = Path(args.probe)
    census_path = Path(args.census)
    for path in (probe_path, census_path):
        if not path.is_file():
            print(f"[presetlib473] mapping input missing: {path}", file=sys.stderr)
            return EXIT_ENV
    probe = json.loads(probe_path.read_text(encoding="utf-8"))
    census = json.loads(census_path.read_text(encoding="utf-8"))

    vendor = probe["vendors"]["codex"]
    ref_probes = vendor["probes_reference_vector"]
    anchors = ref_probes["p4_distinctive_anchors"]

    rows = census["surface"]["rows"]
    numbered = [row for row in rows if NUMBERED_ID_RE.match(str(row.get("param_id", "")))]

    entries: List[Dict[str, Any]] = []
    for anchor in anchors:
        positions = anchor.get("positions") or []
        if len(positions) != 1:
            continue  # only unique-position anchors pin a correspondence
        idx = anchor["census_idx"]
        matching = [row for row in numbered if int(str(row.get("param_id"))) == idx]
        if not matching:
            continue
        row = matching[0]
        steps = row.get("num_steps") or 0
        if not row.get("is_discrete") or steps < 2:
            # A unique-position discrete anchor with a known step count is
            # invertible; anything else stays withheld.
            continue
        entries.append({
            "census_param_id": str(idx),
            "census_name": row.get("name"),
            "xml_position": positions[0],
            "num_steps": steps,
            "census_fresh_normalized": row.get("normalized_value", row.get("value")),
            "expected_fresh_realworld": anchor["expected_rw"],
            "evidence": "unique_position_in_reference_vector (fresh-state hypothesis)",
        })

    discrete_count = sum(1 for row in numbered if row.get("is_discrete"))
    table = {
        "schema": SCHEMA,
        "card": "PRESET-LIB-KEYS-1 (473)",
        "source_probe": str(probe_path),
        "source_census": str(census_path),
        "xml_vector_length": vendor["xml_vector_length"],
        "census_numbered_count": vendor["census_numbered_count"],
        "mapping_state": "per_param_semantic_mapping (state 2 of the card three-state contract)",
        "anchor_count": len(entries),
        "entries": entries,
        "withheld_summary": {
            "census_numbered_total": len(numbered),
            "discrete_total": discrete_count,
            "mapped": len(entries),
            "unmapped_discrete": discrete_count - len(entries),
            "unmapped_continuous": len(numbered) - discrete_count,
            "reason": "no offline real-world range oracle (census exposes normalized 0..1 only); "
                      "Phase 2 live value_text round-trip probing required per AGENTS 7/8 evidence tiers",
        },
        "apply_policy": {
            "value_face": "normalized_value",
            "normalization": "normalized = xml_realworld / (num_steps - 1) for mapped discrete entries",
            "withheld": "disclosed per candidate (467 aliases_withheld pattern); never silent",
            "verify": "per-param readback |delta| <= 1e-3 after write (459 typed discipline)",
        },
    }
    out_path = Path(args.out)
    out_path.parent.mkdir(parents=True, exist_ok=True)
    out_path.write_text(json.dumps(table, ensure_ascii=False, indent=1),
                        encoding="utf-8")
    print(f"[presetlib473] mapping table: anchors={len(entries)} "
          f"mapped={len(entries)} of {len(numbered)} census numbered "
          f"(discrete={discrete_count}, continuous={len(numbered)-discrete_count} withheld) "
          f"-> {out_path}", flush=True)
    if not entries:
        print("[presetlib473] FATAL: zero anchors — mapping table unusable", file=sys.stderr)
        return EXIT_ENV
    return EXIT_OK


if __name__ == "__main__":
    sys.exit(main())
