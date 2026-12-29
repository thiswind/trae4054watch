import Cocoa

let duration = CommandLine.arguments.count > 1 ? (Double(CommandLine.arguments[1]) ?? 60.0) : 60.0

final class BarView: NSView {
    var progress: CGFloat = 0 { didSet { needsDisplay = true } }
    var done: Bool = false { didSet { needsDisplay = true } }

    override func draw(_ dirtyRect: NSRect) {
        let radius = bounds.height / 2
        let track = NSBezierPath(roundedRect: bounds, xRadius: radius, yRadius: radius)
        NSColor(calibratedWhite: 1.0, alpha: 0.22).setFill()
        track.fill()

        let fillW = bounds.width * max(0, min(1, progress))
        if fillW > 0.5 {
            let r = NSRect(x: 0, y: 0, width: fillW, height: bounds.height)
            let fill = NSBezierPath(roundedRect: r, xRadius: radius, yRadius: radius)
            (done ? NSColor.systemGreen : NSColor.systemBlue).setFill()
            fill.fill()
        }
    }
}

final class AppDelegate: NSObject, NSApplicationDelegate {
    var panel: NSPanel!
    var titleLabel: NSTextField!
    var timeLabel: NSTextField!
    var bar: BarView!
    var timer: Timer?
    var elapsed: Double = 0
    var finished = false

    func applicationDidFinishLaunching(_ notification: Notification) {
        let w: CGFloat = 300, h: CGFloat = 78

        panel = NSPanel(
            contentRect: NSRect(x: 0, y: 0, width: w, height: h),
            styleMask: [.borderless, .nonactivatingPanel],
            backing: .buffered,
            defer: false
        )
        panel.level = .statusBar
        panel.isOpaque = false
        panel.backgroundColor = .clear
        panel.hasShadow = true
        panel.ignoresMouseEvents = true
        panel.collectionBehavior = [.canJoinAllSpaces, .stationary, .fullScreenAuxiliary]

        let fx = NSVisualEffectView(frame: NSRect(x: 0, y: 0, width: w, height: h))
        fx.material = .hudWindow
        fx.blendingMode = .behindWindow
        fx.state = .active
        fx.wantsLayer = true
        fx.layer?.cornerRadius = 14
        fx.layer?.masksToBounds = true
        panel.contentView = fx

        titleLabel = NSTextField(labelWithString: "Trae AI 服务重启中")
        titleLabel.frame = NSRect(x: 16, y: 46, width: 200, height: 18)
        titleLabel.font = NSFont.systemFont(ofSize: 12.5, weight: .semibold)
        titleLabel.textColor = .white
        fx.addSubview(titleLabel)

        timeLabel = NSTextField(labelWithString: "剩余 \(Int(duration))s")
        timeLabel.frame = NSRect(x: 200, y: 46, width: 84, height: 18)
        timeLabel.alignment = .right
        timeLabel.font = NSFont.monospacedDigitSystemFont(ofSize: 12, weight: .medium)
        timeLabel.textColor = NSColor(calibratedWhite: 1.0, alpha: 0.85)
        fx.addSubview(timeLabel)

        bar = BarView(frame: NSRect(x: 16, y: 22, width: w - 32, height: 6))
        fx.addSubview(bar)

        // 放到屏幕右上角、菜单栏下方
        if let screen = NSScreen.main {
            let vf = screen.visibleFrame
            panel.setFrameOrigin(NSPoint(x: vf.maxX - w - 14, y: vf.maxY - h - 10))
        }
        panel.orderFrontRegardless()

        timer = Timer.scheduledTimer(withTimeInterval: 0.05, repeats: true) { [weak self] _ in
            self?.tick()
        }
    }

    func tick() {
        if finished { return }
        elapsed += 0.05
        let p = min(1.0, elapsed / duration)
        bar.progress = CGFloat(p)
        let remaining = max(0, Int(ceil(duration - elapsed)))
        timeLabel.stringValue = "剩余 \(remaining)s"

        if elapsed >= duration {
            finished = true
            timer?.invalidate()
            bar.done = true
            bar.progress = 1.0
            titleLabel.stringValue = "应该可以用了，去发消息吧"
            timeLabel.stringValue = ""
            NSSound(named: "Ping")?.play()
            DispatchQueue.main.asyncAfter(deadline: .now() + 3.0) {
                NSApp.terminate(nil)
            }
        }
    }
}

let app = NSApplication.shared
app.setActivationPolicy(.accessory)
let delegate = AppDelegate()
app.delegate = delegate
app.run()
