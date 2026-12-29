// trae4054watch：macOS 菜单栏常驻工具。
// 监控 Trae CN 日志中的 4054（自定义模型代理链路失败），命中后自动重启 ai-server 子进程。
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/getlantern/systray"
)

const (
	logsRoot   = "Library/Application Support/Trae CN/logs"
	aiServerID = "process-type=ai-server"
	plistLabel = "com.thiswind.trae4054watch"
)

var (
	dryRun    = flag.Bool("dry-run", false, "只检测和记录，不执行 kill")
	once      = flag.Bool("once", false, "扫描一次后退出")
	cooldown  = flag.Duration("cooldown", 90*time.Second, "两次重启之间的最短间隔")
	install   = flag.Bool("install", false, "安装为 LaunchAgent（登录自启）")
	uninstall = flag.Bool("uninstall", false, "卸载 LaunchAgent")
	noSound   = flag.Bool("no-sound", false, "触发时不播放提示音")
	countdownDur = flag.Duration("countdown", 60*time.Second, "触发后倒计时提示的时长")
)

var (
	watcherRef *Watcher
	mLast      *systray.MenuItem
	mManualRef *systray.MenuItem
	countdownMu sync.Mutex
	countdownActive bool
)

func home() string {
	h, _ := os.UserHomeDir()
	return h
}

func logFilePath() string {
	return filepath.Join(home(), "Library", "Logs", "trae4054watch.log")
}

var logMu sync.Mutex

func logf(format string, a ...any) {
	msg := fmt.Sprintf("%s %s\n", time.Now().Format("2006-01-02 15:04:05"), fmt.Sprintf(format, a...))
	// 终端运行时同时打印到屏幕；被 launchd 拉起时 stdout 已重定向到同一文件，不再重复输出
	if fi, err := os.Stdout.Stat(); err == nil && fi.Mode()&os.ModeCharDevice != 0 {
		fmt.Print(msg)
	}
	logMu.Lock()
	defer logMu.Unlock()
	f, err := os.OpenFile(logFilePath(), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err == nil {
		f.WriteString(msg)
		f.Close()
	}
}

func latestLogDir() string {
	root := filepath.Join(home(), logsRoot)
	entries, err := os.ReadDir(root)
	if err != nil {
		return ""
	}
	var newest string
	var newestTime time.Time
	for _, e := range entries {
		if !e.IsDir() || !strings.HasPrefix(e.Name(), "20") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		if info.ModTime().After(newestTime) {
			newestTime = info.ModTime()
			newest = filepath.Join(root, e.Name())
		}
	}
	return newest
}

func rendererFiles(dir string) []string {
	if dir == "" {
		return nil
	}
	m, _ := filepath.Glob(filepath.Join(dir, "window1", "renderer*.log"))
	return m
}

type tail struct {
	path string
	off  int64
}

func readNew(t *tail) []string {
	f, err := os.Open(t.path)
	if err != nil {
		return nil
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil
	}
	if info.Size() < t.off {
		t.off = 0
	}
	if info.Size() == t.off {
		return nil
	}
	if _, err := f.Seek(t.off, io.SeekStart); err != nil {
		return nil
	}
	b, _ := io.ReadAll(f)
	t.off = info.Size()
	var lines []string
	for _, ln := range strings.Split(string(b), "\n") {
		if ln != "" {
			lines = append(lines, ln)
		}
	}
	return lines
}

func is4054(line string) bool {
	return strings.Contains(line, `"errorCode":4054`) && strings.Contains(line, "Handling error event")
}

func hasAIServer() bool {
	out, err := exec.Command("pgrep", "-f", aiServerID).Output()
	return err == nil && strings.TrimSpace(string(out)) != ""
}

func killAIServer() error {
	return exec.Command("pkill", "-f", aiServerID).Run()
}

// ---------- 监控循环 ----------

type Watcher struct {
	mu      sync.Mutex
	running bool
	stopCh  chan struct{}
}

func (w *Watcher) IsRunning() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.running
}

func (w *Watcher) Start() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.running {
		return
	}
	w.running = true
	w.stopCh = make(chan struct{})
	go w.loop(w.stopCh)
}

func (w *Watcher) Stop() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.running {
		return
	}
	w.running = false
	close(w.stopCh)
}

