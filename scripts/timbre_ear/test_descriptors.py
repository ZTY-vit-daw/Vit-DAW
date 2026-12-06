#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""Golden-sample tests for card 476 TIMBRE-EAR-DESCRIPTORS-1.

Runs the real CLI (``descriptors.py``) as a subprocess against synthesized
48 kHz signals written to a per-run ``tempfile`` directory (never the source
tree). Tolerances are exactly the card's; failing one of them is a stop
condition, not something to be loosened.

Run:
    python scripts/timbre_ear/test_descriptors.py    # must exit 0

Interpretation notes (documented so the assertions stay honest):
  * T6 "rate 0" rows: a static tone cannot express a modulation depth; rate=0
    with nominal depth>0 is synthesized as a *static detune* of that depth.
    Depth-as-modulation is then ~0 cents and rate is null (fail-closed).
  * T6 zero-depth rows: no honest estimator can report a modulation rate from
    zero modulation, so rate must be null and depth must sit under 3 cents.
  * T9 "mono": the analyzer expands a 1-channel file to dual-mono, hence
    width 0 is the honest value.
"""

import json
import math
import os
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

import numpy as np
from scipy.io import wavfile

HERE = Path(__file__).resolve().parent
DESCRIPTORS = HERE / "descriptors.py"
FS = 48000
NOISE_SEED = 20261123  # fixed seed: every synthesized file is byte-stable

_tmp_root = Path(tempfile.mkdtemp(prefix="timbre_ear_golden_"))
_results = []  # (tag, ok, detail)


# --- tiny check harness ----------------------------------------------------

def check(tag, ok, detail=""):
    _results.append((tag, bool(ok), detail))
    print(f"{'PASS' if ok else 'FAIL'}  {tag}  {detail}")


def run_checks(tag, checks):
    """checks: list of (description, bool). One aggregate result per T-item."""
    failed = [d for d, ok in checks if not ok]
    detail = "all ok" if not failed else "FAILED: " + "; ".join(failed)
    check(tag, not failed, detail)


# --- WAV/CLI helpers -------------------------------------------------------

def write_wav(name, data, fs=FS):
    """Write float32 WAV (mono 1-D or stereo [n,2]) into the temp dir."""
    arr = np.asarray(data, dtype=np.float64)
    if arr.ndim == 2:
        arr = arr.astype(np.float32)
    else:
        arr = arr.astype(np.float32)
    p = _tmp_root / name
    wavfile.write(str(p), fs, arr)
    return p


def run_analyze(wav, mode=None, out=None):
    out = out or (_tmp_root / (Path(wav).stem + "_desc.json"))
    cmd = [sys.executable, str(DESCRIPTORS), "analyze", str(wav)]
    if mode:
        cmd += ["--mode", mode]
    cmd += ["--out", str(out)]
    proc = subprocess.run(cmd, capture_output=True, text=True)
    return proc.returncode, out, proc


def run_compare(a_json, b_json, out):
    cmd = [sys.executable, str(DESCRIPTORS), "compare", str(a_json), str(b_json),
           "--out", str(out)]
    proc = subprocess.run(cmd, capture_output=True, text=True)
    return proc.returncode, out, proc


def load(p):
    return json.loads(Path(p).read_text(encoding="utf-8"))


def json_clean(p):
    """No NaN/Inf tokens anywhere in the JSON bytes (card: no NaN/Inf ever)."""
    b = Path(p).read_bytes()
    return (b"NaN" not in b) and (b"Infinity" not in b)


# --- deterministic signal builders -----------------------------------------

def tvec(n):
    return np.arange(n, dtype=np.float64) / FS


def normalize(x, target=0.5):
    m = float(np.max(np.abs(x)))
    return x / m * target if m > 0 else x


def sine(freq, n, amp=1.0):
    return amp * np.sin(2.0 * np.pi * freq * tvec(n))


def saw_additive(f0, n, kmax):
    """Band-limited sawtooth by additive synthesis (no aliasing; phases fixed
    at 0 -> fully deterministic)."""
    t = tvec(n)
    x = np.zeros(n)
    for k in range(1, kmax + 1):
        x += np.sin(2.0 * np.pi * k * f0 * t) / k
    return x


def square_additive(f0, n, kmax):
    """Odd-harmonics-only additive square (exact Fourier series, no aliasing)."""
    t = tvec(n)
    x = np.zeros(n)
    for k in range(1, kmax + 1, 2):
        x += np.sin(2.0 * np.pi * k * f0 * t) / k
    return x


def fade(x, ms_in=10.0, ms_out=10.0):
    n = len(x)
    g = np.ones(n)
    if ms_in > 0:
        ni = max(2, int(ms_in / 1000.0 * FS))
        g[:ni] = np.linspace(0.0, 1.0, ni)
    if ms_out > 0:
        no = max(2, int(ms_out / 1000.0 * FS))
        g[-no:] = np.linspace(1.0, 0.0, no)
    return x * g


def adsr_gain(n, att_s, dec_s=0.12, sus=0.8, rel_s=0.02):
    """Linear attack to 1.0, linear decay corner to sus, hold, linear release."""
    g = np.full(n, sus, dtype=np.float64)
    ni = max(2, int(round(att_s * FS)))
    g[:ni] = np.linspace(0.0, 1.0, ni)
    nd = int(round(dec_s * FS))
    g[ni:ni + nd] = np.linspace(1.0, sus, nd)
    nr = int(round(rel_s * FS))
    g[n - nr:] = np.linspace(sus, 0.0, nr)
    return g


def decay_gain(n, slope_db, att_s=0.005):
    """Instant-ish attack to 1.0 then exponential decay at slope_db dB/s."""
    t = tvec(n)
    g = np.power(10.0, slope_db * np.maximum(t - att_s, 0.0) / 20.0)
    na = max(2, int(round(att_s * FS)))
    g[:na] = np.linspace(0.0, 1.0, na)
    return g


def vibrato_sine(fc, rate_hz, depth_cents, n):
    """True FM by phase accumulation: instantaneous deviation = depth_cents.
    rate=0 -> static detune of depth_cents (documented T6 interpretation)."""
    t = tvec(n)
    if rate_hz == 0:
        f_inst = np.full(n, fc * 2.0 ** (depth_cents / 1200.0))
    else:
        f_inst = fc * 2.0 ** (depth_cents * np.sin(2.0 * np.pi * rate_hz * t) / 1200.0)
    phase = 2.0 * np.pi * np.cumsum(f_inst) / FS
    return np.sin(phase)


def kmax_for(f0):
    """Highest harmonic under Nyquist (band-limited sawtooth order)."""
    return int((0.499 * FS) // f0)


# --- T1..T13 ---------------------------------------------------------------

def t1_saw_partials():
    """T1: sawtooth f0=220 -> partial_amplitudes ~ 1/n (n=1..16, +/-10%)."""
    wav = write_wav("t1_saw.wav", fade(normalize(saw_additive(220.0, int(2.5 * FS), kmax_for(220.0)))))
    rc, out, proc = run_analyze(wav, mode="sustain")
    checks = [("exit 0", rc == 0)]
    if rc == 0:
        res = load(out)
        pa = res["harmonic"]["partial_amplitudes"]
        checks.append(("json no NaN/Inf", json_clean(out)))
        checks.append(("16 partials present", len(pa) == 16 and all(v is not None for v in pa)))
        errs = []
        if all(v is not None for v in pa):
            for k in range(1, 17):
                expect = 1.0 / k
                err = abs(pa[k - 1] - expect) / expect
                if err > 0.10:
                    errs.append(f"n={k}:{pa[k - 1]:.4f} vs {expect:.4f} err={err:.3f}")
        checks.append(("all 1/n within +/-10%", not errs))
        if errs:
            checks.append(("worst offenders", False))
    run_checks("T1", checks)


def t2_square_odd_even():
    """T2: square -> odd ~ 1/n, even < 2%, odd_even_ratio consistent."""
    n = int(2.5 * FS)
    saw_wav = write_wav("t2_saw.wav", fade(normalize(saw_additive(220.0, n, kmax_for(220.0)))))
    sq_wav = write_wav("t2_square.wav", fade(normalize(square_additive(220.0, n, kmax_for(220.0)))))
    rc_sq, out_sq, _ = run_analyze(sq_wav, mode="sustain")
    rc_sw, out_sw, _ = run_analyze(saw_wav, mode="sustain")
    checks = [("square exit 0", rc_sq == 0), ("saw exit 0", rc_sw == 0)]
    if rc_sq == 0 and rc_sw == 0:
        sq = load(out_sq)["harmonic"]
        sw = load(out_sw)["harmonic"]
        pa = sq["partial_amplitudes"]
        checks.append(("json no NaN/Inf", json_clean(out_sq) and json_clean(out_sw)))
        odd_errs = []
        even_bad = []
        for k in range(1, 17):
            v = pa[k - 1]
            if k % 2 == 1:
                expect = 1.0 / k
                if v is None or abs(v - expect) / expect > 0.10:
                    odd_errs.append(f"n={k}:{v}")
            else:
                if v is None or v >= 0.02:
                    even_bad.append(f"n={k}:{v}")
        checks.append(("odd ~ 1/n +/-10%", not odd_errs))
        checks.append(("even < 2%", not even_bad))
        checks.append(("square odd_even_ratio > 10 (card: consistent with odd-only)",
                       sq["odd_even_ratio"] is not None and sq["odd_even_ratio"] > 10.0))
        checks.append(("saw odd_even_ratio < 3 (contrast)",
                       sw["odd_even_ratio"] is not None and sw["odd_even_ratio"] < 3.0))
    run_checks("T2", checks)


def t3_centroid_order():
    """T3: sine < lowpass-saw < saw centroids strictly increase; band-limited
    saw centroid_relative within +/-15% of analytic 16/H16 (magnitude-weighted)."""
    n = int(2.5 * FS)
    w_sine = write_wav("t3_sine.wav", fade(normalize(sine(220.0, n))))
    w_saw16 = write_wav("t3_saw16.wav", fade(normalize(saw_additive(220.0, n, 16))))
    w_sawfull = write_wav("t3_sawfull.wav", fade(normalize(saw_additive(220.0, n, kmax_for(220.0)))))
    rc1, o1, _ = run_analyze(w_sine, mode="sustain")
    rc2, o2, _ = run_analyze(w_saw16, mode="sustain")
    rc3, o3, _ = run_analyze(w_sawfull, mode="sustain")
    checks = [(f"exit 0 x3 ({rc1},{rc2},{rc3})", rc1 == 0 and rc2 == 0 and rc3 == 0)]
    if rc1 == 0 and rc2 == 0 and rc3 == 0:
        c1 = load(o1)["spectral"]["centroid_hz"]
        c2 = load(o2)["spectral"]["centroid_hz"]
        c3 = load(o3)["spectral"]["centroid_hz"]
        rel2 = load(o2)["spectral"]["centroid_relative"]
        h16 = sum(1.0 / k for k in range(1, 17))
        analytic_rel = 16.0 / h16
        checks.append(("centroids strictly increasing",
                       None not in (c1, c2, c3) and c1 < c2 < c3))
        checks.append((f"saw16 centroid_relative {rel2} vs analytic {analytic_rel:.4f} +/-15%",
                       rel2 is not None and abs(rel2 - analytic_rel) / analytic_rel <= 0.15))
    run_checks("T3", checks)


def t4_attack():
    """T4: ADSR attacks 20/80/300 ms within +/-max(10 ms, 25%)."""
    checks = []
    for att_ms in (20.0, 80.0, 300.0):
        n = int(2.5 * FS)
        g = adsr_gain(n, att_ms / 1000.0)
        wav = write_wav(f"t4_att{int(att_ms)}.wav", normalize(sine(220.0, n) * g))
        rc, out, _ = run_analyze(wav, mode="sustain")
        checks.append((f"att={att_ms:.0f}ms exit 0", rc == 0))
        if rc == 0:
            got = load(out)["envelope"]["attack_ms"]
            tol = max(10.0, 0.25 * att_ms)
            ok = got is not None and abs(got - att_ms) <= tol
            checks.append((f"att={att_ms:.0f}ms measured={got} tol=+/-{tol:.1f}ms", ok))
    run_checks("T4", checks)


def t5_decay():
    """T5: exponential decay -6 / -20 dB/s within +/-25%."""
    checks = []
    for slope in (-6.0, -20.0):
        n = int(6.0 * FS)
        x = fade(sine(220.0, n) * decay_gain(n, slope), 5.0, 5.0)
        wav = write_wav(f"t5_decay{abs(int(slope))}.wav", normalize(x))
        rc, out, _ = run_analyze(wav, mode="sustain")
        checks.append((f"slope={slope} exit 0", rc == 0))
        if rc == 0:
            got = load(out)["envelope"]["decay_db_per_s"]
            ok = got is not None and abs(got - slope) <= 0.25 * abs(slope)
            checks.append((f"slope={slope} measured={got} tol=25%", ok))
    run_checks("T5", checks)


def t6_vibrato():
    """T6: vibrato rate/depth. 4.5 Hz rows: rate +/-0.5 Hz, depth +/-25%.
    Zero-depth rows: depth < 3 cents and rate null (nothing measurable).
    rate=0 rows: static detune -> depth-as-modulation < 3 cents, rate null."""
    cases = [
        (0.0, 0.0, "static"),
        (0.0, 40.0, "detune40"),
        (4.5, 0.0, "v0"),
        (4.5, 15.0, "v15"),
        (4.5, 40.0, "v40"),
    ]
    checks = []
    for rate, depth, tag in cases:
        wav = write_wav(f"t6_{tag}.wav",
                        fade(normalize(vibrato_sine(220.0, rate, depth, int(3.0 * FS))), 10.0, 10.0))
        rc, out, _ = run_analyze(wav, mode="sustain")
        checks.append((f"{tag} exit 0", rc == 0))
        if rc != 0:
            continue
        mod = load(out)["modulation"]
        r, d = mod["vibrato_rate_hz"], mod["vibrato_depth_cents"]
        if rate == 4.5 and depth == 15.0:
            checks.append((f"v15 rate={r} in [4.0,5.0]", r is not None and 4.0 <= r <= 5.0))
            checks.append((f"v15 depth={d} in [11.25,18.75]",
                           d is not None and 15.0 * 0.75 <= d <= 15.0 * 1.25))
        elif rate == 4.5 and depth == 40.0:
            checks.append((f"v40 rate={r} in [4.0,5.0]", r is not None and 4.0 <= r <= 5.0))
            checks.append((f"v40 depth={d} in [30,50]",
                           d is not None and 40.0 * 0.75 <= d <= 40.0 * 1.25))
        else:
            checks.append((f"{tag} depth={d} < 3 cents", d is not None and d < 3.0))
            checks.append((f"{tag} rate={r} is null (fail-closed)", r is None))
    run_checks("T6", checks)


def t7_beating():
    """T7: two sines 220 + 222 Hz -> beating_hz = 2 +/- 0.3."""
    n = int(4.5 * FS)
    wav = write_wav("t7_beating.wav", fade(normalize(sine(220.0, n) + sine(222.0, n)), 10.0, 10.0))
    rc, out, _ = run_analyze(wav, mode="sustain")
    checks = [("exit 0", rc == 0)]
    if rc == 0:
        b = load(out)["modulation"]["beating_hz"]
        checks.append((f"beating={b} in [1.7,2.3]", b is not None and 1.7 <= b <= 2.3))
    run_checks("T7", checks)


def t8_loudness_invariance():
    """T8: same signal at -12 dB -> compare total distance < 0.02."""
    n = int(2.5 * FS)
    saw = normalize(saw_additive(220.0, n, kmax_for(220.0)))
    wa = write_wav("t8_a.wav", fade(saw))
    wb = write_wav("t8_b.wav", fade(saw * (10.0 ** (-12.0 / 20.0))))
    rca, oa, _ = run_analyze(wa, mode="sustain")
    rcb, ob, _ = run_analyze(wb, mode="sustain")
    checks = [("analyze exit 0 x2", rca == 0 and rcb == 0)]
    if rca == 0 and rcb == 0:
        rc, oc, _ = run_compare(oa, ob, _tmp_root / "t8_diff.json")
        checks.append(("compare exit 0", rc == 0))
        if rc == 0:
            total = load(oc)["total_distance"]
            checks.append((f"total_distance={total} < 0.02", total is not None and total < 0.02))
    run_checks("T8", checks)


def t9_stereo_width():
    """T9: mono width 0+/-0.05; 10 ms Haas delay width > 0.3."""
    n = int(2.0 * FS)
    mono = normalize(sine(220.0, n))
    w_mono = write_wav("t9_mono.wav", fade(mono, 10.0, 10.0))
    L = fade(mono, 10.0, 10.0)
    d = int(round(0.010 * FS))
    R = np.zeros(n)
    R[d:] = L[:n - d]
    w_haas = write_wav("t9_haas.wav", np.stack([L, R], axis=1))
    rc1, o1, _ = run_analyze(w_mono, mode="sustain")
    rc2, o2, _ = run_analyze(w_haas, mode="sustain")
    checks = [(f"exit 0 x2 ({rc1},{rc2})", rc1 == 0 and rc2 == 0)]
    if rc1 == 0 and rc2 == 0:
        w1 = load(o1)["stereo"]["width"]
        w2 = load(o2)["stereo"]["width"]
        checks.append((f"mono width={w1} in [-0.05,0.05]", w1 is not None and abs(w1) <= 0.05))
        checks.append((f"haas width={w2} > 0.3", w2 is not None and w2 > 0.3))
    run_checks("T9", checks)


def t10_noise():
    """T10: sine + -20 dB white noise -> larger noise_ratio AND flatness."""
    n = int(2.5 * FS)
    clean = normalize(sine(220.0, n))
    rng = np.random.default_rng(NOISE_SEED)
    noise = rng.standard_normal(n)
    noise *= (0.1 * float(np.sqrt(np.mean(clean ** 2)))) / float(np.std(noise))
    noisy = normalize(clean + noise)
    wc = write_wav("t10_clean.wav", fade(clean))
    wn = write_wav("t10_noisy.wav", fade(noisy))
    rc1, o1, _ = run_analyze(wc, mode="sustain")
    rc2, o2, _ = run_analyze(wn, mode="sustain")
    checks = [(f"exit 0 x2 ({rc1},{rc2})", rc1 == 0 and rc2 == 0)]
    if rc1 == 0 and rc2 == 0:
        sc = load(o1)["spectral"]
        sn = load(o2)["spectral"]
        checks.append((f"noise_ratio noisy {sn['noise_ratio']} > clean {sc['noise_ratio']}",
                       None not in (sn["noise_ratio"], sc["noise_ratio"])
                       and sn["noise_ratio"] > sc["noise_ratio"]))
        checks.append((f"flatness noisy {sn['flatness']} > clean {sc['flatness']}",
                       None not in (sn["flatness"], sc["flatness"])
                       and sn["flatness"] > sc["flatness"]))
    run_checks("T10", checks)


def t11_peak_dbfs():
    """T11: 0.5-amplitude sine -> peak_dbfs = -6.02 +/- 0.1."""
    n = int(1.0 * FS)
    wav = write_wav("t11_half.wav", normalize(sine(220.0, n)))
    rc, out, _ = run_analyze(wav, mode="sustain")
    checks = [("exit 0", rc == 0)]
    if rc == 0:
        pk = load(out)["level"]["peak_dbfs"]
        checks.append((f"peak_dbfs={pk} within [-6.1206,-5.9206]",
                       pk is not None and abs(pk - (-6.0206)) <= 0.1))
    run_checks("T11", checks)


def t12_unavailable():
    """T12: silence / too-short -> exit 3, status=unavailable, no NaN in JSON."""
    checks = []
    sil = write_wav("t12_silence.wav", np.zeros(int(1.0 * FS)))
    short = write_wav("t12_short.wav", normalize(sine(220.0, int(0.2 * FS))))
    for wav, tag in ((sil, "silence"), (short, "short")):
        rc, out, proc = run_analyze(wav)
        checks.append((f"{tag} exit 3 (got {rc})", rc == 3))
        if out and Path(out).exists():
            res = load(out)
            checks.append((f"{tag} status=unavailable", res["meta"]["status"] == "unavailable"))
            checks.append((f"{tag} json no NaN/Inf", json_clean(out)))
    run_checks("T12", checks)


def t13_determinism():
    """T13: same file twice -> byte-identical JSON; auto mode resolves sustain."""
    checks = []
    saw_wav = _tmp_root / "t1_saw.wav"
    vib_wav = _tmp_root / "t6_v40.wav"
    for wav in (saw_wav, vib_wav):
        rc1, o1, _ = run_analyze(wav)  # default mode: auto
        rc2, o2, _ = run_analyze(wav)
        b1 = Path(o1).read_bytes()
        b2 = Path(o2).read_bytes()
        checks.append((f"{Path(wav).name} two runs exit 0", rc1 == 0 and rc2 == 0))
        checks.append((f"{Path(wav).name} byte-identical JSON", b1 == b2))
    if saw_wav.exists():
        rc, o, _ = run_analyze(saw_wav)
        if rc == 0:
            checks.append((f"auto resolves sustain (mode={load(o)['meta']['mode']})",
                           load(o)["meta"]["mode"] == "sustain"))
    run_checks("T13", checks)


def tx_cli_contracts():
    """Extra (beyond card table): usage errors exit 2; unreadable file exit 3."""
    checks = []
    p1 = subprocess.run([sys.executable, str(DESCRIPTORS), "analyze"],
                        capture_output=True, text=True)
    checks.append((f"analyze without wav -> exit 2 (got {p1.returncode})", p1.returncode == 2))
    p2 = subprocess.run([sys.executable, str(DESCRIPTORS), "frobnicate"],
                        capture_output=True, text=True)
    checks.append((f"unknown subcommand -> exit 2 (got {p2.returncode})", p2.returncode == 2))
    p3 = subprocess.run([sys.executable, str(DESCRIPTORS), "analyze",
                         str(_tmp_root / "does_not_exist.wav"),
                         "--out", str(_tmp_root / "tx_missing.json")],
                        capture_output=True, text=True)
    checks.append((f"missing wav -> exit 3 (got {p3.returncode})", p3.returncode == 3))
    if (_tmp_root / "tx_missing.json").exists():
        checks.append(("missing wav -> status unavailable",
                       load(_tmp_root / "tx_missing.json")["meta"]["status"] == "unavailable"))
    run_checks("TX-usage", checks)


ALL_TESTS = [t1_saw_partials, t2_square_odd_even, t3_centroid_order, t4_attack,
             t5_decay, t6_vibrato, t7_beating, t8_loudness_invariance, t9_stereo_width,
             t10_noise, t11_peak_dbfs, t12_unavailable, t13_determinism,
             tx_cli_contracts]


def main():
    try:
        for fn in ALL_TESTS:
            fn()
    finally:
        passed = sum(1 for _, ok, _ in _results if ok)
        total = len(_results)
        print(f"summary: {passed}/{total} checks passed "
              f"({', '.join(t for t, ok, _ in _results if not ok) or 'no failures'})")
        if os.environ.get("TIMBRE_EAR_KEEP") != "1":
            shutil.rmtree(_tmp_root, ignore_errors=True)
    return 0 if all(ok for _, ok, _ in _results) else 1


if __name__ == "__main__":
    sys.exit(main())
