package handle

import (
	"log/slog"
	"sync"
)

// Server stores only stable SAP identifiers. COM proxies are acquired per
// operation and released by the caller that acquired them.
type Server struct {
	sessionMu           sync.RWMutex
	sessionManager      *sessionManager
	confirmationMu      sync.Mutex
	actionConfirmations map[string]actionConfirmation
}

var defaultSessionManager = newSessionManager()

func NewServer() *Server {
	return &Server{
		sessionManager:      defaultSessionManager,
		actionConfirmations: make(map[string]actionConfirmation),
	}
}

// StartSessionBusyPolling starts the sessionManager background busy polling loop.
// Must be called only from the coordinator process (main.go). Worker processes
// construct Server via workerServerSession but never call this.
func (s *Server) StartSessionBusyPolling() {
	s.sessionManager.startBusyPolling()
}

func (s *Server) Close() {
	defaultPipeWorkerManager.ShutdownAll()

	// 停止 Busy 轮询（sessionManager 后台循环，D4）
	s.sessionManager.stopBusyPolling()

	s.sessionMu.Lock()
	defer s.sessionMu.Unlock()
	s.confirmationMu.Lock()
	s.actionConfirmations = nil
	s.confirmationMu.Unlock()
	s.sessionManager.clear()
	slog.Info("SAP GUI server resources cleaned up")
}
