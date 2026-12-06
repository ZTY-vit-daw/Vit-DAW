#!/usr/bin/env python3
"""608 S4（LEGAME-AUDITION-COURSE-WIRING-1）课程材料试听真栈探针。

由 lead 在真实运行栈（VitApp 内核 + Go agent + 已开始课程）上执行；执行侧不启栈。
探针只走 agent HTTP 面 + 读日志/写运行工件，不改产品代码、不启停进程：

  对每个 --ref（如 s14 讲解/题面材料 ref、rhythm 材料 ref）：
    1. POST /agent/lesson/audition/play_ref {session_id, ref, context}
       → 断言 status=ok、session.status=playing、source_kind ∈ {midi,audio}、
         audition_node_mode=daw_track、track_id、params_verified（midi=10/audio=0）、
         produces_audio_asset=false、playback_range effective 时长>0；
    2. POST /agent/lesson/audition/status_ref → 仍 playing（或已播尽 stopped 也算真实收尾，
       但播放后立即查应 playing）；
    3. POST /agent/lesson/audition/stop_ref → stopped；
  全程断言 **零** /agent/lesson/audition/{play,stop,status}_material 请求（课程 UI 已切
  DAW runtime；探针自身不调 wav 面），并读内核日志 VIT309_RTLEVEL 非静音行；
  agent 日志「脚本启动后追加段」零 start_render、零 audition.play_material。
  ref→源覆盖由服务端解析（MIDI 优先，音频兜底）；任一无源 → 404
  course_audition_source_missing 原文记录。

失败分类（summary.error_kind）：probe_assert / env_precondition / stack_unavailable。
注意：耳听（音色/回放）由 lead/用户完成；自动面只证端点/播放态/RTLEVEL/零 wav。

运行（ps1 包装负责 recents 快照/还原、lease 记录）：
  python scripts/audition_course_wiring_smoke.py --run-root <工件目录> \\
      --kernel-log <内核日志> --agent-log <agent 日志> \\
      --ref pitch-repeat-v2 --ref rhythm-even [--ref <教学材料 ref> ...]

契约：coord/cards/todo/2026-12-02-608-LEGAME-AUDITION-COURSE-WIRING-1.md；
607 S3b AUDITION MATERIAL runtime 已 PASS。
"""

from __future__ import annotations

import argparse
import json
import os
import re
import sys
import time
import urllib.error
import urllib.request
from datetime import datetime, timezone
from pathlib import Path

SCHEMA = "vit_audition_course_wiring_smoke.v1"
DEFAULT_HTTP_TIMEOUT = 180.0
LEGACY_AUDITION_PATHS = (
    "/agent/lesson/audition/play_material",
    "/agent/lesson/audition/stop_material",
    "/agent/lesson/audition/status_material",
)


class ProbeFailure(Exception):
    def __init__(self, kind: str, message: str):
        super().__init__(message)
        self.kind = kind


def now_iso() -> str:
    return datetime.now(timezone.utc).isoformat()


class Recorder:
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


def play_ref_leg(
    base_url: str, recorder: Recorder, ref: str, context: str, timeout: float
) -> dict:
    session_id = "material-audition-s4-" + re.sub(r"[^A-Za-z0-9]+", "-", ref)[:40]
    status, receipt = http_json(
        base_url,
        "POST",
        "/agent/lesson/audition/play_ref",
        recorder,
        {"session_id": session_id, "ref": ref, "context": context},
        timeout=timeout,
    )
    if status == 404:
        # ref 无真实源：fail-honest 原文记录，判该腿失败（课程材料覆盖不全=须先补映射）。
        require(False, "probe_assert", f"ref={ref} 无 MIDI/音频真实源（HTTP 404）: {receipt}")
    require(status == 200 and receipt.get("status") == "ok", "probe_assert", f"ref={ref} play_ref 失败: HTTP {status} {receipt}")
    session = receipt.get("session") or {}
    require(session.get("status") == "playing", "probe_assert", f"ref={ref} 未进入播放: {session.get('status')}")
    plane = session.get("audition_preview_plane") or {}
    require(plane.get("audio_is_playing") is True, "probe_assert", f"ref={ref} plane 未在响: {plane}")
    require(plane.get("audition_node_mode") == "daw_track", "probe_assert", f"ref={ref} 非 DAW 轨 runtime: {plane}")
    source_kind = session.get("source_kind")
    require(source_kind in ("midi", "audio"), "probe_assert", f"ref={ref} source_kind={source_kind!r} 非法")
    require(bool(session.get("track_id")), "probe_assert", f"ref={ref} 回执缺 track_id")
    require(session.get("produces_audio_asset") is False, "probe_assert", f"ref={ref} 不得产 wav")
    params = int(session.get("params_verified") or 0)
    if source_kind == "midi":
        require(params == 10, "probe_assert", f"ref={ref} MIDI 源 soft-keys 参数读回={params}（应 10）")
        require(bool(session.get("plugin_id")), "probe_assert", f"ref={ref} MIDI 源缺乐器")
    else:
        require(params == 0 and not session.get("plugin_id"), "probe_assert", f"ref={ref} 音频源不应挂乐器")
    range_map = session.get("playback_range") or {}
    duration = float(range_map.get("effective_duration_seconds") or 0)
    require(duration > 0, "probe_assert", f"ref={ref} 有效窗口时长={duration}（应 >0）")
    # RTLEVEL tap 每 250ms 一行；播后驻留，避免立即 status/stop 导致只有 started/stopped、无电平行。
    time.sleep(1.5)
    # status_ref：刚起播应仍 playing（若已播尽即为 stopped——都算真实收尾，但记披露）。
    status, status_receipt = http_json(
        base_url, "POST", "/agent/lesson/audition/status_ref", recorder, {"session_id": session_id}, timeout=30
    )
    require(status == 200, "probe_assert", f"ref={ref} status_ref HTTP {status}: {status_receipt}")
    status_session = status_receipt.get("session") or {}
    # stop_ref：停播并收敛。
    status, stop_receipt = http_json(
        base_url, "POST", "/agent/lesson/audition/stop_ref", recorder, {"session_id": session_id}, timeout=60
    )
    require(status == 200 and (stop_receipt.get("session") or {}).get("status") == "stopped", "probe_assert", f"ref={ref} stop_ref 失败: HTTP {status} {stop_receipt}")
    return {
        "ref": ref,
        "context": context,
        "session_id": session_id,
        "source_kind": source_kind,
        "track_id": session.get("track_id"),
        "clip_id": session.get("clip_id"),
        "plugin_id": session.get("plugin_id"),
        "params_verified": params,
        "playback_range": range_map,
        "status_after_play": status_session.get("status"),
        "commands": session.get("commands"),
        "pass": True,
    }


