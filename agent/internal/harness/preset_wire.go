package harness

// preset_wire.go — SRC-PRESET-CHAT-WIRE-1 (461): harness-side assembly of the
// instrument-preset tool face. The 384 timbre demo proved the instrument
// machines (agent/internal/instruments: GM 128 word table + Surge XT 624
// factory index + class semantics) were consumed only by the template builder
// path and never wired into the chat capability surface — the agent honestly
// reported "no tool to enumerate/switch Surge presets". This file closes that
// gap with three agent-local commands (registered in tools/catalog.go,
// dispatched from invokeLocal):
//
//	preset_list    preset.list    — class/keyword/category enumeration over
//	                              the read-only FactoryIndex (FilterByClass),
//	                              degrade semantics inherited from the
//	                              instruments package (fail-honest).
//	preset_load    preset.load    — the 459 runtime transcription channel:
//	                              get_plugin_parameters → typed write plan
//	                              (srcpreset.BuildWritePlan) → set_plugin_param
//	                              per step with read-back verification →
//	                              save_project only after every step verified.
//	preset_current preset.current — session-recorded preset name read-back.
//
// Contract anchors honored here:
//   - Typed writes only (红线): every write goes through the plan built from
//     the vendor preset transcript bridged onto the live kernel surface rows;
//     no raw/bare writes. Each write is verified by a fresh
//     get_plugin_parameters read-back against the transcript's typed value
//     (tolerance inherited from the 459 capture device READBACK_TOL = 1e-3).
//   - Read-back failure = honest disclosure, never fabrication: a failed step
//     stops the load, the project is NOT saved, and the verified step count is
//     reported as-is.
//   - The kernel parameter surface has no preset-name row (459
//     STATE-DECODE-FINDINGS; the factory .fxp transcripts carry ~573 named
//     parameters, none of them the preset name), so preset.current reads the
//     session-recorded load record. Nothing recorded = honest empty.
//   - Sidecar boundary (recorded in the card run PROGRESS): the state sidecar
//     extraction of the 459 capture device (template asset freezing) is a
//     device-leg artifact; the chat load leg's persistence is carried by the
//     kernel project save. No sidecar is produced here.
//   - RiskConfirm tier follows the card: preset.load is RiskConfirm +
//     RequiresConfirmation (the pending-confirmation chain covers the whole
//     write+save sequence), preset.list/preset.current are read-only
//     RiskDirect.
//
// FIX-PRESET-FACE-JUICY-SF-1 (2026-12-06): the face used to assume the target
// track carried Surge XT. Course projects actually mount Juicy SF +
// GeneralUser GS (bank/preset parameters 3016252 / 1167385311), so "把鼓点音色
// 换成 808" used to enumerate the Surge factory library and then report the
// drums track had no instrument. preset.list/current/load now resolve the
// target track's ACTUAL instrument from the project shadow:
//   - Juicy SF (SF2): list programs (kernel plugin_list_programs for bank 0 +
//     the registered GeneralUser GS bank-128 kits), read the current
//     bank/preset from get_plugin_parameters, and write bank/preset through
//     set_plugin_param {value_text} with read-back verification.
//   - Surge XT: the pre-existing .fxp typed transcription path, unchanged.
//   - Empty/no-instrument track: no_instrument + the list of tracks that DO
//     carry an instrument (track_id/name/plugin/current program), so the model
//     can retarget instead of concluding the band has no sound source.
//   - No track_id: the old Surge factory summary is kept (plus a family hint).
//
// B2-B-PRESET-SF2-NAME-1 (2026-12-06): the SF2 program NAME face was bank-blind.
// The kernel plugin_list_programs reply is scoped to whatever bank is currently
// selected on the plugin (while bank 128/808 is selected, index 40 is the Brush
// drum kit), but the face assumed it was always the bank-0 GM table, tagged its
// rows bank 0, and preset.load resolved the post-write name from the PRE-write
// bank list — so one address 0/40 read "Brush" in the load receipt and "Violin"
// in preset.current, and the model guessed bank 0 / program 40 from GM knowledge.
// Now:
//   - the kernel list is always tagged with the bank it belongs to (read from the
//     parameter face) and never treated as a universal table;
//   - bank 0 rows/names come from the GM Level 1 table (the program-number labels
//     the parameter face displays), bank 128 rows/names from the registered course
//     kits plus the kernel list when that list is the bank-128 kit list;
//   - preset.list/load/current share one bank-explicit catalog, so one address
//     has exactly one name;
//   - preset.load without preset_name accepts bank+preset only when that row was
//     actually disclosed by an earlier preset.list in this session (no GM-number
//     guessing), resolves preset_name to an address before writing, and resolves
//     the receipt name from the POST-write bank table.
//   - name resolution failures and name conflicts are disclosed (name_source /
//     name_verified), never papered over with a fabricated name.

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"vit-daw-agent/internal/instruments"
	"vit-daw-agent/internal/instruments/adapters"
	"vit-daw-agent/internal/srcpreset"
)

// presetReadBackTolerance mirrors the 459 capture device READBACK_TOL: the
// maximum |read_back - typed| accepted as a verified write.
const presetReadBackTolerance = 1e-3

// presetListDefaultLimit / presetListMaxLimit bound the enumeration rows.
const (
	presetListDefaultLimit = 40
	presetListMaxLimit     = 200
)

// FIX-PRESET-FACE-JUICY-SF-1: Juicy SF 3.1.0 automation parameter ids (613
// real-stack capture; the same constants the course audition path uses in
// agent/internal/chat/course_instruments.go). The parameter face is normalized
// 0..1 with the GM bank/preset number as its display text, so writes go
// through value_text (613-B/613-D convention) and read-back parses value_text.
const (
	juiceSFBankParamID    = "3016252"
	juiceSFProgramParamID = "1167385311"

	juiceSFBankParamNameHint    = "bank is selected in the soundfont"
	juiceSFProgramParamNameHint = "patch"

	// presetSF2MaxBank / presetSF2MaxPreset bound the GeneralUser GS address
	// space (bank 0..128, preset 0..127).
	presetSF2MaxBank   = 128
	presetSF2MaxPreset = 127
)

// B2-B-PRESET-SF2-NAME-1: the three reviewed name sources of the SF2 face. Every
// row and every name receipt discloses one of these so the same GM label is
// never silently swapped for a kernel table scoped to another bank.
const (
	// presetSF2NameSourceGM is the GM Level 1 patch map: the bank-0 program
	// number labels the parameter face displays (index 40 = Violin).
	presetSF2NameSourceGM = "gm_standard_table"
	// presetSF2NameSourceKernel is the kernel IUnitInfo program list, which is
	// scoped to the bank currently selected on the plugin (bank 128 = drum kits).
	presetSF2NameSourceKernel = "kernel_program_list"
	// presetSF2NameSourceRegistry is the course drum-kit registration
	// (Power 128/16, 808/909 128/25).
	presetSF2NameSourceRegistry = "course_registry"
)

// presetListEvidencePrefix namespaces the session record of rows actually
// disclosed by preset.list. preset.load uses it to answer "was this bank/preset
// address really in the rows the model saw?" — a bare GM program number is not
// evidence. Records live in the existing presetLoadRecords map (same mutex) so
// no new Harness state is introduced.
const presetListEvidencePrefix = "\x00preset_list_evidence\x00"

// presetTrackInstrumentKind names the actual instrument family on a track.
type presetTrackInstrumentKind string

const (
	presetInstrumentNone    presetTrackInstrumentKind = "none"
	presetInstrumentJuicySF presetTrackInstrumentKind = "juicysf_sf2"
	presetInstrumentSurge   presetTrackInstrumentKind = "surge_xt"
	presetInstrumentOther   presetTrackInstrumentKind = "other_external"
)

// presetTrackInstrument is the resolved target of one preset-face request.
type presetTrackInstrument struct {
	TrackID     string
	TrackName   string
	PluginID    string
	PluginName  string
	Identifier  string
	Kind        presetTrackInstrumentKind
	TrackExists bool
	// InstrumentRow is the kernel's own is_instrument disclosure when present;
	// FX-only external plugins stay out of the instrument-candidate list.
	InstrumentRow bool
}

// presetSF2Program is one GeneralUser GS program address (bank/preset/name).
type presetSF2Program struct {
	Bank   int
	Preset int
	Name   string
	Source string // gm_standard_table | kernel_program_list | course_registry
	// Family is the GM Level 1 family of a bank-0 program ("Piano", "Strings",
	// ...); it is empty for kit rows. Query matching uses it for course-language
	// instrument words (钢琴/弦乐) without translating the names themselves.
	Family string
}

// presetSF2RegistryPrograms are the GeneralUser GS bank-128 drum kits the
// course registry pins (agent/internal/chat/course_instruments.go
// courseDrumKitRegistry). The kernel IUnitInfo program list is scoped to the
// bank currently selected on the plugin, so the registered kits are the stable
// bank-128 names (they never depend on which bank is selected); when the kernel
// list itself belongs to bank 128 its extra kits are added by
// presetSF2ProgramCatalog. Power (128/16) is the course/default rhythm kit;
// 808/909 (128/25) is the electronic kit users ask for by name.
var presetSF2RegistryPrograms = []presetSF2Program{
	{Bank: 128, Preset: 16, Name: "Power", Source: presetSF2NameSourceRegistry},
	{Bank: 128, Preset: 25, Name: "808/909", Source: presetSF2NameSourceRegistry},
}

// presetSF2GMPrograms returns the bank-0 GM Level 1 label table (0-based preset
// index = GM Number-1; index 40 = Violin, index 2 = Electric Grand Piano). This
// is the same 128-program word table the parameter face displays as program
// numbers and the instruments package already reviews; it never comes from the
// kernel list, whose wording is scoped to the selected bank.
//
// Evidence note (B2-B): get_plugin_parameters DOES expose program-name labels
// through the VST3 "Program" parameter (id 1886548852 / 'prst',
// display_probe.discrete_labels), but those labels are generated live by
// ProgramChangeParameter::toString -> juicysfplugin FluidSynthModel::getProgramName,
// which resolves the index inside the CURRENT bank. At bank 128 index 40 labels
// "Brush", so that parameter cannot serve as a bank-independent bank-0 table
// (doing so would recreate the Brush/Violin mix-up this card fixes). The fixed
// reviewed GM table keeps one address at exactly one name across bank states.
func presetSF2GMPrograms() []presetSF2Program {
	gm := instruments.GMPrograms()
	out := make([]presetSF2Program, 0, len(gm))
	for _, program := range gm {
		out = append(out, presetSF2Program{
			Bank:   0,
			Preset: program.Number - 1,
			Name:   program.Name,
			Source: presetSF2NameSourceGM,
			Family: program.Family,
		})
	}
	return out
}

// presetSF2ProgramCatalog builds the one bank-explicit program catalog shared by
// preset.list / preset.load / preset.current for a live instance.
//
//   - bank 128: the registered course kits first, then (only when the kernel
//     list belongs to bank 128, i.e. bank 128 is the selected bank) the kernel
//     kit rows for addresses the registry does not pin;
//   - bank 0: the full GM Level 1 table, always. The kernel list is never used
//     for bank-0 names, because that list is scoped to the selected bank and
//     would make the same address read differently before/after a bank switch.
func presetSF2ProgramCatalog(currentBank int, kernelPrograms []presetSF2Program) []presetSF2Program {
	out := make([]presetSF2Program, 0, len(presetSF2RegistryPrograms)+128+len(kernelPrograms))
	out = append(out, presetSF2RegistryPrograms...)
	out = append(out, presetSF2GMPrograms()...)
	if currentBank != 128 {
		return out
	}
	seen := make(map[[2]int]struct{}, len(out))
	for _, program := range out {
		seen[[2]int{program.Bank, program.Preset}] = struct{}{}
	}
	for _, program := range kernelPrograms {
		if program.Bank != 128 {
			continue
		}
		key := [2]int{program.Bank, program.Preset}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, program)
	}
	return out
}

