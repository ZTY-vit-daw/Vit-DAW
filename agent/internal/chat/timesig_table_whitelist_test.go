package chat

import "testing"

// 490 AGENT-TIMESIG-TABLE-1: the chat capability whitelist must carry the
// whole-table meter tool. A missing line shadows
// transport.set_time_signature_table from the model in chat-driven agent
// loops (same mechanism as the 276/282 whitelist anchors).
func TestAgentLoopTransportToolsIncludeTimeSignatureTable(t *testing.T) {
	found := false
	for _, name := range agentLoopTransportTools() {
		if name == "transport.set_time_signature_table" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("agentLoopTransportTools missing transport.set_time_signature_table")
	}
}
