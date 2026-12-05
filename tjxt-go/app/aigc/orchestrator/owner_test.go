package orchestrator

import "testing"

func TestConversationOwnership(t *testing.T) {
	main, _ := newChain(t)

	if !main.CheckOwner("conv-own", 1001) {
		t.Fatal("first access should bind owner")
	}
	if !main.CheckOwner("conv-own", 1001) {
		t.Fatal("same user should pass")
	}
	if main.CheckOwner("conv-own", 2002) {
		t.Fatal("different user must be rejected")
	}
}
