package lessonbank

import (
	"fmt"
	"testing"
)

// TestDeriveStepBindingsFromProductionBank 是 532 E-2 真栈窗首跑缺陷的回归锚：
// 生产题库（519）+ 三卷生产语料必须能派生 s1..s11 全部题目绑定并构造载荷——
// 否则真实栈 lesson/start 以 bank_integrity「题目绑定未配置（D-4）」拒绝启动，
// 而零栈测试（注入 Course 绑定）覆盖不到这条接线。
func TestDeriveStepBindingsFromProductionBank(t *testing.T) {
	corpus, err := LoadCorpus(
		repoPath(t, "coord", "runs", "LESSON-READINGS-1", "readings.yaml"),
		repoPath(t, "coord", "lesson-designs", "music-creation-unit2", "lessonbank", "unit2-core-materials.readings.yaml"),
		repoPath(t, "coord", "lesson-designs", "music-creation-unit2", "lessonbank", "unit2-lieshimuqian.readings.yaml"),
	)
	if err != nil {
		t.Fatalf("生产三卷语料合并失败: %v", err)
	}
	loaded, err := LoadBankFile(repoPath(t, "coord", "lesson-designs", "music-creation-unit2", "lessonbank", "bank.yaml"), corpus)
	if err != nil {
		t.Fatalf("生产题库应通过三验，却被拒绝：\n%v", err)
	}
	bindings, err := DeriveStepBindings(loaded.Bank)
	if err != nil {
		t.Fatalf("生产题库绑定派生失败: %v", err)
	}
	for i := 1; i <= 11; i++ {
		step := fmt.Sprintf("s%d", i)
		pair, ok := bindings[step]
		if !ok {
			t.Fatalf("知识点 %s 未派生绑定（D-4 自描述缺失）：%v", step, bindings)
		}
		for _, qid := range pair {
			if _, err := BuildPayload(loaded, qid); err != nil {
				t.Fatalf("%s 绑定题 %q 载荷构造失败: %v", step, qid, err)
			}
		}
	}
}

// TestDeriveStepBindingsStructuralRules：结构判据（歧义/缺等价题/无链）全闭集。
func TestDeriveStepBindingsStructuralRules(t *testing.T) {
	// 歧义：同一知识点两道主用题 → fail-closed，不猜。
	ambiguous := &QuestionBank{Questions: []Question{
		{ID: "a", KnowledgePoint: "s1", EquivalentQuestion: "e1"},
		{ID: "b", KnowledgePoint: "s1", EquivalentQuestion: "e2"},
		{ID: "e1", KnowledgePoint: "s1"},
		{ID: "e2", KnowledgePoint: "s1"},
	}}
	if _, err := DeriveStepBindings(ambiguous); err == nil {
		t.Fatal("同一知识点多主用题必须报歧义")
	}
	// 等价题不在卷内 → fail-closed。
	missing := &QuestionBank{Questions: []Question{
		{ID: "a", KnowledgePoint: "s1", EquivalentQuestion: "nope"},
	}}
	if _, err := DeriveStepBindings(missing); err == nil {
		t.Fatal("等价题缺失必须报错")
	}
	// 无等价题链 → 空 map（既有「未绑定」披露语义不变）。
	noChain := &QuestionBank{Questions: []Question{{ID: "a", KnowledgePoint: "s1"}}}
	out, err := DeriveStepBindings(noChain)
	if err != nil || len(out) != 0 {
		t.Fatalf("无等价题链应返回空绑定，got %v err=%v", out, err)
	}
}
