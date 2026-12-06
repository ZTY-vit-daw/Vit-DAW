#!/usr/bin/env python3
"""473 PRESET-LIB-KEYS-1 Phase 1 step 3: Waves XML -> VST3 parameter-face
mapping feasibility probe (offline, zero-stack, read-only).

Question (card 473 step 3): can the RealWorld parameter vector in the Waves
factory 1000.xml be applied to the plugin's VST3 parameter face (the face
captured by the 466 census via get_plugin_parameters)?

Three-state answer contract:
  1 sequence-mappable    XML position i == census param_id i (after
                         normalization) — direct sequential apply works
  2 per-param semantic   order/units differ but anchors pin down a
                         reproducible correspondence table
  3 not mappable         no reproducible correspondence evidence

Evidence inputs (all read-only):
  - init vectors      factory neutral patches (CODEX "Init"; Element2
                      "Full Reset") from presetlib473_parse_waves_presets.py
  - reference vectors the presumed fresh-instantiate states (CODEX "Welcome
                      To CODEX"; Element2 "Welcome to Element II") extracted
                      read-only from the vendor XMLs
  - 466 census param surfaces  (coord/runs/MULTIVENDOR-PRESET-CHANNEL-1/
                      waves_fullmap_20261122_r2/
                      waves_matrix_paramsurface_{codex,element}.json)
    captured on a FRESHLY INSTANTIATED plugin (no preset applied), i.e. the
    factory default state — which the reference vector should describe if the
    shell auto-loads its welcome preset.

Probes (per vendor, against BOTH vectors):
  P1 length        XML vector length vs census numbered param count.
  P2 identity      census discrete params (num_steps N>=3): expected
                   real-world value round(norm*(N-1)) at XML position ==
                   census index?  (identity-order hypothesis)
  P3 any-position  expected values found anywhere in the vector
  P4 distinctive   anchors from rare-step params (N >= 17) — unique
                   positional evidence, per-param semantic mapping seed
  P5 pair-diff     init vs reference: same layout? how many slots change?
  P6 grid check    census continuous values on small-denominator rationals
                   (units clue)

Output: mapping_probe.json + console summary under --out-dir.
Exit codes: 0 probe written; 2 environment (input missing).
"""
from __future__ import annotations

import argparse
import json
import re
import sys
import xml.etree.ElementTree as ET
from pathlib import Path
from typing import Any, Dict, List, Optional, Tuple

SCHEMA = "presetlib473.mapping_probe.v1"
EXIT_OK = 0
EXIT_ENV = 2

NUMBERED_ID_RE = re.compile(r"^\d+$")


def load_json(path: Path) -> Dict[str, Any]:
    return json.loads(path.read_text(encoding="utf-8"))


def census_rows(census_path: Path) -> List[Dict[str, Any]]:
    data = load_json(census_path)
    surface = data.get("surface", {})
    if not surface.get("ok"):
        raise ValueError(f"census surface not ok: {census_path}")
    return surface.get("rows", [])


def numbered_rows(rows: List[Dict[str, Any]]) -> List[Tuple[int, Dict[str, Any]]]:
    return [(int(str(row.get("param_id"))), row) for row in rows
            if NUMBERED_ID_RE.match(str(row.get("param_id", "")))]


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


def nearest_rational(value: float, max_den: int = 512) -> Optional[Tuple[int, int]]:
    best: Optional[Tuple[int, int]] = None
    best_err = 1e-9
    lo_n, lo_d, hi_n, hi_d = 0, 1, 1, 1
    for _ in range(4096):
        med_n, med_d = lo_n + hi_n, lo_d + hi_d
        if med_d > max_den:
            break
        frac = med_n / med_d
        err = abs(frac - value)
        if err < best_err:
            best_err, best = err, (med_n, med_d)
        if value < frac:
            hi_n, hi_d = med_n, med_d
        elif value > frac:
            lo_n, lo_d = med_n, med_d
        else:
            return (med_n, med_d)
    return best


