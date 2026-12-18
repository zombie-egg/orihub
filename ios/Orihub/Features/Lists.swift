import SwiftUI

struct Hall: View {
  let data: Snapshot
  @EnvironmentObject var session: Session
  @State var claim: Delivery?
  @State var tracking: String?
  var pool: [Record] { data.Orders.filter { $0.Order.Status == "待接单" } }
  var body: some View {
    ScrollView {
      VStack(alignment: .leading, spacing: Style.gap) {
        HStack {
          Label(data.current?.Name ?? "", systemImage: "mappin.and.ellipse").foregroundStyle(
            .secondary)
          Spacer()
          Text("\(pool.count) 个可接任务").font(.headline)
        }
        ForEach(pool) { record in
          let o = record.Order
          VStack(alignment: .leading, spacing: 12) {
            HStack {
              ServiceIcon(icon: o.icon)
              Text(o.Size + "件包裹 × \(o.Count)").font(.headline)
              Spacer()
              Text(Format.money(o.Fee)).monospacedDigit().font(.title2.bold()).foregroundStyle(
                Color.accentColor)
            }
            Label(data.node(o.Point)?.Name ?? o.Point, systemImage: "circle").foregroundStyle(
              .secondary)
            Label(o.Address, systemImage: "mappin.circle.fill")
            HStack {
              Text(o.ID).font(.caption).foregroundStyle(.secondary)
              Spacer()
              Button("立即接单") { claim = o }.primary().accessibilityIdentifier("claim-" + o.ID)
            }
          }.card()
        }
        if pool.isEmpty {
          ContentUnavailableView(
            "暂无可接任务", systemImage: "shippingbox", description: Text("有新任务时会自动更新"))
        }
        SyncStatus()
      }.padding(Style.gap)
    }.background(Style.base).refreshable { await session.refresh() }.navigationTitle("任务大厅")
      .confirmationDialog(
        "确认领取任务？", isPresented: Binding(get: { claim != nil }, set: { if !$0 { claim = nil } }),
        titleVisibility: .visible, presenting: claim
      ) { o in
        Button("确认接单") { Task { if await session.action(o.ID, "claim") { tracking = o.ID } } }
      } message: { o in
        Text((data.node(o.Point)?.Name ?? o.Point) + " → " + o.Address)
      }
      .navigationDestination(item: $tracking) { Tracking(id: $0) }
  }
}
struct Orders: View {
  let data: Snapshot
  @EnvironmentObject var session: Session
  @State var query = ""
  @State var scope = 0
  var filtered: [Record] {
    data.mine.filter { r in
      let o = r.Order
      return (scope == 0 || (scope == 1 && !o.done) || (scope == 2 && o.done))
        && (query.isEmpty
          || [o.name, o.ID, o.Status, o.Address].joined().localizedCaseInsensitiveContains(query))
    }
  }
  var body: some View {
    List {
      Picker("状态", selection: $scope) {
        Text("全部").tag(0)
        Text("进行中").tag(1)
        Text("已结束").tag(2)
      }.pickerStyle(.segmented).listRowBackground(Color.clear).listRowInsets(EdgeInsets())
      ForEach(filtered) { record in
        let o = record.Order
        Section {
          NavigationLink {
            Tracking(id: o.ID)
          } label: {
            VStack(alignment: .leading, spacing: 12) {
              HStack {
                ServiceIcon(icon: o.icon, color: o.Kind == "waste" ? .teal : .accentColor)
                Text(o.name).font(.headline)
                Spacer()
                Badge(label: o.Status)
              }
              Text(o.Address)
              Text(Format.time(o.Created, date: true) + " · " + o.ID).font(.footnote)
                .foregroundStyle(.secondary)
              if !o.CancelReason.isEmpty {
                Text("取消原因 · " + o.CancelReason).font(.subheadline).foregroundStyle(.secondary)
              }
            }.padding(.vertical, 6)
          }.accessibilityIdentifier("order-" + o.ID)
        }
      }
      if filtered.isEmpty { ContentUnavailableView("暂无相关记录", systemImage: "tray") }
    }.listSectionSpacing(12).navigationTitle(session.courier ? "我的任务" : "我的订单").searchable(
      text: $query, prompt: "搜索单号、地址或状态"
    ).refreshable { await session.refresh() }
  }
}
struct Earnings: View {
  let data: Snapshot
  @EnvironmentObject var session: Session
  var rows: [Commission] { data.Finance ?? [] }
  func sum(_ status: String) -> String {
    Format.money(rows.filter { $0.Status == status }.reduce(0) { $0 + $1.Amount })
  }
  var body: some View {
    List {
      Section {
        VStack(alignment: .leading, spacing: 12) {
          Label("可结算佣金", systemImage: "wallet.bifold.fill").foregroundStyle(Color.accentColor)
          Text(sum("可结算")).font(.largeTitle.bold()).monospacedDigit()
          Divider()
          HStack {
            ForEach(["待结算", "已结算"], id: \.self) { status in
              VStack(alignment: .leading) {
                Text(status).font(.subheadline).foregroundStyle(.secondary)
                Text(sum(status)).monospacedDigit().font(.headline)
              }.frame(maxWidth: .infinity, alignment: .leading)
            }
          }
        }.padding(.vertical, 12)
      } footer: {
        Text("交接后记账，配送完成后可结算。模拟结算周期为 \(data.current?.Cycle ?? 0) 天。")
      }
      Section("佣金流水") {
        ForEach(rows) { row in
          VStack(alignment: .leading, spacing: 6) {
            HStack {
              Text(row.ID)
              Spacer()
              Text(Format.money(row.Amount)).bold()
            }
            HStack {
              Text(Format.time(row.Updated, date: true)).foregroundStyle(.secondary)
              Spacer()
              Badge(label: row.Status)
            }.font(.footnote)
          }
        }
        if rows.isEmpty { Text("暂无佣金流水").foregroundStyle(.secondary) }
      }
    }.navigationTitle("收益").refreshable { await session.refresh() }
  }
}