// presetLoadRecord is the session-side record of one completed preset load
// (every planned write verified). It is the honest source for preset.current
// on Surge XT; Juicy SF reads the live bank/preset back from the kernel.
type presetLoadRecord struct {
	TrackID       string    `json:"track_id"`
	PluginID      string    `json:"plugin_id"`
	PresetName    string    `json:"preset_name"`
	Category      string    `json:"category"`
	MetaName      string    `json:"meta_name,omitempty"`
	Path          string    `json:"path"`
	LoadedAt      time.Time `json:"loaded_at"`
	WrittenSteps  int       `json:"written_steps"`
	WavetableRisk bool      `json:"wavetable_risk"`
	Unmatched     int       `json:"unmatched"`
	OutOfRange    int       `json:"out_of_range"`
	Bank          int       `json:"bank,omitempty"`
	Preset        int       `json:"preset,omitempty"`
	Instrument    string    `json:"instrument,omitempty"`
	HasSF2Address bool      `json:"has_sf2_address,omitempty"`
}

// presetRecordKey namespaces one load record by track + plugin instance.
func presetRecordKey(trackID, pluginID string) string {
	return trackID + "\x00" + pluginID
}

// recordPresetLoad stores the load record (called only after full verify).
func (h *Harness) recordPresetLoad(record presetLoadRecord) {
	if h == nil {
		return
	}
	h.presetLoadMu.Lock()
	defer h.presetLoadMu.Unlock()
	if h.presetLoadRecords == nil {
		h.presetLoadRecords = map[string]presetLoadRecord{}
	}
	h.presetLoadRecords[presetRecordKey(record.TrackID, record.PluginID)] = record
}

// lookupPresetLoad returns the session-record for one track/plugin pair.
func (h *Harness) lookupPresetLoad(trackID, pluginID string) (presetLoadRecord, bool) {
	if h == nil {
		return presetLoadRecord{}, false
	}
	h.presetLoadMu.Lock()
	defer h.presetLoadMu.Unlock()
	record, ok := h.presetLoadRecords[presetRecordKey(trackID, pluginID)]
	return record, ok
}

// presetListEvidenceKey namespaces one disclosed preset.list row inside the
// existing presetLoadRecords map (same mutex, no new Harness state).
func presetListEvidenceKey(trackID, pluginID string, bank, preset int) string {
	return presetListEvidencePrefix + trackID + "\x00" + pluginID + "\x00" + strconv.Itoa(bank) + "\x00" + strconv.Itoa(preset)
}

// recordPresetListEvidence records exactly the rows one preset.list response
// disclosed. preset.load uses this as "row evidence": a bank/preset address is
// only accepted without preset_name when the model has actually seen that row.
func (h *Harness) recordPresetListEvidence(trackID, pluginID string, rows []map[string]any) {
	if h == nil || strings.TrimSpace(trackID) == "" || strings.TrimSpace(pluginID) == "" || len(rows) == 0 {
		return
	}
	h.presetLoadMu.Lock()
	defer h.presetLoadMu.Unlock()
	if h.presetLoadRecords == nil {
		h.presetLoadRecords = map[string]presetLoadRecord{}
	}
	for _, row := range rows {
		bank, bankOK := presetIntArg(row, "bank", "bank_number")
		preset, presetOK := presetIntArg(row, "preset", "program", "program_index", "patch")
		if !bankOK || !presetOK {
			continue
		}
		h.presetLoadRecords[presetListEvidenceKey(trackID, pluginID, bank, preset)] = presetLoadRecord{
			TrackID:       trackID,
			PluginID:      pluginID,
			PresetName:    fmt.Sprint(row["name"]),
			Bank:          bank,
			Preset:        preset,
			Instrument:    "preset_list_evidence",
			HasSF2Address: true,
			LoadedAt:      time.Now(),
		}
	}
}

// presetSF2AddressHasListEvidence reports whether this exact bank/preset row was
// disclosed by a preset.list call for the same track/plugin instance.
func (h *Harness) presetSF2AddressHasListEvidence(trackID, pluginID string, bank, preset int) bool {
	if h == nil {
		return false
	}
	h.presetLoadMu.Lock()
	defer h.presetLoadMu.Unlock()
	_, ok := h.presetLoadRecords[presetListEvidenceKey(trackID, pluginID, bank, preset)]
	return ok
}

// presetFactoryIndex builds the read-only Surge factory index from the
// default root (VIT_SURGE_FACTORY_ROOT override honored by the instruments
// package). The error is surfaced so callers degrade honestly instead of
// matching against a phantom library.
func presetFactoryIndex() (instruments.FactoryIndex, error) {
	root := instruments.DefaultFactoryRoot()
	return instruments.BuildFactoryIndex(root)
}

// presetList implements preset.list. With a track_id the response branches on
// the target track's actual instrument (Juicy SF SF2 / Surge XT / none); with
// no track_id the legacy Surge factory summary is preserved and augmented with
// an instrument-family hint plus the project's instrument-bearing tracks.
func (h *Harness) presetList(ctx context.Context, cmd map[string]any) (map[string]any, error) {
	trackID := strings.TrimSpace(firstString(cmd, "track_id", "target_track_id"))
	if trackID == "" {
		out, err := h.presetListSurge(cmd)
		if err != nil {
			return out, err
		}
		return h.annotatePresetListSummary(out), nil
	}
	instrument, trackFound := h.resolvePresetTrackInstrument(trackID)
	if !trackFound {
		return h.presetNoInstrumentResult(ctx, presetNoInstrumentContext{
			TrackID:   trackID,
			TrackName: "",
			Degrade:   "track_not_found",
			Note:      fmt.Sprintf("当前工程状态下找不到轨道 %q（阴影未加载该轨）：先 track.list 确认轨 id，再按实际乐器查。", trackID),
		}), nil
	}
	switch instrument.Kind {
	case presetInstrumentJuicySF:
		return h.presetListJuicySF(ctx, cmd, instrument)
	case presetInstrumentSurge:
		out, err := h.presetListSurge(cmd)
		if err != nil {
			return out, err
		}
		out["track_id"] = instrument.TrackID
		out["track_name"] = instrument.TrackName
		out["plugin_id"] = instrument.PluginID
		out["plugin_name"] = instrument.PluginName
		out["instrument"] = string(presetInstrumentSurge)
		out["instrument_note"] = "目标轨乐器是 Surge XT：以下为 Surge 出厂预设（.fxp），用 preset.load {track_id, preset_path} 装载。"
		return out, nil
	case presetInstrumentOther:
		out := h.presetNoInstrumentResult(ctx, presetNoInstrumentContext{
			TrackID:   trackID,
			TrackName: instrument.TrackName,
			Degrade:   "unsupported_instrument",
			Note: fmt.Sprintf("轨道 %q 的乐器是 %q，不在本工具面支持范围（Juicy SF SF2 bank/preset、Surge XT 出厂预设）。不猜参数，改用该插件的参数级工具。",
				instrument.TrackName, instrument.PluginName),
		})
		out["plugin_name"] = instrument.PluginName
		return out, nil
	default:
		return h.presetNoInstrumentResult(ctx, presetNoInstrumentContext{
			TrackID:   trackID,
			TrackName: instrument.TrackName,
			Degrade:   "no_instrument",
			Note: fmt.Sprintf("轨道 %q 没有可定位的乐器（无 Juicy SF / Surge XT 实例），所以这里没有音色可换。含乐器的轨见 tracks_with_instruments：按实际发声轨重试。",
				instrument.TrackName),
		}), nil
	}
}

// presetListSurge is the 461 Surge XT factory enumeration (unchanged
// semantics; kept as-is so the Surge face does not regress).
func (h *Harness) presetListSurge(cmd map[string]any) (map[string]any, error) {
	index, err := presetFactoryIndex()
	if err != nil {
		return map[string]any{
			"status":       "ok",
			"available":    false,
			"degrade":      instruments.DegradeNoSurgeIndex,
			"degrade_note": fmt.Sprintf("Surge XT 出厂预设库当前不可读，无法枚举预设：%v。如实报告，不编造预设。", err),
			"rows":         []map[string]any{},
			"count":        0,
		}, nil
	}

	query := strings.TrimSpace(firstString(cmd, "query", "instrument", "instrument_query"))
	class := strings.TrimSpace(firstString(cmd, "class", "instrument_class"))
	category := strings.TrimSpace(firstString(cmd, "category"))
	keyword := strings.TrimSpace(firstString(cmd, "keyword", "name_keyword"))
	limit := presetListDefaultLimit
	if raw, ok := numberValueFromMap(cmd, "limit"); ok && !math.IsNaN(raw) && !math.IsInf(raw, 0) && raw > 0 {
		limit = int(math.Min(math.Round(raw), presetListMaxLimit))
	}

	// Category summary when no filter at all is requested.
	if query == "" && class == "" && category == "" && keyword == "" {
		rows := make([]map[string]any, 0)
		for _, cat := range index.CategoryCounts() {
			rows = append(rows, map[string]any{
				"category": cat.Category,
				"count":    cat.Count,
				"invalid":  cat.Invalid,
				"classes":  classStrings(cat.Semantics),
			})
		}
		return map[string]any{
			"status":        "ok",
			"available":     true,
			"factory_root":  index.Root,
			"patch_count":   len(index.Patches),
			"invalid_count": index.InvalidCount,
			"summary":       true,
			"rows":          rows,
			"count":         len(rows),
		}, nil
	}

	// Free-text query resolves through the deterministic class word rules
	// (Chinese/English/GM). No class resolved = honest degrade, no guess.
	resolvedClass := instruments.ClassUnknown
	var matchedTerm string
	if query != "" {
		resolvedClass, matchedTerm = instruments.ClassForQuery(query)
		if resolvedClass == instruments.ClassUnknown {
			return map[string]any{
				"status":       "ok",
				"available":    false,
				"degrade":      instruments.DegradeNoClass,
				"degrade_note": fmt.Sprintf("没能在「%s」里识别出乐器语义（支持钢琴/电钢/风琴/贝斯/鼓/弦乐/铜管/合成器等词与 GM 标准名）。如实报告，不随意挑一个。", query),
				"rows":         []map[string]any{},
				"count":        0,
			}, nil
		}
	}
	if class != "" {
		resolvedClass = instruments.Class(class)
	}

	var patches []instruments.FactoryPatch
	if resolvedClass != instruments.ClassUnknown {
		patches = index.FilterByClass(resolvedClass)
	} else {
		patches = append(patches, index.Patches...)
	}
	if category != "" {
		patches = filterPatchesByCategory(patches, category)
	}
	if keyword != "" {
		patches = filterPatchesByKeyword(patches, keyword)
	}

	total := len(patches)
	rows := make([]map[string]any, 0, presetMin(total, limit))
	for _, patch := range patches {
		if len(rows) >= limit {
			break
		}
		patchClass, ok := instruments.PatchSemantics(patch)
		classValue := string(patchClass)
		if !ok {
			classValue = ""
		}
		rows = append(rows, map[string]any{
			"category":  patch.Category,
			"name":      patch.Name,
			"path":      patch.Path,
			"header_ok": patch.HeaderOK,
			"class":     classValue,
		})
	}
	out := map[string]any{
		"status":    "ok",
		"available": true,
		"count":     len(rows),
		"total":     total,
		"rows":      rows,
		"limit":     limit,
	}
	if resolvedClass != instruments.ClassUnknown {
		out["resolved_class"] = string(resolvedClass)
		if matchedTerm != "" {
			out["matched_term"] = matchedTerm
		}
	}
	if total == 0 {
		// 不可得=诚实空：该类在出厂库没有预设分类（例如 strings），照实披露。
		out["degrade"] = instruments.DegradeNoCandidate
		out["degrade_note"] = fmt.Sprintf("Surge XT 出厂预设库中没有命中筛选的预设（类 %q 的该乐器分类不在出厂库中）。如实报告，不硬造候选。", string(resolvedClass))
	}
	return out, nil
}

func filterPatchesByCategory(patches []instruments.FactoryPatch, category string) []instruments.FactoryPatch {
	out := make([]instruments.FactoryPatch, 0, len(patches))
	for _, patch := range patches {
		if strings.EqualFold(strings.TrimSpace(patch.Category), category) {
			out = append(out, patch)
		}
	}
	return out
}

