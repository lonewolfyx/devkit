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
let bounds = CGRect(x: 2, y: 2, width: 20, height: 20)
let tile = NSBezierPath(roundedRect: bounds, xRadius: 5, yRadius: 5)
let gradient = NSGradient(
    starting: NSColor(srgbRed: 0.12, green: 0.74, blue: 0.82, alpha: 1),
    ending: NSColor(srgbRed: 0.06, green: 0.25, blue: 0.78, alpha: 1)
)!
gradient.draw(in: tile, angle: -60)

context.setStrokeColor(NSColor.white.cgColor)
context.setFillColor(NSColor.white.cgColor)
context.setLineWidth(1.4)
context.setLineCap(.round)
context.setLineJoin(.round)
context.move(to: CGPoint(x: 12, y: 14))
context.addLine(to: CGPoint(x: 12, y: 10))
context.move(to: CGPoint(x: 7, y: 7))
context.addLine(to: CGPoint(x: 7, y: 10))
context.addLine(to: CGPoint(x: 17, y: 10))
context.addLine(to: CGPoint(x: 17, y: 7))
context.strokePath()
context.strokeEllipse(in: CGRect(x: 9.5, y: 14, width: 5, height: 5))
for x in [5.4, 15.4] {
    context.fillEllipse(in: CGRect(x: x, y: 5, width: 3.2, height: 3.2))
}
let data = bitmap.representation(using: .png, properties: [:])!
try data.write(to: URL(fileURLWithPath: "packages/port/resources/icon.png"), options: .atomic)
