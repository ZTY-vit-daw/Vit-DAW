#!/usr/bin/env python3
"""473 PRESET-LIB-KEYS-1 Phase 1 step 1: Waves vendor preset catalog parser.

Parses the two factory preset libraries discovered by the 472 on-disk census
(coord/runs/STACKLEG-PRESET-TEMPO-1/RESULT.md, section 盘上预设普查):

  - Waves CODEX   : C:\\Program Files (x86)\\Waves\\Plug-Ins V17\\CODEX.bundle\\
                    Contents\\Resources\\Presets\\1000.xml
  - Waves Element2: C:\\Program Files (x86)\\Waves\\Plug-Ins V17\\Element2.bundle\\
                    Contents\\Resources\\Presets\\1000.xml

Both files are PresetXMLTree v2: <Preset Name=.. GenericType=..> with
<PresetHeader> (PluginName/PluginVersion) and <PresetData Setup="CURRENT">
containing <Parameters Type="RealWorld"> — a whitespace-separated vector of
real-world parameter values where "*" marks "leave unchanged" slots.

STRICTLY READ-ONLY on vendor files: this script opens the bundle XMLs for
reading and writes ONLY to --out-dir (guarded: the out-dir must not be inside
any vendor bundle path — AGENTS.md section 10 authoritative-input protection).

Outputs (idempotent, written under --out-dir):
  codex_catalog.json / element2_catalog.json
      {schema, source_path, source_sha256, preset_count,
       vector_length_distribution, presets:[{index, name, generic_type,
       plugin_version, vector_length, star_count, first_params_sample}]}
  codex_keyboard_shortlist.json / element2_keyboard_shortlist.json
      {schema, regex, total_presets, shortlist_count, presets:[...with
       matched_term...], near_miss_diagnostics}
  codex_init_vector.json / element2_init_vector.json
      full RealWorld token vector of the reference/default preset (CODEX
      "Init"; Element2 "Welcome to Element II" — its factory reference), the
      positional anchor input for the mapping feasibility probe.

Keyboard-class shortlist regex follows the 472 device KEYBOARD_PROGRAM_RE
word-boundary semantics (scripts/stackleg_preset_tempo_smoke.py) extended
with the card 473 terms electric / harpsi(chord) / suitcase:

  (^|[^a-z])(keys?|piano|clav(inet)?|organ|rhodes|wurli|e\\.?p|electric|
   harpsi(chord)?|suitcase)([^a-z]|$)     (IGNORECASE, applied to preset Name)

Exit codes: 0 catalog written; 2 environment (vendor file missing / out-dir
guard tripped / XML parse failure).
"""
from __future__ import annotations

import argparse
import hashlib
import json
import re
import sys
import xml.etree.ElementTree as ET
from pathlib import Path
from typing import Any, Dict, List, Optional

SCHEMA = "presetlib473.waves_catalog.v1"

# 472 KEYBOARD_PROGRAM_RE word-boundary semantics + card 473 added terms.
KEYBOARD_PROGRAM_RE = re.compile(
    r"(^|[^a-z])(keys?|piano|clav(inet)?|organ|rhodes|wurli|e\.?p|electric"
    r"|harpsi(chord)?|suitcase)([^a-z]|$)",
    re.IGNORECASE)

FIRST_SAMPLE_TOKENS = 8

# Vendor bundle prefixes the out-dir must NOT live inside (section 10 guard).
VENDOR_PREFIXES = (
    r"C:\Program Files (x86)\Waves",
    r"C:\Program Files\Waves",
)

DEFAULT_CODEX_XML = (r"C:\Program Files (x86)\Waves\Plug-Ins V17"
                     r"\CODEX.bundle\Contents\Resources\Presets\1000.xml")
DEFAULT_ELEMENT2_XML = (r"C:\Program Files (x86)\Waves\Plug-Ins V17"
                        r"\Element2.bundle\Contents\Resources\Presets\1000.xml")

EXIT_OK = 0
EXIT_ENV = 2


def sha256_file(path: Path) -> str:
    digest = hashlib.sha256()
    with open(path, "rb") as handle:
        for chunk in iter(lambda: handle.read(1 << 20), b""):
            digest.update(chunk)
    return digest.hexdigest()


def guard_out_dir(out_dir: Path) -> None:
    """AGENTS.md section 10: never write inside a vendor bundle."""
    resolved = str(out_dir.resolve()).lower()
    for prefix in VENDOR_PREFIXES:
        if resolved.startswith(prefix.lower()):
            raise SystemExit(f"out-dir guard tripped: {out_dir} is inside vendor prefix {prefix}")


def matched_term(name: str) -> Optional[str]:
    match = KEYBOARD_PROGRAM_RE.search(name)
    if not match:
        return None
    # group(2) is the stem alternation (group 1 = leading boundary,
    # group 3 = trailing boundary).
    return match.group(2)


def keyboard_diagnostics(names: List[str]) -> Dict[str, Any]:
    """Honest near-miss scan (diagnostics only; the contract shortlist stays
    the regex above): substrings that suggest keyboard families the strict
    word-boundary regex did NOT catch (e.g. plural stems, 'pianos')."""
    loose_stems = ("piano", "organ", "rhodes", "wurli", "clav", "harpsi",
                   "suitcase", "electric", "key")
    near_miss: List[str] = []
    for name in names:
        if KEYBOARD_PROGRAM_RE.search(name):
            continue
        lowered = name.lower()
        if any(stem in lowered for stem in loose_stems):
            near_miss.append(name)
    return {"count": len(near_miss), "samples": near_miss[:25]}


