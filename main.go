package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"sap-gui-mcp/config"
	"sap-gui-mcp/handle"
	"sap-gui-mcp/sapgui"
	"sap-gui-mcp/utils"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// Version 版本号
var Version = "0.1.0"

func main() {
	exitCode := 0
	args := os.Args
	if len(args) > 1 && handle.IsPipeWorkerArgs(args[1:]) {
		os.Exit(handle.RunPipeWorker(args[2:]))
	}

	cfg, err := config.GetConfig()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load config: %v\n", err)
		os.Exit(1)
	}
	slog.Info("application starting")

	// Coordinator COM task timeout: honor config like the worker pipe-worker entry
	// (pipe_worker_windows.go). Without this the coordinator falls back to the
	// hardcoded 20s default, which freezes the STA for that long on a hung SAP
	// Scripting call (e.g. ABAP debugger activation) before the timeout fires
	// and the stuck STA worker is detached for lazy rebuild.
	// Busy guard TTLs: injected here rather than read from config inside utils,
	// because utils and config are both leaf packages that must not depend on
	// each other. Defaults are unchanged (200ms / 10s) when config omits them.
	utils.ApplyComTuning(utils.ComTuning{
		BusyGuardReadTTL:      time.Duration(cfg.BusyGuardReadTTLMillis) * time.Millisecond,
		BusyGuardUncertainTTL: time.Duration(cfg.BusyGuardUncertainTTLSecond) * time.Second,
	})

	if err := sapgui.Init(time.Duration(cfg.ComTaskTimeoutSeconds) * time.Second); err != nil {
		slog.Error("failed to set COM task timeout from config", "error", err, "comTaskTimeoutSeconds", cfg.ComTaskTimeoutSeconds)
	}

	handleServer := handle.NewServer()

	// Start Busy polling goroutine (sessionManager 后台循环，自适应频率，D4)
	log.Println("[Main] Starting session busy polling goroutine")
	handleServer.StartSessionBusyPolling()

	defer func() {
		handleServer.Close()
		slog.Info("application stopped")
		if exitCode != 0 {
			os.Exit(exitCode)
		}
	}()

	auditLogger, err := newAuditLogger(cfg)
	if err != nil {
		slog.Error("failed to initialize audit logger", "error", err)
		exitCode = 1
		return
	}

	hooks := newServerHooks(auditLogger)
	hooks.AddAfterCallTool(func(ctx context.Context, id any, message *mcp.CallToolRequest, result any) {
		handle.SanitizeToolResultForClient(result)
	})
	s := newMCPServer(hooks)

	registerTools(s, handleServer)
	registerResources(s)
	registerPrompts(s, handleServer)
	registerAuditNotifications(s, auditLogger)

	slog.Info("starting MCP stdio server")
	errLogger := log.New(os.Stderr, "", log.LstdFlags)
	if err := serveStdioGracefully(s, errLogger, 4*time.Second); err != nil {
		slog.Error("server error", "error", err)
		exitCode = 1
	}
}

func newMCPServer(hooks *server.Hooks) *server.MCPServer {
	return server.NewMCPServer(
		"SAP GUI MCP Server",
		Version,
		server.WithToolCapabilities(false),
		server.WithResourceCapabilities(false, false),
		server.WithPromptCapabilities(true),
		server.WithLogging(),
		server.WithHooks(hooks),
		server.WithInputSchemaValidation(),
		server.WithRecovery(),
	)
}

func serveStdioGracefully(s *server.MCPServer, errLogger *log.Logger, shutdownTimeout time.Duration) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	startTime := time.Now()

	// Startup diagnostics
	slog.Info("MCP stdio server starting",
		"pid", os.Getpid(),
		"stdin_fd", os.Stdin.Fd(),
		"stdout_fd", os.Stdout.Fd(),
	)

	stdioServer := server.NewStdioServer(s)
	stdioServer.SetErrorLogger(errLogger)

	serverErr := make(chan error, 1)
	go func() {
		slog.Debug("stdio listener goroutine starting")
		err := stdioServer.Listen(ctx, os.Stdin, os.Stdout)
		slog.Info("stdio listener returned", "error", err, "uptime", time.Since(startTime))
		serverErr <- err
	}()

	// Heartbeat to show server is alive
	go func() {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				slog.Debug("MCP server heartbeat", "uptime", time.Since(startTime))
			case <-ctx.Done():
				slog.Info("heartbeat stopped", "reason", ctx.Err())
				return
			}
		}
	}()

	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(signalChan)

	// Minimum uptime protection
	minUptime := 5 * time.Minute

	select {
	case err := <-serverErr:
		uptime := time.Since(startTime)
		if uptime < minUptime && !errors.Is(err, context.Canceled) {
			slog.Warn("server exited too early - possible client connection issue",
				"uptime", uptime,
				"min_uptime", minUptime,
				"error", err,
			)
		}
		slog.Info("MCP stdio server exiting", "uptime", uptime, "exit_reason", "listener_returned")
		if errors.Is(err, context.Canceled) {
			return nil
		}
		return err
	case sig := <-signalChan:
		slog.Info("MCP stdio server exiting", "uptime", time.Since(startTime), "exit_reason", "signal")
		return gracefulExit(sig, cancel, serverErr, shutdownTimeout)
	}
}