func (w *Watcher) loop(stop chan struct{}) {
	cooldownUntil := time.Time{}
	curDir := ""
	files := map[string]*tail{}

	for {
		select {
		case <-stop:
			return
		default:
		}
		dir := latestLogDir()
		if dir != curDir {
			curDir = dir
			files = map[string]*tail{}
			for _, p := range rendererFiles(dir) {
				off := int64(0)
				if info, err := os.Stat(p); err == nil {
					off = info.Size()
				}
				files[p] = &tail{path: p, off: off}
			}
			if dir != "" {
				logf("监视日志目录: %s", dir)
			}
		}
		for _, p := range rendererFiles(curDir) {
			if _, ok := files[p]; !ok {
				off := int64(0)
				if info, err := os.Stat(p); err == nil {
					off = info.Size()
				}
				files[p] = &tail{path: p, off: off}
			}
			for _, ln := range readNew(files[p]) {
				if !is4054(ln) {
					continue
				}
				ts := ln
				if len(ts) > 19 {
					ts = ts[:19]
				}
				logf("检测到 4054: %s", ts)
				if *dryRun {
					logf("dry-run，跳过 kill")
					continue
				}
				if time.Now().Before(cooldownUntil) {
					logf("冷却中，跳过（下次可执行: %s）", cooldownUntil.Format("15:04:05"))
					continue
				}
				restartAIServer("自动")
				cooldownUntil = time.Now().Add(*cooldown)
			}
		}
		select {
		case <-stop:
			return
		case <-time.After(2 * time.Second):
		}
	}
}

// refreshTitle 按监控状态刷新菜单栏标题
func refreshTitle() {
	if watcherRef == nil {
		return
	}
	countdownMu.Lock()
	active := countdownActive
	countdownMu.Unlock()
	if active {
		return // 倒计时进行中，标题由倒计时循环控制
	}
	if watcherRef.IsRunning() {
		systray.SetTitle("T4054●")
	} else {
		systray.SetTitle("T4054○")
	}
}