func filterPatchesByKeyword(patches []instruments.FactoryPatch, keyword string) []instruments.FactoryPatch {
	needle := strings.ToLower(strings.TrimSpace(keyword))
	if needle == "" {
		return patches
	}
	out := make([]instruments.FactoryPatch, 0, len(patches))
	for _, patch := range patches {
		if strings.Contains(strings.ToLower(patch.Name), needle) {
			out = append(out, patch)
		}
	}
	return out
}

func classStrings(classes []instruments.Class) []string {
	out := make([]string, 0, len(classes))
	for _, class := range classes {
		out = append(out, string(class))
	}
	return out
}

// presetLoad implements preset.load. It resolves the target track's actual
// instrument and dispatches: Juicy SF → SF2 bank/preset write + read-back;
// Surge XT → the pre-existing .fxp typed transcription channel; no instrument
// → honest no_instrument + instrument-bearing track candidates (no error, so
// the model can retarget instead of reporting a missing sound source).
func (h *Harness) presetLoad(ctx context.Context, cmd map[string]any) (map[string]any, error) {
	trackID := strings.TrimSpace(firstString(cmd, "track_id", "target_track_id"))
	if trackID == "" {
		return nil, errors.New("preset.load requires track_id (the track whose instrument receives the preset)")
	}
	instrument, trackFound := h.resolvePresetTrackInstrument(trackID)
	explicitPluginID := strings.TrimSpace(firstString(cmd, "plugin_id", "plugin_item_id", "node_id"))
	// Note: "preset" is an integer SF2 selector on a Juicy SF track, so the
	// dispatcher only treats preset_path/path as a Surge .fxp path.
	presetPath := strings.TrimSpace(firstString(cmd, "preset_path", "path"))
	hasSF2Selector := presetHasSF2Selector(cmd)
	if trackFound {
		switch instrument.Kind {
		case presetInstrumentJuicySF:
			return h.presetLoadJuicySF(ctx, cmd, instrument)
		case presetInstrumentSurge:
			return h.presetLoadSurge(ctx, cmd)
		case presetInstrumentOther:
			return map[string]any{
				"status":       "ok",
				"loaded":       false,
				"available":    false,
				"instrument":   string(presetInstrumentOther),
				"plugin_name":  instrument.PluginName,
				"degrade":      "unsupported_instrument",
				"degrade_note": fmt.Sprintf("轨道 %q 的乐器是 %q，不在本工具面支持范围（Juicy SF SF2 bank/preset、Surge XT 出厂预设）；零写入。", instrument.TrackName, instrument.PluginName),
				"track_id":     trackID,
			}, nil
		default:
			noInstrument := h.presetNoInstrumentResult(ctx, presetNoInstrumentContext{
				TrackID:   trackID,
				TrackName: instrument.TrackName,
				Degrade:   "no_instrument",
				Note: fmt.Sprintf("轨道 %q 没有可定位的乐器，无法装载音色（零写入）。含乐器的轨见 tracks_with_instruments。",
					instrument.TrackName),
			})
			noInstrument["loaded"] = false
			return noInstrument, nil
		}
	}
	// The track is not in the current shadow state. Keep the legacy Surge path
	// when a .fxp is supplied (explicit plugin_id or auto-location); probe the
	// explicit plugin's parameter surface for the Juicy SF bank/program rows
	// only when the request actually uses SF2 selectors and no .fxp path.
	if explicitPluginID != "" && (hasSF2Selector || presetPath == "") {
		if h.presetJuicySFSurfaceDetected(ctx, trackID, explicitPluginID) {
			return h.presetLoadJuicySF(ctx, cmd, presetTrackInstrument{
				TrackID:  trackID,
				PluginID: explicitPluginID,
				Kind:     presetInstrumentJuicySF,
			})
		}
	}
	if explicitPluginID != "" && presetPath != "" {
		return h.presetLoadSurge(ctx, cmd)
	}
	if presetPath != "" {
		return h.presetLoadSurge(ctx, cmd)
	}
	return nil, fmt.Errorf("preset.load: track %q is not in the current project state, so its instrument cannot be resolved; pass plugin_id with either preset_path (Surge XT .fxp) or bank+preset (Juicy SF SF2)", trackID)
}

// presetLoadSurge is the 459 typed transcription channel (unchanged behavior:
// parse vendor .fxp → read live surface → typed write plan → per-step
// read-back → save after every step verified).
func (h *Harness) presetLoadSurge(ctx context.Context, cmd map[string]any) (map[string]any, error) {
	trackID := strings.TrimSpace(firstString(cmd, "track_id", "target_track_id"))
	if trackID == "" {
		return nil, errors.New("preset.load requires track_id (the track whose Surge XT instance receives the preset)")
	}
	presetPath := strings.TrimSpace(firstString(cmd, "preset_path", "preset", "path"))
	if presetPath == "" {
		return nil, errors.New("preset.load requires preset_path (from preset.list rows; do not invent a path)")
	}
	if h.kernel == nil {
		return nil, errors.New("preset.load requires a connected kernel")
	}

	pluginID := strings.TrimSpace(firstString(cmd, "plugin_id", "plugin_item_id", "node_id"))
	pluginLocated := false
	if pluginID == "" {
		pluginID = h.locateSurgePluginForTrack(trackID)
		if pluginID == "" {
			return nil, fmt.Errorf("preset.load: track %q has no locatable Surge XT instrument instance in the current project state; pass plugin_id explicitly", trackID)
		}
		pluginLocated = true
	}

	transcript, err := srcpreset.ParsePresetFile(presetPath)
	if err != nil {
		return nil, fmt.Errorf("preset.load: vendor preset %q unreadable (fail-honest): %w", presetPath, err)
	}

	surface, err := h.presetSurfaceRows(ctx, trackID, pluginID)
	if err != nil {
		return nil, err
	}

	// Card 467: the adapter manifest is the查表 face — aliases and the
	// control-type table come from the embedded surge-xt manifest keyed by
	// identifier + version hash, never from inline research logic. The
	// version gate follows the user ruling: mismatch → cheap surface-diff
	// review degrade (aliases withheld), never a silent rebuild; unknown
	// plugin → honest refuse (preset-level tasks route to the manifest flow).
	pluginName := strings.TrimSpace(firstString(cmd, "plugin_name", "adapter"))
	if pluginName == "" {
		pluginName = "surge xt"
	}
	reportedVersion := strings.TrimSpace(firstString(cmd, "plugin_version", "adapter_version"))
	registry, regErr := adapters.DefaultRegistry()
	if regErr != nil {
		return map[string]any{
			"status":       "ok",
			"loaded":       false,
			"degrade":      "adapter_registry_unavailable",
			"degrade_note": fmt.Sprintf("适配器清单注册表不可读（载入即校验拒绝）：%v。零写入，如实报告，不降级到裸写。", regErr),
			"preset_path":  presetPath,
		}, nil
	}
	match := registry.Select(pluginName, reportedVersion)
	adapterSummary := map[string]any{
		"identifier":       "",
		"plugin_version":   "",
		"version_hash":     "",
		"version_reported": reportedVersion,
		"version_checked":  match.VersionChecked,
		"match":            string(match.Status),
		"aliases_applied":  0,
		"aliases_withheld": 0,
		"control_types":    0,
	}
	var plan *srcpreset.BridgeReport
	var steps []srcpreset.WriteStep
	switch match.Status {
	case adapters.MatchUnknown:
		return map[string]any{
			"status":       "ok",
			"loaded":       false,
			"degrade":      "adapter_manifest_missing",
			"degrade_note": fmt.Sprintf("插件 %q 没有适配器清单（identifier+版本哈希无记录）：预设级任务走建卡流程固化清单，不猜测参数。参数级控制可走裸读参数面并顺手沉淀学习笔记。", pluginName),
			"plugin_name":  pluginName,
			"preset_path":  presetPath,
			"adapter":      adapterSummary,
		}, nil
	case adapters.MatchVersionMismatch:
		// Version drift: the alias table was captured against the recorded
		// version — withhold it wholesale and keep only the conversion table
		// (token matching still bridges by name). The cheap reconciliation
		// (surface diff review) is the degrade path, not a rebuild.
		manifest := match.Manifest
		plan, steps = srcpreset.BuildWritePlanWithTable(transcript, surface, nil, manifest.Table())
		adapterSummary["identifier"] = manifest.Identity.Identifier
		adapterSummary["plugin_version"] = manifest.Identity.PluginVersion
		adapterSummary["version_hash"] = manifest.Identity.VersionHash
		adapterSummary["aliases_withheld"] = len(manifest.AliasMap())
		adapterSummary["control_types"] = manifest.Table().Len()
	default:
		manifest := match.Manifest
		plan, steps = srcpreset.BuildWritePlanWithManifest(transcript, surface, manifest)
		adapterSummary["identifier"] = manifest.Identity.Identifier
		adapterSummary["plugin_version"] = manifest.Identity.PluginVersion
		adapterSummary["version_hash"] = manifest.Identity.VersionHash
		adapterSummary["aliases_applied"] = len(manifest.AliasMap()) - len(plan.AliasesWithheld)
		adapterSummary["aliases_withheld"] = len(plan.AliasesWithheld)
		adapterSummary["control_types"] = manifest.Table().Len()
	}
	// Version mismatch keeps the typed discipline but carries the reconcile
	// disclosure on every response (stub interface for the cheap surface-diff
	// review; the deeper reconciliation is a separate card).
	if match.Status == adapters.MatchVersionMismatch {
		adapterSummary["reconcile"] = map[string]any{
			"required": match.Reconcile.Required,
			"mode":     match.Reconcile.Mode,
			"note":     match.Reconcile.Note,
		}
	}
	if len(steps) == 0 {
		return map[string]any{
			"status":       "ok",
			"loaded":       false,
			"degrade":      "no_bridgeable_parameters",
			"degrade_note": "预设转写无法桥接到当前内核参数面（bridged=0），零写入。如实报告，不猜测参数。",
			"preset_path":  presetPath,
			"bridge":       presetBridgeSummary(plan),
			"adapter":      adapterSummary,
		}, nil
	}

	written := 0
	var failedStep *srcpreset.WriteStep
	var failureDetail string
	for i := range steps {
		step := steps[i]
		writeCmd := map[string]any{
			"cmd":       "set_plugin_param",
			"track_id":  trackID,
			"plugin_id": pluginID,
			"param_id":  step.ParamID,
			"value":     step.Normalized,
			"confirmed": true,
		}
		reply, _, err := h.kernel.SendCommand(ctx, writeCmd)
		if err != nil || firstString(reply, "status") != "ok" {
			failedStep = &steps[i]
			failureDetail = fmt.Sprintf("set_plugin_param %q write rejected: kernel status=%q err=%v", step.ParamID, firstString(reply, "status"), err)
			break
		}
		got, gotErr := h.presetReadBackValue(ctx, trackID, pluginID, step.ParamID)
		if gotErr != nil {
			failedStep = &steps[i]
			failureDetail = fmt.Sprintf("read-back after write %q failed: %v", step.ParamID, gotErr)
			break
		}
		delta := math.Abs(got - step.Typed)
		if delta > presetReadBackTolerance {
			failedStep = &steps[i]
			failureDetail = fmt.Sprintf("read-back mismatch after write %q: typed=%g read_back=%g |Δ|=%g exceeds tolerance %g", step.ParamID, step.Typed, got, delta, presetReadBackTolerance)
			break
		}
		written++
	}

	bridgeSummary := presetBridgeSummary(plan)
	if failedStep != nil {
		// 红线：回读失败=诚实披露不编造。零保存；工程未 save，可用 project.undo
		// 回退已写入的步骤。written 已验证的步数照实披露。
		return map[string]any{
			"status":         "ok",
			"loaded":         false,
			"verified_steps": written,
			"planned_steps":  len(steps),
			"failed_step": map[string]any{
				"param_id":     failedStep.ParamID,
				"surface_name": failedStep.SurfaceName,
				"stream_name":  failedStep.StreamName,
				"typed":        failedStep.Typed,
				"normalized":   failedStep.Normalized,
			},
			"failure_detail": failureDetail,
			"degrade_note":   "预设装载在读回核对处失败：工程未保存，音色未完成替换。如实报告已验证步数，不声称装载成功。",
			"preset_path":    presetPath,
			"bridge":         bridgeSummary,
			"adapter":        adapterSummary,
		}, nil
	}

	saveReply, _, saveErr := h.kernel.SendCommand(ctx, map[string]any{"cmd": "save_project"})
	saveOK := saveErr == nil && firstString(saveReply, "status") == "ok"
	if !saveOK {
		return map[string]any{
			"status":         "ok",
			"loaded":         false,
			"verified_steps": written,
			"planned_steps":  len(steps),
			"saved":          false,
			"failure_detail": fmt.Sprintf("all %d writes verified but save_project failed: kernel status=%q err=%v", written, firstString(saveReply, "status"), saveErr),
			"degrade_note":   "全部写入已验证但工程保存失败：参数已写入运行中的内核但未持久化。如实披露，不声称装载完成。",
			"preset_path":    presetPath,
			"bridge":         bridgeSummary,
			"adapter":        adapterSummary,
		}, nil
	}

	record := presetLoadRecord{
		TrackID:       trackID,
		PluginID:      pluginID,
		PresetName:    transcript.Meta.Name,
		Category:      transcript.Meta.Category,
		MetaName:      transcript.Meta.Name,
		Path:          presetPath,
		LoadedAt:      time.Now(),
		WrittenSteps:  written,
		WavetableRisk: transcript.WavetableRisk,
		Unmatched:     plan.Unmatched,
		OutOfRange:    plan.OutOfRange,
	}
	h.recordPresetLoad(record)

	out := map[string]any{
		"status":         "ok",
		"loaded":         true,
		"saved":          true,
		"verified_steps": written,
		"planned_steps":  len(steps),
		"preset": map[string]any{
			"name":     record.PresetName,
			"category": record.Category,
			"path":     record.Path,
		},
		"track_id":  trackID,
		"plugin_id": pluginID,
		"bridge":    bridgeSummary,
		"adapter":   adapterSummary,
	}
	if pluginLocated {
		out["plugin_located"] = true
	}
	if transcript.WavetableRisk {
		out["wavetable_risk"] = true
		out["degrade_note"] = "该预设引用 wavetable 存储：wt blob 不经参数面转写，音色可能与原预设不完全一致（诚实缺口）。"
	}
	return out, nil
}

