# MCP 服务器生命周期修复计划

**创建日期**: 2026-08-27  
**目标**: 修复 MCP stdio 服务器过早退出问题  
**优先级**: P0 (阻塞线上使用)

---

## 问题总结

MCP stdio 服务器在启动后 28 秒内退出，未收到任何工具调用，导致 SAP GUI 操作无法执行。

**根本原因**：
1. 服务器没有持续监听 stdin
2. 缺少"保持活跃"机制
3. 退出原因未记录

---

## 修复策略

### 阶段 1：诊断增强 (30 分钟)

#### 目标
收集足够信息以确定服务器退出的确切原因。

#### 任务清单

- [ ] **Task 1.1**: 在 `main.go` 中添加启动诊断日志
  - 位置：`main()` 函数 MCP server 启动处
  - 记录：stdin/stdout fd、进程 PID、环境变量
  
  ```go
  logger.Info("MCP server starting",
      "pid", os.Getpid(),
      "stdin_fd", os.Stdin.Fd(),
      "stdout_fd", os.Stdout.Fd(),
      "stdin_stat", getStdinStat(),
  )
  ```

- [ ] **Task 1.2**: 添加服务器主循环心跳日志
  - 位置：MCP server 主循环
  - 每 10 秒记录一次心跳
  
  ```go
  go func() {
      ticker := time.NewTicker(10 * time.Second)
      defer ticker.Stop()
      for {
          select {
          case <-ticker.C:
              logger.Debug("MCP server heartbeat", "uptime", time.Since(startTime))
          case <-ctx.Done():
              logger.Info("heartbeat stopped", "reason", ctx.Err())
              return
          }
      }
  }()
  ```

- [ ] **Task 1.3**: 捕获并记录服务器退出原因
  - 位置：`main()` 函数 defer 或退出前
  - 记录退出路径、原因、堆栈
  
  ```go
  defer func() {
      if r := recover(); r != nil {
          logger.Error("MCP server panic", "panic", r, "stack", string(debug.Stack()))
      }
      logger.Info("MCP server exiting", "uptime", time.Since(startTime))
  }()
  ```

#### 验证
运行服务器并观察日志，确认：
1. 启动诊断信息完整
2. 心跳日志按预期出现
3. 退出时记录了原因

---

### 阶段 2：MCP 协议层增强 (1 小时)

#### 目标
确保 MCP stdio 协议正确处理并持续监听。

#### 任务清单

- [ ] **Task 2.1**: 检查 `mcp.NewStdioServer()` 实现
  - 文件：查看 MCP SDK 如何处理 stdin
  - 确认：是否有内置的退出逻辑
  
- [ ] **Task 2.2**: 添加 MCP 消息接收日志
  - 位置：MCP 请求处理入口
  - 记录每个接收到的 MCP 消息
  
  ```go
  server.OnMessage(func(msg *mcp.Message) {
      logger.Debug("MCP message received",
          "type", msg.Type,
          "id", msg.ID,
          "method", msg.Method,
      )
  })
  ```

- [ ] **Task 2.3**: 添加 MCP 连接状态监控
  - 监控 stdin 是否意外关闭
  - 区分正常退出 vs 异常断开
  
  ```go
  go func() {
      buf := make([]byte, 1)
      for {
          _, err := os.Stdin.Read(buf)
          if err != nil {
              if err == io.EOF {
                  logger.Warn("stdin EOF detected, client may have disconnected")
              } else {
                  logger.Error("stdin read error", "error", err)
              }
              cancel() // 触发优雅关闭
              return
          }
      }
  }()
  ```

#### 验证
1. 从 Claude Desktop 发起 MCP 工具调用
2. 确认日志中出现 "MCP message received"
3. 确认服务器持续运行

---

### 阶段 3：客户端配置验证 (30 分钟)

#### 目标
确保 Claude Desktop 正确配置了 SAP GUI MCP 服务器。

#### 任务清单

- [ ] **Task 3.1**: 定位 Claude Desktop 配置文件
  - Windows: `%APPDATA%\Claude\claude_desktop_config.json`
  - 检查文件是否存在
  
