#!/usr/bin/env python3
"""473 PRESET-LIB-KEYS-1 continuation: extend the CODEX XML->param-face
mapping table with the LIVE value_text range oracle (Phase 2 run
run_20261122_205017), offline, zero-stack, read-only inputs.

REPORT.md section 4.6 promised this completion path: with the real-world
domain [rw_min, rw_max] of every numbered census parameter (parsed from the
probe's text_at_min/text_at_max display strings), the expected fresh-state
real-world value of each parameter is

    rw_expected = rw_min + norm_eff * (rw_max - rw_min)

    norm_eff = round(norm*(N-1))/(N-1)  for discrete params (quantization
                                        step consistency, card algorithm)
    norm_eff = norm                     for continuous params

and the Welcome reference vector (= fresh-instantiate state hypothesis,
supported by the Phase 1 unique anchors) is scanned for matching slots:

  - a NEW PIN (evidence value_text_domain_unique) requires uniqueness in BOTH
    directions: the parameter matches exactly one slot AND that slot is
    claimed by exactly one parameter (slot-centric unique-domain-hit plus
    param-side uniqueness — a value like 0 appearing in many domains/slots
    must never pin);
  - INIT CROSS-VALIDATION: the same slot in the Init vector must stay inside
    the parameter's domain (and on a quantization step for discrete params);
    contradiction demotes the candidate to withheld (never guessed away);
  - v1 anchors are preserved verbatim; a new pin conflicting with a v1 entry
    (same param at a different slot, or claiming a v1 slot for another param)
    is withheld with the conflict recorded.

Honest buckets (every numbered param lands in exactly one):
  pinned_v1_only / pinned_new / pinned_both, withheld (reason recorded),
  no_match, unparseable_domain, degenerate_domain.  Stats header reports
  pinned/withheld/total over the 174 numbered census params.

Inputs (all read-only):
  --ranges   run_20261122_205017/driver/codex_value_text_ranges.json
             (176 rows keyed by param_id incl. named rows like "dry level";
             numbered rows only are consumed)
  --probe    mapping/mapping_probe.json   (existing anchors + probe stats)
  --census   466 waves_matrix_paramsurface_codex.json (norms, num_steps)
  --v1       mapping/codex_param_mapping.v1.json
  --welcome  mapping/codex_reference_vector.json (Welcome To CODEX, 222 slots)
  --init     mapping/codex_init_vector.json      (Init, 222 slots)
Output:
  --out      mapping/codex_param_mapping.v2.json

Tolerance model: display strings are rounded; a parsed endpoint carries an
error of at most half a display ulp. The interpolation therefore uses
tol = 0.5 * 10^(-min(decimals_min, decimals_max)) + 1e-9 (the coarser display
dominates). Values that match only under guessed unit transforms (%, /100,
index offsets like display 1..64 vs internal 0..63) are NOT chased — they
land in no_match/withheld with reasons (fail-honest; card discipline: 不得硬猜).

Exit codes: 0 table written; 2 environment (input missing / parse failure).
"""
from __future__ import annotations

import argparse
import json
import re
import sys
from pathlib import Path
from typing import Any, Dict, List, Optional, Tuple

SCHEMA = "presetlib473.codex_param_mapping.v2"
EXIT_OK = 0
EXIT_ENV = 2

NUMERIC_TEXT_RE = re.compile(r"^\s*([+-]?\d+(?:\.\d+)?)\s*([^\s].*)?$")
NON_NUMERIC_TOKENS = {"off", "on", "-inf", "+inf", "inf", "nan"}
UNIT_MULTIPLIERS = {"khz": 1e3, "mhz": 1e6, "hz": 1.0, "ms": 1e-3,
                    "us": 1e-6, "s": 1.0, "sec": 1.0, "x": 1.0, "db": 1.0,
                    "st": 1.0, "cents": 1.0}


def load_json(path: Path) -> Dict[str, Any]:
    return json.loads(path.read_text(encoding="utf-8"))


def parse_display_value(raw: Any) -> Tuple[Optional[float], Optional[str]]:
    """Parse a plugin display string into a real-world float.
    Returns (value, unit). Non-numeric displays (Off/On, table names, 1/32
    note divisions, +/-INF) return (None, None) — the parameter is honestly
    excluded from domain matching."""
    text = str(raw).strip()
    if not text or text.lower() in NON_NUMERIC_TOKENS:
        return None, None
    match = NUMERIC_TEXT_RE.match(text)
    if not match:
        return None, None
    try:
        value = float(match.group(1))
    except ValueError:
        return None, None
    unit = (match.group(2) or "").strip().lower()
    multiplier = UNIT_MULTIPLIERS.get(unit, 1.0)
    return value * multiplier, (unit or None)