// presetSurfaceRows reads one live plugin parameter surface through
// get_plugin_parameters and narrows the rows onto srcpreset.SurfaceRow.
func (h *Harness) presetSurfaceRows(ctx context.Context, trackID, pluginID string) ([]srcpreset.SurfaceRow, error) {
	reply, _, err := h.kernel.SendCommand(ctx, map[string]any{
		"cmd":       "get_plugin_parameters",
		"track_id":  trackID,
		"plugin_id": pluginID,
	})
	if err != nil {
		return nil, fmt.Errorf("preset.load: get_plugin_parameters failed: %w", err)
	}
	if firstString(reply, "status") != "ok" {
		return nil, fmt.Errorf("preset.load: get_plugin_parameters returned status %q (track %q plugin %q)", firstString(reply, "status"), trackID, pluginID)
	}
	rows := mapRowsFromAny(reply["parameters"])
	out := make([]srcpreset.SurfaceRow, 0, len(rows))
	for _, row := range rows {
		surface := srcpreset.SurfaceRow{
			ParamID:    firstString(row, "param_id"),
			Name:       firstString(row, "name"),
			IsDiscrete: boolValueDefault(row["is_discrete"], false),
		}
		if surface.ParamID == "" {
			continue
		}
		surface.Value = rowNumber(row, "value")
		surface.NormalizedValue = rowNumber(row, "normalized_value")
		surface.Min = rowNumber(row, "min")
		surface.Max = rowNumber(row, "max")
		if raw, ok := numberValueFromMap(row, "num_steps"); ok {
			surface.NumSteps = int(raw)
		}
		out = append(out, surface)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("preset.load: plugin %q on track %q exposed zero parameter rows — cannot build a typed write plan", pluginID, trackID)
	}
	return out, nil
}

func rowNumber(row map[string]any, key string) float64 {
	value, ok := numberValueFromMap(row, key)
	if !ok {
		return 0
	}
	return value
}

// presetReadBackValue re-reads one parameter's typed value after a write.
func (h *Harness) presetReadBackValue(ctx context.Context, trackID, pluginID, paramID string) (float64, error) {
	reply, _, err := h.kernel.SendCommand(ctx, map[string]any{
		"cmd":       "get_plugin_parameters",
		"track_id":  trackID,
		"plugin_id": pluginID,
	})
	if err != nil {
		return 0, err
	}
	if firstString(reply, "status") != "ok" {
		return 0, fmt.Errorf("get_plugin_parameters status %q", firstString(reply, "status"))
	}
	for _, row := range mapRowsFromAny(reply["parameters"]) {
		if firstString(row, "param_id") == paramID {
			value, ok := numberValueFromMap(row, "value")
			if !ok {
				return 0, fmt.Errorf("param %q row has no numeric value", paramID)
			}
			return value, nil
		}
	}
	return 0, fmt.Errorf("param %q not present after write", paramID)
}

func presetBridgeSummary(plan *srcpreset.BridgeReport) map[string]any {
	if plan == nil {
		return nil
	}
	return map[string]any{
		"bridged":      plan.Bridged,
		"unmatched":    plan.Unmatched,
		"ambiguous":    plan.Ambiguous,
		"out_of_range": plan.OutOfRange,
	}
}

// presetCurrent implements preset.current. The target track's actual
// instrument decides the source: Juicy SF reads the live bank/preset back from
// the kernel parameter surface (SF2 display text), while Surge XT keeps the
// session-recorded preset name (the kernel surface has no preset-name row).
// Empty tracks return no_instrument + instrument-bearing candidates.
func (h *Harness) presetCurrent(ctx context.Context, cmd map[string]any) (map[string]any, error) {
	trackID := strings.TrimSpace(firstString(cmd, "track_id", "target_track_id"))
	if trackID == "" {
		return nil, errors.New("preset.current requires track_id")
	}
	explicitPluginID := strings.TrimSpace(firstString(cmd, "plugin_id", "plugin_item_id", "node_id"))
	instrument, trackFound := h.resolvePresetTrackInstrument(trackID)
	if trackFound {
		switch instrument.Kind {
		case presetInstrumentJuicySF:
			return h.presetCurrentJuicySF(ctx, trackID, instrument.PluginID)
		case presetInstrumentSurge:
			return h.presetCurrentSurge(cmd, instrument.PluginID)
		case presetInstrumentOther:
			return map[string]any{
				"status":       "ok",
				"available":    false,
				"instrument":   string(presetInstrumentOther),
				"plugin_name":  instrument.PluginName,
				"degrade":      "unsupported_instrument",
				"degrade_note": fmt.Sprintf("轨道 %q 的乐器是 %q，不在本工具面支持范围（Juicy SF SF2 / Surge XT），无法读预设。如实报告。", instrument.TrackName, instrument.PluginName),
			}, nil
		default:
			return h.presetNoInstrumentResult(ctx, presetNoInstrumentContext{
				TrackID:   trackID,
				TrackName: instrument.TrackName,
				Degrade:   "no_instrument",
				Note: fmt.Sprintf("轨道 %q 没有可定位的乐器，没有当前音色可读。含乐器的轨见 tracks_with_instruments。",
					instrument.TrackName),
			}), nil
		}
	}
	if explicitPluginID != "" {
		if h.presetJuicySFSurfaceDetected(ctx, trackID, explicitPluginID) {
			return h.presetCurrentJuicySF(ctx, trackID, explicitPluginID)
		}
		return h.presetCurrentSurge(cmd, explicitPluginID)
	}
	return map[string]any{
		"status":       "ok",
		"available":    false,
		"track_id":     trackID,
		"degrade":      "no_project_state",
		"degrade_note": fmt.Sprintf("当前工程状态下无法解析轨道 %q 的乐器（阴影未初始化/无该轨），也没有传 plugin_id，无法读取当前预设。如实报告，不编造预设名。", trackID),
	}, nil
}

// presetCurrentSurge keeps the 461 session-record read-back for Surge XT.
func (h *Harness) presetCurrentSurge(cmd map[string]any, pluginID string) (map[string]any, error) {
	trackID := strings.TrimSpace(firstString(cmd, "track_id", "target_track_id"))
	if pluginID == "" {
		pluginID = h.locateSurgePluginForTrack(trackID)
	}
	if pluginID == "" {
		return map[string]any{
			"status":       "ok",
			"available":    false,
			"degrade":      "no_surge_instance",
			"degrade_note": fmt.Sprintf("轨道 %q 在当前工程状态里没有可定位的 Surge XT 实例，无法读取预设。如实报告。", trackID),
		}, nil
	}
	record, ok := h.lookupPresetLoad(trackID, pluginID)
	if !ok {
		return map[string]any{
			"status":       "ok",
			"available":    false,
			"track_id":     trackID,
			"plugin_id":    pluginID,
			"degrade":      "not_loaded_in_session",
			"degrade_note": "内核参数面没有预设名行，本会话内未对该实例执行过 preset.load，因此无法回读当前预设名。如实报告，不编造预设名。",
		}, nil
	}
	return map[string]any{
		"status":    "ok",
		"available": true,
		"track_id":  trackID,
		"plugin_id": pluginID,
		"preset": map[string]any{
			"name":     record.PresetName,
			"category": record.Category,
			"path":     record.Path,
		},
		"loaded_at":      record.LoadedAt.UTC().Format(time.RFC3339),
		"verified_steps": record.WrittenSteps,
		"source":         "session_record",
		"degrade_note":   "来源为本会话 preset.load 装载记录（内核参数面无预设名行）；工程被外部改动后该记录可能失效。",
	}, nil
}

// locateSurgePluginForTrack scans the shadow summary for the track's Surge XT
// instrument instance (excludes the "Surge XT Effects" FX sibling). Returns
// the plugin id, or "" when none is locatable.
func (h *Harness) locateSurgePluginForTrack(trackID string) string {
	if h == nil || h.shadow == nil || strings.TrimSpace(trackID) == "" {
		return ""
	}
	summary := h.shadow.Summary()
	for _, track := range mapRowsFromAny(summary["tracks"]) {
		rowTrackID := strings.TrimSpace(firstString(track, "track_id", "id", "uid", "kernel_track_id"))
		if rowTrackID != trackID {
			continue
		}
		for _, plugin := range presetTrackPluginRows(track) {
			name := strings.ToLower(strings.TrimSpace(firstString(plugin, "plugin_name", "name", "display_name", "label")))
			if name == "" || strings.Contains(name, "effects") {
				continue
			}
			if name == "surge xt" {
				return strings.TrimSpace(firstString(plugin, "plugin_item_id", "item_id", "plugin_id", "id", "node_id"))
			}
		}
	}
	return ""
}

// ---------------------------------------------------------------------------
// FIX-PRESET-FACE-JUICY-SF-1: actual-instrument resolution + SF2 branch
// ---------------------------------------------------------------------------

// resolvePresetTrackInstrument resolves the track's actual instrument from the
// project shadow. TrackExists distinguishes "empty track" (honest
// no_instrument + candidates) from "track id not in the current state".
func (h *Harness) resolvePresetTrackInstrument(trackID string) (presetTrackInstrument, bool) {
	if h == nil || h.shadow == nil || strings.TrimSpace(trackID) == "" {
		return presetTrackInstrument{TrackID: trackID, Kind: presetInstrumentNone}, false
	}
	for _, track := range mapRowsFromAny(h.shadow.Summary()["tracks"]) {
		rowTrackID := strings.TrimSpace(firstString(track, "track_id", "id", "uid", "kernel_track_id"))
		if rowTrackID != trackID {
			continue
		}
		instrument := presetInstrumentFromTrackRow(track)
		instrument.TrackExists = true
		if instrument.TrackName == "" {
			instrument.TrackName = trackID
		}
		return instrument, true
	}
	return presetTrackInstrument{TrackID: trackID, Kind: presetInstrumentNone}, false
}