func gracefulExit(sig os.Signal, cancel context.CancelFunc, serverErr <-chan error, shutdownTimeout time.Duration) error {
	slog.Info("caught shutdown signal", "signal", sig.String())
	cancel()

	timer := time.NewTimer(shutdownTimeout)
	defer timer.Stop()

	select {
	case err := <-serverErr:
		if errors.Is(err, context.Canceled) {
			err = nil
		}
		slog.Info("server exiting")
		return err
	case <-timer.C:
		return fmt.Errorf("server shutdown timed out after %s", shutdownTimeout)
	}
}

func registerResources(s *server.MCPServer) {
	vkeyResource := handle.GetVKeyResourceDescription()
	s.AddResource(vkeyResource, handle.VKeyResourceHandler)
	slog.Info("registered resource", "uri", handle.VKeyResourceURI)

	commandResource := handle.GetCommandResourceDescription()
	s.AddResource(commandResource, handle.CommandResourceHandler)
	slog.Info("registered resource", "uri", handle.CommandResourceURI)

	componentResource := handle.GetComponentResourceDescription()
	s.AddResource(componentResource, handle.ComponentResourceHandler)
	slog.Info("registered resource", "uri", handle.ComponentResourceURI)
}

func registerPrompts(s *server.MCPServer, handleServer *handle.Server) {
	loginGuidePrompt := mcp.NewPrompt("login_guide",
		mcp.WithPromptDescription("Interactive guide for SAP login. Collects required information (system, client, user, password) from user and performs login. Use this when user wants to login but hasn't provided all credentials."),
		mcp.WithArgument("system",
			mcp.ArgumentDescription("SAP system ID (e.g., 'PRD', 'DEV'). Optional - can use default from config if not provided."),
		),
		mcp.WithArgument("client",
			mcp.RequiredArgument(),
			mcp.ArgumentDescription("SAP client number (e.g., '100'). Required."),
		),
		mcp.WithArgument("user",
			mcp.RequiredArgument(),
			mcp.ArgumentDescription("SAP username. Required."),
		),
		mcp.WithArgument("password",
			mcp.RequiredArgument(),
			mcp.ArgumentDescription("SAP password. Required."),
		),
		mcp.WithArgument("language",
			mcp.ArgumentDescription("SAP language code (default: System Language). Optional."),
		),
	)
	s.AddPrompt(loginGuidePrompt, handleServer.LoginGuideHandler)
	slog.Info("registered prompt", "name", "login_guide")

	alvTemplatePrompt := mcp.NewPrompt("abap_alv_template",
		mcp.WithPromptDescription("Provides an ABAP ALV report template using REUSE_ALV_GRID_DISPLAY_LVC. Returns a complete template with adaptation instructions based on the provided parameters."),
		mcp.WithArgument("report_name",
			mcp.RequiredArgument(),
			mcp.ArgumentDescription("ABAP report program name (e.g., 'zsd_order_list')."),
		),
		mcp.WithArgument("table_name",
			mcp.RequiredArgument(),
			mcp.ArgumentDescription("Main database table to query (e.g., 'vbak', 'mara')."),
		),
		mcp.WithArgument("fields",
			mcp.RequiredArgument(),
			mcp.ArgumentDescription("Comma-separated list of fields to display in ALV (e.g., 'vbeln,erdat,ernam,netwr')."),
		),
		mcp.WithArgument("description",
			mcp.ArgumentDescription("Natural language description of what the program should do. Optional."),
		),
	)
	s.AddPrompt(alvTemplatePrompt, handleServer.AlvTemplateHandler)
	slog.Info("registered prompt", "name", "abap_alv_template")
}
