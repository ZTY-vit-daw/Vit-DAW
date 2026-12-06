package chat

import "testing"

// KERNEL-NEWPROJ-NAME-1：/agent/ui/state project 记录透传内核创建时工程名。
// 具名（shadow 携 project_name）→键在场；未名草稿/旧内核→键缺席（旧形状逐位
// 不变，工程面回退路径派生名）。
func TestUIProjectStatePassesThroughProjectName(t *testing.T) {
	named := uiProjectState(map[string]any{
		"initialized":  true,
		"project_path": "",
		"project_name": "演示工程_甲",
	})
	if got, ok := named["project_name"]; !ok || got != "演示工程_甲" {
		t.Fatalf("project_name = %#v (present=%t), want 演示工程_甲", got, ok)
	}
	if named["project_path"] != "" {
		t.Fatalf("project_path passthrough = %#v", named["project_path"])
	}

	legacy := uiProjectState(map[string]any{
		"initialized":  true,
		"project_path": "D:/demo/Unsaved.vit",
	})
	if _, present := legacy["project_name"]; present {
		t.Fatalf("legacy shape must not gain a project_name key: %#v", legacy["project_name"])
	}
	if legacy["project_path"] != "D:/demo/Unsaved.vit" {
		t.Fatalf("legacy project_path = %#v", legacy["project_path"])
	}
}