// presetTrackPluginRows returns every plugin row attached to one track: the
// track-level plugin chain plus rack nodes. Course instruments (Juicy SF) are
// mounted through rack_add_node, so they live under track["rack"]["nodes"] —
// the card's actual-project shape — not in the track plugin chain.
func presetTrackPluginRows(track map[string]any) []map[string]any {
	rows := append([]map[string]any{}, mapRowsFromAny(track["plugins"])...)
	if rack := mapFromAny(track["rack"]); len(rack) > 0 {
		rows = append(rows, mapRowsFromAny(rack["nodes"])...)
	}
	if len(rows) == 0 {
		rows = append(rows, mapRowsFromAny(track["rack_nodes"])...)
	}
	return rows
}

// presetInstrumentFromTrackRow picks the instrument family of one shadow track
// row. Juicy SF wins when a track somehow carries several instruments (it is
// the course default); Surge XT keeps the legacy face; other external plugins
// are disclosed as unsupported rather than silently treated as Surge.
func presetInstrumentFromTrackRow(track map[string]any) presetTrackInstrument {
	instrument := presetTrackInstrument{
		TrackID:   strings.TrimSpace(firstString(track, "track_id", "id", "uid", "kernel_track_id")),
		TrackName: strings.TrimSpace(firstString(track, "name", "track_name")),
		Kind:      presetInstrumentNone,
	}
	var other *presetTrackInstrument
	for _, plugin := range presetTrackPluginRows(track) {
		kind, pluginID, pluginName, identifier, instrumentFlag := classifyPresetPluginRow(plugin)
		if kind == presetInstrumentNone || pluginID == "" {
			continue
		}
		candidate := presetTrackInstrument{
			TrackID:       instrument.TrackID,
			TrackName:     instrument.TrackName,
			PluginID:      pluginID,
			PluginName:    pluginName,
			Identifier:    identifier,
			Kind:          kind,
			TrackExists:   true,
			InstrumentRow: instrumentFlag,
		}
		switch kind {
		case presetInstrumentJuicySF:
			return candidate
		case presetInstrumentSurge:
			if instrument.Kind == presetInstrumentNone || instrument.Kind == presetInstrumentOther {
				instrument = candidate
			}
		default:
			if other == nil {
				other = &candidate
			}
		}
	}
	if instrument.Kind == presetInstrumentNone && other != nil {
		instrument = *other
	}
	return instrument
}

// classifyPresetPluginRow maps one plugin row onto the preset face's family
// enum. Built-in volume/pan rows and FX siblings ("Surge XT Effects") are not
// instruments. The returned flag is the kernel's own is_instrument disclosure
// when present (used to keep FX-only tracks out of the candidate list).
func classifyPresetPluginRow(plugin map[string]any) (presetTrackInstrumentKind, string, string, string, bool) {
	pluginName := strings.TrimSpace(firstString(plugin, "plugin_name", "name", "display_name", "label"))
	name := strings.ToLower(pluginName)
	pluginID := strings.TrimSpace(firstString(plugin, "plugin_item_id", "item_id", "plugin_id", "id", "node_id"))
	identifier := strings.TrimSpace(firstString(plugin, "identifier", "plugin_identifier", "file_or_identifier", "plugin_path", "path", "filename"))
	identifierLower := strings.ToLower(identifier)
	pluginType := strings.ToLower(strings.TrimSpace(firstString(plugin, "type", "plugin_type")))
	instrumentFlag := boolValueDefault(plugin["is_instrument"], boolValueDefault(plugin["isInstrument"], false))
	if name == "" || pluginID == "" {
		return presetInstrumentNone, "", "", "", false
	}
	if pluginType == "volume" || pluginType == "pan" || pluginType == "master" || pluginType == "aux" {
		return presetInstrumentNone, "", "", "", false
	}
	if strings.Contains(name, "volume") && strings.Contains(name, "pan") {
		return presetInstrumentNone, "", "", "", false
	}
	if strings.Contains(name, "effects") || strings.Contains(identifierLower, "effects") {
		return presetInstrumentNone, "", "", "", false
	}
	if strings.Contains(name, "juicy") || strings.Contains(identifierLower, "juicysfplugin") {
		return presetInstrumentJuicySF, pluginID, pluginName, identifier, true
	}
	if name == "surge xt" || strings.Contains(identifierLower, "surge xt") {
		return presetInstrumentSurge, pluginID, pluginName, identifier, true
	}
	return presetInstrumentOther, pluginID, pluginName, identifier, instrumentFlag
}

// presetHasSF2Selector reports whether the request carries SF2 bank/preset
// arguments (used to decide whether an unresolved track should be probed for a
// Juicy SF surface instead of falling through to the Surge .fxp path).
func presetHasSF2Selector(cmd map[string]any) bool {
	if _, ok := presetIntArg(cmd, "bank", "bank_number"); ok {
		return true
	}
	if _, ok := presetIntArg(cmd, "preset", "program", "program_index", "patch"); ok {
		return true
	}
	return strings.TrimSpace(firstString(cmd, "preset_name", "program_name", "patch_name")) != ""
}

// presetNoInstrumentContext carries one honest no-instrument answer.
type presetNoInstrumentContext struct {
	TrackID   string
	TrackName string
	Degrade   string
	Note      string
}

// presetNoInstrumentResult is the honest empty used by preset.list/current/load
// on tracks without a supported instrument: no_instrument + the tracks that DO
// carry an instrument, each with its current program so the model can retarget.
func (h *Harness) presetNoInstrumentResult(ctx context.Context, in presetNoInstrumentContext) map[string]any {
	out := map[string]any{
		"status":                  "ok",
		"available":               false,
		"track_id":                in.TrackID,
		"degrade":                 in.Degrade,
		"degrade_note":            in.Note,
		"tracks_with_instruments": h.presetInstrumentCandidates(ctx, true),
	}
	if in.TrackName != "" {
		out["track_name"] = in.TrackName
	}
	if len(mapRowsFromAny(out["tracks_with_instruments"])) == 0 {
		out["degrade_note"] = in.Note + "（当前工程没有检出 Juicy SF / Surge XT 乐器轨。）"
	}
	return out
}

// presetInstrumentCandidates lists the instrument-bearing tracks of the
// current project. withCurrent also reads each known instrument's current
// program (Juicy SF bank/preset from the kernel, Surge from the session
// record); read failures are disclosed per row instead of aborting the list.
func (h *Harness) presetInstrumentCandidates(ctx context.Context, withCurrent bool) []map[string]any {
	out := make([]map[string]any, 0)
	if h == nil || h.shadow == nil {
		return out
	}
	for _, track := range mapRowsFromAny(h.shadow.Summary()["tracks"]) {
		instrument := presetInstrumentFromTrackRow(track)
		if instrument.Kind == presetInstrumentNone {
			continue
		}
		if instrument.Kind == presetInstrumentOther && !instrument.InstrumentRow {
			// An FX-only external plugin is not an instrument candidate.
			continue
		}
		row := map[string]any{
			"track_id":   instrument.TrackID,
			"name":       instrument.TrackName,
			"plugin":     instrument.PluginName,
			"plugin_id":  instrument.PluginID,
			"instrument": string(instrument.Kind),
		}
		if withCurrent {
			switch instrument.Kind {
			case presetInstrumentJuicySF:
				if bank, preset, err := h.presetJuicySFCurrentBankPreset(ctx, instrument.TrackID, instrument.PluginID); err == nil {
					programs, _, _ := h.presetSF2KernelPrograms(ctx, instrument.PluginID, bank)
					catalog := presetSF2ProgramCatalog(bank, programs)
					name, nameSource := presetSF2NameForAddress(catalog, bank, preset)
					row["current_program"] = map[string]any{
						"bank": bank, "preset": preset,
						"name":          name,
						"name_source":   nameSource,
						"name_verified": name != "",
						"source":        "kernel_readback",
					}
				} else {
					row["current_program_note"] = fmt.Sprintf("内核参数面回读失败：%v", err)
				}
			case presetInstrumentSurge:
				if record, ok := h.lookupPresetLoad(instrument.TrackID, instrument.PluginID); ok {
					row["current_program"] = map[string]any{
						"name":     record.PresetName,
						"category": record.Category,
						"source":   "session_record",
					}
				}
			}
		}
		out = append(out, row)
	}
	sort.SliceStable(out, func(i, j int) bool {
		return fmt.Sprint(out[i]["track_id"]) < fmt.Sprint(out[j]["track_id"])
	})
	return out
}

// annotatePresetListSummary keeps the legacy no-track_id Surge summary but
// discloses the other instrument family and the tracks that actually carry an
// instrument — the user-visible trap was the model enumerating Surge while the
// project's sounding track was Juicy SF.
func (h *Harness) annotatePresetListSummary(out map[string]any) map[string]any {
	if out == nil {
		return out
	}
	out["instrument_families"] = []string{"surge_xt_factory_fxp", "juicysf_sf2"}
	out["instrument_hint"] = "不带 track_id 时这里只列 Surge XT 出厂预设；工程实际发声乐器可能是 Juicy SF（SF2 bank/preset）。先 preset.list {track_id} 查该轨实际乐器，再按 bank/preset 选择（808/909 = bank 128 preset 25，Power 原声鼓组 = bank 128 preset 16）。"
	if candidates := h.presetInstrumentCandidates(nil, false); len(candidates) > 0 {
		out["tracks_with_instruments"] = candidates
	}
	return out
}

// presetJuicySFSurfaceDetected probes an explicitly addressed plugin for the
// Juicy SF bank/program parameter rows (used when the track is not in the
// shadow). Any read failure reports false so the legacy Surge path owns the
// error message.
func (h *Harness) presetJuicySFSurfaceDetected(ctx context.Context, trackID, pluginID string) bool {
	if h == nil || h.kernel == nil || strings.TrimSpace(pluginID) == "" {
		return false
	}
	rows, err := h.presetParameterRows(ctx, trackID, pluginID)
	if err != nil {
		return false
	}
	_, _, ok := presetSF2AddressFromRows(rows)
	return ok
}

// presetParameterRows reads the live plugin parameter surface.
func (h *Harness) presetParameterRows(ctx context.Context, trackID, pluginID string) ([]map[string]any, error) {
	if h.kernel == nil {
		return nil, errors.New("未连接内核")
	}
	reply, _, err := h.kernel.SendCommand(ctx, map[string]any{
		"cmd":       "get_plugin_parameters",
		"track_id":  trackID,
		"plugin_id": pluginID,
	})
	if err != nil {
		return nil, err
	}
	if firstString(reply, "status") != "ok" {
		return nil, fmt.Errorf("get_plugin_parameters status %q: %s", firstString(reply, "status"), firstString(reply, "message"))
	}
	rows := mapRowsFromAny(reply["parameters"])
	if len(rows) == 0 {
		return nil, fmt.Errorf("plugin %q on track %q exposed zero parameter rows", pluginID, trackID)
	}
	return rows, nil
}

// presetSF2AddressFromRows extracts the current SF2 bank/preset from the
// parameter rows (exact Juicy SF param ids first, display-name hint second).
func presetSF2AddressFromRows(rows []map[string]any) (int, int, bool) {
	bank, bankOK := presetParamInt(rows, juiceSFBankParamID, juiceSFBankParamNameHint)
	preset, presetOK := presetParamInt(rows, juiceSFProgramParamID, juiceSFProgramParamNameHint)
	return bank, preset, bankOK && presetOK
}