def main() -> int:
    parser = argparse.ArgumentParser(description="608 S4 课程材料试听真栈探针（lead 执行）")
    parser.add_argument("--agent-base-url", default=os.environ.get("VIT_AGENT_BASE_URL", "http://127.0.0.1:7878"))
    parser.add_argument("--repo-root", default=os.environ.get("VIT_REPO_ROOT", "D:/Vit_DAW"))
    parser.add_argument("--run-root", required=True)
    parser.add_argument("--ref", action="append", required=True, help="课程材料 ref（可重复；s14 讲解/题面 + rhythm 至少一条）")
    parser.add_argument("--context", default="teach", help="teach|practice|reference|versions（回执披露）")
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
    summary = {
        "schema_version": SCHEMA,
        "card": "608-LEGAME-AUDITION-COURSE-WIRING-1",
        "status": "running",
        "created_at": now_iso(),
        "run_root": str(run_root),
        "agent_base_url": args.agent_base_url,
        "refs": args.ref,
        "context": args.context,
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
        status, health = http_json(args.agent_base_url, "GET", "/health", recorder, timeout=10)
        require(status == 200, "stack_unavailable", f"/health 非 200（HTTP {status}）")
        summary["health"] = health
        require(kernel_log is not None and kernel_log.exists(), "env_precondition", "找不到内核日志（--kernel-log 或 VitApp/Workspace/Logs 最新 *.log）")
        for ref in args.ref:
            require(bool(ref.strip()), "probe_assert", "--ref 不能为空")
            summary["legs"][ref] = play_ref_leg(args.agent_base_url, recorder, ref.strip(), args.context, args.http_timeout)

        rtlevel = wait_rtlevel_non_silent(kernel_log, kernel_log_offset, args.rtlevel_threshold_db, args.rtlevel_wait_seconds)
        summary["rtlevel"] = {**rtlevel, "kernel_log": str(kernel_log)}
        require(bool(rtlevel.get("verified")), "probe_assert", "RTLEVEL 非静音未成立：" + str(rtlevel.get("hint", "")))

        # 负向：本探针请求账零 legacy wav 面；agent 日志追加段零 render/play_material。
        legacy = [entry["path"] for entry in recorder.ledger if entry["path"] in LEGACY_AUDITION_PATHS]
        appended = read_appended_log(agent_log, agent_log_offset) if agent_log else ""
        wav_face = {
            "agent_log": str(agent_log) if agent_log else "",
            "checked": bool(agent_log),
            "legacy_paths": legacy,
            "start_render": appended.count("start_render"),
            "play_material": appended.count("audition.play_material"),
        }
        summary["wav_face"] = wav_face
        require(not legacy, "probe_assert", f"本探针不得走 legacy wav 材料端点: {legacy}")
        if agent_log:
            require(wav_face["start_render"] == 0, "probe_assert", f"课程试听路径出现 start_render（{wav_face['start_render']} 次）")
            require(wav_face["play_material"] == 0, "probe_assert", f"课程试听路径出现 audition.play_material（{wav_face['play_material']} 次）")

        write_summary("pass")
        print("PASS audition_course_wiring_smoke（play_ref/status_ref/stop_ref + RTLEVEL + 零 wav 面）；工件:", run_root)
        return 0
    except ProbeFailure as failure:
        summary["errors"].append(f"{failure.kind}: {failure}")
        write_summary("fail", failure.kind, str(failure))
        print(f"FAIL [{failure.kind}] {failure}", file=sys.stderr)
        return 1
    except KeyboardInterrupt:
        write_summary("aborted", "interrupted", "KeyboardInterrupt")
        return 130
    except Exception as failure:  # noqa: BLE001
        write_summary("fail", "unexpected", repr(failure))
        print(f"FAIL [unexpected] {failure!r}", file=sys.stderr)
        return 1


if __name__ == "__main__":
    sys.exit(main())
