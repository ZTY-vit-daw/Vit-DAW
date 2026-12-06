package chat

// 606 S3a 顺带修复：eduJamSessionCard 末尾自递归（chat/edu_jam_chat.go:1699→1725）。
// 旧实现在“项目包未启用/未命中缓存 + 普通工程 legacy 卡”路径上 `return s.eduJamSessionCard(session)`
// = 无限递归 → 栈溢出崩溃；正确行为=回退 legacy levels 目录卡（注释既有语义）。
// 本测试固定：无 project UUID 的会话（普通工程）从 legacy levels 目录装载卡。

import (
	"testing"
)

func TestEduJamSessionCardLegacyFallbackNoRecursion(t *testing.T) {
	// 仓库夹具只读；env 指到既有 levels 目录（edu_jam_chat_test.go 同款夹具）。
	t.Setenv("VIT_EDU_LEVELS_DIR", eduJamTestLevelsDir)
	server := &Server{}
	card, err := server.eduJamSessionCard(eduJamSession{
		SchemaVersion:  eduJamSessionSchemaVersion,
		LevelID:        eduJamDefaultLevelID,
		ConversationID: "conv-606-recursion",
	})
	if err != nil {
		t.Fatalf("普通工程会话回退 legacy levels 卡失败（自递归修复回归）: %v", err)
	}
	if card == nil {
		t.Fatalf("legacy levels 卡装载返回 nil card")
	}
	if card.ID != eduJamDefaultLevelID {
		t.Fatalf("装载卡 id=%q（want %q）", card.ID, eduJamDefaultLevelID)
	}
	if len(card.Nodes) == 0 {
		t.Fatalf("legacy 卡 nodes 为空（夹具异常）")
	}
}

// TestEduJamSessionCardLegacyMissingLevelFailsHonest legacy 卡不可加载时如实报错
// （不递归、不静默吞）。
func TestEduJamSessionCardLegacyMissingLevelFailsHonest(t *testing.T) {
	t.Setenv("VIT_EDU_LEVELS_DIR", t.TempDir())
	server := &Server{}
	if _, err := server.eduJamSessionCard(eduJamSession{
		SchemaVersion:  eduJamSessionSchemaVersion,
		LevelID:        "no-such-level",
		ConversationID: "conv-606-recursion-missing",
	}); err == nil {
		t.Fatalf("legacy 卡不可加载须如实报错（fail-honest）")
	}
}
