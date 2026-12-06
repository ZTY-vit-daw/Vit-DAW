#!/usr/bin/env python3
"""607 S3b 材料试听真栈探针（A1）：材料试听 = DAW 工程轨 + 乐器 + FX 链 + transport。

由 lead 在真实运行栈（VitApp 内核 + Go agent）上执行；执行侧不启栈。探针只走 agent HTTP
面 + 读日志/写 run 工件，不改产品代码、不启停进程：

  A1-audio（material_audio）：侧车 assets[].audio_clip（包内相对路径+sha 已在加载期对账）
      → add_track→rename_track→import_media_to_track（无乐器）→fx_chain→loop/seek/play
      →（可选）switch_fx 停播换 FX 再播 → stop
  A1-midi （material_midi）：侧车 midi_reference → add_track→rename_track→import_midi_to_track
      → instrument（Surge+soft-keys 10 参读回）→fx_chain→transport → stop
  两条腿共用：RTLEVEL 非静音（内核日志 VIT309_RTLEVEL；缺失=失败，不当通过）；
  agent 日志脚本启动后追加段零 start_render、零 audition.play_material。

成功条件（全部满足 → exit 0）：两条腿 PASS + RTLEVEL 非静音 + 零 wav 面 + 收尾 stop。
失败分类（summary.error_kind）：probe_assert / env_precondition / stack_unavailable。

注意：耳听（音色/回放）由 lead/用户完成；自动面只证命令面/播放态/非静音/零 wav。
card 的 materials 侧车由 S2 编译产物提供（legame/cards/<id>.audition.plan.json）。

运行（ps1 包装负责 recents 快照/还原、lease 记录）：
  python scripts/audition_material_smoke.py --agent-base-url http://127.0.0.1:7878 \\
      --repo-root <repo> --run-root <工件目录> --plan-path <工程包侧车路径> \\
      [--audio-node n-audio] [--midi-node n-midi] [--fx-plugin <插件标识>] \\
      [--kernel-log <内核日志>] [--agent-log <agent 日志>]

契约：coord/runs/604-LEGAME-AUDITION-AUDIO-RETURN-1/REPORT.md §1/§4 A1；
coord/cards/todo/2026-12-02-607-LEGAME-AUDITION-MATERIAL-RUNTIME-1.md。
"""

from __future__ import annotations

import argparse
import json
import os
import re
import sys
import time
import urllib.error
import urllib.parse
import urllib.request
from datetime import datetime, timezone
from pathlib import Path

SCHEMA = "vit_audition_material_smoke.v1"
DEFAULT_HTTP_TIMEOUT = 240.0


class ProbeFailure(Exception):
    def __init__(self, kind: str, message: str):
        super().__init__(message)
        self.kind = kind


def now_iso() -> str:
    return datetime.now(timezone.utc).isoformat()


class Recorder:
    """HTTP 请求/回执工件（每次运行新 run 目录，不覆盖旧 run）。"""

    def __init__(self, run_root: Path):
        self.run_root = run_root
        self.requests_dir = run_root / "requests"
        self.responses_dir = run_root / "responses"
        self.requests_dir.mkdir(parents=True, exist_ok=True)
        self.responses_dir.mkdir(parents=True, exist_ok=True)
        self.seq = 0
        self.ledger = []

    def record(self, method: str, path: str, status: int, payload: object) -> None:
        self.seq += 1
        name = f"{self.seq:03d}_{method.lower()}_{re.sub(r'[^A-Za-z0-9]+', '_', path).strip('_')[:80]}"
        body = {"at": now_iso(), "seq": self.seq, "method": method, "path": path, "status": status, "payload": payload}
        (self.requests_dir / f"{name}.json").write_text(json.dumps(body, ensure_ascii=False, indent=2), encoding="utf-8")
        if method == "POST":
            (self.responses_dir / f"{name}.json").write_text(
                json.dumps(payload, ensure_ascii=False, indent=2), encoding="utf-8"
            )
        self.ledger.append({"seq": self.seq, "method": method, "path": path, "status": status})