// presetParamInt reads one Juicy SF parameter as its display integer. The
// parameter face is normalized 0..1 with the GM number as display text, so the
// value_text channel is the authoritative one (613-B/613-D convention); a
// normalized float alone is not decoded into a program number (never guess).
func presetParamInt(rows []map[string]any, paramID, nameHint string) (int, bool) {
	for _, row := range rows {
		rowParamID := firstString(row, "param_id", "id", "raw_param_id")
		if rowParamID != paramID {
			continue
		}
		if value, ok := presetIntFromText(firstString(row, "value_text", "display_text")); ok {
			return value, true
		}
		return 0, false
	}
	hint := strings.ToLower(strings.TrimSpace(nameHint))
	if hint == "" {
		return 0, false
	}
	value, matches := 0, 0
	for _, row := range rows {
		name := strings.ToLower(firstString(row, "name", "raw_param_name", "alias"))
		if !strings.Contains(name, hint) {
			continue
		}
		if resolved, ok := presetIntFromText(firstString(row, "value_text", "display_text")); ok {
			value = resolved
			matches++
		}
	}
	if matches == 1 {
		return value, true
	}
	return 0, false
}

func presetIntFromText(raw string) (int, bool) {
	text := strings.TrimSpace(raw)
	if text == "" {
		return 0, false
	}
	value, err := strconv.Atoi(text)
	if err != nil {
		return 0, false
	}
	return value, true
}

// presetIntArg parses an integer argument that may arrive as a number or a
// numeric string (model tool arguments are JSON).
func presetIntArg(cmd map[string]any, keys ...string) (int, bool) {
	if raw, ok := numberValueFromMap(cmd, keys...); ok {
		if math.IsNaN(raw) || math.IsInf(raw, 0) {
			return 0, false
		}
		return int(math.Round(raw)), true
	}
	for _, key := range keys {
		if value, ok := cmd[key]; ok {
			if parsed, ok := presetIntFromText(fmt.Sprint(value)); ok {
				return parsed, true
			}
		}
	}
	return 0, false
}

// presetJuicySFCurrentBankPreset reads the live bank/preset of a Juicy SF
// instance through get_plugin_parameters.
func (h *Harness) presetJuicySFCurrentBankPreset(ctx context.Context, trackID, pluginID string) (int, int, error) {
	rows, err := h.presetParameterRows(ctx, trackID, pluginID)
	if err != nil {
		return 0, 0, err
	}
	bank, preset, ok := presetSF2AddressFromRows(rows)
	if !ok {
		return 0, 0, fmt.Errorf("Juicy SF bank/program parameter rows (%s/%s) not present on plugin %q", juiceSFBankParamID, juiceSFProgramParamID, pluginID)
	}
	return bank, preset, nil
}

// presetSF2KernelPrograms enumerates the plugin's IUnitInfo program list. The
// list is scoped to the bank currently selected on the plugin (GeneralUser GS:
// bank 0 = 128 melodic programs, bank 128 = drum kits, index 40 = Brush), so the
// caller must pass the bank it just read from the parameter face; every row is
// tagged with that bank. The returned info map discloses the association
// verbatim so an unreadable list or an unloaded soundfont degrades honestly
// instead of inventing names or pretending the list is a universal table.
func (h *Harness) presetSF2KernelPrograms(ctx context.Context, pluginID string, bank int) ([]presetSF2Program, map[string]any, error) {
	info := map[string]any{
		"available":       false,
		"bank":            bank,
		"bank_scope":      "current_bank",
		"list_belongs_to": bank,
	}
	if h.kernel == nil {
		return nil, info, errors.New("未连接内核")
	}
	reply, _, err := h.kernel.SendCommand(ctx, map[string]any{
		"cmd":       "plugin_list_programs",
		"plugin_id": pluginID,
	})
	if err != nil {
		return nil, info, err
	}
	if firstString(reply, "status") != "ok" {
		return nil, info, fmt.Errorf("plugin_list_programs status %q: %s", firstString(reply, "status"), firstString(reply, "message"))
	}
	programs := make([]presetSF2Program, 0)
	for _, row := range mapRowsFromAny(reply["programs"]) {
		name := strings.TrimSpace(firstString(row, "name", "program_name"))
		index, ok := numberValueFromMap(row, "index", "program_index")
		if name == "" || !ok {
			continue
		}
		programs = append(programs, presetSF2Program{
			Bank:   bank,
			Preset: int(math.Round(index)),
			Name:   name,
			Source: presetSF2NameSourceKernel,
		})
	}
	info["available"] = len(programs) > 0
	info["program_count"] = len(programs)
	info["unit_info_status"] = firstString(reply, "unit_info_status")
	info["source"] = firstString(reply, "source")
	info["program_list_id"] = firstString(reply, "program_list_id")
	first := ""
	if len(programs) > 0 {
		first = programs[0].Name
	}
	info["first_program_name"] = first
	info["soundfont_loaded"] = first != "" && !presetSF2PlaceholderProgramName(first)
	return programs, info, nil
}

// presetSF2PlaceholderProgramName reports the kernel's "Preset N" placeholder
// (no soundfont loaded yet) — the same honest signal 613-C/613-D consume.
func presetSF2PlaceholderProgramName(name string) bool {
	text := strings.TrimSpace(name)
	if !strings.HasPrefix(text, "Preset ") {
		return false
	}
	_, ok := presetIntFromText(strings.TrimSpace(strings.TrimPrefix(text, "Preset ")))
	return ok
}

// presetSF2NameForAddress resolves a program name for one bank/preset address
// from the bank-explicit catalog (presetSF2ProgramCatalog). Unknown addresses
// return "" (never a fabricated name).
func presetSF2NameForAddress(programs []presetSF2Program, bank, preset int) (string, string) {
	for _, program := range programs {
		if program.Bank == bank && program.Preset == preset {
			return program.Name, program.Source
		}
	}
	return "", ""
}

// presetSF2Row renders one program candidate row. Every row carries its bank and
// name_source: the model must never read a bank-128 kit name as a bank-0 label.
func presetSF2Row(program presetSF2Program, currentBank, currentPreset int) map[string]any {
	family := "melodic"
	if program.Bank >= 128 {
		family = "drum_kit"
	}
	row := map[string]any{
		"bank":        program.Bank,
		"preset":      program.Preset,
		"name":        program.Name,
		"family":      family,
		"source":      program.Source,
		"name_source": program.Source,
		"current":     program.Bank == currentBank && program.Preset == currentPreset,
	}
	if program.Family != "" {
		row["gm_family"] = program.Family
	}
	return row
}

// presetSF2IsDrumQuery reports drum-kit vocabulary for the SF2 face.
func presetSF2IsDrumQuery(text string) bool {
	lower := strings.ToLower(strings.TrimSpace(text))
	if lower == "" {
		return false
	}
	for _, word := range []string{"鼓", "drum", "drums", "kit", "percussion", "打击", "节奏", "groove"} {
		if strings.Contains(lower, word) {
			return true
		}
	}
	return false
}

// presetSF2QueryAliases maps course-language instrument words onto the English
// GM names/families used verbatim by the program tables (e.g. 钢琴 → the GM
// "Piano" family, which contains the course default 0/2 Electric Grand Piano;
// 小提琴 → Violin). Empty names/family entries are not used.
var presetSF2QueryAliases = []struct {
	terms  []string
	names  []string
	family string
}{
	{terms: []string{"钢琴", "piano"}, family: "Piano"},
	{terms: []string{"电钢琴", "电钢"}, names: []string{"electric"}, family: "Piano"},
	{terms: []string{"小提琴"}, names: []string{"violin"}},
	{terms: []string{"中提琴"}, names: []string{"viola"}},
	{terms: []string{"大提琴"}, names: []string{"cello"}},
	{terms: []string{"弦乐"}, family: "Strings"},
	{terms: []string{"吉他"}, names: []string{"guitar"}},
	{terms: []string{"贝斯", "贝司"}, names: []string{"bass"}},
	{terms: []string{"长笛"}, names: []string{"flute"}},
	{terms: []string{"小号"}, names: []string{"trumpet"}},
	{terms: []string{"铜管"}, family: "Brass"},
	{terms: []string{"马林巴"}, names: []string{"marimba"}},
	{terms: []string{"木琴"}, names: []string{"xylophone"}},
}

// presetSF2RowMatchesQuery matches a query against one row: drum vocabulary
// narrows onto kits, everything else is a name/number substring (808/909,
// Power, Electric Grand Piano...) plus the course-language aliases above.
func presetSF2RowMatchesQuery(row map[string]any, query string) bool {
	needle := strings.ToLower(strings.TrimSpace(query))
	if needle == "" {
		return true
	}
	name := strings.ToLower(fmt.Sprint(row["name"]))
	if name != "" && (strings.Contains(name, needle) || strings.Contains(needle, name)) {
		return true
	}
	bank := int(rowNumber(row, "bank"))
	preset := int(rowNumber(row, "preset"))
	if presetSF2IsDrumQuery(needle) && bank == 128 {
		return true
	}
	if presetText, ok := presetIntFromText(needle); ok && presetText == preset {
		return true
	}
	for _, alias := range presetSF2QueryAliases {
		matchedTerm := false
		for _, term := range alias.terms {
			if strings.Contains(needle, strings.ToLower(term)) {
				matchedTerm = true
				break
			}
		}
		if !matchedTerm {
			continue
		}
		if alias.family != "" && strings.EqualFold(fmt.Sprint(row["gm_family"]), alias.family) {
			return true
		}
		for _, aliasName := range alias.names {
			if strings.Contains(name, strings.ToLower(aliasName)) {
				return true
			}
		}
	}
	// Common aliases: "808"/"909" → 128/25, "power"/"原声鼓" → 128/16.
	if bank == 128 && preset == 25 && (strings.Contains(needle, "808") || strings.Contains(needle, "909")) {
		return true
	}
	if bank == 128 && preset == 16 && (strings.Contains(needle, "power") || strings.Contains(needle, "原声鼓")) {
		return true
	}
	return false
}

