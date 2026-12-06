#!/usr/bin/env python3
"""473 PRESET-LIB-KEYS-1 Phase 1 step 2: Surge XT factory library inventory.

Locates and inventories the Surge XT factory patch library (read-only), the
preset source used by the 459/467 .fxp channel (vitsrcpreset / preset.load):

  C:\\ProgramData\\Surge XT\\patches_factory\\<Category>\\<Patch>.fxp

459 precedents (coord/runs/SRC-TIMBRE-V3-PRESET-1/CANDIDATES-AND-PROOF-PLAN.md):
624 .fxp / 17 categories, invalid=0; candidates combine a directory prior
(Keys/Plucks) with word matching. 384 leg-A counted the same 624. This script
uses recursive enumeration (637 total: 624 category-level + 13 under
Tutorials/Formula Modulator) and records both numbers.

Keyboard-class shortlist mechanism (both recorded per hit, 459-consistent):
  - regex  : 472 KEYBOARD_PROGRAM_RE word-boundary semantics + card 473 terms
             (keys/piano/clav/organ/rhodes/wurli/e-p/electric/harpsi/suitcase)
             applied to the patch name (filename stem);
  - dirprior: the patch lives in the factory "Keys" category folder.

The .fxp file content is NOT parsed (Surge writes a format variant; the load
path is the 459/467 vitsrcpreset channel's job in Phase 2). Only the 4-byte
"CcnK" magic is checked as header_ok (read-only open).

STRICTLY READ-ONLY: no file under the Surge data root is ever written; all
output goes to --out-dir (guarded against being inside the data root).

Outputs under --out-dir:
  surge_inventory.json    full inventory (all patches, category, header_ok)
  surge_keyboard_shortlist.json  keyboard-class hits with hit mechanism

Exit codes: 0 inventory written; 2 environment (root missing / guard tripped).
"""
from __future__ import annotations

import argparse
import json
import re
import sys
from pathlib import Path
from typing import Any, Dict, List

SCHEMA = "presetlib473.surge_inventory.v1"

KEYBOARD_PROGRAM_RE = re.compile(
    r"(^|[^a-z])(keys?|piano|clav(inet)?|organ|rhodes|wurli|e\.?p|electric"
    r"|harpsi(chord)?|suitcase)([^a-z]|$)",
    re.IGNORECASE)

KEYS_CATEGORY = "Keys"
FXP_MAGIC = b"CcnK"

EXIT_OK = 0
EXIT_ENV = 2

DEFAULT_ROOT = r"C:\ProgramData\Surge XT"


def guard_out_dir(out_dir: Path, data_root: Path) -> None:
    """AGENTS.md section 10: never write inside the vendor data root."""
    try:
        out_dir.resolve().relative_to(data_root.resolve())
    except ValueError:
        return
    raise SystemExit(f"out-dir guard tripped: {out_dir} is inside Surge data root {data_root}")


def matched_term(name: str) -> str | None:
    match = KEYBOARD_PROGRAM_RE.search(name)
    return match.group(2) if match else None


def header_ok(path: Path) -> bool:
    try:
        with open(path, "rb") as handle:
            return handle.read(4) == FXP_MAGIC
    except OSError:
        return False


def main() -> int:
    parser = argparse.ArgumentParser(
        description="473 Surge XT factory inventory (READ-ONLY)")
    parser.add_argument("--surge-root", default=DEFAULT_ROOT,
                        help="Surge XT data root (default C:\\ProgramData\\Surge XT)")
    parser.add_argument("--out-dir", required=True)
    args = parser.parse_args()

    data_root = Path(args.surge_root)
    patches_root = data_root / "patches_factory"
    if not patches_root.is_dir():
        print(f"[presetlib473] Surge factory patches root missing: {patches_root}",
              file=sys.stderr)
        return EXIT_ENV
    out_dir = Path(args.out_dir)
    guard_out_dir(out_dir, data_root)
    out_dir.mkdir(parents=True, exist_ok=True)

    # ---- inventory (recursive; read-only) ----
    patches: List[Dict[str, Any]] = []
    category_counts: Dict[str, int] = {}
    nested_count = 0
    invalid_header = 0
    for fxp in sorted(patches_root.rglob("*.fxp")):
        rel = fxp.relative_to(patches_root)
        category = rel.parts[0]
        nested = len(rel.parts) > 2
        if nested:
            nested_count += 1
        ok = header_ok(fxp)
        if not ok:
            invalid_header += 1
        name = fxp.stem
        patches.append({
            "category": category,
            "name": name,
            "relative_path": str(rel).replace("\\", "/"),
            "nested": nested,
            "header_ok": ok,
            "size_bytes": fxp.stat().st_size,
        })
        category_counts[category] = category_counts.get(category, 0) + 1

    inventory = {
        "schema": SCHEMA,
        "data_root": str(data_root),
        "patches_root": str(patches_root),
        "factory_patch_count": len(patches),
        "factory_patch_count_top_level_only": sum(
            1 for p in patches if not p["nested"]),
        "nested_fxp_count": nested_count,
        "invalid_header_count": invalid_header,
        "category_counts": category_counts,
        "thirdparty_patch_count": sum(
            1 for _ in (data_root / "patches_3rdparty").rglob("*.fxp")) if (data_root / "patches_3rdparty").is_dir() else 0,
        "patches": patches,
    }
    (out_dir / "surge_inventory.json").write_text(
        json.dumps(inventory, ensure_ascii=False, indent=1), encoding="utf-8")

    # ---- keyboard shortlist (regex + Keys dir prior; mechanism recorded) ----
    hits: List[Dict[str, Any]] = []
    for patch in patches:
        mechanisms = []
        term = matched_term(patch["name"])
        if term:
            mechanisms.append("regex")
        if patch["category"] == KEYS_CATEGORY:
            mechanisms.append("dirprior")
        if mechanisms:
            hits.append(dict(patch, hit_mechanisms=mechanisms,
                             matched_term=term))
    shortlist = {
        "schema": "presetlib473.keyboard_shortlist.v1",
        "source_tag": "surge_xt_factory",
        "regex": KEYBOARD_PROGRAM_RE.pattern,
        "regex_semantics": "472 KEYBOARD_PROGRAM_RE word boundaries + card 473 electric/harpsi/suitcase",
        "dir_prior_category": KEYS_CATEGORY,
        "total_patches": len(patches),
        "shortlist_count": len(hits),
        "presets": hits,
    }
    (out_dir / "surge_keyboard_shortlist.json").write_text(
        json.dumps(shortlist, ensure_ascii=False, indent=1), encoding="utf-8")

    regex_only = sum(1 for h in hits if h["hit_mechanisms"] == ["regex"])
    dir_only = sum(1 for h in hits if h["hit_mechanisms"] == ["dirprior"])
    both = sum(1 for h in hits if set(h["hit_mechanisms"]) == {"regex", "dirprior"})
    print(f"[presetlib473] surge: factory_patches={len(patches)} "
          f"(top-level={inventory['factory_patch_count_top_level_only']}, "
          f"nested={nested_count}, invalid_header={invalid_header}) "
          f"thirdparty={inventory['thirdparty_patch_count']} "
          f"keyboard_shortlist={len(hits)} (regex_only={regex_only}, "
          f"dirprior_only={dir_only}, both={both})", flush=True)
    print(f"[presetlib473] surge data root untouched (read-only)", flush=True)
    return EXIT_OK


if __name__ == "__main__":
    sys.exit(main())
