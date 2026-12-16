import SwiftUI

/// Groups neighboring Liquid Glass controls on iOS 26+ so their glass surfaces
/// can blend and morph cleanly; falls back to a transparent passthrough on iOS 17–25.
struct LiquidGlassContainer<Content: View>: View {
    var spacing: CGFloat = 8
    @ViewBuilder let content: () -> Content

    var body: some View {
        if #available(iOS 26.0, *) {
            GlassEffectContainer(spacing: spacing) {
                content()
            }
        } else {
            content()
        }
    }
}

/// Applies native iOS 26 Liquid Glass (`.glassEffect`) with an `.ultraThinMaterial`
/// + subtle hairline border fallback on iOS 17–25.
struct LiquidGlassModifier<S: Shape>: ViewModifier {
    let shape: S
    var tint: Color? = nil
    var interactive: Bool = true
    var fallbackBorder: Color = Color.primary.opacity(0.14)

    func body(content: Content) -> some View {
        if #available(iOS 26.0, *) {
            content
                .glassEffect(resolvedGlass, in: shape)
        } else {
            content
                .background(.ultraThinMaterial, in: shape)
                .background {
                    if let tint {
                        shape.fill(tint.opacity(0.85))
                    }
                }
                .overlay(
                    shape.stroke(tint?.opacity(0.45) ?? fallbackBorder, lineWidth: 0.75)
                )
                .shadow(color: .black.opacity(0.08), radius: 4, y: 1)
        }
    }

    @available(iOS 26.0, *)
    private var resolvedGlass: Glass {
        var glass = Glass.regular
        if let tint {
            glass = glass.tint(tint)
        }
        if interactive {
            glass = glass.interactive()
        }
        return glass
    }
}

extension View {
    func liquidGlass<S: Shape>(
        in shape: S = Capsule(),
        tint: Color? = nil,
        interactive: Bool = true,
        fallbackBorder: Color = Color.primary.opacity(0.14)
    ) -> some View {
        modifier(
            LiquidGlassModifier(
                shape: shape,
                tint: tint,
                interactive: interactive,
                fallbackBorder: fallbackBorder
            )
        )
    }
}