def vector_probes(label: str, tokens: List[str],
                  numbered: List[Tuple[int, Dict[str, Any]]]) -> Dict[str, Any]:
    values = vec_floats(tokens)
    probes: Dict[str, Any] = {"vector_label": label, "vector_length": len(tokens),
                              "star_count": sum(1 for t in tokens if t == "*")}
    # ---- P2 identity-order ----
    identity_hits: List[Dict[str, Any]] = []
    misses: List[Dict[str, Any]] = []
    tested = 0
    for idx, row in numbered:
        if not row.get("is_discrete"):
            continue
        steps = row.get("num_steps") or 0
        if steps < 3:
            continue
        tested += 1
        norm = float(row.get("normalized_value", row.get("value", 0.0)))
        expected = round(norm * (steps - 1))
        at_idx = values[idx] if idx < len(values) else None
        record = {"census_idx": idx, "name": row.get("name"), "num_steps": steps,
                  "norm": round(norm, 6), "expected_rw": expected, "xml_at_idx": at_idx}
        if at_idx is not None and abs(at_idx - expected) < 1e-6:
            identity_hits.append(record)
        else:
            misses.append(record)
    probes["p2_identity"] = {"tested": tested, "identity_hits": len(identity_hits),
                             "hits_detail": identity_hits[:12],
                             "misses_sample": misses[:8]}
    # ---- P3 any-position ----
    anypos = []
    for record in misses:
        positions = [i for i, v in enumerate(values)
                     if v is not None and abs(v - record["expected_rw"]) < 1e-6]
        anypos.append(dict(record, positions=positions[:12],
                           position_count=len(positions)))
    probes["p3_any_position"] = {
        "missed_at_identity": len(anypos),
        "found_elsewhere": sum(1 for a in anypos if a["position_count"] > 0)}
    # ---- P4 distinctive anchors (num_steps >= 17) ----
    anchors = []
    for idx, row in numbered:
        steps = row.get("num_steps") or 0
        if steps < 17 or not row.get("is_discrete"):
            continue
        norm = float(row.get("normalized_value", row.get("value", 0.0)))
        expected = round(norm * (steps - 1))
        positions = [i for i, v in enumerate(values)
                     if v is not None and abs(v - expected) < 1e-6]
        anchors.append({"census_idx": idx, "name": row.get("name"),
                        "num_steps": steps, "expected_rw": expected,
                        "positions": positions[:12]})
    probes["p4_distinctive_anchors"] = anchors
    return probes


def extract_vector(xml_path: Path, preset_name: str) -> Optional[List[str]]:
    root = ET.parse(xml_path).getroot()  # read-only
    for preset in root.findall("Preset"):
        if preset.get("Name", "").strip().lower() == preset_name.strip().lower():
            params = preset.find("PresetData/Parameters[@Type='RealWorld']")
            return (params.text or "").split() if params is not None else []
    return None


def grid_check(numbered: List[Tuple[int, Dict[str, Any]]]) -> Dict[str, Any]:
    grid_stats: Dict[str, Any] = {"total": 0, "grid_hits": {},
                                  "examples": {}}
    for den in (63, 62, 127, 31, 15, 16, 17, 64):
        grid_stats["grid_hits"][str(den)] = 0
    for idx, row in numbered:
        if row.get("is_discrete"):
            continue
        norm = float(row.get("normalized_value", row.get("value", 0.0)))
        grid_stats["total"] += 1
        frac = nearest_rational(norm, max_den=200)
        if frac:
            num, den = frac
            if den in (63, 62, 127, 31, 15, 16, 17, 64):
                grid_stats["grid_hits"][str(den)] += 1
                grid_stats["examples"].setdefault(str(den), []).append(
                    {"census_idx": idx, "name": row.get("name"),
                     "norm": norm, "frac": f"{num}/{den}"})
    return grid_stats