def http_json(
    base_url: str, method: str, path: str, recorder: Recorder, body: dict | None = None, timeout: float = DEFAULT_HTTP_TIMEOUT
) -> tuple[int, dict]:
    url = base_url.rstrip("/") + path
    data = None
    headers = {"Accept": "application/json"}
    if body is not None:
        data = json.dumps(body, ensure_ascii=False).encode("utf-8")
        headers["Content-Type"] = "application/json; charset=utf-8"
    request = urllib.request.Request(url, data=data, headers=headers, method=method)
    try:
        with urllib.request.urlopen(request, timeout=timeout) as response:
            raw = response.read().decode("utf-8", errors="replace")
            status = response.status
    except urllib.error.HTTPError as error:
        raw = error.read().decode("utf-8", errors="replace")
        status = error.code
    except (urllib.error.URLError, TimeoutError, OSError) as error:
        raise ProbeFailure("stack_unavailable", f"{method} {path} 连接失败（栈不可达？）: {error}") from error
    try:
        payload = json.loads(raw) if raw.strip() else {}
    except json.JSONDecodeError:
        payload = {"raw": raw}
    recorder.record(method, path, status, payload)
    return status, payload


def require(condition: bool, kind: str, message: str) -> None:
    if not condition:
        raise ProbeFailure(kind, message)


def read_appended_log(path: Path, offset: int) -> str:
    if not path.exists():
        return ""
    with path.open("rb") as handle:
        handle.seek(0, os.SEEK_END)
        size = handle.tell()
        handle.seek(min(offset, size))
        return handle.read().decode("utf-8", errors="replace")


def newest_kernel_log(repo_root: Path) -> Path | None:
    logs_dir = repo_root / "VitApp" / "Workspace" / "Logs"
    if not logs_dir.is_dir():
        return None
    candidates = sorted(logs_dir.glob("*.log"), key=lambda p: p.stat().st_mtime, reverse=True)
    return candidates[0] if candidates else None


RTLEVEL_RE = re.compile(r"VIT309_RTLEVEL track=(\S+) name=\"([^\"]*)\" db_l=(-?\d+(?:\.\d+)?) db_r=(-?\d+(?:\.\d+)?)")


def wait_rtlevel_non_silent(path: Path, offset: int, threshold_db: float, deadline_seconds: float) -> dict:
    deadline = time.time() + deadline_seconds
    last_text = ""
    while time.time() < deadline:
        last_text = read_appended_log(path, offset)
        rows = [
            {"track": match.group(1), "name": match.group(2), "db_l": float(match.group(3)), "db_r": float(match.group(4))}
            for match in RTLEVEL_RE.finditer(last_text)
        ]
        audible = [row for row in rows if max(row["db_l"], row["db_r"]) > threshold_db]
        if audible:
            return {"verified": True, "levels": rows, "audible": audible, "threshold_db": threshold_db}
        time.sleep(0.5)
    return {
        "verified": False,
        "levels": [],
        "threshold_db": threshold_db,
        "hint": "未发现 VIT309_RTLEVEL 非静音行：启动内核时须设置 VIT309_RTLEVEL=1（log-only tap，"
        "播放开始后每 250ms 一行 track=... db_l=... db_r=...）；缺失不当通过。",
    }


def load_plan(plan_path: Path) -> dict:
    try:
        raw = plan_path.read_text(encoding="utf-8")
    except OSError as error:
        raise ProbeFailure("env_precondition", f"侧车不可读: {plan_path}: {error}") from error
    try:
        plan = json.loads(raw)
    except json.JSONDecodeError as error:
        raise ProbeFailure("env_precondition", f"侧车不是合法 JSON: {error}") from error
    if plan.get("schema_version") != "vit.legame_audition_plan.v0":
        raise ProbeFailure("env_precondition", f"侧车 schema 非 v0: {plan.get('schema_version')}")
    if plan.get("produces_audio_asset") is not False:
        raise ProbeFailure("env_precondition", "侧车 produces_audio_asset 须恒 false")
    return plan


