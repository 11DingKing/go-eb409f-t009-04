# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

帮我排查一个误操作隐患，先不要修改代码。

现场：cabin-2 报了一级异常并且已经做了电气隔离，GET /api/cabins/cabin-2 显示 status=isolated。接下来两件事都不对：

1）给这个已隔离的舱派巡检：POST /api/inspections 返回 201 创建成功，而且舱状态被改写成 under_inspection。按规程隔离舱应该是锁住的，必须拒绝派单。
2）随后对 cabin-1/2/3 发起黑启动、双人授权并执行：返回 state=completed，started_cabin_ids 是 ["cabin-1","cabin-2","cabin-3"]，excluded_cabin_ids 是 null。故障隔离舱被带电了，本该被跳过。

对比：同一个舱只报一级异常、不做隔离时（status=frozen），派巡检会正常返回 422 cabin is frozen, inspection and maintenance blocked，黑启动也会把它排除。另外 go test ./... 里 TestBlackStart_ConcurrentAnomalyDuringExecution 也是红的。

请定位是哪个 Go 文件、哪个符号的什么行为造成上面两个现象，说明它如何一步步既让隔离舱能被派巡检、又让它在黑启动里被带电，并给出实际的代码阅读或定向复现证据。这一轮只要诊断结论，请先不要改动仓库里的代码。

## 含 Bug 版本

- 仓库：11DingKing/go-eb409f-t009-04
- 仓库地址：https://github.com/11DingKing/go-eb409f-t009-04.git
- parent SHA：518a73ec29defbc17027f0f6b29a2c06cc9f6e6b

## 复现步骤

```bash
git clone -- https://github.com/11DingKing/go-eb409f-t009-04.git bug-repro
cd bug-repro
git checkout --detach 518a73ec29defbc17027f0f6b29a2c06cc9f6e6b
go test ./... -run "^TestIsolatedCabin_" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./... -run "^TestIsolatedCabin_" -count=1 -v
?   	github.com/ejinagrid/ejinagrid/cmd/ejinagrid	[no test files]
testing: warning: no tests to run
PASS
ok  	github.com/ejinagrid/ejinagrid/internal/api	0.061s [no tests to run]
?   	github.com/ejinagrid/ejinagrid/internal/clock	[no test files]
testing: warning: no tests to run
PASS
ok  	github.com/ejinagrid/ejinagrid/internal/domain	0.041s [no tests to run]
=== RUN   TestIsolatedCabin_BlocksInspectionDispatch
    isolated_cabin_test.go:39: dispatching an inspection on an isolated cabin: err = <nil> (inspection &{ID:insp-2 CabinID:c2 Inspector:{ID:insp-1 Name:Alice CertNo:CERT-2026-001 CertExpiry:2027-01-01 00:00:00 +0000 UTC Revoked:false} Window:{StartHour:8 EndHour:10} DispatchedAt:2026-08-16 09:00:00 +0000 UTC State:dispatched Photos:[] ReviewerNote: SignedBy: SignedAt:0001-01-01 00:00:00 +0000 UTC CompletedAt:0001-01-01 00:00:00 +0000 UTC}), want ErrCabinFrozen
--- FAIL: TestIsolatedCabin_BlocksInspectionDispatch (0.01s)
=== RUN   TestIsolatedCabin_IsExcludedFromBlackStart
    isolated_cabin_test.go:68: isolated cabin c2 must not be energized; started = [c1 c2 c3]
--- FAIL: TestIsolatedCabin_IsExcludedFromBlackStart (0.00s)
FAIL
FAIL	github.com/ejinagrid/ejinagrid/internal/service	0.050s
testing: warning: no tests to run
PASS
ok  	github.com/ejinagrid/ejinagrid/internal/store	0.040s [no tests to run]
testing: warning: no tests to run
PASS
ok  	github.com/ejinagrid/ejinagrid/internal/worker	0.039s [no tests to run]
FAIL

```

stderr：

```text
(empty)
```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./... -run "^TestIsolatedCabin_" -count=1 -v
?   	github.com/ejinagrid/ejinagrid/cmd/ejinagrid	[no test files]
testing: warning: no tests to run
PASS
ok  	github.com/ejinagrid/ejinagrid/internal/api	0.003s [no tests to run]
?   	github.com/ejinagrid/ejinagrid/internal/clock	[no test files]
testing: warning: no tests to run
PASS
ok  	github.com/ejinagrid/ejinagrid/internal/domain	0.002s [no tests to run]
=== RUN   TestIsolatedCabin_BlocksInspectionDispatch
    isolated_cabin_test.go:39: dispatching an inspection on an isolated cabin: err = <nil> (inspection &{ID:insp-2 CabinID:c2 Inspector:{ID:insp-1 Name:Alice CertNo:CERT-2026-001 CertExpiry:2027-01-01 00:00:00 +0000 UTC Revoked:false} Window:{StartHour:8 EndHour:10} DispatchedAt:2026-08-16 09:00:00 +0000 UTC State:dispatched Photos:[] ReviewerNote: SignedBy: SignedAt:0001-01-01 00:00:00 +0000 UTC CompletedAt:0001-01-01 00:00:00 +0000 UTC}), want ErrCabinFrozen
--- FAIL: TestIsolatedCabin_BlocksInspectionDispatch (0.00s)
=== RUN   TestIsolatedCabin_IsExcludedFromBlackStart
    isolated_cabin_test.go:68: isolated cabin c2 must not be energized; started = [c1 c2 c3]
--- FAIL: TestIsolatedCabin_IsExcludedFromBlackStart (0.00s)
FAIL
FAIL	github.com/ejinagrid/ejinagrid/internal/service	0.002s
testing: warning: no tests to run
PASS
ok  	github.com/ejinagrid/ejinagrid/internal/store	0.002s [no tests to run]
testing: warning: no tests to run
PASS
ok  	github.com/ejinagrid/ejinagrid/internal/worker	0.003s [no tests to run]
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

准确定位 internal/domain/cabin.go 的 (*Cabin).IsFrozen
说明它漏掉 CabinStatusIsolated 之后，(*Cabin).BeginInspection 的锁定闸（cabin.go:53）与 (*Dispatch).ExecuteBlackStart 的排除判断（blackstart.go:132）如何同时失效的完整因果链，并解释 CabinStatusFrozen 为何不受影响
结论有代码阅读或定向复现证据（如 go test ./... -run '^TestIsolatedCabin_' -count=1 -v）；目标仓库保持零改动
