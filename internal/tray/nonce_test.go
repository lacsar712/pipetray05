package tray

import "testing"

// 管排托盘·nonce 防重放：相同 route_token 二次提交必须被拒收。
func TestNonceBook_RejectsCrossRequestReplay(t *testing.T) {
	b := NewNonceBook()
	token := "route-7f3a-dcs-001"

	// 第一笔：首见，Accept。
	if !b.CheckAndRemember(token) {
		t.Fatalf("first submit of token should be accepted")
	}
	// 第二笔：跨请求重放相同 token，必须拒收。
	if b.CheckAndRemember(token) {
		t.Fatalf("replayed token must be rejected on second submit")
	}
}

func TestNonceBook_EmptyRejected(t *testing.T) {
	b := NewNonceBook()
	if b.CheckAndRemember("") {
		t.Fatalf("empty token must be rejected")
	}
}

func TestNonceBook_DistinctTokensAccepted(t *testing.T) {
	b := NewNonceBook()
	for _, tok := range []string{"a", "b", "c"} {
		if !b.CheckAndRemember(tok) {
			t.Fatalf("distinct token %q should be accepted", tok)
		}
	}
}
