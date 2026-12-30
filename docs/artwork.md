# 专题图与图标

探索页的两张专题图来自内置图片生成器，参考图为项目根目录的 `DevKit-探索.png`。标题、说明和按钮由 SwiftUI 实时绘制。以下为两张插画的生成提示词。

## packages/devkit/resources/art/jetbrains.png

Extract and re-render JUST the left JetBrains story artwork in the supplied screenshot as a clean flat edge-to-edge 1.86:1 landscape background texture for implementation. MATCH the original composition precisely. Deep inky midnight indigo open space across the left 52% (this space MUST be completely empty for overlay UI). A swooping loop of glossy sculptural iridescent folded ribbons, glowing orange hot pink fuchsia ultramarine and violet, pouring in from the upper right corner and flowing down to the lower edge like the reference. On the right at x=77%, y=51%, in the ribbons is the tilted black JetBrains square brand plaque (width 25% of picture), white uppercase letters JET then BRAINS on two left-aligned lines, short white horizontal dash at bottom left. Preserve this brand mark and only this. REMOVE the white heading, captions and subtitle on left. No other text. Preserve crisp, clean, gorgeous high detail and vivid highlights. No app interface, no screenshot, no white margins, no rounded corners. Deliver only the rectangular art by itself, FULL BLEED. Wide landscape.

## packages/devkit/resources/art/figma.png

Extract and re-render JUST the right Figma feature story artwork from the screenshot as a clean 1.86:1 landscape background texture for implementation. Exact composition, edge to edge pale apricot creamy peach color, left 45% of frame stays empty peach for future overlay UI. The tactile, softly lit matte 3D Figma brand mark sits on the right at x=68%, y=50% and occupies 80% of the image height. Rounded red and coral pill across the top, second row purple semicylinder on left and circular bright cyan on right and green lobe below at bottom left; precisely like the reference. Long soft shadows, one tiny dark designer cursor arrow with white edge near the right, very thin indigo Bezier curve and handles whimsically curving behind design from x=38% lower side to the right edge, just like the reference artwork. Absolutely NO lettering at all, REMOVE the title, all subtitles, all text. No words; no letters. No app interface, no screenshot, no white margins, no rounded corners. Deliver only the rectangular art by itself, FULL BLEED. Wide landscape.

## 图标来源

PortKit 的[矢量图标](../packages/portkit/resources/icon.svg)与应用使用的 PNG 图标共用 24 × 24 坐标网格。PNG 由 `scripts/draw-portkit-icon.swift` 生成。DevKit 应用图标由 `scripts/draw-icon.swift` 生成。CLion、dotCover、dotMemory、dotTrace、ReSharper、ReSharper C++ 和 RubyMine 的图标来自 [JetBrains 官方品牌资源](https://www.jetbrains.com/company/brand/)。其余产品图标来自本机对应应用的资源或 `Artwork.swift` 中绘制的标识。项目没有打包第三方软件的安装文件。
