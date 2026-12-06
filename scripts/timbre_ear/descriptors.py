#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""Timbre ear: deterministic timbre descriptors measured from one rendered WAV.

Card 476 TIMBRE-EAR-DESCRIPTORS-1 (experiment tooling; zero stack, numpy+scipy only).
This is the "computational ear" half of the "sculpt a synth patch from a reference
timbre" experiment: it turns a WAV rendered from one and the same note into a
deterministic descriptor vector (schema ``timbre_descriptors.v0``) so a later card
can compare "target vs current" objectively.

Usage:
    python scripts/timbre_ear/descriptors.py analyze <wav> [--mode auto|sustain|phrase] [--out <json>]
    python scripts/timbre_ear/descriptors.py compare <a.json> <b.json> [--out <diff.json>]

Exit codes:
    analyze : 0 usable (status ok|degraded), 3 unavailable (silent/too short/unreadable),
              2 usage error (bad CLI arguments)
    compare : 0 on valid inputs (2 if the inputs are not descriptor JSONs)
    tests   : see test_descriptors.py (card golden samples T1..T13)

Design invariants (card acceptance criteria):
    * Deterministic: identical input file -> byte-identical JSON output (no wall-clock,
      no RNG, no threading-dependent reductions; numpy FFT/pocketfft is deterministic).
    * Fail-closed: a quantity that cannot be measured becomes JSON ``null`` and is listed
      in ``meta.unavailable_reasons``; silent / too-short input exits 3 with
      ``status=unavailable``. NaN/Inf never reach the output (sanitize pass + allow_nan=False).
    * Loudness is not timbre: ``level.*`` is recorded but never enters the compare distance.
