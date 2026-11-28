//go:build windows

package handle

import (
	"context"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"sap-gui-mcp/sapgui"
	"sap-gui-mcp/utils"
)

const (
	sessionNotificationBuffer = 64
	sessionEventTextLimit     = 1024
)

var sessionNotificationHub struct {
	once sync.Once
	ch   chan pipeWorkerNotification
}

type sessionEventPublisher struct {
	sessionID string
	epoch     string
	seq       atomic.Uint64
	overflow  atomic.Bool
}

func startSessionNotificationHub() {
	sessionNotificationHub.once.Do(func() {
		sessionNotificationHub.ch = make(chan pipeWorkerNotification, sessionNotificationBuffer)
		go func() {
			for notification := range sessionNotificationHub.ch {
				if err := writePipeWorkerFrame(notification); err != nil {
					slog.Warn("session event notification failed", "event", notification.Event, "session_id", notification.SessionID, "error", err)
				}
			}
		}()
	})
}

func (p *sessionEventPublisher) publish(event string, payload map[string]interface{}) {
	if p == nil || sessionNotificationHub.ch == nil {
		return
	}
	notification := pipeWorkerNotification{
		Version:     pipeWorkerVersion,
		Kind:        "notification",
		Event:       event,
		SessionID:   p.sessionID,
		Timestamp:   time.Now().UTC().Format(time.RFC3339Nano),
		WorkerEpoch: p.epoch,
		WorkerSeq:   p.seq.Add(1),
		Payload:     payload,
	}
	select {
	case sessionNotificationHub.ch <- notification:
	default:
		slog.Warn("session event notification dropped", "event", event, "session_id", p.sessionID, "worker_seq", notification.WorkerSeq)
		if p.overflow.CompareAndSwap(false, true) {
			go p.publishOverflowMarker()
		}
	}
}

func (p *sessionEventPublisher) publishOverflowMarker() {
	notification := pipeWorkerNotification{
		Version: pipeWorkerVersion, Kind: "notification", Event: "session.event_overflow",
		SessionID: p.sessionID, Timestamp: time.Now().UTC().Format(time.RFC3339Nano),
		WorkerEpoch: p.epoch, WorkerSeq: p.seq.Add(1),
		Payload: map[string]interface{}{"reconcile_required": true},
	}
	for {
		select {
		case sessionNotificationHub.ch <- notification:
			p.overflow.Store(false)
			return
		default:
			time.Sleep(time.Millisecond)
		}
	}
}

func adviseSessionWorkerEventSink(info pipeWorkerInfo, startedAt time.Time) {
	execution := utils.NewComExecutionContext(context.Background(), utils.ComTaskPolicyBounded)
	session, err := newWorkerGuiSession(execution, info.SessionID)
	if err != nil {
		slog.Warn("session event sink: resolve session failed", "session_id", info.SessionID, "error", err)
		return
	}
	defer session.Release()
	publisher := &sessionEventPublisher{
		sessionID: canonicalSessionIDInput(info.SessionID),
		epoch:     startedAt.Format(time.RFC3339Nano),
	}
	if _, err := session.AdviseEvents(func(event sapgui.GuiEventType, args []interface{}) {
		name, payload, ok := sessionEventNotification(event, args)
		if ok {
			publisher.publish(name, payload)
		}
	}); err != nil {
		slog.Warn("session event sink: AdviseEvents failed", "session_id", info.SessionID, "error", err)
	}
}

func sessionEventNotification(event sapgui.GuiEventType, args []interface{}) (string, map[string]interface{}, bool) {
	switch event {
	case sapgui.SapSessionStartRequestEvent:
		return "session.request_started", nil, true
	case sapgui.SapSessionEndRequestEvent:
		return "session.request_ended", nil, true
	case sapgui.SapSessionProgressIndicatorEvent:
		return "session.progress", map[string]interface{}{
			"percentage": eventInt(args, 0),
			"text":       eventText(args, 1),
		}, true
	case sapgui.SapSessionErrorEvent:
		return "session.error", map[string]interface{}{
			"error_id": eventInt(args, 1),
			"desc1":    eventText(args, 2),
			"desc2":    eventText(args, 3),
			"desc3":    eventText(args, 4),
			"desc4":    eventText(args, 5),
		}, true
	case sapgui.SapSessionAbapScriptingEvent:
		return "session.abap_scripting", map[string]interface{}{"param": eventText(args, 0)}, true
	default:
		return "", nil, false
	}
}

func eventInt(args []interface{}, index int) int64 {
	if index < 0 || index >= len(args) {
		return 0
	}
	switch value := args[index].(type) {
	case int:
		return int64(value)
	case int16:
		return int64(value)
	case int32:
		return int64(value)
	case int64:
		return value
	case uint32:
		return int64(value)
	default:
		return 0
	}
}

func eventText(args []interface{}, index int) string {
	if index < 0 || index >= len(args) {
		return ""
	}
	value, ok := args[index].(string)
	if !ok {
		return ""
	}
	value = strings.TrimSpace(value)
	if len(value) > sessionEventTextLimit {
		value = value[:sessionEventTextLimit]
	}
	return value
}