def pick_node(plan: dict, explicit: str, source_kind: str) -> str:
    if explicit:
        return explicit
    for node in plan.get("nodes") or []:
        audition = node.get("audition") or {}
        if audition.get("source_kind") == source_kind:
            return str(node.get("node_id") or "")
    raise ProbeFailure("env_precondition", f"侧车没有 source_kind={source_kind} 的节点（用 --xxx-node 显式指定）")


def assert_no_wav_faces(appended_log: str) -> dict:
    counts = {
        "start_render": appended_log.count("start_render"),
        "play_material": appended_log.count("audition.play_material"),
    }
    return counts


def run_leg(
    base_url: str,
    recorder: Recorder,
    plan_path: str,
    plan: dict,
    node_id: str,
    source_kind: str,
    expect_instrument: bool,
    fx_plugin: str,
) -> dict:
    require(bool(node_id), "probe_assert", f"{source_kind} 缺节点 id")
    status, receipt = http_json(
        base_url, "POST", "/agent/legame/audition/material", recorder, {"plan_path": plan_path, "node_id": node_id}
    )
    require(status == 200 and receipt.get("ok") is True, "probe_assert", f"{source_kind} 起播失败: HTTP {status} {receipt}")
    require(receipt.get("source_kind") == source_kind, "probe_assert", f"来源不符: {receipt.get('source_kind')} != {source_kind}")
    require(receipt.get("card_id") == plan.get("card_id"), "probe_assert", f"卡 id 不符: {receipt.get('card_id')}")
    require(bool(receipt.get("plan_sha256")), "probe_assert", "回执未披露侧车 sha256")
    require(receipt.get("produces_audio_asset") is False, "probe_assert", "produces_audio_asset 须恒 false")
    require(receipt.get("is_playing") is True, "probe_assert", f"{source_kind} 未进入播放: {receipt}")
    window = receipt.get("window_seconds") or []
    require(
        isinstance(window, list) and len(window) == 2 and float(window[1]) > float(window[0]),
        "probe_assert",
        f"{source_kind} 窗口秒域非法: {window}",
    )
    require(bool(receipt.get("track_id")), "probe_assert", f"{source_kind} 回执缺 track_id")
    if source_kind == "material_audio":
        require(not receipt.get("instrument_plugin_id"), "probe_assert", "audio 材料不应挂乐器")
        require(int(receipt.get("params_verified") or 0) == 0, "probe_assert", "audio 材料不应写乐器参数")
        require(receipt.get("audio_self_contained") is False, "probe_assert", "audio 应为 reference_original（未复制媒体，回执须披露）")
    else:
        require(bool(receipt.get("instrument_plugin_id")), "probe_assert", "MIDI 材料须挂乐器")
        require(int(receipt.get("params_verified") or 0) == 10, "probe_assert", "MIDI 乐器 soft-keys 10 参读回未成立")
        require(bool(receipt.get("clip_id")), "probe_assert", "MIDI 材料缺 clip_id")
    commands = receipt.get("commands") or []
    if receipt.get("replay") is False:
        require("add_track" in commands and "rename_track" in commands, "probe_assert", f"装配命令序缺 add/rename: {commands}")
        expected_import = "import_media_to_track" if source_kind == "material_audio" else "import_midi_to_track"
        require(expected_import in commands, "probe_assert", f"装配命令序缺 {expected_import}: {commands}")
        require("play" in commands, "probe_assert", f"播放命令缺失: {commands}")
    result = {"node_id": node_id, "receipt": receipt, "commands": commands}
    # 真栈 RTLEVEL tap 每 250ms 一行；播放后驻留，避免立即 stop 导致只有 started/stopped、无电平行。
    time.sleep(1.5)
    # 可选：停播→换尾部 FX→再播（A1 音频腿按 604 §4）。
    if fx_plugin:
        status, switch_receipt = http_json(
            base_url,
            "POST",
            "/agent/legame/audition/material/switch_fx",
            recorder,
            {"plan_path": plan_path, "node_id": node_id, "fx_plugin_identifier": fx_plugin},
        )
        require(status == 200 and switch_receipt.get("ok") is True, "probe_assert", f"{source_kind} switch_fx 失败: HTTP {status} {switch_receipt}")
        require(switch_receipt.get("is_playing") is True, "probe_assert", f"{source_kind} switch_fx 后未继续播放: {switch_receipt}")
        result["switch_fx"] = switch_receipt
        time.sleep(1.5)
    status, stop_receipt = http_json(
        base_url, "POST", "/agent/legame/audition/material/stop", recorder, {"plan_path": plan_path, "node_id": node_id}
    )
    require(status == 200 and stop_receipt.get("is_playing") is False, "probe_assert", f"{source_kind} stop 失败: {stop_receipt}")
    result["stop"] = stop_receipt
    result["pass"] = True
    return result


