import SwiftUI

@main struct OrihubApp: App {
  @StateObject private var session = Session()
  @Environment(\.scenePhase) private var phase
  var body: some Scene {
    WindowGroup {
      Group {
        if session.restoring {
          ProgressView("正在恢复登录…")
        } else if let data = session.data {
          Workspace(data: data).id(data.User.ID)
        } else {
          Login()
        }
      }
      #if DEBUG
        .preferredColorScheme(
          ProcessInfo.processInfo.arguments.contains("-OrihubDark") ? .dark : nil)
      #endif
      .environmentObject(session).task { await session.restore() }
      .onChange(of: phase) { old, new in
        if new == .background { session.pause() }
        if new == .active && session.data != nil && !session.live {
          session.connect()
          Task { await session.refresh() }
        }
      }
    }
  }
}
struct Workspace: View {
  let data: Snapshot
  @State private var tab = 0
  @State private var addresses = false
  var body: some View {
    TabView(selection: $tab) {
      if data.User.service == "courier" {
        NavigationStack { Hall(data: data) }.tabItem { Label("接单", systemImage: "shippingbox") }
          .tag(0)
        NavigationStack { Orders(data: data) }.tabItem { Label("任务", systemImage: "checklist") }
          .tag(1)
        NavigationStack { Earnings(data: data) }.tabItem { Label("收益", systemImage: "creditcard") }
          .tag(2)
      } else {
        NavigationStack {
          Home(data: data, tab: $tab).toolbar {
            ToolbarItem(placement: .topBarLeading) { Brand().frame(width: 94, height: 28) }
            ToolbarItem(placement: .topBarTrailing) {
              Button {
                addresses = true
              } label: {
                HStack(spacing: 4) {
                  Image(systemName: "mappin.and.ellipse")
                  Text(
                    (data.current?.Name ?? "选择地址")
                      + (data.address.map { " · " + $0.Building + " " + $0.Room } ?? "")
                  ).font(.subheadline.weight(.medium)).lineLimit(1).truncationMode(.middle)
                  Image(systemName: "chevron.down").font(.caption)
                }
              }.accessibilityIdentifier("addresses")
            }
          }
        }.tabItem { Label("首页", systemImage: "house") }.tag(0)
        NavigationStack { Orders(data: data) }.tabItem {
          Label("订单", systemImage: "list.bullet.rectangle")
        }.tag(1)
      }
      NavigationStack { Profile(data: data) }.tabItem {
        Label("我的", systemImage: "person.crop.circle")
      }.tag(3)
    }.sheet(isPresented: $addresses) { Addresses() }.notices()
  }
}
struct Login: View {
  @EnvironmentObject var session: Session
  @State private var username = ""
  @State private var password = ""
  @FocusState var focus: Bool
  func login() {
    focus = false
    Task {
      await session.login(username, password)
      password = ""
    }
  }
  var body: some View {
    ScrollView {
      VStack(alignment: .leading, spacing: Style.section) {
        Brand().frame(width: 144, height: 42).padding(.top, 64)
        Text("欢迎回来").font(.largeTitle.bold())
        VStack(spacing: 0) {
          TextField("账号", text: $username).textContentType(.username).textInputAutocapitalization(
            .never
          ).autocorrectionDisabled().accessibilityIdentifier("username").frame(minHeight: 50)
          Divider()
          SecureField("密码", text: $password).textContentType(.password).submitLabel(.go).onSubmit(
            login
          ).accessibilityIdentifier("password").frame(minHeight: 50)
        }.focused($focus).padding(.horizontal, Style.gap).background(
          Style.surface, in: .rect(cornerRadius: Style.radius))
        ActionButton(title: session.busy ? "正在登录…" : "登录", id: "login", action: login).disabled(
          username.isEmpty || password.isEmpty)
        if session.canRetryRestore {
          Button("重新连接上次会话") { Task { await session.restore() } }.frame(minHeight: 44)
        }
        Text("使用客户或快递员账号登录，系统将自动识别身份。").foregroundStyle(.secondary).font(.subheadline)
      }.padding(20)
    }.background(Style.base).scrollDismissesKeyboard(.interactively).notices()
  }
}
