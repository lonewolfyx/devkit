import SwiftUI

public struct SegmentedTabs: View {
    let label: String
    @Binding var selection: String
    let options: [(title: String, value: String)]

    @Environment(\.colorScheme) private var scheme

    public init(label: String, selection: Binding<String>, options: [(title: String, value: String)]) {
        self.label = label
        self._selection = selection
        self.options = options
    }

    public var body: some View {
        HStack(spacing: 0) {
            ForEach(options, id: \.value) { option in
                let selected = selection == option.value
                Button {
                    selection = option.value
                } label: {
                    Text(option.title)
                        .font(.system(size: 13, weight: selected ? .medium : .regular))
                        .foregroundStyle(selected ? Color.primary : Color.secondary)
                        .frame(maxWidth: .infinity, minHeight: 25)
                        .background {
                            if selected {
                                RoundedRectangle(cornerRadius: 5)
                                    .fill(scheme == .dark ? Color.white.opacity(0.09) : Color.white)
                                    .shadow(color: .black.opacity(0.08), radius: 1, y: 1)
                            }
                        }
                        .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .accessibilityAddTraits(selected ? .isSelected : [])
            }
        }
        .padding(3)
        .background(Color.primary.opacity(0.055), in: RoundedRectangle(cornerRadius: 8))
        .overlay(RoundedRectangle(cornerRadius: 8).strokeBorder(Color.primary.opacity(0.06)))
        .accessibilityElement(children: .contain)
        .accessibilityLabel(label)
    }
}