def main() -> int:
    parser = argparse.ArgumentParser(description="607 S3b 材料试听 A1 真栈探针（lead 执行）")
    parser.add_argument("--agent-base-url", default=os.environ.get("VIT_AGENT_BASE_URL", "http://127.0.0.1:7878"))
    parser.add_argument("--repo-root", default=os.environ.get("VIT_REPO_ROOT", "D:/Vit_DAW"))
    parser.add_argument("--run-root", required=True)
    parser.add_argument("--plan-path", required=True, help="S2 侧车 vit.legame_audition_plan.v0（卡目录内）")
    parser.add_argument("--card-id", default="", help="可选：期望的卡 id（不匹配=失败）")
    parser.add_argument("--audio-node", default="", help="material_audio 节点 id（空=按侧车自动选首个）")
    parser.add_argument("--midi-node", default="", help="material_midi 节点 id（空=按侧车自动选首个）")
    parser.add_argument("--fx-plugin", default="", help="可选：switch_fx 目标插件标识（A1 音频腿）")
    parser.add_argument("--kernel-log", default="")
    parser.add_argument("--agent-log", default="")
    parser.add_argument("--rtlevel-threshold-db", type=float, default=-60.0)
    parser.add_argument("--rtlevel-wait-seconds", type=float, default=15.0)
    parser.add_argument("--http-timeout", type=float, default=DEFAULT_HTTP_TIMEOUT)
    args = parser.parse_args()

    repo_root = Path(args.repo_root)
    run_root = Path(args.run_root)
    run_root.mkdir(parents=True, exist_ok=True)
    recorder = Recorder(run_root)
    plan_path = Path(args.plan_path).resolve()
    summary = {
        "schema_version": SCHEMA,
        "card": "607-LEGAME-AUDITION-MATERIAL-RUNTIME-1",
        "status": "running",
        "created_at": now_iso(),
        "run_root": str(run_root),
        "agent_base_url": args.agent_base_url,
        "plan_path": str(plan_path),
        "legs": {},
        "rtlevel": {},
        "wav_face": {},
        "errors": [],
        "error_kind": None,
    }
    agent_log = Path(args.agent_log) if args.agent_log else None
    kernel_log = Path(args.kernel_log) if args.kernel_log else newest_kernel_log(repo_root)
    agent_log_offset = agent_log.stat().st_size if agent_log and agent_log.exists() else 0
    kernel_log_offset = kernel_log.stat().st_size if kernel_log.exists() else 0
    summary["agent_log"] = str(agent_log) if agent_log else ""
    summary["kernel_log"] = str(kernel_log) if kernel_log else ""

    def write_summary(status: str, error_kind: str | None = None, error: str | None = None) -> None:
        summary["status"] = status
        summary["error_kind"] = error_kind
        summary["finished_at"] = now_iso()
        if error:
            summary["errors"].append(error)
        summary["requests"] = recorder.ledger
        (run_root / "summary.json").write_text(json.dumps(summary, ensure_ascii=False, indent=2), encoding="utf-8")

    try:
        plan = load_plan(plan_path)
        if args.card_id:
            require(plan.get("card_id") == args.card_id, "env_precondition", f"侧车 card_id={plan.get('card_id')} != --card-id={args.card_id}")
        summary["plan"] = {
            "card_id": plan.get("card_id"),
            "schema_version": plan.get("schema_version"),
            "nodes": len(plan.get("nodes") or []),
        }
        status, health = http_json(args.agent_base_url, "GET", "/health", recorder, timeout=10)
        require(status == 200, "stack_unavailable", f"/health 非 200（HTTP {status}）")
        summary["health"] = health
        require(kernel_log is not None and kernel_log.exists(), "env_precondition", "找不到内核日志（--kernel-log 或 VitApp/Workspace/Logs 最新 *.log）")

        audio_node = pick_node(plan, args.audio_node, "material_audio")
        midi_node = pick_node(plan, args.midi_node, "material_midi")

        # A1-audio：material_audio 无乐器 + fx + loop/play（可选 switch_fx）。
        summary["legs"]["audio"] = run_leg(
            args.agent_base_url, recorder, str(plan_path), plan, audio_node, "material_audio", False, args.fx_plugin
        )
        # A1-midi：material_midi 有乐器（Surge+10 参读回）+ fx + transport。
        summary["legs"]["midi"] = run_leg(
            args.agent_base_url, recorder, str(plan_path), plan, midi_node, "material_midi", True, ""
        )

        # RTLEVEL 非静音（真栈声学面；缺失=失败，不当通过）。
        rtlevel = wait_rtlevel_non_silent(kernel_log, kernel_log_offset, args.rtlevel_threshold_db, args.rtlevel_wait_seconds)
        summary["rtlevel"] = {**rtlevel, "kernel_log": str(kernel_log)}
        require(bool(rtlevel.get("verified")), "probe_assert", "RTLEVEL 非静音未成立：" + str(rtlevel.get("hint", "")))

        # 负向：agent 日志脚本启动后追加段零 start_render / 零 audition.play_material。
        appended = read_appended_log(agent_log, agent_log_offset) if agent_log else ""
        wav_face = {"agent_log": str(agent_log) if agent_log else "", "checked": bool(agent_log), **assert_no_wav_faces(appended)}
        summary["wav_face"] = wav_face
        if agent_log:
            require(wav_face["start_render"] == 0, "probe_assert", f"材料试听路径出现 start_render（{wav_face['start_render']} 次）")
            require(wav_face["play_material"] == 0, "probe_assert", f"材料试听路径出现 audition.play_material（{wav_face['play_material']} 次）")

        write_summary("pass")
        print("PASS audition_material_smoke（A1-audio + A1-midi + RTLEVEL + 零 wav 面）；工件:", run_root)
        return 0
    except ProbeFailure as failure:
        summary["errors"].append(f"{failure.kind}: {failure}")
        write_summary("fail", failure.kind, str(failure))
        print(f"FAIL [{failure.kind}] {failure}", file=sys.stderr)
        return 1
    except KeyboardInterrupt:
        write_summary("aborted", "interrupted", "KeyboardInterrupt")
        return 130
    except Exception as failure:  # noqa: BLE001 - 顶层兜底：未分类异常如实落工件
        write_summary("fail", "unexpected", repr(failure))
        print(f"FAIL [unexpected] {failure!r}", file=sys.stderr)
        return 1


if __name__ == "__main__":
    sys.exit(main())
