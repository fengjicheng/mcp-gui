---
archived-with: 2026-08-27-complete-session-event-and-task-pipeline
status: final
---
﻿---
change: complete-session-event-and-task-pipeline
design-doc: docs/superpowers/specs/2026-08-26-session-event-singleflight-design.md
base-ref: 8d1892eea60fc1c4638948fc5aeb9a50fc071049
---

# Session Event 涓庡悓姝ュ崟椋炲疄鏂借鍒?
> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 鍦ㄤ繚鎸佸悓姝?MCP 杩斿洖鍜屾瘡 session 鍗曢鐨勫墠鎻愪笅锛岃ˉ榻愬彲楠岃瘉 session identity銆佹搷浣?evidence銆佷簲绫?Session hook锛屼互鍙婁簨浠堕噸鍚?涓㈠け璇婃柇銆?
**Architecture:** session worker 浠嶆槸鍞竴涓氬姟 COM 鎵ц鑰咃紱dispatch 鍓嶅悗鍦?worker 鍐呴噰闆嗙函鏁版嵁 evidence锛宑oordinator 鍙淮鎶ょ粦瀹氥€佸崟椋炲拰淇濆畧鎭㈠鐘舵€併€係ession callback 閫氳繃涓€涓彲澶嶇敤鐨?sink decoder 澶嶅埗 primitive锛屽啀鎶曢€掑埌鏈夌晫 notification writer锛沜oordinator 渚濇嵁 worker epoch/sequence 杩囨护涓庤ˉ鍋匡紝浜嬩欢璺緞涓嶆墽琛?COM銆?
**Tech Stack:** Go 1.25銆乬o-ole銆乄indows COM STA銆乶amed pipe銆丼AP GUI Scripting API 8.00 PL08銆丆omet/OpenSpec銆?
## Global Constraints

