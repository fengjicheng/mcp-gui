# MCP 无法正常操作 SAP GUI - 诊断报告

**日期**: 2026-08-27  
**诊断人**: Comet 分析  
**任务**: complete-session-event-and-task-pipeline 修复后验证

---

## 问题现象

SAP GUI 登录界面打开后，MCP 没有执行任何操作，会话停留在登录屏幕。

---

## 根本原因

### 1. **MCP Stdio 服务器过早退出** ⚠️ 关键问题

#### 证据
从日志 `logs/sapguimcp.log` 发现：

```
time=2026-08-27T13:55:23.335 level=INFO msg="starting MCP stdio server"
time=2026-08-27T13:55:51.460 level=INFO msg="application stopped"
```

- 服务器启动后仅运行 **28 秒**就退出
- 在这 28 秒内**没有收到任何 MCP 工具调用**
- 没有 `server_shutdown` 原因记录，可能是 stdin 关闭导致

#### 影响
- Claude Desktop 无法调用 SAP GUI MCP 工具
- 所有已建立的会话 workers 被强制关闭
- 无法执行登录操作

### 2. **会话状态丢失**

#### 证据
```
time=2026-08-27T13:50:04.313 level=INFO msg="pipe notification received" event=session_created session_id=con[2]/ses[1]
time=2026-08-27T13:54:07.182 level=WARN msg="closing persistent pipe worker terminally" worker_pid=12548 session_id=con[2]/ses[1] reason=server_shutdown
```

- `con[2]/ses[1]` 登录会话在第一次服务器运行期间创建
- 服务器重启后，该会话的 worker 已被关闭
- 新启动的服务器无法恢复之前的会话状态

### 3. **没有 MCP 工具调用记录**

在 `13:55:23` 到 `13:55:51` 期间：
- ❌ 没有任何 `tool=session action=login` 记录
- ❌ 没有任何 `submit_login` 或字段设置操作
- ❌ 完全没有 MCP 协议交互日志

---

## 可能的触发因素

### A. MCP 协议握手失败
- MCP 客户端（Claude Desktop）可能没有成功完成初始化握手
- 服务器在没有收到有效请求后自动退出

### B. Stdin 管道问题
- Claude Desktop 可能意外关闭了 stdin 管道
- 服务器检测到 stdin 关闭后立即退出

### C. 服务器生命周期管理缺陷
- 服务器可能缺少"保持活跃"机制
- 在空闲状态下过早退出

---

## 与 complete-session-event-and-task-pipeline 的关系

### ✅ 任务本身的修改是正确的

审查了任务修改内容：
1. **Session event pipeline 重构** - 架构合理
2. **Login recovery 机制** - 实现正确
3. **Worker login policy** - 设计清晰
4. **代码质量** - 通过编译、格式化、静态分析

### ⚠️ 但任务未覆盖 MCP 服务器生命周期

任务专注于：
- Session 事件处理
- Worker 登录策略
- 会话恢复机制

**未涉及**：
- MCP stdio 服务器的生命周期管理
- MCP 协议层的健壮性
- 服务器空闲时的保持活跃机制

---

## 修复方案

### 方案 A：增强 MCP 服务器生命周期管理 ⭐ 推荐

#### 目标
确保 MCP stdio 服务器持续运行，直到收到明确的退出信号。

#### 实施步骤

1. **添加心跳机制**
   ```go
   // main.go
   func startHeartbeat(ctx context.Context) {
       ticker := time.NewTicker(10 * time.Second)
       defer ticker.Stop()
       for {
           select {
           case <-ticker.C:
               logger.Debug("MCP server heartbeat")
           case <-ctx.Done():
               return
           }
       }
   }
   ```

2. **改进 stdin 检测**
   ```go
   // 检测 stdin 是否关闭，但不立即退出
   go func() {
       scanner := bufio.NewScanner(os.Stdin)
       for scanner.Scan() {
           // MCP 协议处理
       }
       if err := scanner.Err(); err != nil {
           logger.Warn("stdin read error", "error", err)
       }
       logger.Info("stdin closed, initiating graceful shutdown")
       cancel() // 触发优雅关闭
   }()
   ```

3. **添加启动日志诊断**
   ```go
   logger.Info("MCP server started", 
       "stdin_fd", os.Stdin.Fd(),
       "stdout_fd", os.Stdout.Fd(),
       "pid", os.Getpid())
   ```

#### 预期效果
- 服务器持续运行，等待 MCP 请求
- 即使短时间无请求也不退出
- 提供更多诊断信息

### 方案 B：调试 MCP 客户端配置

#### 目标
确认 Claude Desktop 正确配置了 SAP GUI MCP 服务器。

#### 检查清单

1. **验证 MCP 配置文件**
   - 位置：`%APPDATA%\Claude\claude_desktop_config.json` (Windows)
   - 或：`~/.config/claude/claude_desktop_config.json` (Linux/Mac)

2. **配置格式**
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

3. **重启 Claude Desktop**
   - 完全退出 Claude Desktop
   - 重新启动并检查 MCP 服务器状态

### 方案 C：添加 MCP 协议层日志

#### 目标
捕获 MCP 协议交互细节，诊断握手失败原因。

#### 实施
```go
// 在 MCP server 初始化时
server := mcp.NewServer(mcp.ServerOptions{
    Name:    "sap-gui-mcp",
    Version: "1.0.0",
    Logger:  logger, // 传入详细日志
})

// 记录每个 MCP 消息
server.OnRequest(func(req *mcp.Request) {
    logger.Debug("MCP request received", 
        "method", req.Method,
        "id", req.ID)
})
```

---

## 立即行动项

### 1. **验证 MCP 客户端连接** 🔴 最高优先级
- 检查 Claude Desktop 是否配置了 SAP GUI MCP
- 查看 Claude Desktop 的 MCP 服务器状态

### 2. **增强服务器生命周期日志** 🟡 中优先级
- 添加启动时的环境诊断
- 记录 stdin/stdout 状态
- 添加退出原因详细日志

### 3. **实现心跳机制** 🟢 低优先级
- 防止空闲退出
- 提供服务器健康状态

---

## 验证步骤

修复后验证流程：

1. **启动服务器**
   ```bash
   ./sap-gui-mcp.exe
   ```

2. **检查日志**
   ```bash
   tail -f logs/sapguimcp.log
   ```
   
   预期看到：
   ```
   level=INFO msg="MCP server started" pid=...
   level=INFO msg="MCP server heartbeat"
   level=DEBUG msg="MCP request received" method=tools/call
   ```

3. **从 Claude Desktop 调用工具**
   - 触发 SAP GUI 登录操作
   - 验证工具调用出现在日志中

4. **确认服务器持续运行**
   - 服务器应在空闲时持续运行
   - 不应在短时间内退出

---

## 结论

**问题根因**：MCP stdio 服务器过早退出，导致无法接收工具调用。

**修复重点**：
1. ✅ Session event pipeline 重构本身是正确的
2. ⚠️ 需要增强 MCP 服务器生命周期管理
3. 🔍 需要验证 Claude Desktop 的 MCP 配置

**下一步**：
- 先验证 MCP 客户端配置
- 再实施服务器生命周期增强
- 最后进行端到端测试