"""

from __future__ import annotations

import argparse
import json
import math
import sys
import traceback
from pathlib import Path

import numpy as np
from scipy.io import wavfile
from scipy.signal import find_peaks, hilbert

SCHEMA = "timbre_descriptors.v0"
COMPARE_SCHEMA = "timbre_compare.v0"

# ---------------------------------------------------------------------------
# Compare weight table -- the single place where comparison priorities live.
# Each row: (field path, weight, eps, note). Per-dimension normalized distance:
#     d = |a - b| / max(|a|, |b|, eps)
# i.e. a relative distance with a per-dimension absolute floor ``eps`` so that
# near-zero values (e.g. a suppressed even harmonic) cannot blow the metric up.
# Total distance = weighted mean over dimensions where both sides are non-null.
# If exactly one side is null the dimension counts with distance 1.0 (measurable
# vs unmeasurable is a real difference). If both sides are null it is excluded.
#
# ``level.*`` rows are listed in the report only, with counted=False: loudness is
# not timbre (card T8 requires compare to be invariant to a -12 dB gain change).
# ---------------------------------------------------------------------------
COMPARE_WEIGHTS = [
    ("harmonic.partial_amplitudes", 1.0, 0.02,
     "16 dims, weight applies to each partial. eps=0.02 keeps near-zero partials "
     "from dominating; relative harmonic amplitudes are the core spectral signature"),
    ("harmonic.odd_even_ratio", 1.0, 0.5,
     "odd/even partial amplitude sum ratio; eps=0.5 because the ratio explodes near "
     "a square-like (odd-only) timbre and only coarse agreement is meaningful"),
    ("harmonic.inharmonicity", 1.0, 0.0005,
     "RMS relative detune of partials from exact k*f0; eps=5e-4 (~1 cent) is the "
     "scale of musically audible detune"),
    ("spectral.centroid_hz", 2.0, 20.0,
     "brightness proxy, heavily weighted; eps=20 Hz is ~1% of a 2 kHz centroid"),
    ("spectral.centroid_relative", 2.0, 0.05,
     "centroid/f0, pitch-invariant brightness; eps=0.05 (~a semitone of centroid)"),
    ("spectral.spread_hz", 1.0, 20.0,
     "spectral bandwidth (std around centroid); eps=20 Hz"),
    ("spectral.flatness", 1.0, 0.005,
     "geometric/arithmetic power mean, 0=tonal 1=noisy; eps=0.005"),
    ("spectral.rolloff85_hz", 1.0, 100.0,
     "frequency below which 85% of spectral energy sits; eps=100 Hz"),
    ("spectral.noise_ratio", 2.0, 0.005,
     "energy outside the 16-partial harmonic model / total; heavily weighted "
     "because tonal-vs-noisy is a first-order timbre judgement"),
    ("envelope.attack_ms", 2.0, 2.0,
     "10-90% rise extrapolated to full swing; heavily weighted: attack sharpness "
     "is the most recognisable envelope cue; eps=2 ms"),
    ("envelope.decay_db_per_s", 1.0, 0.5,
     "linear slope of envelope dB after the peak; eps=0.5 dB/s"),
    ("envelope.sustain_level_jitter", 1.0, 0.3,
     "detrended std of envelope dB in the sustain region; eps=0.3 dB"),
    ("modulation.vibrato_rate_hz", 1.0, 0.25,
     "pitch modulation rate; eps=0.25 Hz"),
    ("modulation.vibrato_depth_cents", 1.0, 1.0,
     "pitch modulation depth in cents; eps=1 cent"),
    ("modulation.am_mod_rate_hz", 0.5, 0.25,
     "tremolo rate; half weight: tremolo is often a performance choice rather "
     "than patch identity"),
    ("modulation.am_mod_depth", 0.5, 0.02,
     "relative tremolo depth (0..1); half weight, same reasoning"),
    ("modulation.beating_hz", 1.0, 0.25,
     "closest prominent partial pair <=20 Hz apart (detune/beating); eps=0.25 Hz"),
    ("stereo.width", 2.0, 0.05,
     "1 - inter-channel correlation; heavily weighted: narrow-vs-wide is coarse "
     "but highly salient"),
    ("stereo.side_mid_ratio_db", 1.0, 3.0,
     "10*log10(side energy / mid energy); eps=3 dB ~ just-noticeable level diff"),
]

# Recorded in the compare report but excluded from the distance (see above).
LEVEL_FIELDS = [
    ("level.peak_dbfs", "recorded only: absolute loudness, excluded from timbre distance"),
    ("level.rms_dbfs", "recorded only: average loudness, excluded from timbre distance"),
]

# --- analysis tunables -----------------------------------------------------
MIN_DURATION_S = 0.30      # shorter than this -> unavailable (card T12 "too short")
SILENCE_PEAK_DBFS = -75.0  # peak below this -> unavailable "silent"
N_PARTIALS = 16            # harmonic model order (card schema)
PARTIAL_BAND_REL = 0.35    # per-partial integration band +/-0.35*f0 (covers vibrato
                           # smear of 40 cents at k=16 yet leaves a 0.3*f0 guard gap
                           # against neighbouring partials)
SPEC_FMIN_HZ = 20.0        # spectral statistics band (excludes DC / infra rumble)
SPEC_FMAX_REL_NYQ = 0.999
ENV_SMOOTH_S = 0.002       # envelope smoothing: 2 ms centered boxcar (no group delay)
ACTIVE_THR_DB = -45.0      # active region = envelope above peak-45 dB
DECAY_THR_DB = -35.0       # decay fit stops where envelope falls below peak-35 dB
JITTER_MAX_S = 1.0         # sustain-jitter window length cap
DB_FLOOR = -120.0          # dB floor for envelope/ratio outputs
VIBRATO_MIN_DEPTH_CENTS = 0.5   # below this pitch modulation counts as unmeasurable
AM_MIN_DEPTH_REL = 0.005        # below 0.5% relative AM depth -> unmeasurable
BEATING_MAX_DIFF_HZ = 20.0      # "close partial pair" band for beating detection
BEATING_MIN_DIFF_HZ = 0.3
BEATING_PEAK_THR_DB = -30.0     # spectral peak significance for the pair search
ONSET_HI_DB = -30.0        # note-boundary hysteresis thresholds rel global peak
ONSET_LO_DB = -40.0
PHRASE_MIN_NOTE_S = 0.12   # shorter fragments are not treated as notes
ACTIVE_MIN_S = 0.25        # active region shorter than this: spectrum/harmonics n/a
SPECTRAL_MIN_S = 0.20      # minimum spectral analysis window
FMIN_HZ, FMAX_HZ = 60.0, 5000.0   # f0 search range


# ---------------------------------------------------------------------------
# Small numeric helpers (all deterministic; no RNG anywhere).
# ---------------------------------------------------------------------------

def _moving_avg(x: np.ndarray, length: int) -> np.ndarray:
    """Centered boxcar average with edge replication (zero group delay).

    Implemented via cumulative sums: exact, O(n), works on complex arrays,
    and is bit-deterministic (no FFT rounding path).
    """
    if length < 2:
        return np.array(x, copy=True)
    left = length // 2
    right = length - 1 - left
    xp = np.concatenate((np.full(left, x[0], dtype=x.dtype), x,
                         np.full(right, x[-1], dtype=x.dtype)))
    cs = np.concatenate((np.zeros(1, dtype=x.dtype), np.cumsum(xp)))
    return (cs[length:] - cs[:-length]) / float(length)


def _parabolic(ym: float, y0: float, yp: float) -> float:
    """Vertex offset (in bins) of the parabola through three samples."""
    denom = ym - 2.0 * y0 + yp
    if abs(denom) < 1e-30:
        return 0.0
    d = 0.5 * (ym - yp) / denom
    return float(max(-0.5, min(0.5, d)))


def _band_mask(freqs: np.ndarray, lo: float, hi: float) -> np.ndarray:
    return (freqs >= lo) & (freqs <= hi)


def _power_centroid(freqs: np.ndarray, power: np.ndarray, mask: np.ndarray):
    """Energy-weighted mean frequency inside a band (precise partial locator)."""
    p = power[mask]
    total = float(np.sum(p))
    if total <= 0.0:
        return None
    return float(np.sum(freqs[mask] * p) / total)


def _fit_line(t: np.ndarray, y: np.ndarray):
    """Least-squares line fit -> (value_at_0, slope) or None if degenerate."""
    if len(t) < 3 or np.ptp(t) <= 0.0:
        return None
    tm = float(np.mean(t))
    yc = y - float(np.mean(y))
    denom = float(np.sum((t - tm) ** 2))
    if denom <= 0.0:
        return None
    slope = float(np.sum((t - tm) * yc) / denom)
    intercept = float(np.mean(y) - slope * tm)
    return intercept, slope


def read_wav_normalized(path: Path):
    """Read a WAV into float64 in [-1, 1] scale. Returns (samples [n, ch], fs)."""
    fs, data = wavfile.read(str(path))
    data = np.asarray(data)
    if data.ndim == 1:
        data = data[:, None]
    dt = data.dtype
    if dt == np.uint8:
        samples = (data.astype(np.float64) - 128.0) / 128.0
    elif dt == np.int16:
        samples = data.astype(np.float64) / 32768.0
    elif dt == np.int32:
        # also covers 24-bit PCM, which scipy returns left-justified in int32
        samples = data.astype(np.float64) / 2147483648.0
    else:  # float32 / float64
        samples = data.astype(np.float64)
    return samples, int(fs)


# ---------------------------------------------------------------------------
# Envelope / segmentation
# ---------------------------------------------------------------------------

def envelope_signals(x: np.ndarray, fs: int):
    """Smoothed amplitude envelope (linear + dB) and the active region.

    Envelope = |analytic signal| (Hilbert, reflect-padded to soften edge
    artifacts), then a 2 ms centered boxcar -- a centered filter has no group
    delay, so attack timing stays unbiased. Active region = first-to-last
    crossing of peak-45 dB. First/last (not a contiguous walk) on purpose:
    in sustain mode the input is one note, and internal envelope dips caused
    by beating/tremolo (e.g. two near-unison partials nulling twice a second)
    are part of the note, not note boundaries. Leading/trailing silence is
    still excluded.
    """
    n = len(x)
    pad = min(n // 2, int(0.5 * fs))
    if pad > 0:
        xp = np.concatenate((x[1:pad + 1][::-1], x, x[-pad - 1:-1][::-1]))
    else:
        xp = x
    env = np.abs(hilbert(xp))[pad:pad + n] if pad > 0 else np.abs(hilbert(x))
    smooth_n = max(3, int(round(fs * ENV_SMOOTH_S)) | 1)  # odd length
    env_lin = _moving_avg(env, smooth_n)
    peak = float(np.max(env_lin)) if len(env_lin) else 0.0
    if peak <= 0.0:
        return env_lin, None, None, None, 0.0, None
    env_db = np.maximum(20.0 * np.log10(np.maximum(env_lin, peak * 1e-6)), DB_FLOOR)
    peak_db = float(np.max(env_db))
    thr = peak_db + ACTIVE_THR_DB
    mask = env_db > thr
    if not np.any(mask):
        return env_lin, env_db, None, None, peak, float(peak_db)
    i0 = int(np.argmax(mask))
    i1 = len(mask) - 1 - int(np.argmax(mask[::-1]))
    return env_lin, env_db, i0, i1, peak, float(peak_db)


def onset_times(env_db: np.ndarray, fs: int, a_start: int, a_end: int, peak_db: float):
    """Note boundaries via envelope hysteresis (rise through peak-30 dB).

    Envelope-based rather than spectral-flux based on purpose: for single steady
    notes (the golden-sample regime) it is immune to vibrato-induced spectral
    flux ripple; the known limitation (missed boundaries on strongly decrescendo
    phrases) is documented in the README.
    """
    hi = peak_db + ONSET_HI_DB
    lo = peak_db + ONSET_LO_DB
    onsets = []
    below = True
    for i in range(a_start, a_end + 1):
        v = env_db[i]
        if below:
            if v >= hi:
                onsets.append(i)
                below = False
        elif v < lo:
            below = True
    return onsets


def envelope_block(env_lin: np.ndarray, env_db: np.ndarray, fs: int, reasons: list,
                   decay_thr_db: float = DECAY_THR_DB):
    """Attack / decay / sustain-jitter from the dB envelope.

    attack_ms: linear-fit extrapolation -- find the 10% and 90% crossings of the
    smoothed linear envelope, least-squares fit a line through that segment and
    report peak/slope. For a linear ramp this recovers the exact attack time
    (the 10-90% span alone would systematically underestimate by 20%).
    decay_db_per_s: least-squares slope of envelope dB between peak+5 ms and
    min(peak + 0.6*span, first crossing of peak-35 dB).
    sustain_level_jitter: detrended (linear-fit removed) std of envelope dB over
    the last min(1 s, 35% of span) of the active region, so a pure decay does
    not fake jitter.
    """
    out = {"attack_ms": None, "decay_db_per_s": None, "sustain_level_jitter": None}
    n = len(env_db)
    peak = float(np.max(env_lin))
    peak_db = float(np.max(env_db))
    a_peak = int(np.argmax(env_db))
    mask = env_db > (peak_db + ACTIVE_THR_DB)
    if not np.any(mask):
        reasons.append("active_region_empty")
        return out
    i0 = int(np.argmax(mask))
    i1 = n - 1 - int(np.argmax(mask[::-1]))
    span = (i1 - i0) / fs

    # attack
    thresh = peak * 0.02
    start = i0
    while start <= i1 and env_lin[start] < thresh:
        start += 1
    t10 = None
    for i in range(start, i1 + 1):
        if env_lin[i] >= 0.1 * peak:
            t10 = i
            break
    if t10 is not None:
        t90 = None
        for i in range(t10, i1 + 1):
            if env_lin[i] >= 0.9 * peak:
                t90 = i
                break
        if t90 is not None and t90 > t10:
            seg_t = np.arange(t10, t90 + 1, dtype=np.float64) / fs
            fit = _fit_line(seg_t, env_lin[t10:t90 + 1])
            if fit is not None and fit[1] > 1e-9:
                out["attack_ms"] = 1000.0 * peak / fit[1]
    if out["attack_ms"] is None:
        reasons.append("attack_ramp_not_found")

    # decay
    idx0 = a_peak + int(round(0.005 * fs))
    idx_end = i1 - max(1, int(round(0.001 * fs)))
    below = np.where(env_db[a_peak + 1:i1] < peak_db + decay_thr_db)[0]
    if len(below):
        idx_end = min(idx_end, a_peak + 1 + int(below[0]))
    idx_end = min(idx_end, a_peak + int(round(0.6 * (i1 - i0))))
    if idx_end - idx0 >= max(30, int(round(0.05 * fs))):
        seg_t = np.arange(idx0, idx_end, dtype=np.float64) / fs
        fit = _fit_line(seg_t, env_db[idx0:idx_end])
        if fit is not None:
            out["decay_db_per_s"] = fit[1]
    if out["decay_db_per_s"] is None:
        reasons.append("decay_region_too_short")

    # sustain jitter
    j_len = int(round(min(JITTER_MAX_S, 0.35 * span) * fs))
    j0 = i1 - j_len
    j1 = i1 - max(1, int(round(0.01 * fs)))
    if j1 - j0 >= int(round(0.2 * fs)):
        seg_t = np.arange(j0, j1, dtype=np.float64) / fs
        fit = _fit_line(seg_t, env_db[j0:j1])
        if fit is not None:
            res = env_db[j0:j1] - (fit[0] + fit[1] * seg_t)
            out["sustain_level_jitter"] = float(np.std(res))
    if out["sustain_level_jitter"] is None:
        reasons.append("sustain_region_too_short")
    return out


# ---------------------------------------------------------------------------
# Spectral primitives
# ---------------------------------------------------------------------------

def spectrum_of(x: np.ndarray, fs: int):
    """Hann-windowed rfft of one analysis region.

    Returns (freqs, X, N, sum_w2). Amplitude of an isolated sinusoid is recovered
    by Parseval band integration: A = sqrt(2*sum|X|^2_band / (N*sum(w^2))) --
    bin-alignment independent (no scalloping error), unlike peak-bin reading
    which would cost up to 1.4 dB (15%) for Hann at half-bin offset.
    """
    x = np.asarray(x, dtype=np.float64)
    n = len(x)
    w = np.hanning(n)
    X = np.fft.rfft(x * w)
    freqs = np.fft.rfftfreq(n, d=1.0 / fs)
    return freqs, X, n, float(np.sum(w ** 2))


def spectral_frame_stats(X: np.ndarray, freqs: np.ndarray, fs: int):
    """Centroid / spread / rolloff85 / flatness over [20 Hz, 0.999*Nyquist).

    centroid/spread are magnitude-weighted (|X|); rolloff uses energy
    (|X|^2) cumulative sum; flatness = geometric/arithmetic mean of power with a
    -120 dB floor so exact-zero bins cannot send log to -inf.
    """
    nyq = fs / 2.0
    mask = _band_mask(freqs, SPEC_FMIN_HZ, SPEC_FMAX_REL_NYQ * nyq)
    if not np.any(mask):
        return {}
    f = freqs[mask]
    mag = np.abs(X[mask])
    smag = float(np.sum(mag))
    if smag <= 0.0:
        return {}
    centroid = float(np.sum(f * mag) / smag)
    spread = float(np.sqrt(np.sum((f - centroid) ** 2 * mag) / smag))
    power = mag ** 2
    cum = np.cumsum(power)
    total = float(cum[-1])
    roll = None
    if total > 0.0:
        idx = int(np.searchsorted(cum, 0.85 * total))
        idx = min(idx, len(f) - 1)
        roll = float(f[idx])
    floor = float(np.max(power)) * 1e-12
    geo = math.exp(float(np.mean(np.log(np.maximum(power, floor)))))
    arith = float(np.mean(power))
    flat = geo / arith if arith > 0.0 else None
    return {"centroid_hz": centroid, "spread_hz": spread,
            "rolloff85_hz": roll, "flatness": flat}


def estimate_f0(x: np.ndarray, fs: int):
    """Autocorrelation pitch estimate, parabolic-refined.

    Autocorrelation (via FFT) is used because it is phase- and polarity-agnostic
    and locks onto the true period for harmonic signals; the search range
    [60, 5000] Hz covers the instrument register this ear targets.
    """
    x = x - float(np.mean(x))
    n = len(x)
    rms = float(np.sqrt(np.mean(x ** 2)))
    if rms < 1e-9:
        return None
    nfft = 1 << (2 * n - 1).bit_length()
    spec = np.fft.rfft(x, nfft)
    ac = np.fft.irfft(spec * np.conj(spec), nfft)[:n]
    if ac[0] <= 0.0:
        return None
    ac = ac / ac[0]
    lag_lo = max(2, int(math.ceil(fs / FMAX_HZ)))
    lag_hi = min(n - 2, int(math.floor(fs / FMIN_HZ)))
    if lag_hi <= lag_lo + 1:
        return None
    seg = ac[lag_lo:lag_hi + 1]
    peaks, _ = find_peaks(seg)
    if len(peaks) == 0:
        return None
    best = int(peaks[int(np.argmax(seg[peaks]))])
    if 0 < best < len(seg) - 1:
        d = _parabolic(seg[best - 1], seg[best], seg[best + 1])
        lag = lag_lo + best + d
    else:
        lag = lag_lo + best
    if lag <= 0:
        return None
    return fs / float(lag)


def refine_f0(X: np.ndarray, freqs: np.ndarray, f0_ac: float):
    """Refine f0 as the power centroid of the band +/-0.35*f0 around the
    autocorrelation estimate (sub-Hz accurate for clean tones; for vibrato the
    smear is symmetric so the centroid stays at the carrier)."""
    if f0_ac is None:
        return None
    mask = _band_mask(freqs, f0_ac * (1.0 - PARTIAL_BAND_REL),
                      f0_ac * (1.0 + PARTIAL_BAND_REL))
    c = _power_centroid(freqs, np.abs(X) ** 2, mask) if np.any(mask) else None
    return c if c is not None else f0_ac


def harmonic_block(X: np.ndarray, freqs: np.ndarray, fs: int, n: int, sum_w2: float,
                   f0: float, reasons: list):
    """16-partial harmonic model: amplitudes, odd/even ratio, inharmonicity,
    and the residual (noise) ratio.

    partial amplitudes: Parseval band integration over +/-0.35*f0 around k*f0
    (energy-conserving, vibrato-tolerant, exact for isolated partials).
    partial frequency: power centroid inside the same band -> drives the
    inharmonicity measure (RMS of A_k-weighted relative detune (f_k - k*f0)/(k*f0)).
    odd_even_ratio: amplitude-sum ratio capped at 1e4 when even partials sit at
    the leakage floor (a capped finite value beats an infinite one).
    noise_ratio: (total band energy - sum of partial band energies) / total.
    """
    nyq_hi = SPEC_FMAX_REL_NYQ * fs / 2.0
    half = PARTIAL_BAND_REL * f0  # +/-0.35*f0 around k*f0 (absolute, not relative
                                  # to k*f0, otherwise high-k bands swallow neighbours)
    amps, fks = [], []
    band_e = []
    for k in range(1, N_PARTIALS + 1):
        lo = max(1.0, k * f0 - half)
        hi = min(nyq_hi, k * f0 + half)
        if hi <= lo:
            amps.append(None)
            fks.append(None)
            band_e.append(0.0)
            continue
        mask = _band_mask(freqs, lo, hi)
        if not np.any(mask):
            amps.append(None)
            fks.append(None)
            band_e.append(0.0)
            continue
        e = float(np.sum(np.abs(X[mask]) ** 2))
        band_e.append(e)
        a = math.sqrt(max(0.0, 2.0 * e / (n * sum_w2)))
        amps.append(a)
        fks.append(_power_centroid(freqs, np.abs(X) ** 2, mask))
    measured = [a for a in amps if a is not None]
    a_max = max(measured) if measured else 0.0
    rel = [(a / a_max) if a is not None else None for a in amps]
    if a_max <= 0.0:
        reasons.append("no_partials_above_floor")

    odd_even = None
    odd_sum = sum(a for k, a in enumerate(amps, start=1) if k % 2 == 1 and a is not None)
    even_sum = sum(a for k, a in enumerate(amps, start=1) if k % 2 == 0 and a is not None)
    if odd_sum > 0.0:
        # cap: denominator floored at 1e-4*odd_sum keeps the ratio finite (<=1e4)
        odd_even = odd_sum / max(even_sum, 1e-4 * odd_sum)

    inharm_num = 0.0
    inharm_den = 0.0
    for k, (a, fk) in enumerate(zip(amps, fks), start=1):
        if a is None or fk is None:
            continue
        d = (fk - k * f0) / (k * f0)
        inharm_num += (a ** 2) * d * d
        inharm_den += a ** 2
    inharmonicity = math.sqrt(inharm_num / inharm_den) if inharm_den > 0.0 else None
    if inharmonicity is None:
        reasons.append("inharmonicity_needs_measured_partials")

    noise_ratio = None
    band_total_mask = _band_mask(freqs, SPEC_FMIN_HZ, nyq_hi)
    e_total = float(np.sum(np.abs(X[band_total_mask]) ** 2)) if np.any(band_total_mask) else 0.0
    if e_total > 0.0:
        noise_ratio = max(0.0, (e_total - sum(band_e)) / e_total)

    return {
        "partial_amplitudes": rel,
        "odd_even_ratio": odd_even,
        "inharmonicity": inharmonicity,
    }, noise_ratio


def beating_hz(X: np.ndarray, freqs: np.ndarray, reasons: list):
    """Closest significant partial pair (|df| <= 20 Hz) -> beating rate.

    Rationale: beating from two near-unison partials (detune, or AM sidebands)
    shows up as two spectral ridges closer than any harmonic spacing; peak-pair
    differences are robust where envelope analysis would confuse beating with
    tremolo. Peaks must exceed -30 dB of the maximum (Hann's first sidelobe is
    -31.5 dB, so pure leakage cannot pass).
    """
    mag = np.abs(X)
    if len(mag) < 8 or float(np.max(mag)) <= 0.0:
        reasons.append("beating_spectrum_empty")
        return None
    thr = float(np.max(mag)) * (10.0 ** (BEATING_PEAK_THR_DB / 20.0))
    peaks, _ = find_peaks(mag, height=thr, prominence=thr * 0.5, distance=3)
    if len(peaks) < 2:
        reasons.append("beating_no_close_partial_pair")
        return None
    df = float(freqs[1] - freqs[0])
    pf = []
    for i in peaks:
        d = _parabolic(mag[i - 1], mag[i], mag[i + 1]) if 0 < i < len(mag) - 1 else 0.0
        pf.append((float(freqs[i] + d * df), float(mag[i])))
    best = None
    best_score = -1.0
    for i in range(len(pf)):
        for j in range(i + 1, len(pf)):
            diff = abs(pf[i][0] - pf[j][0])
            if BEATING_MIN_DIFF_HZ <= diff <= BEATING_MAX_DIFF_HZ:
                score = min(pf[i][1], pf[j][1])
                if score > best_score:
                    best_score = score
                    best = diff
    if best is None:
        reasons.append("beating_no_close_partial_pair")
        return None
    return best


# ---------------------------------------------------------------------------
# Modulation (vibrato / tremolo) via heterodyne tracking
# ---------------------------------------------------------------------------

def _heterodyne_fundamental(x: np.ndarray, fs: int, f0: float):
    """Complex envelope of the fundamental: analytic signal (Hilbert) times
    exp(-j*2*pi*f0*t), boxcar-averaged over exactly 4 periods.

    Why the analytic signal: heterodyning the *real* signal leaves a conjugate
    image at -(fc+f0) whose FM sidebands sit a mere few Hz beside the boxcar's
    narrow nulls and leak back as ~kHz phase ripple (observed as a 2x inflated
    vibrato swing). The analytic signal has no negative frequencies, so the
    image does not exist. The 4-period boxcar then has spectral zeros at
    k*f0, suppressing all other harmonics ~70 dB; what remains is the
    fundamental's slowly rotating phasor whose phase carries the FM (vibrato)
    and whose magnitude carries the AM (tremolo)."""
    length = max(9, int(round(4.0 * fs / f0)))
    pad = min(len(x) // 2, int(0.5 * fs))
    if pad > 4:
        xa = np.concatenate((x[1:pad + 1][::-1], x, x[-pad - 1:-1][::-1]))
        t = np.arange(len(xa), dtype=np.float64) / fs
        an = hilbert(xa) * np.exp(-2j * np.pi * f0 * t)
        c = _moving_avg(an, length)
        return c[pad:pad + len(x)], length
    t = np.arange(len(x), dtype=np.float64) / fs
    an = hilbert(x) * np.exp(-2j * np.pi * f0 * t)
    return _moving_avg(an, length), length


def _modulation_rate_and_depth(sig: np.ndarray, fs: int, lo: float, hi: float):
    """Dominant modulation rate in [lo, hi] Hz plus its coherent amplitude.

    Rate: FFT peak of the (Hann-windowed, 4x zero-padded) detrended signal,
    parabolic-refined. Depth: coherent projection at that rate,
    2*|sum(sig*w*exp(-j*2*pi*f*t))| / sum(w) -- exact for a clean sinusoid and
    robust to the slow decay trend, which the linear detrend removes first.
    """
    sig = np.asarray(sig, dtype=np.float64)
    m = float(np.mean(sig))
    sig = sig - m
    t = np.arange(len(sig), dtype=np.float64) / fs
    fit = _fit_line(t, sig)
    if fit is not None:
        sig = sig - (fit[0] + fit[1] * t)
    w = np.hanning(len(sig))
    nfft = 4 * len(sig)
    Z = np.fft.rfft(sig * w, nfft)
    fr = np.fft.rfftfreq(nfft, d=1.0 / fs)
    mask = _band_mask(fr, lo, hi)
    if not np.any(mask):
        return None, None
    idxs = np.where(mask)[0]
    zm = np.abs(Z[mask])
    k = int(np.argmax(zm))
    i = int(idxs[k])
    d = _parabolic(abs(Z[i - 1]), abs(Z[i]), abs(Z[i + 1])) if 0 < i < len(Z) - 1 else 0.0
    rate = float(fr[i] + d * (fr[1] - fr[0]))
    proj = np.sum(sig * w * np.exp(-2j * np.pi * rate * t))  # complex on purpose
    depth = 2.0 * abs(proj) / float(np.sum(w))
    return rate, depth


def modulation_block(x: np.ndarray, fs: int, f0: float, reasons: list):
    """Vibrato from the tracked instantaneous frequency; tremolo from the
    tracked envelope magnitude."""
    out = {"vibrato_rate_hz": None, "vibrato_depth_cents": None,
           "am_mod_rate_hz": None, "am_mod_depth": None}
    if f0 is None or f0 <= 0 or len(x) < int(1.2 * fs / f0) * 4 + 16:
        reasons.append("modulation_region_too_short")
        return out
    c, length = _heterodyne_fundamental(x, fs, f0)
    trim = min(length * 2, len(c) // 4)  # drop filter/edge-affected borders
    c = c[trim:len(c) - trim]
    if len(c) < int(round(0.5 * fs)):
        reasons.append("modulation_region_too_short")
        return out

    # --- vibrato: phase derivative of the fundamental phasor -> f0(t) ---
    phase = np.unwrap(np.angle(c))
    f_inst = f0 + np.gradient(phase) * fs / (2.0 * np.pi)
    # Physical-plausibility clamp: vibrato beyond ~2 semitones is not vibrato.
    # This also neutralises phase-unwrap spikes where the tracked phasor passes
    # near zero (deep beating), which would otherwise read as absurd pitch jumps.
    dev = f_inst - f0
    lim = 0.12 * f0
    n_clipped = int(np.sum(np.abs(dev) > lim))
    if n_clipped > 0.01 * len(dev):
        reasons.append("vibrato_tracking_unreliable")
        return out
    f_inst = f0 + np.clip(dev, -lim, lim)
    step = max(1, int(round(fs * 0.002)))  # 2 ms trajectory sampling
    traj = f_inst[::step]
    f_med = float(np.median(traj))
    if f_med <= 0:
        reasons.append("vibrato_tracking_failed")
        return out
    cents = 1200.0 * np.log2(traj / f_med)
    rate, depth = _modulation_rate_and_depth(cents, fs / step, 0.4, 16.0)
    if depth is not None and depth >= VIBRATO_MIN_DEPTH_CENTS:
        out["vibrato_rate_hz"] = rate
        out["vibrato_depth_cents"] = float(depth)
    else:
        # honest zero: report the residual as depth (< floor), rate as null
        if depth is not None:
            out["vibrato_depth_cents"] = float(depth)
        reasons.append("vibrato_below_floor")

    # --- tremolo: magnitude of the fundamental phasor ---
    e = np.abs(c)
    e_mean = float(np.mean(e))
    if e_mean > 1e-12:
        rate_a, depth_a = _modulation_rate_and_depth(e, fs, 0.4, 20.0)
        if depth_a is not None and depth_a / e_mean >= AM_MIN_DEPTH_REL:
            out["am_mod_rate_hz"] = rate_a
            out["am_mod_depth"] = float(depth_a / e_mean)
        else:
            reasons.append("am_mod_below_floor")
    else:
        reasons.append("am_mod_below_floor")
    return out


# ---------------------------------------------------------------------------
# Stereo / level
# ---------------------------------------------------------------------------

def stereo_block(L: np.ndarray, R: np.ndarray, reasons: list):
    """width = 1 - Pearson correlation(L, R); side/mid energy ratio in dB.

    Mono input is expanded to dual-mono (L=R) upstream: by definition a mono
    render has zero stereo width (card T9 expects width ~ 0 for mono). The
    side/mid ratio is floored at -120 dB so an exactly-mono render stays finite.
    """
    out = {"width": None, "side_mid_ratio_db": None}
    sl, sr = float(np.std(L)), float(np.std(R))
    scale = max(float(np.max(np.abs(L))), float(np.max(np.abs(R))), 1e-30)
    if sl < 1e-12 * scale or sr < 1e-12 * scale:
        reasons.append("constant_channel")
        return out
    lc = L - float(np.mean(L))
    rc = R - float(np.mean(R))
    corr = float(np.sum(lc * rc) / math.sqrt(float(np.sum(lc * lc)) * float(np.sum(rc * rc))))
    corr = max(-1.0, min(1.0, corr))
    out["width"] = 1.0 - corr
    mid = 0.5 * (L + R)
    side = 0.5 * (L - R)
    e_mid = float(np.sum(mid ** 2))
    e_side = float(np.sum(side ** 2))
    if e_mid > 0.0:
        ratio = (e_side + 1e-12 * e_mid) / e_mid
        out["side_mid_ratio_db"] = max(DB_FLOOR, 10.0 * math.log10(ratio))
    else:
        reasons.append("mid_channel_silent")
    return out


def level_block(samples: np.ndarray):
    peak = float(np.max(np.abs(samples)))
    rms = float(np.sqrt(np.mean(samples ** 2)))
    return {
        "peak_dbfs": 20.0 * math.log10(peak) if peak > 0.0 else None,
        "rms_dbfs": 20.0 * math.log10(rms) if rms > 0.0 else None,
    }


# ---------------------------------------------------------------------------
# Sustain / phrase analysis
# ---------------------------------------------------------------------------

def analyze_sustain(mono: np.ndarray, L: np.ndarray, R: np.ndarray, fs: int, reasons: list):
    """Full descriptor set for one note (the golden-sample main object)."""
    env_lin, env_db, i0, i1, _pk, _pdb = envelope_signals(mono, fs)
    groups = {
        "harmonic": {"partial_amplitudes": [None] * N_PARTIALS,
                     "odd_even_ratio": None, "inharmonicity": None},
        "spectral": {"centroid_hz": None, "centroid_relative": None, "spread_hz": None,
                     "flatness": None, "rolloff85_hz": None, "noise_ratio": None},
        "envelope": {"attack_ms": None, "decay_db_per_s": None, "sustain_level_jitter": None},
        "modulation": {"vibrato_rate_hz": None, "vibrato_depth_cents": None,
                       "am_mod_rate_hz": None, "am_mod_depth": None, "beating_hz": None},
        "stereo": stereo_block(L, R, reasons),
        "level": level_block(mono),
    }
    if env_db is None:
        reasons.append("envelope_peak_zero")
        return groups, None
    if env_lin is None:
        reasons.append("envelope_peak_zero")
        return groups, None

    envb = envelope_block(env_lin, env_db, fs, reasons)
    groups["envelope"].update(envb)

    span_s = (i1 - i0) / fs
    if span_s < ACTIVE_MIN_S:
        reasons.append("active_region_too_short")
        return groups, None

    s0 = i0 + int(round(0.2 * (i1 - i0)))
    s1 = i0 + int(round(0.8 * (i1 - i0)))
    if s1 - s0 < int(round(SPECTRAL_MIN_S * fs)):
        s0, s1 = i0, i1
    if s1 - s0 < int(round(SPECTRAL_MIN_S * fs)):
        reasons.append("spectral_region_too_short")
        return groups, None

    x_spec = mono[s0:s1]
    freqs, X, n, sum_w2 = spectrum_of(x_spec, fs)
    stats = spectral_frame_stats(X, freqs, fs)
    groups["spectral"].update({k: stats.get(k) for k in
                               ("centroid_hz", "spread_hz", "rolloff85_hz", "flatness")})

    f0_ac = estimate_f0(x_spec, fs)
    f0 = refine_f0(X, freqs, f0_ac)
    if f0 is None:
        reasons.append("f0_not_found")
    else:
        groups["spectral"]["centroid_relative"] = groups["spectral"]["centroid_hz"] / f0
        harm, noise_ratio = harmonic_block(X, freqs, fs, n, sum_w2, f0, reasons)
        groups["harmonic"].update(harm)
        if noise_ratio is not None:
            groups["spectral"]["noise_ratio"] = noise_ratio
        else:
            reasons.append("noise_ratio_unavailable")
        groups["modulation"].update(modulation_block(x_spec, fs, f0, reasons))

    b = beating_hz(X, freqs, reasons)
    groups["modulation"]["beating_hz"] = b
    return groups, f0


def analyze_phrase(mono: np.ndarray, L: np.ndarray, R: np.ndarray, fs: int, reasons: list):
    """Multi-note aggregation (card: phrase mode only does aggregate statistics).

    Per note (envelope-hysteresis boundaries): local envelope features; per
    60 ms/20 ms frame: spectral shape features -> median into the main fields,
    quartiles into ``meta.phrase_stats``. Harmonic profile and modulation come
    from the longest note (only stable place to measure a partial model).
    Stereo and level remain global.
    """
    env_lin, env_db, i0, i1, _pk, peak_db = envelope_signals(mono, fs)
    groups = {
        "harmonic": {"partial_amplitudes": [None] * N_PARTIALS,
                     "odd_even_ratio": None, "inharmonicity": None},
        "spectral": {"centroid_hz": None, "centroid_relative": None, "spread_hz": None,
                     "flatness": None, "rolloff85_hz": None, "noise_ratio": None},
        "envelope": {"attack_ms": None, "decay_db_per_s": None, "sustain_level_jitter": None},
        "modulation": {"vibrato_rate_hz": None, "vibrato_depth_cents": None,
                       "am_mod_rate_hz": None, "am_mod_depth": None, "beating_hz": None},
        "stereo": stereo_block(L, R, reasons),
        "level": level_block(mono),
    }
    phrase_stats = {}
    if env_db is None:
        reasons.append("envelope_peak_zero")
        return groups, phrase_stats, None

    onsets = onset_times(env_db, fs, i0, i1, peak_db)
    bounds = [i0] + onsets + [i1]
    min_note = int(round(PHRASE_MIN_NOTE_S * fs))
    notes = [(bounds[i], bounds[i + 1]) for i in range(len(bounds) - 1)
             if bounds[i + 1] - bounds[i] >= min_note]
    if len(notes) < 2:
        # forced phrase mode on a single-note render: fall back to the full
        # sustain analysis instead of emitting an empty aggregate
        reasons.append("phrase_fallback_single_note")
        groups_s, f0_s = analyze_sustain(mono, L, R, fs, reasons)
        return groups_s, None, f0_s

    phrase_stats["notes"] = len(notes)
    phrase_stats["note_durations_s"] = [(b - a) / fs for a, b in notes]

    frame_feats = {"centroid_hz": [], "spread_hz": [], "flatness": [], "rolloff85_hz": []}
    attacks, decays, jitters = [], [], []
    win = int(round(0.06 * fs))
    hop = int(round(0.02 * fs))

    # longest note carries the harmonic profile and the modulation estimates
    longest = max(notes, key=lambda ab: ab[1] - ab[0])

    for (a, b) in notes:
        seg = mono[a:b]
        if len(seg) < win:
            continue
        ev_lin, ev_db, n_i0, n_i1, _p, _pd = envelope_signals(seg, fs)
        if ev_db is not None:
            local_reasons: list = []
            eb = envelope_block(ev_lin, ev_db, fs, local_reasons, decay_thr_db=-25.0)
            if eb["attack_ms"] is not None:
                attacks.append(eb["attack_ms"])
            if eb["decay_db_per_s"] is not None:
                decays.append(eb["decay_db_per_s"])
            if eb["sustain_level_jitter"] is not None:
                jitters.append(eb["sustain_level_jitter"])
        for f0i in range(a, b - win, hop):
            freqs_f, X_f, n_f, sw2_f = spectrum_of(mono[f0i:f0i + win], fs)
            st = spectral_frame_stats(X_f, freqs_f, fs)
            for k in frame_feats:
                if st.get(k) is not None:
                    frame_feats[k].append(st[k])

    # aggregate per-frame features: median -> main fields, quartiles -> phrase_stats
    for k, arr in frame_feats.items():
        if arr:
            q25, q50, q75 = (float(v) for v in np.percentile(np.array(arr), [25, 50, 75]))
            groups["spectral"][k] = q50
            phrase_stats["spectral." + k] = {"p25": q25, "p50": q50, "p75": q75}
        else:
            reasons.append("phrase_frames_empty:" + k)

    for field, arr in (("attack_ms", attacks), ("decay_db_per_s", decays),
                       ("sustain_level_jitter", jitters)):
        if arr:
            groups["envelope"][field] = float(np.median(np.array(arr)))
            phrase_stats["envelope." + field] = float(np.median(np.array(arr)))
        else:
            reasons.append("phrase_envelope_missing:" + field)

    # harmonic profile + modulation from the longest (most stable) note
    a, b = longest
    x_note = mono[a:b]
    freqs, X, n, sum_w2 = spectrum_of(x_note, fs)
    f0_ac = estimate_f0(x_note, fs)
    f0 = refine_f0(X, freqs, f0_ac)
    if f0 is None:
        reasons.append("f0_not_found")
    else:
        harm, noise_ratio = harmonic_block(X, freqs, fs, n, sum_w2, f0, reasons)
        groups["harmonic"].update(harm)
        if noise_ratio is not None:
            groups["spectral"]["noise_ratio"] = noise_ratio
        if groups["spectral"]["centroid_hz"] is not None:
            groups["spectral"]["centroid_relative"] = groups["spectral"]["centroid_hz"] / f0
        groups["modulation"].update(modulation_block(x_note, fs, f0, reasons))
    groups["modulation"]["beating_hz"] = beating_hz(X, freqs, reasons)
    return groups, phrase_stats, f0


# ---------------------------------------------------------------------------
# Result assembly, sanitize, JSON
# ---------------------------------------------------------------------------

def _empty_meta(path_str: str, requested_mode: str):
    return {
        "file": path_str,
        "mode": None,
        "requested_mode": requested_mode,
        "duration_s": None,
        "sample_rate": None,
        "channels": None,
        "status": "unavailable",
        "unavailable_reasons": [],
    }


def _null_groups():
    return {
        "harmonic": {"partial_amplitudes": [None] * N_PARTIALS,
                     "odd_even_ratio": None, "inharmonicity": None},
        "spectral": {"centroid_hz": None, "centroid_relative": None, "spread_hz": None,
                     "flatness": None, "rolloff85_hz": None, "noise_ratio": None},
        "envelope": {"attack_ms": None, "decay_db_per_s": None, "sustain_level_jitter": None},
        "modulation": {"vibrato_rate_hz": None, "vibrato_depth_cents": None,
                       "am_mod_rate_hz": None, "am_mod_depth": None, "beating_hz": None},
        "stereo": {"width": None, "side_mid_ratio_db": None},
        "level": {"peak_dbfs": None, "rms_dbfs": None},
    }


def _sanitize(obj, reasons: list, path: str = ""):
    """Fail-closed final gate: any non-finite float becomes null and is logged.
    Deterministic traversal order (dict insertion order)."""
    if isinstance(obj, dict):
        return {k: _sanitize(v, reasons, f"{path}.{k}" if path else k)
                for k, v in obj.items()}
    if isinstance(obj, (list, tuple)):
        return [_sanitize(v, reasons, f"{path}[{i}]") for i, v in enumerate(obj)]
    if isinstance(obj, bool) or obj is None or isinstance(obj, str):
        return obj
    if isinstance(obj, (int, np.integer)):
        return int(obj)
    if isinstance(obj, (float, np.floating)):
        v = float(obj)
        if math.isnan(v) or math.isinf(v):
            reasons.append(f"nonfinite:{path}")
            return None
        return v
    return str(obj)


def _dump_json(obj, out_path):
    """Byte-deterministic JSON: fixed indent, sorted-free (insertion order),
    explicit \n newlines, UTF-8 bytes. allow_nan=False is the last-resort gate."""
    text = json.dumps(obj, indent=2, ensure_ascii=True, allow_nan=False) + "\n"
    if out_path is None:
        sys.stdout.write(text)
    else:
        Path(out_path).write_bytes(text.encode("utf-8"))


def _set_status(result: dict):
    reasons = result["meta"]["unavailable_reasons"]
    if result["meta"]["status"] != "unavailable":
        result["meta"]["status"] = "degraded" if reasons else "ok"
    return result


def _unavailable_output(wav_path, requested_mode, reasons, fs=None, duration=None,
                        channels=None):
    result = {
        "schema": SCHEMA,
        "meta": _empty_meta(str(wav_path), requested_mode),
        "harmonic": _null_groups()["harmonic"],
        "spectral": _null_groups()["spectral"],
        "envelope": _null_groups()["envelope"],
        "modulation": _null_groups()["modulation"],
        "stereo": _null_groups()["stereo"],
        "level": _null_groups()["level"],
    }
    result["meta"]["sample_rate"] = fs
    result["meta"]["duration_s"] = duration
    result["meta"]["channels"] = channels
    result["meta"]["unavailable_reasons"] = list(reasons)
    return _sanitize(result, result["meta"]["unavailable_reasons"])


# ---------------------------------------------------------------------------
# compare
# ---------------------------------------------------------------------------

def _iter_weight_rows():
    """Expand the weight table to concrete (name, weight, eps, note) rows.
    partial_amplitudes expands to 16 indexed dimensions."""
    for name, w, eps, note in COMPARE_WEIGHTS:
        if name == "harmonic.partial_amplitudes":
            for i in range(N_PARTIALS):
                yield f"harmonic.partial_amplitudes[{i}]", w, eps, note
        else:
            yield name, w, eps, note


def _get_field(desc: dict, name: str):
    group, _, field = name.partition(".")
    if field.endswith("]"):
        field = field[:field.index("[")]
        idx = int(name[name.index("[") + 1:name.index("]")])
        arr = desc.get(group, {}).get(field, None)
        if isinstance(arr, list) and 0 <= idx < len(arr):
            return arr[idx]
        return None
    return desc.get(group, {}).get(field, None)


def compare_descriptors(a: dict, b: dict, path_a: str, path_b: str):
    dims = []
    total_w = 0.0
    total_wd = 0.0
    for name, w, eps, note in _iter_weight_rows():
        va = _get_field(a, name)
        vb = _get_field(b, name)
        if va is None and vb is None:
            d = None
            counted = False
        elif va is None or vb is None:
            d = 1.0
            counted = True
        else:
            d = abs(float(va) - float(vb)) / max(abs(float(va)), abs(float(vb)), eps)
            counted = True
        if counted:
            total_w += w
            total_wd += w * d
        dims.append({
            "name": name, "weight": w, "eps": eps, "note": note,
            "value_a": va, "value_b": vb, "distance": d, "counted": counted,
        })
    for name, note in LEVEL_FIELDS:
        group, _, field = name.partition(".")
        dims.append({
            "name": name, "weight": 0.0, "eps": None, "note": note,
            "value_a": a.get(group, {}).get(field), "value_b": b.get(group, {}).get(field),
            "distance": None, "counted": False,
        })
    total = (total_wd / total_w) if total_w > 0.0 else None
    return {
        "schema": COMPARE_SCHEMA,
        "a": path_a,
        "b": path_b,
        "total_distance": total,
        "counted_weight": total_w,
        "dimensions": dims,
    }


# ---------------------------------------------------------------------------
# CLI commands
# ---------------------------------------------------------------------------

def cmd_analyze(args) -> int:
    wav_path = Path(args.wav)
    requested = args.mode
    try:
        samples, fs = read_wav_normalized(wav_path)
    except Exception as exc:  # unreadable / missing -> unavailable (fail-closed)
        out = _unavailable_output(wav_path, requested, [f"wav_unreadable:{exc}"])
        _dump_json(out, args.out)
        return 3

    n = samples.shape[0]
    duration = n / float(fs)
    channels = int(samples.shape[1])
    mono = samples.mean(axis=1)
    peak = float(np.max(np.abs(samples)))

    if duration < MIN_DURATION_S:
        out = _unavailable_output(wav_path, requested,
                                 [f"too_short:duration {duration:.3f}s < {MIN_DURATION_S:.2f}s"],
                                 fs=fs, duration=duration, channels=channels)
        _dump_json(out, args.out)
        return 3
    if peak <= 0.0 or 20.0 * math.log10(peak) < SILENCE_PEAK_DBFS:
        out = _unavailable_output(wav_path, requested, ["silent_input"],
                                 fs=fs, duration=duration, channels=channels)
        _dump_json(out, args.out)
        return 3

    reasons: list = []
    try:
        L = samples[:, 0] if channels >= 2 else mono
        R = samples[:, 1] if channels >= 2 else mono

        mode = requested
        phrase_stats = None
        if mode == "auto":
            env_lin, env_db, i0, i1, _pk, peak_db = envelope_signals(mono, fs)
            n_on = len(onset_times(env_db, fs, i0, i1, peak_db)) if env_db is not None else 0
            mode = "sustain" if n_on <= 1 else "phrase"
        if mode == "phrase":
            groups, phrase_stats, _f0 = analyze_phrase(mono, L, R, fs, reasons)
        else:
            groups, _f0 = analyze_sustain(mono, L, R, fs, reasons)
    except Exception as exc:
        traceback.print_exc(file=sys.stderr)
        out = _unavailable_output(wav_path, requested, [f"internal_error:{exc}"],
                                 fs=fs, duration=duration, channels=channels)
        _dump_json(out, args.out)
        return 3

    meta = {
        "file": str(wav_path),
        "mode": mode,
        "requested_mode": requested,
        "duration_s": duration,
        "sample_rate": fs,
        "channels": channels,
        "status": None,
        "unavailable_reasons": [],
    }
    result = {"schema": SCHEMA, "meta": meta}
    for g in ("harmonic", "spectral", "envelope", "modulation", "stereo", "level"):
        result[g] = groups[g]
    if phrase_stats is not None:
        meta["phrase_stats"] = phrase_stats
    result = _sanitize(result, reasons)
    # _sanitize rebuilds dicts, so re-attach the (possibly extended) reason list
    # to the *rebuilt* meta, then derive the status from it.
    result["meta"]["unavailable_reasons"] = reasons
    _set_status(result)
    _dump_json(result, args.out)
    return 0


def _load_descriptor(path_str: str):
    try:
        with open(path_str, "r", encoding="utf-8") as fh:
            obj = json.load(fh)
    except Exception as exc:
        raise ValueError(f"cannot read {path_str}: {exc}")
    if not isinstance(obj, dict) or "schema" not in obj:
        raise ValueError(f"{path_str} is not a descriptor JSON (no schema field)")
    for g in ("harmonic", "spectral", "envelope", "modulation", "stereo", "level"):
        if not isinstance(obj.get(g), dict):
            raise ValueError(f"{path_str} is not a descriptor JSON (missing group {g})")
    return obj


def cmd_compare(args) -> int:
    try:
        a = _load_descriptor(args.a)
        b = _load_descriptor(args.b)
    except ValueError as exc:
        print(f"error: {exc}", file=sys.stderr)
        return 2
    result = compare_descriptors(a, b, str(args.a), str(args.b))
    result = _sanitize(result, [])
    _dump_json(result, args.out)
    return 0


def build_parser():
    p = argparse.ArgumentParser(
        prog="descriptors.py",
        description="Timbre descriptors from one rendered WAV (card 476).")
    sub = p.add_subparsers(dest="command")
    pa = sub.add_parser("analyze", help="measure descriptors of a WAV")
    pa.add_argument("wav", help="input WAV (any PCM/float layout scipy reads)")
    pa.add_argument("--mode", choices=["auto", "sustain", "phrase"], default="auto",
                    help="sustain=single note (golden-sample object); phrase=multi-note "
                         "aggregates; auto=pick by note-boundary count")
    pa.add_argument("--out", default=None, help="output JSON path (default: stdout)")
    pc = sub.add_parser("compare", help="compare two descriptor JSONs")
    pc.add_argument("a")
    pc.add_argument("b")
    pc.add_argument("--out", default=None, help="output diff JSON path (default: stdout)")
    return p


def main(argv=None) -> int:
    parser = build_parser()
    args = parser.parse_args(argv)
    if args.command == "analyze":
        return cmd_analyze(args)
    if args.command == "compare":
        return cmd_compare(args)
    parser.print_usage(sys.stderr)
    return 2


if __name__ == "__main__":
    sys.exit(main())