// presetListJuicySF is the SF2 branch of preset.list. Bank semantics are
// explicit: the kernel program list belongs to the currently selected bank and
// is tagged with it; bank-0 rows always use the GM Level 1 label table and
// bank-128 rows use the registered course kits (plus the kernel kit list when
// that list is the bank-128 list). Every returned row carries its bank and
// name_source, and exactly the returned rows are recorded as the session's
// preset.list evidence for a later bank+preset preset.load.
func (h *Harness) presetListJuicySF(ctx context.Context, cmd map[string]any, instrument presetTrackInstrument) (map[string]any, error) {
	bank, currentPreset, currentErr := h.presetJuicySFCurrentBankPreset(ctx, instrument.TrackID, instrument.PluginID)
	if currentErr != nil {
		return map[string]any{
			"status":       "ok",
			"available":    false,
			"instrument":   string(presetInstrumentJuicySF),
			"track_id":     instrument.TrackID,
			"track_name":   instrument.TrackName,
			"plugin_id":    instrument.PluginID,
			"plugin_name":  instrument.PluginName,
			"degrade":      "sf2_surface_unavailable",
			"degrade_note": fmt.Sprintf("目标轨 %q 是 Juicy SF，但内核参数面读不到 bank/preset（%v）：无法列当前音色，也不写入。如实报告，不按 Surge 继续查。", instrument.TrackName, currentErr),
		}, nil
	}
	programs, programInfo, listErr := h.presetSF2KernelPrograms(ctx, instrument.PluginID, bank)
	catalog := presetSF2ProgramCatalog(bank, programs)

	// Degrade honesty: without a readable, loaded kernel program table the
	// bank-0 GM rows are withheld from the listing (they would describe a
	// soundfont the plugin has not loaded); the registered kits stay listable.
	listable := catalog
	degrade := ""
	degradeNote := ""
	switch {
	case listErr != nil:
		degrade = "sf2_program_list_unavailable"
		degradeNote = fmt.Sprintf("Juicy SF 的 bank/preset 参数可读可写，但内核程序表读不到（%v）：只列已登记的 128 鼓组（Power 128/16、808/909 128/25），bank-0 程序名不编造。", listErr)
	case programInfo["available"] != true:
		degrade = "sf2_program_list_unavailable"
		degradeNote = "内核 plugin_list_programs 没返回 Juicy SF 程序表（插件可能未载入音色库或未实现 IUnitInfo）：只列已登记的 128 鼓组，bank-0 程序名不编造。"
	case programInfo["soundfont_loaded"] != true:
		degrade = "soundfont_not_loaded"
		degradeNote = fmt.Sprintf("Juicy SF 还没载入音色库（bank %d 程序表首项仍是 %q）：程序名不可信，写入 bank/preset 也不会出声。课程试听链路通常会自动装载 GeneralUser GS；先装配/试听一次再换音色。", bank, programInfo["first_program_name"])
	}
	if degrade != "" {
		kept := make([]presetSF2Program, 0, len(catalog))
		for _, program := range catalog {
			if program.Bank == 0 && program.Source == presetSF2NameSourceGM {
				continue
			}
			kept = append(kept, program)
		}
		listable = kept
	}

	rows := make([]map[string]any, 0, len(listable))
	for _, program := range listable {
		rows = append(rows, presetSF2Row(program, bank, currentPreset))
	}

	query := strings.TrimSpace(firstString(cmd, "query", "instrument", "instrument_query"))
	class := strings.TrimSpace(firstString(cmd, "class", "instrument_class"))
	keyword := strings.TrimSpace(firstString(cmd, "keyword", "name_keyword"))
	bankFilter, hasBankFilter := presetIntArg(cmd, "bank", "bank_number")
	presetFilter, hasPresetFilter := presetIntArg(cmd, "preset", "program", "program_index", "patch")
	limit := presetListDefaultLimit
	if raw, ok := numberValueFromMap(cmd, "limit"); ok && !math.IsNaN(raw) && !math.IsInf(raw, 0) && raw > 0 {
		limit = int(math.Min(math.Round(raw), presetListMaxLimit))
	}
	filtered := rows
	if hasBankFilter {
		filtered = presetFilterRows(filtered, func(row map[string]any) bool {
			return int(rowNumber(row, "bank")) == bankFilter
		})
	}
	if hasPresetFilter {
		filtered = presetFilterRows(filtered, func(row map[string]any) bool {
			return int(rowNumber(row, "preset")) == presetFilter
		})
	}
	if class != "" {
		if presetSF2IsDrumQuery(class) {
			filtered = presetFilterRows(filtered, func(row map[string]any) bool {
				return int(rowNumber(row, "bank")) >= 128
			})
		} else {
			filtered = presetFilterRows(filtered, func(row map[string]any) bool {
				return strings.Contains(strings.ToLower(fmt.Sprint(row["name"])), strings.ToLower(class))
			})
		}
	}
	if query != "" {
		filtered = presetFilterRows(filtered, func(row map[string]any) bool {
			return presetSF2RowMatchesQuery(row, query)
		})
	}
	if keyword != "" {
		filtered = presetFilterRows(filtered, func(row map[string]any) bool {
			return strings.Contains(strings.ToLower(fmt.Sprint(row["name"])), strings.ToLower(keyword))
		})
	}

	total := len(filtered)
	limited := filtered
	if len(limited) > limit {
		limited = limited[:limit]
	}
	// Record exactly the rows this call disclosed: preset.load may use a
	// bank/preset address only when the model has actually seen that row.
	h.recordPresetListEvidence(instrument.TrackID, instrument.PluginID, limited)

	current := map[string]any{
		"bank":          bank,
		"preset":        currentPreset,
		"source":        "kernel_readback",
		"name_verified": false,
	}
	if name, source := presetSF2NameForAddress(catalog, bank, currentPreset); name != "" {
		current["name"] = name
		current["name_source"] = source
		current["name_verified"] = true
	}
	out := map[string]any{
		"status":           "ok",
		"available":        true,
		"instrument":       string(presetInstrumentJuicySF),
		"instrument_label": "Juicy SF + GeneralUser GS (SF2 bank/preset)",
		"track_id":         instrument.TrackID,
		"track_name":       instrument.TrackName,
		"plugin_id":        instrument.PluginID,
		"plugin_name":      instrument.PluginName,
		"current":          current,
		"rows":             limited,
		"count":            len(limited),
		"total":            total,
		"limit":            limit,
		"hint":             "SF2 bank 0 是 GM 旋律音色（0/40 Violin、0/2 Electric Grand Piano），bank 128 是鼓组（128/16 Power、128/25 808/909）。先用 query/keyword 查行，再 preset.load {track_id, preset_name}（推荐）或 {track_id, bank, preset}（bank/preset 必须来自本次 preset.list 返回的行）。",
		"program_list":     programInfo,
		"bank_tables":      presetSF2BankTableSummary(listable),
	}
	if source, ok := current["name_source"]; ok {
		out["name_source"] = source
	}
	if degrade != "" {
		out["degrade"] = degrade
		out["degrade_note"] = degradeNote
	}
	if total == 0 && degrade == "" {
		out["degrade"] = "no_sf2_program_match"
		out["degrade_note"] = fmt.Sprintf("GeneralUser GS 程序表 + 已登记鼓组里没有命中筛选的行（query=%q）：如实报告，不硬造候选；可用 preset.list {track_id} 查看全部。", query)
	}
	return out, nil
}

// presetSF2BankTableSummary groups the listable catalog by bank+source so the
// response states which reviewed table backs each bank.
func presetSF2BankTableSummary(catalog []presetSF2Program) []map[string]any {
	type tableKey struct {
		bank   int
		source string
	}
	counts := make(map[tableKey]int)
	order := make([]tableKey, 0, 3)
	for _, program := range catalog {
		key := tableKey{bank: program.Bank, source: program.Source}
		if _, ok := counts[key]; !ok {
			order = append(order, key)
		}
		counts[key]++
	}
	sort.SliceStable(order, func(i, j int) bool {
		if order[i].bank != order[j].bank {
			return order[i].bank < order[j].bank
		}
		return order[i].source < order[j].source
	})
	out := make([]map[string]any, 0, len(order))
	for _, key := range order {
		out = append(out, map[string]any{
			"bank":          key.bank,
			"source":        key.source,
			"name_source":   key.source,
			"program_count": counts[key],
		})
	}
	return out
}

func presetFilterRows(rows []map[string]any, keep func(map[string]any) bool) []map[string]any {
	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		if keep(row) {
			out = append(out, row)
		}
	}
	return out
}

