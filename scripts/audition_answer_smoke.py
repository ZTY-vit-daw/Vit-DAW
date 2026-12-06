#!/usr/bin/env python3
"""606 S3a 返听真栈探针（R1：实践后返听答题轨 MIDI = DAW 轨 + 乐器 + FX + transport）。

由 lead 在真实运行栈（VitApp 内核 + Go agent；Godot 前端可不开）上执行；执行侧不启栈。
本探针只走 agent HTTP 面 + 读日志/写 run 工件，**不改产品代码、不启停进程**：

  R1-1  GET  /agent/lesson/answer_clip                  → 按步定位答题轨/片段/窗口（found=true）
  R1-2  POST /agent/legame/audition/answer              → 工程轨挂 Surge XT + soft-keys 10 参读回
                                                          + 拍→秒窗口 + transport_set_loop/seek/play
  R1-3  RTLEVEL 非静音                                  → 内核日志 VIT309_RTLEVEL 行（VIT309_RTLEVEL=1）
  R1-4  POST /agent/invoke apply_midi_note_patch 改一音  → get_midi_clip_notes 重读（音符变化）
        → 再 POST /agent/legame/audition/answer          → 第二次播放仍 is_playing
  R1-5  日志零 start_render / 零 audition.play_material  → agent 日志「脚本启动后追加段」断言

成功条件（全部满足 → exit 0）：R1-1..R1-5 PASS 且 summary.json status=pass。
失败分类（写进 summary.error_kind）：probe_assert / env_precondition / stack_unavailable。
注意：本探针不做耳听断言——「声音随改音变化」的听感由 lead/用户耳听；自动面只证
音符变化 + 播放态 + RTLEVEL 非静音。

运行（由 lead 在已登记栈位执行；ps1 包装负责 recents 快照/还原）：
  python scripts/audition_answer_smoke.py --agent-base-url http://127.0.0.1:7878 \\
      --project-path <工程.vit> --project-uuid <uuid> --step-id <实践步 id> \\
      --run-root <工件目录> [--kernel-log <内核日志>] [--agent-log <agent 日志>]

契约来源：coord/runs/604-LEGAME-AUDITION-AUDIO-RETURN-1/REPORT.md §2.3 R1；
coord/cards/todo/2026-12-02-606-LEGAME-AUDITION-RETURN-RUNTIME-1.md。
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

SCHEMA = "vit_audition_answer_smoke.v1"
DEFAULT_HTTP_TIMEOUT = 180.0
RTLEVEL_SILENT_DB = -100.0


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
    base_url: str,
    method: str,
    path: str,
    recorder: Recorder,
    body: dict | None = None,
    timeout: float = DEFAULT_HTTP_TIMEOUT,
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
        start = min(offset, size)
        handle.seek(start)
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
        "appended_bytes": len(last_text.encode("utf-8")),
        "hint": "未发现 VIT309_RTLEVEL 非静音行：请确认启动内核时设置 VIT309_RTLEVEL=1（log-only tap，"
        "播放开始后每 250ms 一行 track=... db_l=... db_r=...）；本探针不把缺失当通过。",
    }


def clip_notes(base_url: str, recorder: Recorder, clip_id: str, track_id: str, timeout: float) -> list[dict]:
    status, payload = http_json(
        base_url,
        "POST",
        "/agent/invoke",
        recorder,
        {
            "tool": "get_midi_clip_notes",
            "args": {"clip_id": clip_id, "track_id": track_id},
            "confirmed": False,
            "source": "ask_vit_lead_audition_smoke",
        },
        timeout=timeout,
    )
    require(status == 200 and isinstance(payload.get("result"), dict), "probe_assert", f"get_midi_clip_notes 失败: HTTP {status} {payload}")
    notes = payload["result"].get("notes")
    require(isinstance(notes, list), "probe_assert", f"get_midi_clip_notes 无 notes 数组: {payload}")
    return notes


def main() -> int:
    parser = argparse.ArgumentParser(description="606 S3a 返听 R1 真栈探针（lead 执行）")
    parser.add_argument("--agent-base-url", default=os.environ.get("VIT_AGENT_BASE_URL", "http://127.0.0.1:7878"))
    parser.add_argument("--repo-root", default=os.environ.get("VIT_REPO_ROOT", "D:/Vit_DAW"))
    parser.add_argument("--project-path", required=True)
    parser.add_argument("--project-uuid", required=True)
    parser.add_argument("--step-id", required=True, help="实践步 id（有答题轨/判定窗口的 practice 步）")
    parser.add_argument("--run-root", required=True)
    parser.add_argument("--kernel-log", default="", help="内核日志路径（空=自动找 VitApp/Workspace/Logs 最新 *.log）")
    parser.add_argument("--agent-log", default="", help="agent 日志路径（空=不查零 start_render/play_material 腿）")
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
        "card": "606-LEGAME-AUDITION-RETURN-RUNTIME-1",
        "status": "running",
        "created_at": now_iso(),
        "run_root": str(run_root),
        "agent_base_url": args.agent_base_url,
        "project_path": args.project_path,
        "project_uuid": args.project_uuid,
        "step_id": args.step_id,
        "r1": {},
        "wav_face": {},
        "rtlevel": {},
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
        # 0) 栈可达性（只读）。
        status, health = http_json(args.agent_base_url, "GET", "/health", recorder, timeout=10)
        require(status == 200, "stack_unavailable", f"/health 非 200（HTTP {status}）")
        summary["health"] = health

        # 1) R1-1：AnswerClip 按步定位答题轨/片段/窗口（找不到如实失败，不猜）。
        query = urllib.parse.urlencode(
            {"project_path": args.project_path, "project_uuid": args.project_uuid, "step_id": args.step_id}
        )
        status, clip = http_json(args.agent_base_url, "GET", f"/agent/lesson/answer_clip?{query}", recorder, timeout=30)
        summary["r1"]["answer_clip"] = clip
        require(status == 200, "probe_assert", f"answer_clip HTTP {status}: {clip}")
        require(bool(clip.get("found")), "probe_assert", f"answer_clip found=false（{clip.get('reason', 'no reason')}）：这一步还没有写入内容")
        clip_id = str(clip.get("clip_id") or "")
        track_id = str(clip.get("track_id") or "")
        require(bool(clip_id) and bool(track_id), "probe_assert", f"answer_clip 缺 clip_id/track_id: {clip}")
        summary["r1"]["clip"] = {"clip_id": clip_id, "track_id": track_id, "window": clip.get("window")}

        # 2) R1-2：返听播放（挂乐器+10 参读回+loop/seek/play；零 wav 面由服务端保证）。
        body = {"project_path": args.project_path, "project_uuid": args.project_uuid, "step_id": args.step_id}
        status, answer = http_json(args.agent_base_url, "POST", "/agent/legame/audition/answer", recorder, body, timeout=args.http_timeout)
        summary["r1"]["answer"] = answer
        require(status == 200 and answer.get("ok") is True, "probe_assert", f"audition/answer 失败: HTTP {status} {answer}")
        require(answer.get("is_playing") is True, "probe_assert", f"audition/answer is_playing!=true: {answer}")
        require(str(answer.get("track_id")) == track_id, "probe_assert", f"返听轨 {answer.get('track_id')} != AnswerClip 轨 {track_id}")
        require(str(answer.get("clip_id")) == clip_id, "probe_assert", f"返听 clip {answer.get('clip_id')} != AnswerClip clip {clip_id}")
        require(bool(answer.get("plugin_id")), "probe_assert", f"返听回执缺 plugin_id: {answer}")
        require(int(answer.get("params_verified") or 0) == 10, "probe_assert", f"soft-keys 读回参数量 {answer.get('params_verified')} != 10")
        window_seconds = answer.get("window_seconds") or []
        require(
            isinstance(window_seconds, list) and len(window_seconds) == 2 and float(window_seconds[1]) > float(window_seconds[0]),
            "probe_assert",
            f"返听窗口秒域非法: {window_seconds}",
        )
        require(answer.get("produces_audio_asset") is False, "probe_assert", "produces_audio_asset 须恒 false（不产 wav）")

        # 3) R1-3：RTLEVEL 非静音（真栈声学面；缺失=失败，不当通过）。
        require(kernel_log is not None and kernel_log.exists(), "env_precondition", "找不到内核日志（--kernel-log 指定或 VitApp/Workspace/Logs 最新 *.log）")
        rtlevel = wait_rtlevel_non_silent(kernel_log, kernel_log_offset, args.rtlevel_threshold_db, args.rtlevel_wait_seconds)
        summary["rtlevel"] = {**rtlevel, "kernel_log": str(kernel_log)}
        require(bool(rtlevel.get("verified")), "probe_assert", "RTLEVEL 非静音未成立：" + str(rtlevel.get("hint", "")))

        # 4) R1-4：改一个音 → 重读（音符变化）→ 再播。
        notes = clip_notes(args.agent_base_url, recorder, clip_id, track_id, args.http_timeout)
        summary["r1"]["notes_before"] = notes
        require(len(notes) > 0, "probe_assert", "答题片段没有音符（先写入内容再跑本探针）")
        changed = False
        new_notes = []
        for index, note in enumerate(notes):
            pitch = int(note.get("pitch") or 0)
            start = float(note.get("start") or 0.0)
            length = float(note.get("length") or note.get("duration") or 0.0)
            if index == 0 and not changed:
                pitch += 2  # 只改一个音的音高（+2 半音）；其余原样
                changed = True
            new_notes.append({"pitch": pitch, "start": start, "length": length})
        region_length = float(clip.get("length_beats") or 0.0) or max(
            (float(note.get("start") or 0.0) + float(note.get("length") or note.get("duration") or 0.0)) for note in notes
        )
        patch_args = {
            "clip_id": clip_id,
            "track_id": track_id,
            "time_unit": "beats",
            "operations": [
                {
                    "op": "replace_region",
                    "region_start": 0,
                    "region_length": region_length,
                    "time_unit": "beats",
                    "notes": new_notes,
                }
            ],
        }
        status, patch = http_json(
            args.agent_base_url,
            "POST",
            "/agent/invoke",
            recorder,
            {"tool": "apply_midi_note_patch", "args": patch_args, "confirmed": True, "source": "ask_vit_lead_audition_smoke"},
            timeout=args.http_timeout,
        )
        summary["r1"]["apply_patch"] = patch
        require(status == 200 and patch.get("status") == "ok", "probe_assert", f"apply_midi_note_patch 失败: HTTP {status} {patch}")
        notes_after = clip_notes(args.agent_base_url, recorder, clip_id, track_id, args.http_timeout)
        summary["r1"]["notes_after"] = notes_after
        require(len(notes_after) == len(notes), "probe_assert", f"改音后音符数变化（before={len(notes)} after={len(notes_after)}）")
        changed_after = [note for note in notes_after if int(note.get("pitch") or 0) != int(notes[0].get("pitch") or 0)]
        require(bool(changed_after), "probe_assert", "apply_midi_note_patch 后重读音符未变化（改音未生效）")
        # 再播：stop→answer→is_playing（零渲染重播）。
        status, stop = http_json(args.agent_base_url, "POST", "/agent/legame/audition/stop", recorder, body, timeout=60)
        require(status == 200 and stop.get("ok") is True, "probe_assert", f"audition/stop 失败: HTTP {status} {stop}")
        status, answer_again = http_json(args.agent_base_url, "POST", "/agent/legame/audition/answer", recorder, body, timeout=args.http_timeout)
        summary["r1"]["answer_after_edit"] = answer_again
        require(status == 200 and answer_again.get("ok") is True and answer_again.get("is_playing") is True, "probe_assert", f"改音后重播失败: HTTP {status} {answer_again}")
        status, final_stop = http_json(args.agent_base_url, "POST", "/agent/legame/audition/stop", recorder, body, timeout=60)
        require(status == 200 and final_stop.get("is_playing") is False, "probe_assert", f"收尾 stop 失败: HTTP {status} {final_stop}")

        # 5) R1-5：日志零 start_render / 零 audition.play_material（agent 日志脚本启动后追加段）。
        appended = read_appended_log(agent_log, agent_log_offset) if agent_log else ""
        wav_face = {
            "agent_log": str(agent_log) if agent_log else "",
            "checked": bool(agent_log),
            "start_render": appended.count("start_render"),
            "play_material": appended.count("audition.play_material"),
        }
        summary["wav_face"] = wav_face
        if agent_log:
            require(wav_face["start_render"] == 0, "probe_assert", f"返听路径出现 start_render（{wav_face['start_render']} 次）")
            require(wav_face["play_material"] == 0, "probe_assert", f"返听路径出现 audition.play_material（{wav_face['play_material']} 次）")

        summary["status"] = "pass"
        write_summary("pass")
        print("PASS audition_answer_smoke（R1-1..R1-5）；工件:", run_root)
        return 0
    except ProbeFailure as failure:
        summary["errors"].append(f"{failure.kind}: {failure}")
        write_summary("fail", failure.kind, str(failure))
        print(f"FAIL [{failure.kind}] {failure}", file=sys.stderr)
        return 1
    except KeyboardInterrupt:
        write_summary("aborted", "interrupted", "KeyboardInterrupt")
        return 130
    except Exception as failure:  # noqa: BLE001 - 探针顶层兜底：未分类异常如实落工件
        write_summary("fail", "unexpected", repr(failure))
        print(f"FAIL [unexpected] {failure!r}", file=sys.stderr)
        return 1


if __name__ == "__main__":
    sys.exit(main())