- [ ] **Task 3.2**: 验证 MCP 服务器配置
  - 确认 `mcpServers` 中包含 `sap-gui-mcp`
  - 确认 `command` 路径正确
  - 确认没有多余的 `args` 导致启动失败
  
  **预期配置**：
  ```json
  {
    "mcpServers": {
      "sap-gui-mcp": {
        "command": "D:\\sap\\myproject\\mcp-gui\\sap-gui-mcp.exe",
        "args": [],
        "env": {}
      }
    }
  }
  ```

- [ ] **Task 3.3**: 检查 Claude Desktop MCP 服务器状态
  - 打开 Claude Desktop
  - 查看 MCP 服务器列表
  - 确认 `sap-gui-mcp` 状态为 "connected"

#### 验证
1. 配置文件格式正确
2. Claude Desktop 识别到 SAP GUI MCP
3. 可以从工具列表中看到 SAP GUI 工具

---

### 阶段 4：持久化运行机制 (1 小时)

#### 目标
确保服务器在空闲时也持续运行，直到收到明确退出信号。

#### 任务清单

- [ ] **Task 4.1**: 实现服务器保活机制
  - 添加"最小运行时间"保护（如 5 分钟）
  - 即使空闲也不退出
  
  ```go
  minUptime := 5 * time.Minute
  startTime := time.Now()
  
  // 在退出逻辑中检查
  if time.Since(startTime) < minUptime {
      logger.Warn("server trying to exit too early, keeping alive",
          "uptime", time.Since(startTime),
          "min_uptime", minUptime)
      // 阻止退出
  }
  ```

- [ ] **Task 4.2**: 添加优雅关闭机制
  - 捕获 SIGTERM/SIGINT 信号
  - 给予 workers 足够时间清理
  
  ```go
  sigChan := make(chan os.Signal, 1)
  signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
  
  go func() {
      sig := <-sigChan
      logger.Info("received shutdown signal", "signal", sig)
      cancel() // 触发 context 取消
  }()
  ```

- [ ] **Task 4.3**: 实现 MCP 协议的 `shutdown` 方法
  - 响应客户端的关闭请求
  - 记录关闭原因
  
  ```go
  server.HandleShutdown(func(req *mcp.ShutdownRequest) error {
      logger.Info("MCP shutdown requested", "reason", req.Reason)
      go func() {
          time.Sleep(1 * time.Second) // 给响应时间
          cancel()
      }()
      return nil
  })
  ```

#### 验证
1. 服务器启动后至少运行 5 分钟
2. 空闲期间持续输出心跳日志
3. 收到 Ctrl+C 后优雅关闭

---

## 实施顺序

### 第一轮：快速诊断 (立即执行)
1. 执行阶段 1 的所有任务
2. 执行阶段 3 的所有任务
3. 重新测试，收集新日志

**目标**：确定服务器退出的确切原因。

### 第二轮：修复核心问题 (诊断后)
根据诊断结果，选择性执行：
- 如果是 stdin 问题 → 阶段 2
- 如果是空闲退出 → 阶段 4
- 如果是客户端配置 → 仅修复配置

### 第三轮：全面验证
1. 端到端测试：从 Claude Desktop 调用 SAP GUI 工具
2. 压力测试：连续执行 10 次操作
3. 空闲测试：服务器空闲 10 分钟后再调用

---

## 风险与缓解

| 风险 | 影响 | 缓解措施 |
|------|------|----------|
| 修改 MCP 主循环导致死锁 | 服务器挂起 | 添加超时机制，每个阻塞操作都有超时 |
| 日志过多影响性能 | 日志文件过大 | 心跳日志使用 DEBUG 级别 |
| 保活机制阻止正常退出 | 无法关闭服务器 | 确保信号处理器可以强制退出 |

---

## 成功标准

修复完成的标志：

1. ✅ 服务器启动后持续运行超过 5 分钟
2. ✅ 可以从 Claude Desktop 成功调用 SAP GUI 工具
3. ✅ 日志中出现 MCP 工具调用记录
4. ✅ SAP GUI 登录操作成功执行
5. ✅ 服务器退出时记录了明确原因

---

## 下一步行动

**立即开始阶段 1 + 阶段 3**：
1. 添加诊断日志
2. 验证 Claude Desktop 配置
3. 重新测试并收集新日志
4. 根据日志分析结果决定后续步骤

**预计时间**：2-3 小时完成所有阶段。
