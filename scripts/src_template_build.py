#!/usr/bin/env python3
"""Course template builder (SRC-PRESET-AGENT-1 card 384 leg D, 2026-11-16;
extended by LESSON-DRUM44-1 card 507, 2026-11-25).

Deterministic generator for the fixed-healthy-source course templates.
Evolves the SRC-TEMPLATE-1 (373) builder:

  1. Clip length unit fix (382 handed-over item, verdict
     template_xml_unit_mismatch): tracktion clear-XML MIDICLIP start/length
     are TimePosition SECONDS read verbatim by the loader. The 373 builder
     wrote beat counts (8.0/16.0). This builder converts design beats to
     seconds at the template tempo (80 bpm: 8 beats -> 6.0 s, 16 -> 12.0 s).

  2. Timbre swap off the saw stand-in (373 M2 user verdict): the only
     audible instrument source on this machine is Surge XT (309: Waves shell
     family renders digital silence, RT-SILENT; no GM kit). Melody and theme
     voices get a patch-internal "soft keys" craft (single osc, low-pass
     filtered, sustained), the groove voice a percussion craft (one-shot
     envelope + noise). Both states are captured on the real stack (leg D
     occupation: instantiate -> set_plugin_param patch-internal params ->
     readback -> save -> VIT_DUMP_CLEAR_XML sidecar) and pinned as state
     files next to the template; GM semantics stay notation declarations.

State files (state attr string verbatim, sha256 recorded in the manifest):
  states/melody_soft_keys_v1.state.txt   (melody + theme voices)
  states/groove_percussion_v1.state.txt  (rhythm voice)

Surge base plugin attributes (identifier/uid/filename/layout) still come
from the 309 E4 evidence fixture; its init state remains the fallback
provenance anchor.

507 LESSON-DRUM44-1 extension: the builder is parameterized per template.
  - melody-drum-v1   (default) unchanged 2/4 four-bar course template;
    output is byte-identical to the 384 leg D product (canonical sha256
    pinned in its manifest).
  - melody-drum44-v1 4/4 sibling for S13-S16 practice (design criteria
    4/4; 503 recon D-2): same five-track layout, same Surge fixture and
    the same two craft state files (copied verbatim into the new template
    dir), TIMESIG pinned 4/4, rhythm track carries TWO four-bar grooves
    (groove-4-4-basic steady backbeat, groove-4-4-fill bar-4 fill), each
    16 beats = 12.0 s at 80 bpm, laid out back to back.

Determinism: no timestamps, no random ids (note ids = md5 of stable keys),
fixed item ids. Same inputs -> byte-identical output (sha256 printed).

Usage: python scripts/src_template_build.py [--repo-root D:/Vit_DAW]
                                            [--template melody-drum-v1]
"""

from __future__ import annotations

import argparse
import hashlib
import re
import sys
from pathlib import Path

SURGE_FIXTURE_REL = (
    "coord/runs/WAVESHELL-OFFRENDER-FIX-1/stackleg_20261109_1906/"
    "e4_surge_xt/waveshell_stackleg_fixture_render_direct_surge_xt.vit"
)

TEMPLATE_DIR_V1 = (
    "coord/lesson-designs/music-creation-unit2/templates/melody-drum-v1/"
)
TEMPLATE_DIR_44 = (
    "coord/lesson-designs/music-creation-unit2/templates/melody-drum44-v1/"
)

KEY_SIGNATURE = "C"
TEMPO_BPM = 80.0
TEMPO_BPM_XML = "80.0"

PLACEHOLDER_PITCH = 60  # C4 — 占位音高 per REVISIONS-2026-11-12 ruling
GROOVE_KICK, GROOVE_SNARE, GROOVE_HAT, GROOVE_OPEN_HAT = 36, 38, 42, 46