- MCP 宸ュ叿缁х画鍚屾杩斿洖锛涗笉瀹炵幇 MCP Tasks銆佸紓姝?result/get/cancel銆丗IFO 闃熷垪銆乣queue_full` 鎴?Elicitation銆?- 鍚屼竴 session 鍚屾椂鍙厑璁镐竴涓笟鍔¤姹傦紱宸叉湁 pending銆丅usy unknown銆乮dentity unverified 鎴?unsafe 鏃剁珛鍗虫嫆缁濓紝涓嶇瓑寰呫€佷笉鍑洪槦銆?- `sapgui/*` 浜嬩欢鍚嶃€佸弬鏁板拰 dispid 涓ユ牸浣跨敤 `sap_gui_scripting_api8.00PL08.txt`锛汣OM 鎿嶄綔蹇呴』缁?`utils/` helper锛宑oordinator 涓嶆帴瑙?COM銆?- callback 鍙В鏋愮幇鏈?`DISPPARAMS` 涓殑 primitive 骞堕潪闃诲鍏ラ槦锛涗笉鏌ユ壘缁勪欢銆佷笉璇诲彇灞炴€с€佷笉閲嶅叆 ComManager銆佷笉鐩存帴 flush pipe銆?- `Busy=false`銆侀€氱敤灞忓箷蹇収鏈彉鍖栧拰 `EndRequest` 鍧囦笉鑳藉崟鐙竻闄ゅ啓鎿嶄綔鐨?`dispatched_unknown`銆?- hook 寮傚父鍙叧闂?`sessionEventHooksEnabled` 骞跺洖閫€鍒扮幇鏈?Application watcher銆乻canner 鍜?Busy 璺緞锛涗笉澧炲姞鍏煎鍒嗘敮鎴栫浜屽鐘舵€佹満銆?- 鏂伴€昏緫浼樺厛鏀惧叆鑱岃矗鍗曚竴鐨勬柊鏂囦欢锛涘悓涓€鍒ゅ畾鎴栧瓧娈电粍瑁呭嚭鐜扮涓夊鍓嶅繀椤绘娊鎴愪竴涓?helper锛岀姝㈠鍒剁涓変唤銆?- 鎸変粨搴撹鍒欎笉鏂板娴嬭瘯鏂囦欢銆佷笉杩愯娴嬭瘯锛涙瘡椤逛娇鐢?`go fmt`銆乣go build`銆乣go vet`銆乣git diff --check`銆侀潤鎬佸绾︽牳瀵瑰拰鐪熸満鎺㈤拡楠岃瘉銆?
---

### Task 1: 鍥哄寲 P-1 identity 鎺㈤拡涓?binding epoch

**Files:**
- Create: `handle/session_identity.go`
- Create: `docs/openspec/changes/complete-session-event-and-task-pipeline/runtime-verification.md`
- Modify: `handle/session_routing.go:96`
- Modify: `handle/pipe_worker_windows.go:2460`
- Modify: `handle/session_manager.go:63`
- Modify: `handle/session_manager_polling.go:150`

**Interfaces:**
- Consumes: scanner `sessions[]` 涓凡鏈夌殑 locator銆乣id`銆乣system_session_id`銆乣session_number`銆乣connection_index`銆乣session_index`銆?- Produces: `sessionIdentityTuple`銆乣observeSessionIdentity(sessionID string, metadata map[string]interface{}) identityObservation`銆侀€昏緫 identity 绱㈠紩銆乣binding_epoch`銆乣identity_verified` 鍜?mismatch 鍚庣殑 dispatch block銆?
- [x] **Step 1: 瀹氫箟绱у噾 identity 绫诲瀷鍜屼弗鏍兼瘮杈冭鍒?*

鍦?`handle/session_identity.go` 瀹氫箟绾暟鎹被鍨嬶紝涓嶄繚瀛?`GuiSession` 鎴?COM 寮曠敤锛?
```go
type sessionIdentityTuple struct {
	Locator         string `json:"locator"`
	RawID           string `json:"raw_id,omitempty"`
	SystemSessionID string `json:"system_session_id,omitempty"`
	SessionNumber   int    `json:"session_number"`
}

type identityObservation struct {
	BindingEpoch uint64
	Verified     bool
	Mismatch     bool
}
```

`identityTupleFromMap` 鍙湪 locator銆乣SystemSessionId` 鍜岄潪璐?`SessionNumber` 閮藉瓨鍦ㄦ椂杩斿洖 verified锛沗logicalKey`/`sameLogicalSession` 姣旇緝 `SystemSessionId + SessionNumber`锛宭ocator 浠呬綔涓轰紶杈撳湴鍧€锛屼笉浣滀负閫昏緫韬唤缁撹銆?
- [x] **Step 2: 璁?scanner 杈撳嚭瀹屾暣 identity tuple**

鎵╁睍 `sessionIdentifiers` 涓€娆¤鍙栧苟杩斿洖 `SessionNumber`锛岃 `workerDetectSessions` 姣忎釜 session 鍥哄畾杈撳嚭锛?
```text
session_id, id, system_session_id, session_number,
connection_index, session_index
```

涓嶅緱涓?identity 鍐嶅彂璧风浜岃疆鏋氫妇锛涘鐢?`session.Info()` 鍚屼竴娆¤鍙栫殑涓や釜瀛楁銆?
- [x] **Step 3: 鍦?session manager 寤虹珛 binding epoch**

涓?`sessionManager` 澧炲姞 `identityBindings map[string]string`锛坙ogical key -> 褰撳墠 locator锛夛紝涓?`sessionRuntimeState` 澧炲姞 `Identity`銆乣IdentityVerified`銆乣IdentityMismatch`銆乣BindingEpoch`锛屽苟瀹炵幇 `observeSessionIdentity`锛氶娆″畬鏁?tuple 寤虹储寮曞苟閫掑 binding epoch锛涘悓 locator + 鍚岄€昏緫韬唤鍙洿鏂?last seen锛涘悓 locator + 涓嶅悓閫昏緫韬唤浣挎棫 binding 澶辨晥锛涘悓閫昏緫韬唤绉诲姩鍒版柊 locator 鏃堕€€褰规棫鍦板潃銆佸叧闂棫 worker锛屽苟鍦ㄦ柊鍦板潃寤虹珛鏂?binding epoch銆備笉寰椾繚鐣欐棫 locator 鍒悕鎴栨妸鏃у閮?`session_id` 闈欓粯璺敱鍒版柊鍦板潃銆?
- [x] **Step 4: mismatch 鏃舵嫆缁?dispatch 骞舵竻鐞嗘棫 worker**

鍦?`sessionDispatchBlockLocked` 澧炲姞鍏堜簬 Busy 鐨?`session_identity_unverified` 鍒嗘敮銆俿canner 娉ㄥ唽杩斿洖 mismatch 鍚庯紝鍦?session manager 閿佸璋冪敤 `defaultPipeWorkerManager.terminalCloseSession(sessionID, "identity_mismatch", err)`锛涗笉寰楀湪鎸侀攣鏈熼棿缁堟杩涚▼鎴栫瓑寰?pipe銆?
- [x] **Step 5: 鍐欏叆 P-1 鐪熸満鎺㈤拡姝ラ鍜岃瘉鎹〃**

鍦?`runtime-verification.md` 寤虹珛琛ㄦ牸锛岄€愭璁板綍鍒濆鏋氫妇銆佸垱寤?session銆侀攢姣侀潪鏈熬 session銆侀噸杩炲悗鐨?locator/raw id/system session id/session number/binding epoch锛涘垽瀹氳鍒欏啓鏄庯細locator 绱㈠紩鍙樺寲涓嶇瓑浜庨€昏緫韬唤鍙樺寲锛屽彧鏈夊畬鏁?tuple 姣旇緝鎵嶈兘鍐冲畾閲嶆柊缁戝畾銆?
- [x] **Step 6: 鏍煎紡鍖栥€佹瀯寤哄苟鎻愪氦 identity 浠诲姟**

Run: `go fmt ./handle`

Run: `go build ./...`

Expected: 涓ゆ潯鍛戒护閫€鍑虹爜鍧囦负 0锛沗session_manage action=list` 鐨勭幇鏈夊悓姝ュ绾︿笉鍙橈紝鍙鍔?identity/state 瀛楁銆?
```bash
git add handle/session_identity.go handle/session_routing.go handle/pipe_worker_windows.go handle/session_manager.go handle/session_manager_polling.go docs/openspec/changes/complete-session-event-and-task-pipeline/runtime-verification.md
git commit -m "feat: bind workers to verified session identity"
```

### Task 2: 鏀跺彛鍗曢缁撴灉鍒嗙被涓?evidence

**Files:**
- Create: `handle/operation_evidence.go`
- Modify: `handle/pipe_worker_protocol.go:34`
- Modify: `handle/pipe_worker_windows.go:164`
- Modify: `handle/worker_dispatch.go:200`
- Modify: `handle/session_manager.go:111`
- Modify: `handle/session_manager_polling.go:110`
- Modify: `handle/pipe_worker_timeout_fields.go`

**Interfaces:**
- Consumes: `pipeWorkerRequest.IsWriteOp`銆乨ispatch accepted/SAP action dispatched銆乣getSessionInfo` 涓?final callback銆?- Produces: `operationEvidenceSnapshot`銆乣operationEvidencePair`銆乣evidencePolicyFor(req pipeWorkerRequest)`锛涘搷搴斿垎绫讳弗鏍间负 not-dispatched銆乲nown-result銆乣dispatched_unknown`銆?
- [x] **Step 1: 瀹氫箟 evidence 鍜屾仮澶嶇瓥鐣ュ叆鍙?*

鍦?`handle/operation_evidence.go` 瀹氫箟锛?
```go
type operationEvidenceSnapshot struct {
	CapturedAt   string `json:"captured_at"`
	RoundTrips   int    `json:"round_trips,omitempty"`
	Transaction  string `json:"transaction,omitempty"`
	Program      string `json:"program,omitempty"`
	ScreenNumber int    `json:"screen_number,omitempty"`
}

type operationEvidencePair struct {
	Before        *operationEvidenceSnapshot `json:"before,omitempty"`
	After         *operationEvidenceSnapshot `json:"after,omitempty"`
	Status        string                     `json:"status"`
	Postcondition string                     `json:"postcondition,omitempty"`
}

type operationEvidencePolicy struct {
	Idempotent    bool
	Postcondition func(before, after *operationEvidenceSnapshot, data map[string]interface{}) bool
}
```

`evidencePolicyFor` 鐢ㄤ竴涓?`tool/action` switch 浣滀负鍞竴鎵╁睍鐐癸紱鏈０鏄庣瓥鐣ヨ繑鍥為浂鍊硷紝缁濅笉鏍规嵁閫氱敤瀛楁鎺ㄦ柇鍙噸璇曘€?
- [x] **Step 2: 鍦?worker 璇锋眰鐢熷懡鍛ㄦ湡閲囬泦 before/after**

鍙甯?session 鐨勪笟鍔¤姹傞噰闆?evidence锛歨andler 鎵ц鍓嶉噰闆?before锛宖inal response 缁勮鍓嶉噰闆?after锛屽苟鍐欏叆 `resp.Data["evidence"]`銆俿canner銆乭ealth銆乴ogin銆丅usy probe 鍜屾棤娉曞畨鍏ㄨ鍙栫殑闃舵杩斿洖 `status=unavailable`锛屼笉鎶?evidence 澶辫触鍗囩骇涓轰笟鍔″け璐ャ€?
- [x] **Step 3: 缁熶竴 coordinator 鐨勪笁绫荤粨鏋滃垽瀹?*

鏂板鍗曚竴 helper锛?
```go
func classifyOperationResult(req pipeWorkerRequest, call pipeWorkerCallResult, err error) string
```

`call.Started=false` 鎴栨槑纭?`dispatch_accepted=false` 杩斿洖 `not_dispatched`锛涙敹鍒扮‘瀹?final response 杩斿洖 `known_result`锛涘凡鎺ョ撼鍐欐搷浣滆秴鏃躲€乸ipe 鏂紑鎴?worker 閫€鍑鸿繑鍥?`dispatched_unknown`銆俙pipeWorkerTimeoutResponse`銆乣completeWorkerDispatch` 鍜屽搷搴斿瓧娈甸兘璋冪敤璇?helper锛岀姝㈠悇鑷淮鎶ょ涓変唤鏉′欢鏍戙€?
- [x] **Step 4: 淇 Busy=false 鑷姩娓?unsafe 鐨勫啿绐?*

鍒犻櫎 `pollAllSessions`銆乣ClearUnsafeUntilVerified` 鍜?`clearUnsafeIfBusyFalseLocked` 涓€滀粎 Busy=false 鍗虫竻 unsafe鈥濈殑鎺堟潈銆侭usy probe 鍙兘鏇存柊 `Busy/BusyKnown`锛涘彧鏈?`evidencePolicyFor` 鐨勫悗缃潯浠舵垚绔嬨€佹樉寮忓箓绛夌瓥鐣ユ垨鏃㈡湁浜哄伐 force recovery 鎵嶈皟鐢ㄦ柊鐨?`clearUnsafeWithEvidenceLocked(reason, evidence)`銆?
- [x] **Step 5: 鎶?evidence 鍥哄寲鍒?pending/final/session state**

涓?`sessionPendingRequest`/`sessionRuntimeState` 淇濆瓨鏈€杩戜竴娆?evidence 鐘舵€佸拰鎭㈠渚濇嵁锛涘墠鍙?timeout response銆乴ate final 涓?`session_manage action=list` 閮藉鐢ㄥ悓涓€涓?`operationEvidenceMap` 杈撳嚭銆俵ate final 鎴愬姛浣嗘病鏈夊０鏄庡悗缃潯浠舵椂淇濈暀鍐欐搷浣滅殑 `dispatched_unknown`锛屼笉寰楀洜 worker 鏈€缁堥€€鍑烘垨 `EndRequest` 鑷姩娓呯悊銆?
- [x] **Step 6: 鏍稿鎵€鏈?dispatch 鍏ュ彛浠嶄负绔嬪嵆鎷掔粷**

浣跨敤 `rg -n "tryBeginRequest|sessionDispatchBlockLocked|errPipeWorkerPending|queue|queued" handle` 鏍稿娌℃湁绛夊緟闃熷垪銆傚皢宸叉湁 pending 鐨勫閮?wait/error 缁熶竴涓?`session_busy`锛屽唴閮?`errPipeWorkerPending` 浠呬綔涓?gate 婕忕綉淇濇姢锛屼笉鏂板閲嶈瘯寰幆銆?
- [x] **Step 7: 鏍煎紡鍖栥€佹瀯寤哄苟鎻愪氦 evidence 浠诲姟**

Run: `go fmt ./handle`

Run: `go build ./...`

Run: `go vet ./...`

Expected: 涓夋潯鍛戒护閫€鍑虹爜鍧囦负 0锛涙湭娲惧彂澶辫触涓嶇疆 unsafe锛屽凡鎺ョ撼鍐欒秴鏃跺缁堜繚鐣?`dispatched_unknown`銆?
```bash
git add handle/operation_evidence.go handle/pipe_worker_protocol.go handle/pipe_worker_windows.go handle/worker_dispatch.go handle/session_manager.go handle/session_manager_polling.go handle/pipe_worker_timeout_fields.go
git commit -m "fix: classify worker results with operation evidence"
```

### Task 3: 寤虹珛鍙墿灞?Session event sink hook

**Files:**
- Modify: `sapgui/GuiEventSink.go:23`
- Create: `sapgui/GuiSession_events.go`
- Modify: `utils/com_event_sink_windows.go:12`
- Modify: `utils/sta_executor.go:471`

**Interfaces:**
- Consumes: 鐜版湁 `GuiEventSink` IDispatch/connection point 鐢熷懡鍛ㄦ湡鍜?`resolveDispatchByID`銆?- Produces: `SessionEvent`銆乣SessionEventHandler`銆乣(*GuiSession).AdviseEvents`锛涗竴涓叡浜?invoke hook锛岃€屼笉鏄鍒剁浜屽 COM vtable銆?
- [x] **Step 1: 鎶?GuiEventSink 鐨勪簨浠跺垎娲炬娊鎴愪竴涓?hook 鐐?*

灏?sink 鐨勭‖缂栫爜 Application switch 鏀跺彛涓猴細

```go
type eventInvoke func(dispid int32, params *ole.DISPPARAMS)

type GuiEventSink struct {
	lpVtbl   *guiEventSinkVtbl
	ref      int32
	invoke   eventInvoke
	eventIID *ole.GUID
}
```

`guiSinkInvoke` 鍙礋璐?panic boundary 鍜?`s.invoke` 璋冪敤銆俙NewGuiEventSink` 淇濇寔 Application decoder锛沗NewGuiSessionEventSink` 鎻愪緵 Session decoder銆傛墍鏈?QueryInterface/Advise/Release 浠ｇ爜鍙繚鐣欎竴浠姐€?
- [x] **Step 2: 瀹氫箟浜旂被 primitive SessionEvent**

鍦?`sapgui/GuiSession_events.go` 瀹氫箟鍥哄畾瀛楁缁撴瀯锛?
```go
type SessionEvent struct {
	Type        GuiEventType
	Percentage  int
	Text        string
	ErrorID     int
	Description [4]string
	Parameter   string
}

type SessionEventHandler func(SessionEvent)
```

涓ユ牸鏄犲皠 `StartRequest(514)`銆乣EndRequest(515)`銆乣Error(516)`銆乣ProgressIndicator(1288)`銆乣AbapScriptingEvent(1289)`锛涘拷鐣?borrowed Session dispatch锛屽彧璇诲彇 Error 鐨勬爣閲忋€佽繘搴︾櫨鍒嗘瘮/鏂囨湰鍜?ABAP 鍙傛暟銆?
- [x] **Step 3: 鎻愪緵鏃?COM 閲嶅叆鐨勫弬鏁拌鍙?helper**

澶嶇敤鐜版湁 `dispParamsView`锛屽鍔犳寜閫昏緫鍙傛暟绱㈠紩璇诲彇 scalar 鐨勫皬 helper锛汼ession decoder 涓嶈皟鐢?`ToIDispatch`銆乣FindById`銆乣Info` 鎴栦换鎰?`utils` COM API銆傚弬鏁版暟閲?绫诲瀷涓嶇鏃堕潤榛樹涪寮冭甯у苟璁颁竴娆″彈闄?warn锛屼笉 panic STA銆?
- [x] **Step 4: 璁?utils 鍙湪鎸囧畾 session 涓婁簨鍔″紡娉ㄥ唽 sink**

鎶?`ReplaceSTAEventSink` 鍐呯殑鈥滄竻鏃?registration + advise + 缁戝畾鏂?registration鈥濇娊鎴愮鏈?`replaceSTAEventSinkOnState`锛屾柊澧烇細

```go
func (m *ComManager) ReplaceSTAEventSinkByID(
	id string,
	advise func(*ole.IDispatch) (interface{}, *ole.IConnectionPoint, uint32, error),
) (uint32, error)
```

璇ユ柟娉曞湪鍚屼竴 `runInSTAState` 闂寘鍐呰皟鐢?`resolveDispatchByID`锛宒efer 閲婃斁涓存椂 dispatch锛屽啀瀹屾垚 advise锛汚pplication 鍏ュ彛缁х画浼?engine銆傜涓変釜 sink 娉ㄥ唽鍏ュ彛鍑虹幇鍓嶄笉寰楀鍒舵浛鎹簨鍔°€?
- [x] **Step 5: 鍦?GuiSession 鏆撮湶瀵圭О娉ㄥ唽 API**

`(*GuiSession).AdviseEvents(handler)` 璇诲彇鑷韩绋冲畾 Id 鍚庤皟鐢?`ReplaceSTAEventSinkByID`锛沗UnadviseEvents` 澶嶇敤 `ClearSTAEventSink`銆俤oc comment 鍐欐槑姣忎釜 worker 鍙嫢鏈変竴涓?sink registration锛宻ession worker 璁㈤槄 Session锛寃atcher worker 璁㈤槄 Application銆?
- [x] **Step 6: 鏍煎紡鍖栥€佹瀯寤哄苟鎻愪氦 hook 鏍稿績**

Run: `go fmt ./sapgui ./utils`

Run: `go build ./...`

Run: `go vet ./...`

Expected: 涓夋潯鍛戒护閫€鍑虹爜鍧囦负 0锛沗rg -n "pQueryInterface|pInvoke" sapgui` 浠嶅彧鏈変竴濂楄嚜寤?sink vtable銆?
```bash
git add sapgui/GuiEventSink.go sapgui/GuiSession_events.go utils/com_event_sink_windows.go utils/sta_executor.go
git commit -m "feat: add extensible SAP session event hooks"
```

### Task 4: 寤虹珛闈為樆濉?notification hub 骞惰闃?Session hooks

**Files:**
- Create: `handle/pipe_worker_notifications_windows.go`
- Modify: `handle/pipe_worker_protocol.go:80`
- Modify: `handle/pipe_worker_windows.go:37`
- Modify: `config/ConfigType.go:4`
- Modify: `config/config.go:28`
- Modify: `config.yaml.example:51`

**Interfaces:**
- Consumes: Task 3 鐨?`SessionEventHandler` 鍜岀幇鏈?worker event pipe encoder銆?- Produces: `workerNotifier`銆佺粺涓€ `pipeWorkerNotification` envelope銆乣worker_epoch`/`worker_seq`銆佹湁鐣?payload 涓?`sessionEventHooksEnabled` capability flag銆?
- [x] **Step 1: 鎵╁睍鎻℃墜鍜?notification envelope**

鍦?handshake 涓彂甯冮殢鏈恒€佷笉鍚?auth token 鐨?`worker_epoch`锛沶otification 鍥哄畾鍖呭惈锛?
```go
type pipeWorkerNotification struct {
	Version     int                    `json:"version"`
	Kind        string                 `json:"kind"`
	WorkerEpoch string                 `json:"worker_epoch"`
	WorkerSeq   uint64                 `json:"worker_seq"`
	Event       string                 `json:"event"`
	RequestID   string                 `json:"request_id,omitempty"`
	SessionID   string                 `json:"session_id"`
	OccurredAt  string                 `json:"occurred_at"`
	Payload     map[string]interface{} `json:"payload,omitempty"`
}
```

response envelope 淇濇寔鍘熸牱锛涘彧鍦?notification 鍒嗘敮瑙ｆ瀽鏂板瀛楁銆?
- [x] **Step 2: 鎶婂悓姝?pipe flush 鏀逛负鍗?writer hub**

鍦ㄦ柊鏂囦欢瀹炵幇涓€涓閲忓浐瀹氱殑 `workerNotifier`锛歝allback 璋冪敤 `TryNotify`锛屽彧鍒嗛厤灏?envelope銆侀€掑鍘熷瓙 sequence 骞舵墽琛屼竴娆￠潪闃诲 channel send锛涗笓鐢?writer goroutine 涓茶 Encode/Flush锛屽苟涓?response writer 鍏辩敤鐜版湁閿併€傞槦鍒楁弧鎴?writer 澶辫触鏃堕€掑 drop/failure 璁℃暟锛屼笅涓€鏉℃垚鍔熼€氱煡鎼哄甫绱璇婃柇锛沜allback 涓嶇瓑寰?pipe銆?
- [x] **Step 3: 缁熶竴鐜版湁涓夌被 notification 璋冪敤鐐?*

Application watcher 鐨?`session_created/session_destroyed`銆乨ebugger 鐨?`sap_action_dispatched` 鍜屾柊鐨?Session hook 鍏ㄩ儴閫氳繃鍚屼竴涓?notifier API銆備笟鍔?dispatch 鐨?`sap_action_dispatched` 浣跨敤鍙繑鍥為敊璇殑鍙潬鍏ュ彛锛涘彧鏈?STA callback 浣跨敤 `TryNotify`锛岀姝㈠鍒?Encode/Flush銆?
- [x] **Step 4: 娉ㄥ唽 Session hooks 骞堕檺鍒?payload**

worker 瀹屾垚 event pipe handshake 鍚庯細watcher role 缁х画璁㈤槄 Application锛涙櫘閫?session worker 鍦?`sessionEventHooksEnabled=true` 鏃惰В鏋愮洰鏍?session 骞惰闃?Session銆備簨浠舵槧灏勪负 `start_request`銆乣end_request`銆乣progress_indicator`銆乣session_error`銆乣abap_scripting_event`锛宲ayload 浠呬繚鐣欏搴?primitive锛涙瘡涓瓧绗︿覆鎸夊瓧鑺備笂闄愭埅鏂苟鏍囪 `truncated=true`銆?
- [x] **Step 5: 澧炲姞鍏抽棴寮€鍏?*

鍦?`Config` 涓?`config.yaml.example` 澧炲姞 `sessionEventHooksEnabled`锛岄粯璁ゅ叧闂敤浜庡垎闃舵鍚敤锛涘叧闂椂涓嶆敞鍐?Session sink锛屼絾 Application watcher銆佸悓姝?response銆丅usy/scanner 鍏ㄩ儴淇濇寔鐜扮姸銆備笉寰楀洜涓?hook 娉ㄥ唽澶辫触缁堟 worker銆?
- [x] **Step 6: 鏍煎紡鍖栥€佹瀯寤哄苟鎻愪氦 worker notification 浠诲姟**

Run: `go fmt ./handle ./config`

Run: `go build ./...`

Run: `go vet ./...`

Expected: 涓夋潯鍛戒护閫€鍑虹爜鍧囦负 0锛沗rg -n "Encode\(notif\)|Flush\(\)" handle` 鍙懡涓?notification writer 鐨勫崟涓€鍑虹嚎鍙ｃ€?
```bash
git add handle/pipe_worker_notifications_windows.go handle/pipe_worker_protocol.go handle/pipe_worker_windows.go config/ConfigType.go config/config.go config.yaml.example
git commit -m "feat: stream session hooks through worker notifications"
```

### Task 5: 鍦?coordinator 娑堣垂 epoch/sequence 骞惰Е鍙戣ˉ鍋?
**Files:**
- Create: `handle/session_event_state.go`
- Modify: `handle/pipe_worker_windows.go:441`
- Modify: `handle/session_manager.go:63`
- Modify: `handle/session_manager_polling.go:60`
- Modify: `handle/worker_dispatch.go:675`

**Interfaces:**
- Consumes: Task 4 鐨?notification envelope銆佸綋鍓?`managedPipeWorker` 鍜?session busy polling銆?- Produces: `recordSessionEvent(notification) eventDisposition`銆乻tale/gap/overflow 璇婃柇銆佸嵆鏃?reconciliation 淇″彿鍜屽悓姝ュ搷搴斾腑鐨勬渶杩戜簨浠舵憳瑕併€?
- [x] **Step 1: 鎶?epoch/sequence 缁戝畾鍒板綋鍓?managed worker**

鎻℃墜鎴愬姛鍚庢妸 epoch 淇濆瓨鍦?`managedPipeWorker.workerEpoch`锛屽苟缁存姢 `lastNotificationSeq`銆俙readLoop` 鍦ㄧ姸鎬佸彉鏇村墠鏍￠獙 worker 浠嶆槸 manager map 涓殑褰撳墠瀹炰緥涓?epoch 鐩稿悓锛涙棫 worker/epoch 閫氱煡鍙 debug 骞朵涪寮冿紝涓嶅叧闂柊 worker銆?
- [x] **Step 2: 妫€娴?gap銆乷verflow 鍜?restart**

sequence 蹇呴』涓ユ牸閫掑锛沗seq > last+1`銆乸ayload drop 璁℃暟鎴?writer failure 閮界敓鎴?`event_loss_count`/`last_event_gap`銆傞噸澶嶆垨鍊掗€€ sequence 浣滀负 stale 涓㈠純銆倃orker restart 鐢ㄦ柊 epoch 浠?sequence 1 寮€濮嬶紝涓嶆妸鏃?epoch 鐨?last sequence 甯﹀叆鏂板疄渚嬨€?
- [x] **Step 3: 杞婚噺鏇存柊 session state**

鍦?`session_event_state.go` 瀹炵幇涓€涓?switch锛歋tartRequest 鍙褰曚簨浠讹紱EndRequest 璁剧疆 `BusyKnown=false` 鍜?`ReadinessProbeRequired=true`锛汸rogress 淇濆瓨鏈€鍚庣櫨鍒嗘瘮/鏂囨湰锛汦rror 淇濆瓨鍙楅檺閿欒鎽樿锛汚BAP event 淇濆瓨鏈€鍚庡弬鏁般€備换浣曞垎鏀兘涓嶅緱娓?`Pending`銆佹敼鍙?dispatch ownership銆佹竻 unsafe 鎴栫洿鎺ヨ皟鐢?worker/COM銆?
- [x] **Step 4: 鐢ㄨ竟娌夸俊鍙疯Е鍙戠幇鏈?reconciliation**

涓?`sessionManager` 澧炲姞瀹归噺 1 鐨?`reconcileChan`锛宍requestReconciliation(reason)` 闈為樆濉炲彂閫侊紱`busyPollLoop` 澧炲姞璇?select 鍒嗘敮骞惰皟鐢ㄧ幇鏈?`pollAllSessions`銆俥vent gap銆乷verflow銆乭ook writer failure 鍜?identity mismatch 閮借蛋璇ュ叆鍙ｏ紝涓嶅啀鍚勮嚜鍚姩 scanner goroutine銆?
- [x] **Step 5: 闄勫甫浜嬩欢鎽樿鍜屽璁?*

`snapshotLocked`/`newSessionDiagnosticMap` 杈撳嚭 `worker_epoch`銆乣last_worker_seq`銆乣last_session_event`銆乣last_progress`銆乣event_loss_count`锛涗娇鐢?`slog` 璁板綍缁撴瀯鍖栧璁″瓧娈点€傚伐鍏蜂粛鍚屾杩斿洖鍘熺被鍨嬶紝涓嶈繑鍥?task handle锛屼篃涓嶅洜 EndRequest 瑙﹀彂鏂?dispatch銆?
- [x] **Step 6: 鏍煎紡鍖栥€佹瀯寤哄苟鎻愪氦 coordinator 浠诲姟**

Run: `go fmt ./handle`

Run: `go build ./...`

Run: `go vet ./...`

Expected: 涓夋潯鍛戒护閫€鍑虹爜鍧囦负 0锛涢潤鎬佹牳瀵?`handlePipeNotification` 鍒?session event 鍒嗘敮涓嶅瓨鍦?`CallWorker`銆乣CallScanner`銆乣ProbeSessionBusyByID` 鎴?COM 璋冪敤銆?
```bash
git add handle/session_event_state.go handle/pipe_worker_windows.go handle/session_manager.go handle/session_manager_polling.go handle/worker_dispatch.go
git commit -m "feat: reconcile ordered session event state"
```

### Task 6: 瀹屾垚鍏煎楠岃瘉銆佺湡鏈鸿瘉鎹笌 Comet build 鏀跺彛

**Files:**
- Modify: `docs/openspec/changes/complete-session-event-and-task-pipeline/runtime-verification.md`
- Modify: `docs/openspec/changes/complete-session-event-and-task-pipeline/tasks.md`
- Modify: `docs/openspec/changes/complete-session-event-and-task-pipeline/.comet.yaml`

**Interfaces:**
- Consumes: Tasks 1-5 鐨勫疄鐜版彁浜や笌 change 鍩虹嚎 `8d1892eea60fc1c4638948fc5aeb9a50fc071049`銆?- Produces: 鍙繘鍏?Comet verify 鐨勯潤鎬侀棬绂併€佺湡鏈哄緟楠岃褰曘€佽寖鍥存牳瀵瑰拰浠诲姟瀹屾垚璇佹嵁銆?
- [x] **Step 1: 鎵ц闈欐€侀棬绂?*

Run: `go fmt ./...`

Run: `go build ./...`

Run: `go vet ./...`

Run: `git diff --check`

Expected: 鍥涙潯鍛戒护閫€鍑虹爜鍧囦负 0锛涙寜椤圭洰瑙勫垯涓嶈繍琛屾祴璇曘€?
- [x] **Step 2: 鏍稿鍚屾鍗曢鍜屾帓闄ら」**

Run: `rg -n "task_id|queue_full|queued cancellation|elicitation|result/get|result/cancel" handle sapgui utils`

Expected: 鏈?change 涓嶆柊澧炰笂杩板紓姝?闃熷垪鍗忚銆備汉宸ヨЕ鍙戝悓涓€ session 鐨勭浜屼釜璇锋眰锛岃褰曞叾绔嬪嵆杩斿洖 `session_busy`锛屼笖娌℃湁绛夊緟鎴栧悗缁嚜鍔ㄦ墽琛屻€?
- [x] **Step 3: 瀹屾垚 identity/evidence 鐪熸満鐭╅樀**

鎸?Task 1 鐨勫垱寤?閿€姣?閲嶈繛姝ラ濉啓 tuple锛涘啀璁板綍鏈淳鍙戞牎楠屽け璐ャ€佸凡鎺ョ撼鍐欒秴鏃躲€乴ate final銆丅usy=false 鍜屼汉宸ユ仮澶嶃€侲xpected: 鏈淳鍙戜笉 unsafe锛涘啓瓒呮椂淇濇寔 `dispatched_unknown`锛汢usy=false 涓嶈嚜鍔ㄦ竻 unsafe锛涙仮澶嶈褰曟槑纭?reason/evidence銆?
- [x] **Step 4: 瀹屾垚 Session hook 鐪熸満鐭╅樀**

鍏堝叧闂?flag 楠岃瘉鍥為€€锛屽啀鍚敤 flag 瑙﹀彂浜旂被浜嬩欢銆傝褰?epoch銆佽繛缁?sequence銆乸rogress payload銆丒rror/ABAP primitive銆亀orker restart 鍚庢柊 epoch锛涢€氳繃鍙楁帶缂╁皬 buffer 鎴栬繛缁簨浠堕獙璇?gap/overflow 浼氳Е鍙?reconciliation锛屾棫 epoch 涓嶄慨鏀瑰綋鍓?state銆?
- [x] **Step 5: 鏍稿 callback 鎬ц兘涓?hook 鎵╁睍杈圭晫**

浜哄伐璇诲彇 `guiSinkInvoke -> Session decoder -> TryNotify` 璋冪敤閾撅紝纭娌℃湁 COM helper銆侀攣绛夊緟銆乸ipe flush 鎴栫粍浠舵煡鎵俱€傜‘璁ゆ柊澧炵鍏釜 hook 鍙渶澧炲姞 `GuiEventType` 鏄犲皠銆乸rimitive decoder 鍜?event-name/payload 鏄犲皠锛屼笉澶嶅埗 sink 鎴?writer 鐢熷懡鍛ㄦ湡銆?
- [x] **Step 6: 鏍稿鏀瑰姩鑼冨洿鍜岄噸澶嶉€昏緫**

Run: `git diff --name-only 8d1892eea60fc1c4638948fc5aeb9a50fc071049..HEAD`

Run: `rg -n "classifyOperationResult|replaceSTAEventSinkOnState|TryNotify|requestReconciliation" handle sapgui utils`

Expected: 姣忎釜鏍稿績 helper 鍙湁涓€涓畾涔夛紱鎵€鏈夎皟鐢ㄧ偣澶嶇敤瀹冦€傝嫢鍚屼竴缁撴灉鍒ゅ畾銆乪vent envelope 鎴?sink 鏇挎崲浠ｇ爜鍑虹幇涓変唤锛屽厛閲嶆瀯鍚庡啀杩涘叆 verify銆?
- [x] **Step 7: standard review銆佸悓姝?tasks 骞舵彁浜よ瘉鎹?*

浣跨敤 `requesting-code-review` 瀹℃煡姝ｇ‘鎬с€丼TA/no-reenter銆侀攣椤哄簭銆亀orker restart銆乮dentity mismatch 鍜?unknown 鎭㈠銆備慨澶嶅叏閮?CRITICAL 鍚庨噸璺戞楠?1锛涗粎鍦ㄨ瘉鎹湡瀹炲畬鎴愭椂鍕鹃€?`tasks.md`銆?
```bash
git add docs/openspec/changes/complete-session-event-and-task-pipeline/runtime-verification.md docs/openspec/changes/complete-session-event-and-task-pipeline/tasks.md docs/openspec/changes/complete-session-event-and-task-pipeline/.comet.yaml
git commit -m "chore: verify session event singleflight pipeline"
```

- [x] **Step 8: 杩愯 Comet build guard**

Run: `comet guard complete-session-event-and-task-pipeline build --apply`

Expected: build guard PASS锛屽苟鎸?`comet state next complete-session-event-and-task-pipeline` 鐨勮緭鍑鸿繘鍏?verify锛涗笉鑷褰掓。銆?
