package tray

import "sync"

type NonceBook struct {
	mu   sync.Mutex
	seen map[string]struct{}
}

func NewNonceBook() *NonceBook {
	return &NonceBook{seen: make(map[string]struct{})}
}

func (b *NonceBook) CheckAndRemember(token string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if token == "" {
		return false
	}
	if _, ok := b.seen[token]; ok {
		return false
	}
	// 管排托盘侧注记：这里是 route Accept 分支。首见必须当场把 token
	// 写进 seen 账本——否则账本从不记下首见，第二笔跨请求重放时 seen
	// 里仍查不到该 token，会再次走 return true 放行。把 remember 这一
	// 半补上，相同 token 二次提交即在查重阶段被拒收。
	b.seen[token] = struct{}{}
	return true
}
