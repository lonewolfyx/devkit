import AppKit

let icon = NSImage(size: NSSize(width: 1024, height: 1024))
icon.lockFocus()
let rect = NSRect(x: 100, y: 100, width: 824, height: 824)
let shell = NSBezierPath(roundedRect: rect, xRadius: 186, yRadius: 186)
NSGraphicsContext.saveGraphicsState()
let s = NSShadow()
s.shadowOffset = NSSize(width: 0, height: -16)
s.shadowBlurRadius = 24
s.shadowColor = NSColor.black.withAlphaComponent(0.22)
s.set()
NSColor.systemBlue.setFill()
shell.fill()
NSGraphicsContext.restoreGraphicsState()
NSGradient(colors: [
    NSColor(srgbRed: 0.00, green: 0.24, blue: 0.80, alpha: 1),
    NSColor(srgbRed: 0.02, green: 0.50, blue: 1, alpha: 1),
    NSColor(srgbRed: 0.30, green: 0.73, blue: 1, alpha: 1),
])!.draw(in: shell, angle: 76)
let outline = NSBezierPath(roundedRect: rect.insetBy(dx: 10, dy: 10), xRadius: 180, yRadius: 180)
outline.lineWidth = 9
NSColor.white.withAlphaComponent(0.22).setStroke()
outline.stroke()
let path = NSBezierPath()
path.move(to: NSPoint(x: 300, y: 686))
path.line(to: NSPoint(x: 476, y: 510))
path.line(to: NSPoint(x: 300, y: 334))
path.move(to: NSPoint(x: 532, y: 336))
path.line(to: NSPoint(x: 728, y: 336))
path.lineWidth = 74
path.lineCapStyle = .round
path.lineJoinStyle = .round
NSColor.white.setStroke()
path.stroke()
icon.unlockFocus()
let data = NSBitmapImageRep(data: icon.tiffRepresentation!)!.representation(using: .png, properties: [:])!
try! data.write(to: URL(fileURLWithPath: "resources/icon.png"))
