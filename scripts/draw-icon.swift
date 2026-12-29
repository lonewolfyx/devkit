import AppKit

let size = 1024
let bitmap = NSBitmapImageRep(
    bitmapDataPlanes: nil, pixelsWide: size, pixelsHigh: size,
    bitsPerSample: 8, samplesPerPixel: 4, hasAlpha: true, isPlanar: false,
    colorSpaceName: .deviceRGB, bytesPerRow: 0, bitsPerPixel: 0
)!
NSGraphicsContext.current = NSGraphicsContext(bitmapImageRep: bitmap)!

// Draw on a 24-point grid so the stroke weight is easy to tune at sidebar size.
let scale = NSAffineTransform()
scale.scale(by: CGFloat(size) / 24)
scale.concat()

let corners = [
    CGPoint(x: 12, y: 22), CGPoint(x: 21, y: 17),
    CGPoint(x: 21, y: 7), CGPoint(x: 12, y: 2),
    CGPoint(x: 3, y: 7), CGPoint(x: 3, y: 17),
]
let cube = CGMutablePath()
cube.move(to: CGPoint(x: 7.5, y: 19.5))
for index in corners.indices {
    let next = corners[(index + 1) % corners.count]
    cube.addArc(tangent1End: corners[index], tangent2End: next, radius: 1.65)
}
cube.closeSubpath()

let seams = CGMutablePath()
let center = CGPoint(x: 12, y: 12)
for edge in [corners[1], corners[3], corners[5]] {
    seams.move(to: center)
    seams.addLine(to: edge)
}

let context = NSGraphicsContext.current!.cgContext
context.setLineWidth(1.15)
context.setLineCap(.round)
context.setLineJoin(.round)

let gradient = NSGradient(colors: [
    NSColor(srgbRed: 0.96, green: 0.37, blue: 0.11, alpha: 1),
    NSColor(srgbRed: 0.86, green: 0.13, blue: 0.32, alpha: 1),
    NSColor(srgbRed: 0.55, green: 0.06, blue: 0.27, alpha: 1),
])!

func drawStroke(_ path: CGPath) {
    context.saveGState()
    context.addPath(path)
    context.replacePathWithStrokedPath()
    context.clip()
    gradient.draw(from: NSPoint(x: 3, y: 20), to: NSPoint(x: 21, y: 4), options: [
        .drawsBeforeStartingLocation, .drawsAfterEndingLocation,
    ])
    context.restoreGState()
}

// Keep the three inner edges inside the rounded silhouette.
context.saveGState()
context.addPath(cube)
context.clip()
drawStroke(seams)
context.restoreGState()
drawStroke(cube)

// Keep the two arms equal in length and leave space above the underline.
let prompt = CGMutablePath()
prompt.move(to: CGPoint(x: 14.1, y: 10.6))
prompt.addLine(to: CGPoint(x: 16.6, y: 8.6))
prompt.addLine(to: CGPoint(x: 14.1, y: 6.6))

let face = CGAffineTransform(a: 1, b: 5.0 / 9.0, c: 0, d: 1, tx: 12, ty: 2)
prompt.move(to: CGPoint(x: 1.9, y: 1.7), transform: face)
prompt.addLine(to: CGPoint(x: 7.1, y: 1.7), transform: face)
context.setLineWidth(0.72)
drawStroke(prompt)

let data = bitmap.representation(using: .png, properties: [:])!
try data.write(to: URL(fileURLWithPath: "packages/devkit/resources/icon.png"), options: .atomic)