def main() -> int:
    parser = argparse.ArgumentParser(
        description="473 Waves XML->param-face mapping feasibility probe (offline, read-only)")
    parser.add_argument("--catalog-dir", required=True)
    parser.add_argument("--census-dir", required=True)
    parser.add_argument("--out-dir", required=True)
    # init (factory neutral) and reference (presumed fresh state) preset names
    parser.add_argument("--codex-init-name", default="Init")
    parser.add_argument("--codex-ref-name", default="Welcome To CODEX")
    parser.add_argument("--element2-init-name", default="Full Reset")
    parser.add_argument("--element2-ref-name", default="Welcome to Element II")
    args = parser.parse_args()

    catalog_dir = Path(args.catalog_dir)
    census_dir = Path(args.census_dir)
    out_dir = Path(args.out_dir)
    out_dir.mkdir(parents=True, exist_ok=True)

    vendors = {
        "codex": {
            "catalog": catalog_dir / "codex_catalog.json",
            "census": census_dir / "waves_matrix_paramsurface_codex.json",
            "init_name": args.codex_init_name,
            "ref_name": args.codex_ref_name,
        },
        "element2": {
            "catalog": catalog_dir / "element2_catalog.json",
            "census": census_dir / "waves_matrix_paramsurface_element.json",
            "init_name": args.element2_init_name,
            "ref_name": args.element2_ref_name,
        },
    }
    for spec in vendors.values():
        for key in ("catalog", "census"):
            if not spec[key].is_file():
                print(f"[presetlib473] probe input missing: {spec[key]}", file=sys.stderr)
                return EXIT_ENV

    report: Dict[str, Any] = {"schema": SCHEMA, "vendors": {}}
    for tag, spec in vendors.items():
        catalog = load_json(spec["catalog"])
        rows = census_rows(spec["census"])
        numbered = numbered_rows(rows)
        named = [str(row.get("param_id")) for row in rows
                 if not NUMBERED_ID_RE.match(str(row.get("param_id", "")))]

        init_tokens = extract_vector(Path(catalog["source_path"]), spec["init_name"])
        ref_tokens = extract_vector(Path(catalog["source_path"]), spec["ref_name"])
        if init_tokens is None or ref_tokens is None:
            print(f"[presetlib473] {tag}: init/ref preset missing in vendor XML "
                  f"(init={spec['init_name']!r} found={init_tokens is not None}, "
                  f"ref={spec['ref_name']!r} found={ref_tokens is not None})",
                  file=sys.stderr)
            return EXIT_ENV
        # persist both vectors as run artifacts (idempotent)
        for label, tokens in (("init", init_tokens), ("reference", ref_tokens)):
            (out_dir / f"{tag}_{label}_vector.json").write_text(json.dumps(
                {"schema": "presetlib473.reference_vector.v1", "source_tag": tag,
                 "label": label, "preset_name": spec["init_name"] if label == "init"
                 else spec["ref_name"], "vector_length": len(tokens),
                 "vector": tokens}, ensure_ascii=False, indent=1), encoding="utf-8")

        result: Dict[str, Any] = {
            "tag": tag,
            "xml_vector_length": len(ref_tokens),
            "init_vector_length": len(init_tokens),
            "lengths_equal": len(init_tokens) == len(ref_tokens),
            "census_row_count": len(rows),
            "census_numbered_count": len(numbered),
            "census_named_params": named,
            "xml_plugin_version": catalog.get("presets", [{}])[0].get("plugin_version"),
            "probes_init_vector": vector_probes(spec["init_name"], init_tokens, numbered),
            "probes_reference_vector": vector_probes(spec["ref_name"], ref_tokens, numbered),
        }
        # ---- P5 init-vs-reference pair diff ----
        a, b = vec_floats(init_tokens), vec_floats(ref_tokens)
        n = min(len(a), len(b))
        diffs = [i for i in range(n) if a[i] is not None and b[i] is not None
                 and abs(a[i] - b[i]) > 1e-9]
        star_mismatch = [i for i in range(n) if (a[i] is None) != (b[i] is None)]
        result["p5_pair_diff"] = {
            "init_label": spec["init_name"], "reference_label": spec["ref_name"],
            "compared_positions": n, "differing_positions": len(diffs),
            "star_slot_mismatches": len(star_mismatch),
            "differing_sample": diffs[:40]}
        # ---- P6 grid check ----
        result["p6_grid_check"] = grid_check(numbered)
        report["vendors"][tag] = result

    out_path = out_dir / "mapping_probe.json"
    out_path.write_text(json.dumps(report, ensure_ascii=False, indent=1),
                        encoding="utf-8")

    for tag, result in report["vendors"].items():
        print(f"[presetlib473] {tag}: xml_len={result['xml_vector_length']} "
              f"init_len={result['init_vector_length']} "
              f"lengths_equal={result['lengths_equal']} "
              f"census_numbered={result['census_numbered_count']} "
              f"census_named={result['census_named_params']} "
              f"xml_plugin_version={result['xml_plugin_version']}", flush=True)
        for probe_key in ("probes_init_vector", "probes_reference_vector"):
            probes = result[probe_key]
            print(f"  [{probe_key} / {probes['vector_label']!r}]", flush=True)
            print(f"    P2 identity: tested={probes['p2_identity']['tested']} "
                  f"hits={probes['p2_identity']['identity_hits']}", flush=True)
            print(f"    P3 any-position: missed={probes['p3_any_position']['missed_at_identity']} "
                  f"found_elsewhere={probes['p3_any_position']['found_elsewhere']}", flush=True)
            print(f"    P4 distinctive anchors ({len(probes['p4_distinctive_anchors'])}):", flush=True)
            for anchor in probes["p4_distinctive_anchors"]:
                print(f"      census[{anchor['census_idx']}] {anchor['name']!r} "
                      f"steps={anchor['num_steps']} expected={anchor['expected_rw']} "
                      f"-> positions {anchor['positions']}", flush=True)
        p5 = result["p5_pair_diff"]
        print(f"  P5 pair-diff: differing={p5['differing_positions']}/{p5['compared_positions']} "
              f"star_mismatches={p5['star_slot_mismatches']}", flush=True)
        p6 = result["p6_grid_check"]
        print(f"  P6 grid: total={p6['total']} hits={p6['grid_hits']}", flush=True)
    print(f"[presetlib473] mapping probe written: {out_path}", flush=True)
    return EXIT_OK


if __name__ == "__main__":
    sys.exit(main())