// presetLoadJuicySF writes one SF2 bank/preset onto a Juicy SF instance via
// set_plugin_param {value_text} and verifies both numbers by a fresh
// get_plugin_parameters read-back before saving the project.
//
// B2-B-PRESET-SF2-NAME-1 selector discipline:
//   - preset_name: resolved against the bank-explicit catalog BEFORE writing;
//     an unknown/ambiguous name or a conflicting bank/preset means zero writes;
//   - bare bank/preset: accepted only for an address a prior preset.list in this
//     session actually disclosed (GM-number guessing is refused), and bank must
//     be explicit (never inferred from the currently selected bank);
//   - the receipt name is resolved from the POST-write bank table, the same
//     catalog preset.current uses, so one address never reports two names.
func (h *Harness) presetLoadJuicySF(ctx context.Context, cmd map[string]any, instrument presetTrackInstrument) (map[string]any, error) {
	if strings.TrimSpace(instrument.PluginID) == "" {
		return nil, fmt.Errorf("preset.load: track %q has a Juicy SF instrument but no locatable plugin id", instrument.TrackID)
	}
	presetPath := strings.TrimSpace(firstString(cmd, "preset_path", "path"))
	bank, hasBank := presetIntArg(cmd, "bank", "bank_number")
	preset, hasPreset := presetIntArg(cmd, "preset", "program", "program_index", "patch")
	selectorName := strings.TrimSpace(firstString(cmd, "preset_name", "program_name", "name", "patch_name"))

	// The kernel program list belongs to the currently selected bank, so read
	// that bank before any name resolution and tag the list with it.
	currentBank, _, currentErr := h.presetJuicySFCurrentBankPreset(ctx, instrument.TrackID, instrument.PluginID)
	if currentErr != nil {
		return map[string]any{
			"status":       "ok",
			"loaded":       false,
			"available":    false,
			"instrument":   string(presetInstrumentJuicySF),
			"track_id":     instrument.TrackID,
			"plugin_id":    instrument.PluginID,
			"degrade":      "sf2_surface_unavailable",
			"degrade_note": fmt.Sprintf("Juicy SF 的 bank/preset 参数面读不到（%v）：既无法解析名字也无法回读验证，零写入。如实报告。", currentErr),
		}, nil
	}
	programs, _, _ := h.presetSF2KernelPrograms(ctx, instrument.PluginID, currentBank)
	catalog := presetSF2ProgramCatalog(currentBank, programs)
	requestedName := ""
	if selectorName != "" {
		resolved, ok, candidates := presetSF2ResolveName(selectorName, catalog)
		if !ok {
			return map[string]any{
				"status":       "ok",
				"loaded":       false,
				"available":    false,
				"instrument":   string(presetInstrumentJuicySF),
				"track_id":     instrument.TrackID,
				"plugin_id":    instrument.PluginID,
				"degrade":      "sf2_program_name_ambiguous",
				"degrade_note": fmt.Sprintf("「%s」在 bank 0 GM 表 + 已登记 128 鼓组里没有唯一匹配：候选 %v。先用 preset.list {track_id, query} 查行，再按行里的 preset_name 或 bank/preset 装载；不按 GM 编号猜地址。", selectorName, candidates),
				"candidates":   candidates,
			}, nil
		}
		if hasBank || hasPreset {
			if (hasBank && resolved.Bank != bank) || (hasPreset && resolved.Preset != preset) {
				return map[string]any{
					"status":       "ok",
					"loaded":       false,
					"instrument":   string(presetInstrumentJuicySF),
					"track_id":     instrument.TrackID,
					"degrade":      "sf2_selector_conflict",
					"degrade_note": fmt.Sprintf("preset_name「%s」= bank %d preset %d，与传入的 bank/preset 不一致；零写入。", selectorName, resolved.Bank, resolved.Preset),
				}, nil
			}
		}
		bank, preset = resolved.Bank, resolved.Preset
		hasBank, hasPreset = true, true
		requestedName = resolved.Name
	}
	if !hasPreset {
		if presetPath != "" {
			return map[string]any{
				"status":       "ok",
				"loaded":       false,
				"instrument":   string(presetInstrumentJuicySF),
				"track_id":     instrument.TrackID,
				"plugin_id":    instrument.PluginID,
				"degrade":      "sf2_requires_bank_preset",
				"degrade_note": "目标轨乐器是 Juicy SF（SF2），不是 Surge XT：.fxp 预设不适用，零写入。请用 preset.list 查行后传 preset_name，或传 bank+preset（808/909 = bank 128 preset 25）。",
			}, nil
		}
		return nil, errors.New("preset.load on a Juicy SF track requires preset_name or bank+preset (e.g. bank 128 preset 25 for 808/909); .fxp presets only apply to Surge XT")
	}
	if !hasBank {
		// The old code defaulted to the currently selected bank, which is how a
		// bare GM program number (40) slipped into whichever bank happened to be
		// selected (128 → Brush). Bank must be explicit evidence.
		return map[string]any{
			"status":       "ok",
			"loaded":       false,
			"available":    false,
			"instrument":   string(presetInstrumentJuicySF),
			"track_id":     instrument.TrackID,
			"plugin_id":    instrument.PluginID,
			"degrade":      "sf2_requires_bank",
			"degrade_note": "SF2 装载需要显式 bank（bank 0 = GM 旋律音色，bank 128 = 鼓组）：不把 preset 号套到当前 bank 上猜地址。先 preset.list 查行，或直接传 preset_name。",
		}, nil
	}
	if bank < 0 || bank > presetSF2MaxBank {
		return nil, fmt.Errorf("preset.load: bank %d out of range 0..%d", bank, presetSF2MaxBank)
	}
	if preset < 0 || preset > presetSF2MaxPreset {
		return nil, fmt.Errorf("preset.load: preset %d out of range 0..%d", preset, presetSF2MaxPreset)
	}
	if requestedName == "" && !h.presetSF2AddressHasListEvidence(instrument.TrackID, instrument.PluginID, bank, preset) {
		// No preset_name and no preset.list row disclosed this exact address:
		// refuse rather than accept a GM-number guess.
		return map[string]any{
			"status":       "ok",
			"loaded":       false,
			"available":    false,
			"instrument":   string(presetInstrumentJuicySF),
			"track_id":     instrument.TrackID,
			"plugin_id":    instrument.PluginID,
			"bank":         bank,
			"preset":       preset,
			"degrade":      "sf2_address_not_listed",
			"degrade_note": fmt.Sprintf("bank %d preset %d 没有出现在本会话 preset.list 返回的行里：不按 GM 编号猜地址，零写入。先 preset.list {track_id, query} 查行，再按行装载；或直接传 preset_name。", bank, preset),
		}, nil
	}

	planned := 2
	writeSteps := []struct {
		paramID string
		value   int
	}{
		{juiceSFBankParamID, bank},
		{juiceSFProgramParamID, preset},
	}
	for _, step := range writeSteps {
		if err := h.presetSetSF2Param(ctx, instrument.TrackID, instrument.PluginID, step.paramID, step.value); err != nil {
			return map[string]any{
				"status":         "ok",
				"loaded":         false,
				"saved":          false,
				"instrument":     string(presetInstrumentJuicySF),
				"track_id":       instrument.TrackID,
				"plugin_id":      instrument.PluginID,
				"verified_steps": 0,
				"planned_steps":  planned,
				"failed_step":    map[string]any{"param_id": step.paramID, "value": step.value},
				"failure_detail": err.Error(),
				"degrade_note":   "SF2 音色写入被内核拒绝：工程未保存，音色未完成替换。如实报告，不声称已换音色。",
			}, nil
		}
	}
	readBank, readPreset, readErr := h.presetJuicySFCurrentBankPreset(ctx, instrument.TrackID, instrument.PluginID)
	if readErr != nil {
		return map[string]any{
			"status":         "ok",
			"loaded":         false,
			"saved":          false,
			"instrument":     string(presetInstrumentJuicySF),
			"track_id":       instrument.TrackID,
			"plugin_id":      instrument.PluginID,
			"verified_steps": 0,
			"planned_steps":  planned,
			"failure_detail": fmt.Sprintf("bank/preset 写入后回读失败: %v", readErr),
			"degrade_note":   "读回失败=诚实披露不编造：工程未保存，音色未确认替换。",
		}, nil
	}
	if readBank != bank || readPreset != preset {
		return map[string]any{
			"status":         "ok",
			"loaded":         false,
			"saved":          false,
			"instrument":     string(presetInstrumentJuicySF),
			"track_id":       instrument.TrackID,
			"plugin_id":      instrument.PluginID,
			"verified_steps": 0,
			"planned_steps":  planned,
			"failure_detail": fmt.Sprintf("read-back mismatch: requested bank=%d preset=%d, read back bank=%d preset=%d", bank, preset, readBank, readPreset),
			"degrade_note":   "回读与写入不一致：工程未保存，音色未完成替换。如实报告，不声称装载成功。",
		}, nil
	}

	saveReply, _, saveErr := h.kernel.SendCommand(ctx, map[string]any{"cmd": "save_project"})
	saveOK := saveErr == nil && firstString(saveReply, "status") == "ok"
	if !saveOK {
		return map[string]any{
			"status":         "ok",
			"loaded":         false,
			"saved":          false,
			"instrument":     string(presetInstrumentJuicySF),
			"track_id":       instrument.TrackID,
			"plugin_id":      instrument.PluginID,
			"bank":           bank,
			"preset":         preset,
			"verified_steps": planned,
			"planned_steps":  planned,
			"failure_detail": fmt.Sprintf("all %d SF2 writes verified but save_project failed: kernel status=%q err=%v", planned, firstString(saveReply, "status"), saveErr),
			"degrade_note":   "参数已写入运行中的内核但工程保存失败：如实披露，不声称装载完成。",
		}, nil
	}

	// Name resolution happens AFTER the bank+preset write: the kernel program
	// list now belongs to the written bank, and the catalog is the same one
	// preset.current uses — the same address therefore reports the same name.
	postPrograms, postInfo, postErr := h.presetSF2KernelPrograms(ctx, instrument.PluginID, bank)
	postCatalog := presetSF2ProgramCatalog(bank, postPrograms)
	name, nameSource := presetSF2NameForAddress(postCatalog, bank, preset)
	nameVerified := name != ""

	record := presetLoadRecord{
		TrackID:       instrument.TrackID,
		PluginID:      instrument.PluginID,
		PresetName:    name,
		LoadedAt:      time.Now(),
		WrittenSteps:  planned,
		Bank:          bank,
		Preset:        preset,
		Instrument:    string(presetInstrumentJuicySF),
		HasSF2Address: true,
	}
	h.recordPresetLoad(record)

	program := map[string]any{
		"bank":          bank,
		"preset":        preset,
		"name":          name,
		"name_source":   nameSource,
		"name_verified": nameVerified,
	}
	out := map[string]any{
		"status":         "ok",
		"loaded":         true,
		"saved":          true,
		"instrument":     string(presetInstrumentJuicySF),
		"track_id":       instrument.TrackID,
		"plugin_id":      instrument.PluginID,
		"bank":           bank,
		"preset":         preset,
		"program":        program,
		"name":           name,
		"name_source":    nameSource,
		"name_verified":  nameVerified,
		"verified_steps": planned,
		"planned_steps":  planned,
		"readback":       map[string]any{"bank": readBank, "preset": readPreset},
		"param_ids":      map[string]any{"bank": juiceSFBankParamID, "program": juiceSFProgramParamID},
		"program_list":   postInfo,
	}
	if postErr != nil {
		out["name_table_note"] = fmt.Sprintf("写后内核程序表读取失败（%v）；名字若来自已核对静态表（bank 0 GM 标签 / 128 登记鼓组）仍按该表给出，否则留空不编造。", postErr)
	}
	if !nameVerified {
		// The write itself is verified by the bank/preset read-back; the NAME is
		// not. Disclose that instead of inventing one ("Brush" everywhere is the
		// exact failure this card removes).
		out["degrade"] = "sf2_program_name_unresolved"
		out["degrade_note"] = fmt.Sprintf("bank %d preset %d 已写入并回读一致，但该地址的名字在已核对表里解析不到（来源：bank 0 GM 表 / 128 登记鼓组 / bank-%d 内核程序表）：不编造名称。", bank, preset, bank)
	}
	if nameVerified && requestedName != "" && !strings.EqualFold(name, requestedName) {
		// Two tables disagree about the same address: do not claim the name
		// matches — disclose both and withhold name_verified.
		out["name_verified"] = false
		program["name_verified"] = false
		out["degrade"] = "sf2_name_conflict"
		out["name_conflict"] = map[string]any{"requested": requestedName, "resolved": name, "requested_source": "preset_name", "resolved_source": nameSource}
		out["degrade_note"] = fmt.Sprintf("写入地址 %d/%d 的名字「%s」与请求名「%s」不一致：不声称名称一致，请 preset.current 复核。", bank, preset, name, requestedName)
	}
	return out, nil
}

// presetSetSF2Param writes one SF2 address component through the plugin's
// display-text channel (Juicy SF's bank/preset are normalized parameters whose
// GM number is the display text; 613-B/613-D same convention).
func (h *Harness) presetSetSF2Param(ctx context.Context, trackID, pluginID, paramID string, value int) error {
	if h.kernel == nil {
		return errors.New("未连接内核")
	}
	text := strconv.Itoa(value)
	reply, _, err := h.kernel.SendCommand(ctx, map[string]any{
		"cmd":        "set_plugin_param",
		"track_id":   trackID,
		"plugin_id":  pluginID,
		"param_id":   paramID,
		"value_text": text,
		"confirmed":  true,
	})
	if err != nil {
		return fmt.Errorf("set_plugin_param %s=%s failed: %w", paramID, text, err)
	}
	if firstString(reply, "status") != "ok" {
		return fmt.Errorf("set_plugin_param %s=%s rejected: kernel status=%q message=%q", paramID, text, firstString(reply, "status"), firstString(reply, "message"))
	}
	return nil
}

// presetSF2ResolveName resolves a preset name against the bank-explicit catalog
// (bank 0 GM table + registered/kernel bank-128 kits). Exact (case-insensitive)
// matches win; otherwise a unique substring match is accepted ("808" → 808/909).
// Ambiguous or missing names return the candidate strings, never a guessed
// address.
func presetSF2ResolveName(name string, catalog []presetSF2Program) (presetSF2Program, bool, []string) {
	needle := strings.ToLower(strings.TrimSpace(name))
	if needle == "" {
		return presetSF2Program{}, false, nil
	}
	exact := make([]presetSF2Program, 0, 2)
	for _, candidate := range catalog {
		if strings.ToLower(candidate.Name) == needle {
			exact = append(exact, candidate)
		}
	}
	if len(exact) == 1 {
		return exact[0], true, nil
	}
	if len(exact) > 1 {
		return presetSF2Program{}, false, presetSF2ProgramLabels(exact)
	}
	matches := make([]presetSF2Program, 0, 2)
	for _, candidate := range catalog {
		if strings.Contains(strings.ToLower(candidate.Name), needle) {
			matches = append(matches, candidate)
		}
	}
	if len(matches) == 1 {
		return matches[0], true, nil
	}
	if len(matches) > 1 {
		return presetSF2Program{}, false, presetSF2ProgramLabels(matches)
	}
	return presetSF2Program{}, false, nil
}

// presetSF2ProgramLabels renders ambiguous candidates as "Name (bank B preset P)".
func presetSF2ProgramLabels(programs []presetSF2Program) []string {
	labels := make([]string, 0, len(programs))
	for _, program := range programs {
		labels = append(labels, fmt.Sprintf("%s (bank %d preset %d)", program.Name, program.Bank, program.Preset))
	}
	return labels
}

// presetCurrentJuicySF reads the live SF2 bank/preset back from the kernel and
// resolves the program name from the same bank-explicit catalog preset.load
// uses (never guessing; bank 0 = GM labels, bank 128 = registered/kernel kits).
func (h *Harness) presetCurrentJuicySF(ctx context.Context, trackID, pluginID string) (map[string]any, error) {
	bank, preset, err := h.presetJuicySFCurrentBankPreset(ctx, trackID, pluginID)
	if err != nil {
		return map[string]any{
			"status":       "ok",
			"available":    false,
			"instrument":   string(presetInstrumentJuicySF),
			"track_id":     trackID,
			"plugin_id":    pluginID,
			"degrade":      "sf2_surface_unavailable",
			"degrade_note": fmt.Sprintf("Juicy SF 的 bank/preset 参数面读不到（%v）：无法回读当前音色。如实报告，不编造。", err),
		}, nil
	}
	programs, programInfo, _ := h.presetSF2KernelPrograms(ctx, pluginID, bank)
	catalog := presetSF2ProgramCatalog(bank, programs)
	name, nameSource := presetSF2NameForAddress(catalog, bank, preset)
	nameVerified := name != ""
	current := map[string]any{
		"bank":          bank,
		"preset":        preset,
		"name":          name,
		"source":        "kernel_readback",
		"name_source":   nameSource,
		"name_verified": nameVerified,
	}
	out := map[string]any{
		"status":        "ok",
		"available":     true,
		"instrument":    string(presetInstrumentJuicySF),
		"track_id":      trackID,
		"plugin_id":     pluginID,
		"bank":          bank,
		"preset":        preset,
		"current":       current,
		"name":          name,
		"program_list":  programInfo,
		"source":        "kernel_readback",
		"name_source":   nameSource,
		"name_verified": nameVerified,
		"degrade_note":  "Juicy SF 的 bank/preset 来自内核参数面回读（显示值为 GM 编号）；bank 0 名称来自 GM Level 1 表，bank 128 名称来自课程登记鼓组（内核表属于 128 时并含内核鼓组行）。与 preset.load 回执同一函数/同一表，同一地址同名。",
	}
	if !nameVerified {
		out["degrade"] = "program_name_unknown"
		out["degrade_note"] = fmt.Sprintf("bank %d preset %d 已从内核回读，但该地址不在已核对程序表（bank 0 GM 表 + 128 登记/内核鼓组）：不编造名称。", bank, preset)
	}
	return out, nil
}

// presetMin avoids depending on the Go 1.21+ builtin min.
func presetMin(a, b int) int {
	if a < b {
		return a
	}
	return b
}
