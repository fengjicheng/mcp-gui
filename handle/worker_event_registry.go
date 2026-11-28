package handle

import (
	"sort"
	"strings"
	"sync"
	"time"
)

// sessionEventRegistry 记录本 worker 进程通过 SAP GUI Application 事件 sink
// 观察到的 session ID。仅 watcher worker 的 registry 被 coordinator 查询
// （session worker 在 Press() 阻塞期间无法响应 pipe 查询，其 registry 不被查询）。
// handler 在 STA 线程写，list_seen_sessions 在 pipe-listener goroutine 读，mutex 保护。
type sessionEventRegistry struct {
	mu   sync.Mutex
	seen map[string]time.Time // 归一化后的 session_id -> 最后见到时间
}

var workerEventRegistry = &sessionEventRegistry{seen: make(map[string]time.Time)}

// normalizeEventSessionID 将事件 Session.Id（如 "/app/con[0]/ses[1]"）归一化为
// coordinator 使用的 "con[0]/ses[1]" 格式。找不到 "con[" 模式则原样返回（防御性）。
func normalizeEventSessionID(id string) string {
	id = strings.TrimSpace(id)
	if i := strings.Index(id, "con["); i >= 0 {
		return id[i:]
	}
	return id
}

func (r *sessionEventRegistry) add(sessionID string) {
	if sessionID == "" {
		return
	}
	r.mu.Lock()
	r.seen[normalizeEventSessionID(sessionID)] = time.Now()
	r.mu.Unlock()
}

func (r *sessionEventRegistry) remove(sessionID string) {
	r.mu.Lock()
	delete(r.seen, normalizeEventSessionID(sessionID))
	r.mu.Unlock()
}

// list 返回当前已见 session_id 的快照（排序以保证输出稳定）。
func (r *sessionEventRegistry) list() []string {
	r.mu.Lock()
	ids := make([]string, 0, len(r.seen))
	for id := range r.seen {
		ids = append(ids, id)
	}
	r.mu.Unlock()
	sort.Strings(ids)
	return ids
}

// toStringSlice 从 interface{} 提取字符串切片。pipe 协议经 JSON 往返后，
// worker 返回的 []string 在 coordinator 侧反序列化为 []interface{}，
// 须逐元素转换（直接 .([]string) 会断言失败，导致 watcher session 丢失）。
func toStringSlice(v interface{}) []string {
	switch arr := v.(type) {
	case []interface{}:
		out := make([]string, 0, len(arr))
		for _, e := range arr {
			if s, ok := e.(string); ok {
				out = append(out, s)
			}
		}
		return out
	case []string:
		return arr
	}
	return nil
}