def parse_catalog(tag: str, xml_path: Path, init_preset_name: str) -> Dict[str, Any]:
    tree = ET.parse(xml_path)  # read-only
    root = tree.getroot()
    if root.tag != "PresetXMLTree":
        raise ValueError(f"{tag}: unexpected root element {root.tag!r}")
    presets: List[Dict[str, Any]] = []
    names: List[str] = []
    init_vector: Optional[List[str]] = None
    vector_distribution: Dict[str, int] = {}
    for index, preset in enumerate(root.findall("Preset")):
        name = str(preset.get("Name", ""))
        generic_type = str(preset.get("GenericType", ""))
        params = preset.find("PresetData/Parameters[@Type='RealWorld']")
        tokens = (params.text or "").split() if params is not None else []
        vector_distribution[str(len(tokens))] = vector_distribution.get(str(len(tokens)), 0) + 1
        preset_version = str(preset.findtext("PresetHeader/PluginVersion", default=""))
        entry = {
            "index": index,
            "name": name,
            "generic_type": generic_type,
            "plugin_version": preset_version,
            "vector_length": len(tokens),
            "star_count": sum(1 for token in tokens if token == "*"),
            "first_params_sample": tokens[:FIRST_SAMPLE_TOKENS],
        }
        presets.append(entry)
        names.append(name)
        if name.strip().lower() == init_preset_name.strip().lower() and init_vector is None:
            init_vector = tokens
    return {
        "catalog": {
            "schema": SCHEMA,
            "source_tag": tag,
            "source_path": str(xml_path),
            "source_sha256": sha256_file(xml_path),
            "xml_tree_version": str(root.get("version", "")),
            "preset_count": len(presets),
            "vector_length_distribution": vector_distribution,
            "presets": presets,
        },
        "names": names,
        "init_vector": init_vector,
    }


def main() -> int:
    parser = argparse.ArgumentParser(
        description="473 Waves preset catalog parser (vendor files READ-ONLY)")
    parser.add_argument("--codex-xml", default=DEFAULT_CODEX_XML)
    parser.add_argument("--element2-xml", default=DEFAULT_ELEMENT2_XML)
    parser.add_argument("--out-dir", required=True,
                        help="artifact output dir (must be outside vendor bundles)")
    parser.add_argument("--codex-init-name", default="Init")
    parser.add_argument("--element2-init-name", default="Welcome to Element II")
    args = parser.parse_args()

    out_dir = Path(args.out_dir)
    guard_out_dir(out_dir)
    out_dir.mkdir(parents=True, exist_ok=True)

    sources = [("codex", Path(args.codex_xml), args.codex_init_name),
               ("element2", Path(args.element2_xml), args.element2_init_name)]
    for tag, xml_path, _ in sources:
        if not xml_path.is_file():
            print(f"[presetlib473] vendor XML missing for {tag}: {xml_path}", file=sys.stderr)
            return EXIT_ENV

    for tag, xml_path, init_name in sources:
        parsed = parse_catalog(tag, xml_path, init_name)
        catalog = parsed["catalog"]
        names = parsed["names"]
        init_vector = parsed["init_vector"]
        catalog_path = out_dir / f"{tag}_catalog.json"
        catalog_path.write_text(json.dumps(catalog, ensure_ascii=False, indent=1),
                                encoding="utf-8")

        hits = [dict(entry, matched_term=matched_term(entry["name"]))
                for entry in catalog["presets"] if matched_term(entry["name"])]
        shortlist = {
            "schema": "presetlib473.keyboard_shortlist.v1",
            "source_tag": tag,
            "regex": KEYBOARD_PROGRAM_RE.pattern,
            "regex_semantics": "472 KEYBOARD_PROGRAM_RE word boundaries + card 473 electric/harpsi/suitcase",
            "total_presets": catalog["preset_count"],
            "shortlist_count": len(hits),
            "presets": hits,
            "near_miss_diagnostics": keyboard_diagnostics(names),
        }
        shortlist_path = out_dir / f"{tag}_keyboard_shortlist.json"
        shortlist_path.write_text(json.dumps(shortlist, ensure_ascii=False, indent=1),
                                  encoding="utf-8")

        init_entry: Dict[str, Any] = {
            "schema": "presetlib473.init_vector.v1",
            "source_tag": tag,
            "requested_name": init_name,
            "found": init_vector is not None,
            "vector_length": len(init_vector) if init_vector is not None else 0,
        }
        if init_vector is not None:
            init_entry["vector"] = init_vector
            init_entry["star_count"] = sum(1 for token in init_vector if token == "*")
        init_path = out_dir / f"{tag}_init_vector.json"
        init_path.write_text(json.dumps(init_entry, ensure_ascii=False, indent=1),
                             encoding="utf-8")

        terms: Dict[str, int] = {}
        for hit in hits:
            term = str(hit["matched_term"]).lower()
            terms[term] = terms.get(term, 0) + 1
        print(f"[presetlib473] {tag}: presets={catalog['preset_count']} "
              f"vector_lengths={catalog['vector_length_distribution']} "
              f"keyboard_shortlist={len(hits)} terms={terms} "
              f"init_found={init_entry['found']} "
              f"(catalog={catalog_path.name}, shortlist={shortlist_path.name})",
              flush=True)

    print("[presetlib473] vendor files untouched (read-only)", flush=True)
    return EXIT_OK


if __name__ == "__main__":
    sys.exit(main())
