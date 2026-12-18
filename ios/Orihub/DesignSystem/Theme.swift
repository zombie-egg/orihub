import SwiftUI

enum Style {
  static let surface = Color(uiColor: .secondarySystemGroupedBackground)
  static let base = Color(uiColor: .systemGroupedBackground)
  static let gap: CGFloat = 16, radius: CGFloat = 22, section: CGFloat = 24
}
extension View {
  @ViewBuilder func addressGlass() -> some View {
    if #available(iOS 26, *) {
      glassEffect(.regular.interactive(), in: .capsule)
    } else {
      background(.regularMaterial, in: .capsule)
    }
  }
  func card() -> some View {
    padding(Style.gap).frame(maxWidth: .infinity, alignment: .leading).background(
      Style.surface, in: RoundedRectangle(cornerRadius: Style.radius))
  }
  @ViewBuilder func primary() -> some View {
    if #available(iOS 26, *) {
      self.buttonStyle(.glassProminent).controlSize(.large)
    } else {
      self.buttonStyle(.borderedProminent).controlSize(.large).buttonBorderShape(.capsule)
    }
  }
  func notices() -> some View { modifier(Notice()) }
}
private struct Notice: ViewModifier {
  @EnvironmentObject var session: Session
  func body(content: Content) -> some View {
    content.alert(
      "Orihub",
      isPresented: Binding(
        get: { session.message != nil }, set: { if !$0 { session.message = nil } })
    ) {
      Button("知道了") { session.message = nil }
    } message: {
      Text(session.message ?? "")
    }
  }
}
struct Brand: View {
  @Environment(\.colorScheme) var theme
  var body: some View {
    Image(theme == .dark ? "BrandDark" : "Brand").resizable().scaledToFit().accessibilityLabel(
      "Orihub")
  }
}
struct ServiceIcon: View {
  let icon: String
  var color: Color = .accentColor
  @ScaledMetric var size: CGFloat = 44
  var body: some View {
    Image(systemName: icon).font(.title3).foregroundStyle(color).frame(width: size, height: size)
      .background(color.opacity(0.12), in: .rect(cornerRadius: size * 0.33))
  }
}
struct Badge: View {
  let label: String
  var body: some View {
    let color: Color =
      ["已完成", "可结算", "开放预约"].contains(label)
      ? .green : ["已取消", "已退回", "已延误"].contains(label) ? .secondary : .accentColor
    Text(label).font(.subheadline.weight(.medium)).foregroundStyle(color).padding(.horizontal, 10)
      .padding(.vertical, 5).background(color.opacity(0.1), in: .capsule)
  }
}
struct SyncStatus: View {
  @EnvironmentObject var session: Session
  var body: some View {
    HStack(spacing: 6) {
      Circle().fill(session.live ? .green : .orange).frame(width: 7, height: 7)
      Text(session.live ? "实时更新" : "正在重连").accessibilityIdentifier("connection")
      if let time = session.updated {
        Text(time, format: .dateTime.hour().minute().second()).monospacedDigit()
          .accessibilityIdentifier("lastUpdate")
      }
      Text("· 模拟环境")
    }.font(.footnote).foregroundStyle(.secondary)
  }
}
struct ActionButton: View {
  var title: String
  var id: String
  let action: () -> Void
  @EnvironmentObject var session: Session
  var body: some View {
    Button(action: action) { Text(title).font(.headline).frame(maxWidth: .infinity, minHeight: 24) }
      .primary().disabled(session.busy).accessibilityIdentifier(id)
  }
}