# Track layout: (design track id, name, voice kind, clips).
# voice kind: None (no instrument), "melody" (soft-keys craft), "groove"
# (percussion craft). Theme shares the melody craft (plugin_ref semantics).
# clips: list of (clip alias, start BEATS, clip item id); empty for
# non-instrument reference/result tracks.
TRACKS_V1 = [
    ("reference-track", "参考与示范", None, []),
    ("melody-track", "我的旋律", "melody", [("rhythm-lab", 0.0, 1111)]),
    ("rhythm-track", "辅助律动（鼓）", "groove", [("groove-2-4-basic", 0.0, 1121)]),
    ("theme-track", "我的八小节主题", "melody", [("eight-bar-theme", 0.0, 1131)]),
    ("result-track", "我的成曲版本", None, []),
]

TRACKS_44 = [
    ("reference-track", "参考与示范", None, []),
    ("melody-track", "我的旋律", "melody", [("rhythm-lab-4-4", 0.0, 1111)]),
    (
        "rhythm-track",
        "辅助律动（鼓）",
        "groove",
        [("groove-4-4-basic", 0.0, 1121), ("groove-4-4-fill", 16.0, 1125)],
    ),
    ("theme-track", "我的八小节主题", "melody", [("eight-bar-theme-4-4", 0.0, 1131)]),
    ("result-track", "我的成曲版本", None, []),
]

# Item id bases (unique across each edit; kernel service ids 1001-1006
# preserved). Both templates share the same five-track shape, so the same
# base table applies per template file.
TRACK_BASE = {
    "reference-track": 1100,
    "melody-track": 1110,
    "rhythm-track": 1120,
    "theme-track": 1130,
    "result-track": 1140,
}


def melody_placeholder_notes(clip_alias: str, beats: int) -> list[dict]:
    """Quarter notes at placeholder pitch, one per beat."""
    return [
        {"p": PLACEHOLDER_PITCH, "b": float(i), "l": 1.0, "v": 90}
        for i in range(beats)
    ]


theme_placeholder_notes = melody_placeholder_notes


def groove_2_4_notes(clip_alias: str, beats: int) -> list[dict]:
    """One 2/4 x 4-bar auxiliary groove, GM percussion notation.

    Leg D rewrite: backbeat opens with a closed hat, each bar closes with an
    open-hat (46) accent, bar 4 keeps the two-snare fill. GM keys pin the
    *notation* semantics; the timbre is the percussion-crafted Surge patch
    (chromatic approximation — declared in template_manifest.json, timbre
    judgement = M2 human node).
    """
    notes: list[dict] = []
    for bar in range(4):
        base = bar * 2.0
        notes.append({"p": GROOVE_KICK, "b": base + 0.0, "l": 0.5, "v": 105})
        notes.append({"p": GROOVE_HAT, "b": base + 0.5, "l": 0.25, "v": 60})
        notes.append({"p": GROOVE_KICK, "b": base + 1.0, "l": 0.5, "v": 95})
        if bar < 3:
            notes.append({"p": GROOVE_SNARE, "b": base + 1.5, "l": 0.5, "v": 90})
            notes.append({"p": GROOVE_OPEN_HAT, "b": base + 1.75, "l": 0.25, "v": 55})
        else:
            # bar 4 fill
            notes.append({"p": GROOVE_SNARE, "b": base + 1.25, "l": 0.25, "v": 80})
            notes.append({"p": GROOVE_SNARE, "b": base + 1.5, "l": 0.25, "v": 85})
            notes.append({"p": GROOVE_OPEN_HAT, "b": base + 1.75, "l": 0.25, "v": 70})
    return notes


def _groove_4_4_bar(base: float) -> list[dict]:
    """One steady 4/4 bar: kick on 1/3, snare on 2/4, hats on eighth notes
    with an open-hat accent on the last half-beat. GM percussion notation."""
    return [
        {"p": GROOVE_KICK, "b": base + 0.0, "l": 0.5, "v": 105},
        {"p": GROOVE_HAT, "b": base + 0.5, "l": 0.25, "v": 60},
        {"p": GROOVE_SNARE, "b": base + 1.0, "l": 0.5, "v": 90},
        {"p": GROOVE_HAT, "b": base + 1.5, "l": 0.25, "v": 60},
        {"p": GROOVE_KICK, "b": base + 2.0, "l": 0.5, "v": 95},
        {"p": GROOVE_HAT, "b": base + 2.5, "l": 0.25, "v": 60},
        {"p": GROOVE_SNARE, "b": base + 3.0, "l": 0.5, "v": 90},
        {"p": GROOVE_OPEN_HAT, "b": base + 3.5, "l": 0.25, "v": 55},
    ]