// countdownHelperPath 定位倒计时浮窗助手二进制
func countdownHelperPath() string {
	name := "trae4054-countdown"
	if exe, err := os.Executable(); err == nil {
		p := filepath.Join(filepath.Dir(exe), name)
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	p := filepath.Join(home(), ".local", "bin", name)
	if _, err := os.Stat(p); err == nil {
		return p
	}
	return ""
}

// startCountdown 触发后进入倒计时：禁用菜单项、弹出进度小窗、标题显示秒数，结束后恢复
func startCountdown() {
	countdownMu.Lock()
	if countdownActive {
		countdownMu.Unlock()
		return
	}
	countdownActive = true
	countdownMu.Unlock()

	dur := *countdownDur
	if mManualRef != nil {
		mManualRef.Disable()
		mManualRef.SetTitle(fmt.Sprintf("重启中… 剩余 %ds", int(dur/time.Second)))
	}
	if helper := countdownHelperPath(); helper != "" {
		_ = exec.Command(helper, fmt.Sprintf("%d", int(dur/time.Second))).Start()
	} else {
		logf("未找到倒计时助手 trae4054-countdown，跳过浮窗")
	}

	go func() {
		end := time.Now().Add(dur)
		for time.Now().Before(end) {
			rem := int(time.Until(end).Seconds() + 0.999)
			if rem < 0 {
				rem = 0
			}
			systray.SetTitle(fmt.Sprintf("T4054 %ds", rem))
			if mManualRef != nil {
				mManualRef.SetTitle(fmt.Sprintf("重启中… 剩余 %ds", rem))
			}
			time.Sleep(time.Second)
		}
		countdownMu.Lock()
		countdownActive = false
		countdownMu.Unlock()
		if mManualRef != nil {
			mManualRef.SetTitle("手动重启 ai-server")
			mManualRef.Enable()
		}
		refreshTitle()
		logf("倒计时结束，ai-server 应该已就绪")
		// 弹一条系统通知（失败不影响功能）
		_ = exec.Command("osascript", "-e",
			`display notification "ai-server 已重启完成，可以发消息了" with title "trae4054watch"`).Run()
	}()
}

// alertTriggered 触发时的提示：响一声 + 标题闪一下 + 菜单里记录上次触发时间
func alertTriggered(reason string) {
	if !*noSound {
		go func() {
			_ = exec.Command("afplay", "/System/Library/Sounds/Glass.aiff").Run()
		}()
	}
	systray.SetTitle("T4054!")
	if mLast != nil {
		mLast.SetTitle(fmt.Sprintf("上次触发: %s（%s）", time.Now().Format("15:04:05"), reason))
	}
	go func() {
		time.Sleep(4 * time.Second)
		refreshTitle()
	}()
}

// restartAIServer 杀掉 ai-server 子进程，由主进程重新拉起（重建 WebSocket）
func restartAIServer(reason string) {
	alertTriggered(reason)
	if !hasAIServer() {
		logf("未找到 ai-server 进程，跳过")
		return
	}
	logf("执行 pkill %s ...", aiServerID)
	if err := killAIServer(); err != nil {
		logf("kill 失败: %v", err)
		return
	}
	time.Sleep(1500 * time.Millisecond)
	if hasAIServer() {
		logf("ai-server 已由主进程重新拉起 ✓")
	} else {
		logf("ai-server 尚未自动拉起（若 AI 仍不可用，请手动重启 Trae）")
	}
	startCountdown()
}

// ---------- LaunchAgent ----------

func plistPath() string {
	return filepath.Join(home(), "Library", "LaunchAgents", plistLabel+".plist")
}

func installAgent() {
	exe, err := os.Executable()
	if err != nil {
		fmt.Println("无法获取可执行文件路径:", err)
		os.Exit(1)
	}
	plist := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key><string>%s</string>
  <key>ProgramArguments</key>
  <array>
    <string>%s</string>
  </array>
  <key>RunAtLoad</key><true/>
  <key>KeepAlive</key><false/>
  <key>StandardOutPath</key><string>%s</string>
  <key>StandardErrorPath</key><string>%s</string>
</dict>
</plist>
`, plistLabel, exe, logFilePath(), logFilePath())
	_ = os.MkdirAll(filepath.Dir(plistPath()), 0o755)
	if err := os.WriteFile(plistPath(), []byte(plist), 0o644); err != nil {
		fmt.Println("写 plist 失败:", err)
		os.Exit(1)
	}
	cmd := exec.Command("launchctl", "load", "-w", plistPath())
	if out, err := cmd.CombinedOutput(); err != nil {
		fmt.Printf("launchctl load 失败: %v\n%s\n", err, out)
		os.Exit(1)
	}
	fmt.Println("已安装并启动 LaunchAgent:", plistPath())
}

func uninstallAgent() {
	_ = exec.Command("launchctl", "unload", "-w", plistPath()).Run()
	_ = os.Remove(plistPath())
	fmt.Println("已卸载 LaunchAgent:", plistLabel)
}

// ---------- 菜单栏 ----------

func runMenuBar(w *Watcher) {
	systray.Run(func() {
		systray.SetTitle("T4054●")

		mToggle := systray.AddMenuItem("停止监控", "启动/停止 4054 监控")
		mManualRef = systray.AddMenuItem("手动重启 ai-server", "立即执行一次 ai-server 重启（重建 WebSocket）")
		mManual := mManualRef
		mLast = systray.AddMenuItem("上次触发: —", "最近一次触发时间")
		mLast.Disable()
		systray.AddSeparator()
		mQuit := systray.AddMenuItem("退出", "停止监控并退出")

		watcherRef = w
		updateTitle := func() {
			if w.IsRunning() {
				systray.SetTitle("T4054●")
				mToggle.SetTitle("停止监控")
			} else {
				systray.SetTitle("T4054○")
				mToggle.SetTitle("启动监控")
			}
		}
		w.Start()
		updateTitle()

		go func() {
			for {
				select {
				case <-mToggle.ClickedCh:
					if w.IsRunning() {
						w.Stop()
						logf("监控已停止（手动）")
					} else {
						w.Start()
						logf("监控已启动（手动）")
					}
					updateTitle()
				case <-mManual.ClickedCh:
					go func() {
						logf("手动触发：重启 ai-server")
						restartAIServer("手动")
					}()
				case <-mQuit.ClickedCh:
					w.Stop()
					systray.Quit()
					return
				}
			}
		}()
	}, func() {
		w.Stop()
	})
}

// acquireSingleInstance 用文件锁保证只跑一个实例（LaunchAgent 与 .app 双击可能各起一个）
func acquireSingleInstance() (*os.File, bool) {
	lockPath := filepath.Join(home(), "Library", "Logs", "trae4054watch.lock")
	f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, true
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		return nil, false
	}
	return f, true
}

func main() {
	flag.Parse()

	if *install {
		installAgent()
		return
	}
	if *uninstall {
		uninstallAgent()
		return
	}
	if *once {
		dir := latestLogDir()
		logf("最新日志目录: %s", dir)
		for _, p := range rendererFiles(dir) {
			b, _ := os.ReadFile(p)
			n := 0
			for _, ln := range strings.Split(string(b), "\n") {
				if is4054(ln) {
					n++
				}
			}
			logf("%s: 4054 x%d", filepath.Base(p), n)
		}
		logf("ai-server 进程存在: %v", hasAIServer())
		return
	}

	w := &Watcher{}
	lock, ok := acquireSingleInstance()
	if !ok {
		fmt.Println("trae4054watch 已在运行，无需重复启动")
		return
	}
	defer lock.Close()
	runMenuBar(w)
}
