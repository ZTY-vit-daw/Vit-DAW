package legamedesign

// 609-E CATALOG-ALIAS-1：loadMaterialCatalog 同文件别名准入规则测试（表驱动，零写盘违规：
// catalog YAML 写 t.TempDir()）。
//
// 口径（卡 2026-12-03-609-E-CATALOG-ALIAS-1）：
//   - 同文件多条登记允许，条件是各条 status 与 sound_check 完全一致；
//   - 不一致 = fail-closed，文案含「准入字段不一致」并列出冲突 id；
//   - byFile 取首条命中（准入字段已保证一致，取哪条对判定无差别）；
//   - 空 file 条目跳过（不误判重复）；文件缺失仍返回 (nil,nil)。

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadMaterialCatalogAlias(t *testing.T) {
	const head = "schema_version: vit.lesson_material_catalog.v0\nitems:\n"
	cases := []struct {
		name       string
		yaml       string
		wantErr    string // 非空=须报错且错误文案含此串
		wantErrID  string // 报错文案还须含的冲突 id（wantErr 非空时校验）
		wantItems  int    // 期望条目数（wantErr 为空时校验）
		byFileWant string // byFile 命中条目 status（wantErr 为空且非空时校验）
	}{
		{
			name: "alias-consistent-admitted",
			yaml: head + "  - {id: hist-entry, file: assets/midi/x.mid, status: generated_symbolic_checked, sound_check: not_performed}\n" +
				"  - {id: ref-key-entry, file: assets/midi/x.mid, status: generated_symbolic_checked, sound_check: not_performed}\n",
			wantItems:  2,
			byFileWant: "generated_symbolic_checked",
		},
		{
			name: "alias-status-mismatch-fail-closed",
			yaml: head + "  - {id: hist-entry, file: assets/midi/x.mid, status: generated_symbolic_checked, sound_check: not_performed}\n" +
				"  - {id: ref-key-entry, file: assets/midi/x.mid, status: transcribed_unverified, sound_check: not_performed}\n",
			wantErr:   "准入字段不一致",
			wantErrID: "ref-key-entry",
		},
		{
			name: "alias-sound-check-mismatch-fail-closed",
			yaml: head + "  - {id: hist-entry, file: assets/midi/x.mid, status: generated_symbolic_checked, sound_check: not_performed}\n" +
				"  - {id: ref-key-entry, file: assets/midi/x.mid, status: generated_symbolic_checked, sound_check: performed}\n",
			wantErr:   "准入字段不一致",
			wantErrID: "hist-entry",
		},
		{
			name: "distinct-files-unchanged",
			yaml: head + "  - {id: a-entry, file: assets/midi/x.mid, status: generated_symbolic_checked, sound_check: not_performed}\n" +
				"  - {id: b-entry, file: assets/midi/b.mid, status: transcribed_unverified, sound_check: \"\"}\n",
			wantItems:  2,
			byFileWant: "generated_symbolic_checked",
		},
		{
			name: "empty-file-entry-skipped",
			yaml: head + "  - {id: empty-entry, file: \"\", status: whatever, sound_check: \"\"}\n" +
				"  - {id: real-entry, file: assets/midi/x.mid, status: generated_symbolic_checked, sound_check: not_performed}\n",
			wantItems:  2,
			byFileWant: "generated_symbolic_checked",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			rel := filepath.Join("assets", "catalog.yaml")
			full := filepath.Join(dir, rel)
			if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
				t.Fatalf("mkdir: %v", err)
			}
			if err := os.WriteFile(full, []byte(c.yaml), 0o644); err != nil {
				t.Fatalf("写 catalog 夹具失败: %v", err)
			}
			cat, err := loadMaterialCatalog(dir, rel)
			if c.wantErr != "" {
				if err == nil {
					t.Fatalf("期望报错（含 %q），got nil（catalog=%+v）", c.wantErr, cat)
				}
				if !strings.Contains(err.Error(), c.wantErr) {
					t.Fatalf("错误文案须含 %q，got: %v", c.wantErr, err)
				}
				if !strings.Contains(err.Error(), c.wantErrID) {
					t.Fatalf("错误文案须列冲突 id %q，got: %v", c.wantErrID, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("不应报错: %v", err)
			}
			if cat == nil || len(cat.Items) != c.wantItems {
				t.Fatalf("条目数须 %d（别名条目保留），got %+v", c.wantItems, cat)
			}
			item, ok := cat.byFile("assets/midi/x.mid")
			if c.byFileWant != "" {
				if !ok {
					t.Fatalf("byFile 须命中 assets/midi/x.mid")
				}
				if item.Status != c.byFileWant {
					t.Fatalf("byFile 命中条目 status=%q, want %q", item.Status, c.byFileWant)
				}
			}
		})
	}
}

// TestLoadMaterialCatalogMissingStillNil：文件缺失仍返回 (nil,nil)（609-E 口径 3：
// 既有行为不动；与别名规则正交，钉住不回归）。
func TestLoadMaterialCatalogMissingStillNil(t *testing.T) {
	dir := t.TempDir()
	cat, err := loadMaterialCatalog(dir, filepath.Join("assets", "catalog.yaml"))
	if err != nil || cat != nil {
		t.Fatalf("文件缺失须返回 (nil,nil)，got cat=%v err=%v", cat, err)
	}
}