def groove_4_4_basic_notes(clip_alias: str, beats: int) -> list[dict]:
    """4/4 x 4-bar steady backbeat groove (S13-S16 practice base).

    Same bar shape all four bars (32 notes); GM keys 36/38/42/46 channel 10,
    same velocity conventions as the 2/4 groove (same lineage, demo-state).
    """
    notes: list[dict] = []
    for bar in range(beats // 4):
        notes.extend(_groove_4_4_bar(bar * 4.0))
    return notes


def groove_4_4_fill_notes(clip_alias: str, beats: int) -> list[dict]:
    """4/4 x 4-bar groove with a bar-4 fill variation (34 notes).

    Bars 1-3 identical to groove-4-4-basic; bar 4 swaps the backbeat snare
    for a three-hit rising snare fill (beats 3.0/3.25/3.5) and closes with
    an open-hat accent on 3.75.
    """
    notes: list[dict] = []
    bars = beats // 4
    for bar in range(bars - 1):
        notes.extend(_groove_4_4_bar(bar * 4.0))
    base = (bars - 1) * 4.0
    notes.append({"p": GROOVE_KICK, "b": base + 0.0, "l": 0.5, "v": 105})
    notes.append({"p": GROOVE_HAT, "b": base + 0.5, "l": 0.25, "v": 60})
    notes.append({"p": GROOVE_SNARE, "b": base + 1.0, "l": 0.5, "v": 90})
    notes.append({"p": GROOVE_HAT, "b": base + 1.5, "l": 0.25, "v": 60})
    notes.append({"p": GROOVE_KICK, "b": base + 2.0, "l": 0.5, "v": 95})
    notes.append({"p": GROOVE_HAT, "b": base + 2.5, "l": 0.25, "v": 60})
    notes.append({"p": GROOVE_SNARE, "b": base + 3.0, "l": 0.25, "v": 80})
    notes.append({"p": GROOVE_SNARE, "b": base + 3.25, "l": 0.25, "v": 85})
    notes.append({"p": GROOVE_SNARE, "b": base + 3.5, "l": 0.25, "v": 90})
    notes.append({"p": GROOVE_OPEN_HAT, "b": base + 3.75, "l": 0.25, "v": 70})
    return notes


# Per-template spec. clip alias -> (length in BEATS, note fn, sequence
# channelNumber, note channel).
TEMPLATES = {
    "melody-drum-v1": {
        "template_rel": TEMPLATE_DIR_V1 + "template.v1.xml",
        "state_melody_rel": TEMPLATE_DIR_V1 + "states/melody_soft_keys_v1.state.txt",
        "state_groove_rel": TEMPLATE_DIR_V1 + "states/groove_percussion_v1.state.txt",
        "uuid": "vitproj_srctemplate1melodydrumv1a0000000001",
        "numerator": 2,
        "denominator": 4,
        "note_id_prefix": "src-template-v1/",
        "tracks": TRACKS_V1,
        "clip_specs": {
            "rhythm-lab": (8.0, melody_placeholder_notes, 1, 0),
            "groove-2-4-basic": (8.0, groove_2_4_notes, 10, 9),
            "eight-bar-theme": (16.0, theme_placeholder_notes, 1, 0),
        },
    },
    "melody-drum44-v1": {
        "template_rel": TEMPLATE_DIR_44 + "template.v1.xml",
        "state_melody_rel": TEMPLATE_DIR_44 + "states/melody_soft_keys_v1.state.txt",
        "state_groove_rel": TEMPLATE_DIR_44 + "states/groove_percussion_v1.state.txt",
        "uuid": "vitproj_srctemplate1melodydrum44v1a0000000001",
        "numerator": 4,
        "denominator": 4,
        "note_id_prefix": "src-template44-v1/",
        "tracks": TRACKS_44,
        "clip_specs": {
            "rhythm-lab-4-4": (16.0, melody_placeholder_notes, 1, 0),
            "groove-4-4-basic": (16.0, groove_4_4_basic_notes, 10, 9),
            "groove-4-4-fill": (16.0, groove_4_4_fill_notes, 10, 9),
            "eight-bar-theme-4-4": (32.0, theme_placeholder_notes, 1, 0),
        },
    },
}


def beats_to_seconds_string(beats: float) -> str:
    seconds = beats * 60.0 / TEMPO_BPM
    text = "{:.2f}".format(seconds).rstrip("0")
    return text + "0" if text.endswith(".") else text


def stable_note_id(prefix: str, clip_alias: str, index: int) -> str:
    digest = hashlib.md5(
        (prefix + clip_alias + "/" + str(index)).encode("utf-8")
    ).hexdigest()
    return "note_" + digest


def extract_surge_base(fixture_path: Path) -> dict:
    """Base Surge XT plugin attributes + proven init state from the 309 E4
    fixture (kept as fallback/provenance even when voice states override)."""
    text = fixture_path.read_text(encoding="utf-8")
    match = re.search(
        r'<PLUGIN type="vst" ([^>]*name="Surge XT"[^>]*?)>\s*<MODIFIERASSIGNMENTS/>',
        text,
        re.S,
    )
    if not match:
        raise SystemExit("surge plugin element not found in fixture: " + str(fixture_path))
    attrs = match.group(1)
    def attr(name: str) -> str:
        m = re.search(name + r'="([^"]*)"', attrs)
        if not m:
            raise SystemExit("surge plugin attribute missing: " + name)
        return m.group(1)
    state = attr("state")
    return {
        "uniqueId": attr("uniqueId"),
        "uid": attr("uid"),
        "filename": attr("filename"),
        "name": attr("name"),
        "manufacturer": attr("manufacturer"),
        "state": state,
        "layout": attr("base64:layout"),
        "state_sha256": hashlib.sha256(state.encode("ascii")).hexdigest(),
    }


def load_state_file(path: Path) -> dict:
    """One pinned voice state: the tracktion state attr string verbatim."""
    if not path.exists():
        raise SystemExit("state file missing (capture it on the stack first): " + str(path))
    state = path.read_text(encoding="ascii").strip()
    if not re.match(r"^\d+\.[A-Za-z0-9+.]+$", state):
        raise SystemExit("state file does not look like a tracktion state blob: " + str(path))
    return {
        "state": state,
        "state_sha256": hashlib.sha256(state.encode("ascii")).hexdigest(),
        "source": str(path),
    }


def note_xml(note: dict, prefix: str, clip_alias: str, index: int, channel: int) -> str:
    return (
        '        <NOTE p="{p}" b="{b}" l="{l}" v="{v}" c="{c}" '
        'vit_note_id="{nid}"/>'.format(
            p=note["p"],
            b=note["b"],
            l=note["l"],
            v=note["v"],
            c=channel,
            nid=stable_note_id(prefix, clip_alias, index),
        )
    )


def clip_xml(spec: dict, alias: str, start_beats: float, clip_id: int) -> str:
    beats, note_fn, channel_number, note_channel = spec["clip_specs"][alias]
    notes = note_fn(alias, int(beats))
    body = "\n".join(
        note_xml(note, spec["note_id_prefix"], alias, i, note_channel)
        for i, note in enumerate(notes)
    )
    return (
        '    <MIDICLIP name="{alias}" start="{start}" length="{len}" offset="0.0" id="{cid}"\n'
        '              sync="0" currentTake="0" speed="1.0" colour="ff55ff00">\n'
        "      <AUTOMATIONCURVES/>\n"
        "      <QUANTISATION/>\n"
        "      <GROOVE/>\n"
        '      <SEQUENCE ver="1" channelNumber="{ch}">\n'
        "{body}\n"
        "      </SEQUENCE>\n"
        "    </MIDICLIP>\n"
    ).format(alias=alias, start=beats_to_seconds_string(start_beats),
             len=beats_to_seconds_string(beats), cid=clip_id,
             ch=channel_number, body=body)


def surge_plugin_xml(base: dict, state: str, plugin_id: int) -> str:
    return (
        '    <PLUGIN type="vst" uniqueId="{uid_hex}" uid="{inst_uid}" filename="{fname}"\n'
        '            name="{name}" manufacturer="{manu}" id="{pid}" enabled="1"\n'
        '            remapOnTempoChange="1" vit_template_role="instrument" state="{state}"\n'
        '            base64:layout="{layout}">\n'
        "      <MODIFIERASSIGNMENTS/>\n"
        "    </PLUGIN>\n"
    ).format(
        uid_hex=base["uniqueId"],
        inst_uid=base["uid"],
        fname=base["filename"],
        name=base["name"],
        manu=base["manufacturer"],
        pid=plugin_id,
        state=state,
        layout=base["layout"],
    )


def track_xml(spec: dict, design_id: str, name: str, voice_kind, clips,
              base: dict, melody_state: dict, groove_state: dict) -> str:
    vbase = TRACK_BASE[design_id]
    parts = ['  <TRACK name="{n}" id="{tid}">'.format(n=name, tid=vbase)]
    parts.append("    <MODIFIERS/>")
    parts.append("    <CLIPSLOTS/>")
    for alias, start_beats, clip_id in clips:
        parts.append(clip_xml(spec, alias, start_beats, clip_id).rstrip("\n"))
    if voice_kind == "melody":
        parts.append(surge_plugin_xml(base, melody_state["state"], vbase + 2).rstrip("\n"))
    elif voice_kind == "groove":
        parts.append(surge_plugin_xml(base, groove_state["state"], vbase + 2).rstrip("\n"))
    parts.append(
        '    <PLUGIN type="volume" id="{vid}" enabled="1" remapOnTempoChange="1">\n'
        "      <MODIFIERASSIGNMENTS/>\n"
        "    </PLUGIN>".format(vid=vbase + 3)
    )
    parts.append('    <PLUGIN type="level" id="{lid}" enabled="1"/>'.format(lid=vbase + 4))
    parts.append("    <OUTPUTDEVICES>")
    parts.append('      <DEVICE name="(default audio output)"/>')
    parts.append("    </OUTPUTDEVICES>")
    parts.append("  </TRACK>")
    return "\n".join(parts) + "\n"


def build_template(spec: dict, base: dict, melody_state: dict, groove_state: dict) -> str:
    tracks = "".join(
        track_xml(spec, design_id, name, voice_kind, clips, base, melody_state, groove_state)
        for design_id, name, voice_kind, clips in spec["tracks"]
    )
    return (
        '<?xml version="1.0" encoding="UTF-8"?>\n'
        "\n"
        '<EDIT appVersion="Unknown" projectID="0/1c5f8d0" creationTime="0" modifiedBy="timoz"\n'
        '      vit_project_uuid="{uuid}"\n'
        '      vit_music_key_signature="{key}"\n'
        '      lastSignificantChange="1a1c00b0264">\n'
        '  <TRANSPORT endToEnd="1" position="0.0"/>\n'
        "  <TEMPOSEQUENCE>\n"
        '    <TEMPO startBeat="0.0" bpm="{bpm}" curve="1.0"/>\n'
        '    <TIMESIG numerator="{num}" denominator="{den}" startBeat="0.0"/>\n'
        "  </TEMPOSEQUENCE>\n"
        "  <VIDEO/>\n"
        '  <CLICKTRACK level="0.6000000238418579"/>\n'
        "  <MASTERVOLUME>\n"
        '    <PLUGIN type="volume" id="1001" enabled="1" volume="0.6376281516">\n'
        "      <MODIFIERASSIGNMENTS/>\n"
        "    </PLUGIN>\n"
        "  </MASTERVOLUME>\n"
        "  <RACKS/>\n"
        "  <MASTERPLUGINS/>\n"
        "  <INPUTDEVICES>\n"
        '    <INPUTDEVICE deviceID="all_midi_in" name="All MIDI Ins"/>\n'
        "  </INPUTDEVICES>\n"
        "  <TRACKCOMPS/>\n"
        "  <SCENES/>\n"
        "  <PITCHSEQUENCE>\n"
        '    <PITCH startBeat="0.0" pitch="60"/>\n'
        "  </PITCHSEQUENCE>\n"
        '  <VIT_AUDIO_SETTINGS migration_state="defaulted_new_project" defaulted_origin="new_project"\n'
        '                      schema_version="vit_project_audio_settings.v1" sample_rate_hz="48000"\n'
        '                      record_file_type="WAV/BWF" record_bit_depth="24" pcm_format="int24"\n'
        '                      internal_processing_format="unknown" import_sample_rate_policy="ask"\n'
        '                      import_bit_depth_policy="keep_original" media_copy_policy="reference_original"\n'
        '                      channel_import_policy="preserve_interleaved" render_default_sample_rate_hz="48000"\n'
        '                      render_default_bit_depth="24" render_default_file_type="WAV"\n'
        '                      dither_policy="unknown"/>\n'
        '  <ARRANGERTRACK name="Arranger" id="1002"/>\n'
        '  <CHORDTRACK name="Chord" id="1003"/>\n'
        '  <MARKERTRACK id="1004" name="Marker"/>\n'
        '  <TEMPOTRACK name="Global" id="1005">\n'
        "    <MODIFIERS/>\n"
        "  </TEMPOTRACK>\n"
        '  <MASTERTRACK name="Master" id="1006">\n'
        "    <MODIFIERS/>\n"
        "  </MASTERTRACK>\n"
        "{tracks}"
        "</EDIT>\n"
    ).format(
        uuid=spec["uuid"],
        key=KEY_SIGNATURE,
        bpm=TEMPO_BPM_XML,
        num=spec["numerator"],
        den=spec["denominator"],
        tracks=tracks,
    )


def main() -> int:
    parser = argparse.ArgumentParser(description="course template builder (384 leg D + 507)")
    parser.add_argument("--repo-root", default=None)
    parser.add_argument("--template", default="melody-drum-v1",
                        choices=sorted(TEMPLATES),
                        help="which course template to build (default: melody-drum-v1)")
    parser.add_argument("--stdout", action="store_true")
    args = parser.parse_args()

    repo = Path(args.repo_root).resolve() if args.repo_root else Path(__file__).resolve().parents[1]
    spec = TEMPLATES[args.template]
    base = extract_surge_base(repo / SURGE_FIXTURE_REL)
    melody_state = load_state_file(repo / spec["state_melody_rel"])
    groove_state = load_state_file(repo / spec["state_groove_rel"])
    template = build_template(spec, base, melody_state, groove_state)

    if args.stdout:
        sys.stdout.write(template)
        return 0

    target = repo / spec["template_rel"]
    target.parent.mkdir(parents=True, exist_ok=True)
    target.write_text(template, encoding="utf-8", newline="\n")
    print("template:", args.template)
    print("written:", target)
    print("bytes:", target.stat().st_size)
    # Canonical-form hash (LF): stable across git autocrlf checkout modes.
    canonical = target.read_bytes().replace(b"\r\n", b"\n")
    print("sha256(canonical LF):", hashlib.sha256(canonical).hexdigest())
    for alias, start_beats, _clip_id in [c for t in spec["tracks"] for c in t[3]]:
        beats, _fn, channel_number, _note_channel = spec["clip_specs"][alias]
        notes = _fn(alias, int(beats))
        print(
            "clip {0}: start_beats={1} length_seconds={2} notes={3} channel={4}".format(
                alias, start_beats, beats_to_seconds_string(beats), len(notes), channel_number
            )
        )
    print("melody state sha256:", melody_state["state_sha256"])
    print("groove state sha256:", groove_state["state_sha256"])
    print("surge init state sha256 (provenance anchor):", base["state_sha256"])
    print("surge identifier: VST3-Surge XT-{0}-{1}".format(base["uniqueId"], base["uid"]))
    return 0


if __name__ == "__main__":
    sys.exit(main())
