import AppKit

let size = 1024
let bitmap = NSBitmapImageRep(
    bitmapDataPlanes: nil, pixelsWide: size, pixelsHigh: size,
    bitsPerSample: 8, samplesPerPixel: 4, hasAlpha: true, isPlanar: false,
    colorSpaceName: .deviceRGB, bytesPerRow: 0, bitsPerPixel: 0
)!
NSGraphicsContext.current = NSGraphicsContext(bitmapImageRep: bitmap)!
let context = NSGraphicsContext.current!.cgContext
context.scaleBy(x: CGFloat(size) / 24, y: CGFloat(size) / 24)
let tile = NSBezierPath(roundedRect: CGRect(x: 2, y: 2, width: 20, height: 20), xRadius: 4.6, yRadius: 4.6)
let gradient = NSGradient(
    starting: .white,
    ending: NSColor(srgbRed: 0.87, green: 0.93, blue: 1, alpha: 1)
)!
gradient.draw(in: tile, angle: -60)
NSColor(srgbRed: 0.78, green: 0.85, blue: 0.96, alpha: 1).setStroke()
tile.lineWidth = 0.12
tile.stroke()

let blue = NSColor(srgbRed: 0.08, green: 0.32, blue: 0.96, alpha: 1)
let cyan = NSColor(srgbRed: 0.02, green: 0.68, blue: 0.96, alpha: 1)
let center = CGPoint(x: 12, y: 12)
context.setStrokeColor(blue.cgColor)
context.setFillColor(blue.cgColor)
context.setLineCap(.round)
context.setLineJoin(.round)
context.setLineWidth(1.2)

// Two opposing paths carry traffic around the central port.
func drawRoute() {
    context.addArc(center: center, radius: 7.35, startAngle: .pi, endAngle: .pi / 2, clockwise: true)
    context.addLine(to: CGPoint(x: 18.6, y: 19.35))
    context.strokePath()
    context.move(to: CGPoint(x: 17.1, y: 20.45))
    context.addLine(to: CGPoint(x: 20.45, y: 19.35))
    context.addLine(to: CGPoint(x: 17.1, y: 18.25))
    context.closePath()
    context.fillPath()
    context.move(to: CGPoint(x: 4.65, y: 12))
    context.addLine(to: CGPoint(x: 7.55, y: 12))
    context.strokePath()
}

drawRoute()
context.saveGState()
context.translateBy(x: 24, y: 24)
context.rotate(by: .pi)
drawRoute()
context.restoreGState()

context.strokeEllipse(in: CGRect(x: 7.55, y: 7.55, width: 8.9, height: 8.9))
context.move(to: CGPoint(x: 12, y: 4.65))
context.addLine(to: CGPoint(x: 12, y: 7.55))
context.move(to: CGPoint(x: 12, y: 16.45))
context.addLine(to: CGPoint(x: 12, y: 19.35))
context.strokePath()

context.setFillColor(cyan.cgColor)
for x in [7.55, 16.45] {
    context.fillEllipse(in: CGRect(x: x - 1.15, y: 10.85, width: 2.3, height: 2.3))
}

let data = bitmap.representation(using: .png, properties: [:])!
try data.write(to: URL(fileURLWithPath: "packages/portkit/resources/icon.png"), options: .atomic)