def decimals_of(raw: Any) -> int:
    """Display precision (digits after the decimal point; capped at 6)."""
    text = str(raw).strip()
    match = NUMERIC_TEXT_RE.match(text)
    if not match:
        return 0
    mantissa = match.group(1)
    if "." in mantissa:
        return min(len(mantissa.split(".")[1]), 6)
    return 0


def vec_floats(tokens: List[str]) -> List[Optional[float]]:
    vals: List[Optional[float]] = []
    for token in tokens:
        if token == "*":
            vals.append(None)
        else:
            try:
                vals.append(float(token))
            except ValueError:
                vals.append(None)
    return vals


def main() -> int:
    parser = argparse.ArgumentParser(
        description="473 extend CODEX mapping table with the value_text range oracle (offline, read-only)")
    parser.add_argument("--ranges", default="")
    parser.add_argument("--probe", default="")
    parser.add_argument("--census", default="")
    parser.add_argument("--v1", default="")
    parser.add_argument("--welcome", default="")
    parser.add_argument("--init", default="")
    parser.add_argument("--out", default="")
    parser.add_argument("--sample-count", type=int, default=5)
    args = parser.parse_args()

    run_root = Path(__file__).resolve().parents[1] / "coord/runs/PRESET-LIB-KEYS-1"
    # The Phase 2 probe-ranges run lives in the lead's main checkout (read-only
    # input); fall back to the worktree-relative path for future runs.
    ranges_path = Path(args.ranges) if args.ranges else None
    candidates = []
    if ranges_path:
        candidates.append(ranges_path)
    candidates += [
        Path("D:/Vit_DAW/coord/runs/PRESET-LIB-KEYS-1/run_20261122_205017/driver/codex_value_text_ranges.json"),
        run_root / "run_20261122_205017/driver/codex_value_text_ranges.json",
    ]
    ranges_path = next((c for c in candidates if c.is_file()), None)
    probe_path = Path(args.probe) if args.probe else run_root / "mapping/mapping_probe.json"
    census_path = Path(args.census) if args.census else Path(
        "D:/Vit_DAW/coord/runs/MULTIVENDOR-PRESET-CHANNEL-1/waves_fullmap_20261122_r2/waves_matrix_paramsurface_codex.json")
    v1_path = Path(args.v1) if args.v1 else run_root / "mapping/codex_param_mapping.v1.json"
    welcome_path = Path(args.welcome) if args.welcome else run_root / "mapping/codex_reference_vector.json"
    init_path = Path(args.init) if args.init else run_root / "mapping/codex_init_vector.json"
    out_path = Path(args.out) if args.out else run_root / "mapping/codex_param_mapping.v2.json"

    required = {"ranges": ranges_path, "probe": probe_path, "census": census_path,
                "v1": v1_path, "welcome": welcome_path, "init": init_path}
    for label, path in required.items():
        if not path or not path.is_file():
            print(f"[presetlib473-ext] input missing ({label}): {path}", file=sys.stderr)
            return EXIT_ENV

    ranges_doc = load_json(ranges_path)
    probe_doc = load_json(probe_path)
    census_doc = load_json(census_path)
    v1_doc = load_json(v1_path)
    welcome_doc = load_json(welcome_path)
    init_doc = load_json(init_path)

    welcome_tokens: List[str] = welcome_doc["vector"]
    init_tokens: List[str] = init_doc["vector"]
    welcome_vals = vec_floats(welcome_tokens)
    init_vals = vec_floats(init_tokens)
    if len(welcome_vals) != len(init_vals):
        print(f"[presetlib473-ext] FATAL: welcome({len(welcome_vals)}) and "
              f"init({len(init_vals)}) vector lengths differ", file=sys.stderr)
        return EXIT_ENV

    census_rows = {str(row.get("param_id")): row
                   for row in census_doc["surface"]["rows"]}
    numbered_ids = sorted((pid for pid in census_rows if pid.isdigit()),
                          key=int)
    total_numbered = len(numbered_ids)

    # ---- v1 anchors (preserved verbatim) ----
    v1_entries = v1_doc.get("entries", [])
    v1_by_param = {str(e["census_param_id"]): e for e in v1_entries}
    v1_slots = {int(e["xml_position"]): str(e["census_param_id"]) for e in v1_entries}

    # ---- domain parse pass ----
    dispositions: Dict[str, Dict[str, Any]] = {}
    domain_params: Dict[str, Dict[str, Any]] = {}
    for pid in numbered_ids:
        row = census_rows[pid]
        range_row = next((r for r in ranges_doc.get("rows", [])
                          if str(r.get("param_id")) == pid), None)
        if range_row is None:
            dispositions[pid] = {"bucket": "no_range_row"}
            continue
        rw_min, unit_min = parse_display_value(range_row.get("text_at_min"))
        rw_max, unit_max = parse_display_value(range_row.get("text_at_max"))
        if rw_min is None or rw_max is None:
            dispositions[pid] = {"bucket": "unparseable_domain",
                                 "text_min": range_row.get("text_at_min"),
                                 "text_max": range_row.get("text_at_max")}
            continue
        if rw_max <= rw_min:
            dispositions[pid] = {"bucket": "degenerate_domain",
                                 "parsed_min": rw_min, "parsed_max": rw_max}
            continue
        norm = row.get("normalized_value", row.get("value"))
        steps = row.get("num_steps") or 0
        is_discrete = bool(row.get("is_discrete")) and steps >= 2
        if is_discrete:
            step = round(float(norm) * (steps - 1))
            norm_eff = step / (steps - 1)
        else:
            step = None
            norm_eff = float(norm)
        tolerance = 0.5 * (10.0 ** (-min(decimals_of(range_row.get("text_at_min")),
                                         decimals_of(range_row.get("text_at_max"))))) + 1e-9
        domain_params[pid] = {
            "name": row.get("name"),
            "is_discrete": is_discrete,
            "num_steps": steps if is_discrete else 0,
            "step": step,
            "norm": float(norm),
            "norm_eff": norm_eff,
            "rw_min": rw_min, "rw_max": rw_max,
            "unit_min": unit_min, "unit_max": unit_max,
            "text_min": range_row.get("text_at_min"),
            "text_max": range_row.get("text_at_max"),
            "tolerance": tolerance,
            "expected_rw": rw_min + norm_eff * (rw_max - rw_min),
        }

    # ---- claim pass: param -> slots, slot -> params (Welcome) ----
    claims: Dict[str, List[int]] = {}
    slot_claims: Dict[int, List[str]] = {}
    for pid, dom in domain_params.items():
        expected = dom["expected_rw"]
        tol = dom["tolerance"]
        matches = [i for i, v in enumerate(welcome_vals)
                   if v is not None and abs(v - expected) <= tol]
        claims[pid] = matches
        for slot in matches:
            slot_claims.setdefault(slot, []).append(pid)

    # ---- pin pass with Init cross-validation and v1 conflict guard ----
    new_pins: List[Dict[str, Any]] = []
    for pid in sorted(domain_params, key=int):
        if pid in v1_by_param:
            continue  # v1-pinned params keep their verbatim entry
        dom = domain_params[pid]
        matches = claims[pid]
        if len(matches) != 1:
            # 0 matches -> no_match bucket; >1 matches -> withheld
            # (domain_overlap) per the card algorithm wording.
            dispositions[pid] = {
                "bucket": "no_match" if len(matches) == 0 else "withheld",
                "reason": "domain_overlap" if len(matches) > 1 else "no_match",
                "expected_rw": dom["expected_rw"], "tolerance": dom["tolerance"],
                "welcome_match_slots": matches,
            }
            continue
        slot = matches[0]
        if slot in slot_claims and len(slot_claims[slot]) != 1:
            dispositions[pid] = {
                "bucket": "withheld", "reason": "domain_overlap",
                "expected_rw": dom["expected_rw"], "tolerance": dom["tolerance"],
                "welcome_match_slots": matches,
                "slot_claimants": slot_claims[slot],
            }
            continue
        # Init cross-validation: same slot must stay inside the domain
        # (and on a quantization step for discrete params).
        init_v = init_vals[slot]
        init_ok = False
        init_detail: Dict[str, Any] = {"init_value": init_v}
        if init_v is None:
            init_detail["note"] = "init slot is '*' (unchanged marker) - containment vacuous"
            init_ok = True
        else:
            inside = dom["rw_min"] - dom["tolerance"] <= init_v <= dom["rw_max"] + dom["tolerance"]
            init_detail["within_domain"] = inside
            if dom["is_discrete"] and inside:
                # locate the step index the init value sits on
                span = dom["rw_max"] - dom["rw_min"]
                k = round((init_v - dom["rw_min"]) / span * (dom["num_steps"] - 1))
                on_step = abs(dom["rw_min"] + k / (dom["num_steps"] - 1) * span - init_v) <= dom["tolerance"]
                init_detail["init_step_index"] = k
                init_detail["on_quantization_step"] = on_step
                inside = inside and on_step
            init_ok = inside
        if not init_ok:
            dispositions[pid] = {
                "bucket": "withheld", "reason": "init_contradiction",
                "expected_rw": dom["expected_rw"], "tolerance": dom["tolerance"],
                "welcome_match_slots": matches, **init_detail,
            }
            continue
        if slot in v1_slots and v1_slots[slot] != pid:
            dispositions[pid] = {
                "bucket": "withheld", "reason": "conflict_with_v1",
                "expected_rw": dom["expected_rw"],
                "welcome_match_slots": matches,
                "v1_slot_owner": v1_slots[slot],
            }
            continue
        new_pins.append({
            "census_param_id": pid,
            "census_name": dom["name"],
            "xml_position": slot,
            "is_discrete": dom["is_discrete"],
            "num_steps": dom["num_steps"],
            "census_fresh_normalized": dom["norm"],
            "expected_rw": dom["expected_rw"],
            "welcome_value": welcome_vals[slot],
            "init_value": init_vals[slot],
            "domain": {"text_min": dom["text_min"], "text_max": dom["text_max"],
                       "parsed_min": dom["rw_min"], "parsed_max": dom["rw_max"],
                       "unit_min": dom["unit_min"], "unit_max": dom["unit_max"],
                       "tolerance": dom["tolerance"]},
            "evidence": "value_text_domain_unique",
        })
        dispositions[pid] = {"bucket": "pinned_new", "xml_position": slot}

    # ---- v1-pinned params keep their entries verbatim ----
    for pid, entry in v1_by_param.items():
        dispositions[pid] = {"bucket": "pinned_v1", "xml_position": entry["xml_position"]}

    # ---- stats + withheld compaction ----
    bucket_counts: Dict[str, int] = {}
    for pid in numbered_ids:
        bucket = dispositions.get(pid, {}).get("bucket", "no_range_row")
        bucket_counts[bucket] = bucket_counts.get(bucket, 0) + 1
    withheld = [
        {"census_param_id": pid, "census_name": census_rows[pid].get("name"),
         **dispositions[pid]}
        for pid in numbered_ids
        if dispositions.get(pid, {}).get("bucket") == "withheld"]
    no_match = [
        {"census_param_id": pid, "census_name": census_rows[pid].get("name"),
         "expected_rw": dispositions[pid].get("expected_rw"),
         "reason": dispositions[pid].get("reason")}
        for pid in numbered_ids
        if dispositions.get(pid, {}).get("bucket") in ("no_match",)]
    unparseable = [
        {"census_param_id": pid, "census_name": census_rows[pid].get("name"),
         "text_min": dispositions[pid].get("text_min"),
         "text_max": dispositions[pid].get("text_max")}
        for pid in numbered_ids
        if dispositions.get(pid, {}).get("bucket") == "unparseable_domain"]
    degenerate = [
        {"census_param_id": pid, "census_name": census_rows[pid].get("name")}
        for pid in numbered_ids
        if dispositions.get(pid, {}).get("bucket") == "degenerate_domain"]
    no_range = [pid for pid in numbered_ids
                if dispositions.get(pid, {}).get("bucket") == "no_range_row"]

    pinned_total = (bucket_counts.get("pinned_v1", 0)
                    + bucket_counts.get("pinned_new", 0))
    withheld_total = bucket_counts.get("withheld", 0)

    # ---- derivation samples (spread across the new pins) ----
    samples: List[Dict[str, Any]] = []
    if new_pins:
        ordered = sorted(new_pins, key=lambda e: int(e["census_param_id"]))
        count = min(args.sample_count, len(ordered))
        indices = [round(i * (len(ordered) - 1) / max(count - 1, 1)) for i in range(count)]
        seen = set()
        for idx in indices:
            if idx in seen:
                continue
            seen.add(idx)
            entry = ordered[idx]
            dom = domain_params[entry["census_param_id"]]
            samples.append({
                "census_param_id": entry["census_param_id"],
                "census_name": entry["census_name"],
                "derivation": {
                    "domain_text": f"[{dom['text_min'].strip()} .. {dom['text_max'].strip()}]",
                    "domain_parsed": [dom["rw_min"], dom["rw_max"]],
                    "census_norm": dom["norm"],
                    "is_discrete": dom["is_discrete"],
                    "num_steps": dom["num_steps"],
                    "quantized_step": dom["step"],
                    "norm_eff": dom["norm_eff"],
                    "expected_rw_formula": ("rw_min + norm_eff * (rw_max - rw_min) = "
                                            f"{dom['rw_min']} + {dom['norm_eff']} * "
                                            f"({dom['rw_max']} - {dom['rw_min']}) = "
                                            f"{dom['expected_rw']}"),
                    "welcome_slot_value": entry["welcome_value"],
                    "welcome_xml_position": entry["xml_position"],
                    "tolerance": dom["tolerance"],
                    "abs_error": abs(entry["welcome_value"] - dom["expected_rw"]),
                    "init_cross_check": {"init_value": entry["init_value"],
                                         "within_domain": bool(
                                             entry["init_value"] is not None
                                             and dom["rw_min"] - dom["tolerance"] <= entry["init_value"]
                                             <= dom["rw_max"] + dom["tolerance"])},
                },
            })

    table = {
        "schema": SCHEMA,
        "card": "PRESET-LIB-KEYS-1 (473) continuation: value_text domain extension",
        "inputs": {
            "ranges": str(ranges_path),
            "probe": str(probe_path),
            "census": str(census_path),
            "v1": str(v1_path),
            "welcome_vector": str(welcome_path),
            "init_vector": str(init_path),
        },
        "algorithm": {
            "expected_rw": "rw_min + norm_eff * (rw_max - rw_min); norm_eff = round(norm*(N-1))/(N-1) for discrete, norm for continuous",
            "tolerance": "0.5 * 10^(-min(display decimals)) + 1e-9 (display ulp bound)",
            "pin_rule": "bidirectional uniqueness (param<->slot) + Init domain/step cross-validation + no v1 conflict",
            "honesty": "unit-transform guesses (%, /100, index offsets) are NOT chased; unmatched params land in no_match/withheld with reasons",
        },
        "stats": {
            "total_numbered": total_numbered,
            "pinned_v1": bucket_counts.get("pinned_v1", 0),
            "pinned_new": bucket_counts.get("pinned_new", 0),
            "pinned_total": pinned_total,
            "withheld_total": withheld_total,
            "withheld_reasons": {reason: sum(1 for w in withheld if w.get("reason") == reason)
                                 for reason in sorted({str(w.get("reason")) for w in withheld})},
            "no_match": len(no_match),
            "unparseable_domain": len(unparseable),
            "degenerate_domain": len(degenerate),
            "no_range_row": len(no_range),
            "coverage_pct": round(100.0 * pinned_total / total_numbered, 1),
            "reconciles": pinned_total + withheld_total + len(no_match)
                          + len(unparseable) + len(degenerate) + len(no_range) == total_numbered,
        },
        "v1_entries_preserved": v1_entries,
        "new_pinned_entries": new_pins,
        "withheld": withheld,
        "no_match": no_match,
        "unparseable_domain": unparseable,
        "degenerate_domain": degenerate,
        "derivations_sample": samples,
    }
    out_path.parent.mkdir(parents=True, exist_ok=True)
    out_path.write_text(json.dumps(table, ensure_ascii=False, indent=1),
                        encoding="utf-8")

    stats = table["stats"]
    print(f"[presetlib473-ext] numbered={stats['total_numbered']} "
          f"pinned_v1={stats['pinned_v1']} pinned_new={stats['pinned_new']} "
          f"pinned_total={stats['pinned_total']} ({stats['coverage_pct']}%) "
          f"withheld={stats['withheld_total']} "
          f"reasons={stats['withheld_reasons']} no_match={stats['no_match']} "
          f"unparseable={stats['unparseable_domain']} "
          f"degenerate={stats['degenerate_domain']} "
          f"no_range_row={stats['no_range_row']} "
          f"reconciles={stats['reconciles']}", flush=True)
    for sample in samples:
        d = sample["derivation"]
        print(f"  sample {sample['census_param_id']} {sample['census_name']!r}: "
              f"{d['domain_text']} expected={d['expected_rw_formula']} "
              f"welcome[{d['welcome_xml_position']}]={d['welcome_slot_value']} "
              f"|err|={d['abs_error']:.2e} tol={d['tolerance']:.3g} "
              f"init={d['init_cross_check']}", flush=True)
    print(f"[presetlib473-ext] v2 table written: {out_path}", flush=True)
    return EXIT_OK


if __name__ == "__main__":
    sys.exit(main())
