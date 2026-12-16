package netstatic

import (
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"
)

// resetNetStaticState 复位包级统计状态，避免用例之间互相串扰。
// 必须在设置 SaveFilePath 之后调用（Stop 可能触发落盘）。
func resetNetStaticState(t *testing.T) {
	t.Helper()
	if err := Stop(); err != nil {
		t.Fatalf("reset: Stop failed: %v", err)
	}
	mu.Lock()
	defer mu.Unlock()
	store = NetStatic{}
	staticCache = make(map[string][]TrafficData)
	lastCounters = map[string]struct{ Tx, Rx uint64 }{}
	config = NetStaticConfig{}
	detectTicker = nil
	saveTicker = nil
	stopCh = nil
	running = false
}

// waitForGoroutineCountLe 轮询直到 goroutine 数量降到 target 及以下，
// 用于断言旧代 goroutine 及时退出、无泄漏。仅在测试主 goroutine 调用。
func waitForGoroutineCountLe(t *testing.T, target int, timeout time.Duration, stage string) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for runtime.NumGoroutine() > target {
		if time.Now().After(deadline) {
			t.Fatalf("%s: goroutine leak: expected <= %d, got %d", stage, target, runtime.NumGoroutine())
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// TestConcurrentStartStopReconfig 是热重配数据竞态的回归测试：
// 高频并发 StartOrContinue / SetNewConfig / Stop 并混入只读查询，
// 要求在 go test -race 下零竞态、零 goroutine 泄漏、无 panic。
func TestConcurrentStartStopReconfig(t *testing.T) {
	SaveFilePath = filepath.Join(t.TempDir(), "net_static.json")
	resetNetStaticState(t)
	time.Sleep(200 * time.Millisecond) // 等待前序用例残留 goroutine 完全退出
	base := runtime.NumGoroutine()

	const workers = 8
	const rounds = 40
	var wg sync.WaitGroup
	start := make(chan struct{})
	errCh := make(chan error, workers*rounds)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			<-start
			for r := 0; r < rounds; r++ {
				var err error
				switch (id + r) % 4 {
				case 0:
					err = StartOrContinue()
				case 1:
					err = SetNewConfig(NetStaticConfig{DetectInterval: 0.02, SaveInterval: 0.03})
				case 2:
					err = Stop()
				default:
					// 只读查询必须与写路径互斥（回归 ensureInitLocked 读锁惰性初始化写入）
					_, err = GetNetStatic()
				}
				if err != nil {
					errCh <- err
					return
				}
			}
		}(i)
	}
	close(start)
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Errorf("concurrent call failed: %v", err)
	}

	// 收尾：停止后所有 goroutine 必须退出，数量回到基线
	if err := Stop(); err != nil {
		t.Fatalf("final Stop failed: %v", err)
	}
	waitForGoroutineCountLe(t, base, 10*time.Second, "after final Stop")
}

// TestOldGenerationGoroutinesExitOnReconfig 是 goroutine 泄漏的回归测试：
// 热重配后旧代 goroutine 必须凭本轮 stopCh 及时退出，而不是挂在被覆盖的
// 包级全局变量上永不退出（参数化传入 detectTicker/saveTicker/stopCh 的意义）。
func TestOldGenerationGoroutinesExitOnReconfig(t *testing.T) {
	SaveFilePath = filepath.Join(t.TempDir(), "net_static.json")
	resetNetStaticState(t)
	time.Sleep(300 * time.Millisecond)
	base := runtime.NumGoroutine()

	if err := StartOrContinue(); err != nil {
		t.Fatalf("StartOrContinue failed: %v", err)
	}
	// 启动后应恰好新增采集与保存两个 goroutine
	if n := runtime.NumGoroutine(); n < base+2 {
		t.Fatalf("expected at least base+2 goroutines after start, got %d (base=%d)", n, base)
	}

	if err := SetNewConfig(NetStaticConfig{DetectInterval: 0.02, SaveInterval: 0.02}); err != nil {
		t.Fatalf("SetNewConfig failed: %v", err)
	}
	// 热重配后旧代 goroutine 必须已退出，数量应回到 base+2
	waitForGoroutineCountLe(t, base+2, 10*time.Second, "after SetNewConfig")

	if err := Stop(); err != nil {
		t.Fatalf("Stop failed: %v", err)
	}
	waitForGoroutineCountLe(t, base, 10*time.Second, "after Stop")
}
