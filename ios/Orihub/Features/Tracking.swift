import SwiftUI

struct Topology: View {
  let nodes: [Node]
  let current: String?
  let target: String?
  let compact: Bool
  var zoom: CGFloat = 1
  var offset: CGSize = .zero
  @Environment(\.colorScheme) private var scheme
  var body: some View {
    GeometryReader { geo in
      let w = geo.size.width
      let h = geo.size.height
      let point: (Node) -> CGPoint = { n in
        CGPoint(
          x: w * 0.5 + (n.X - 50) * (w - 60) * zoom / 100 + offset.width,
          y: h * 0.5 + (n.Y - 50) * (h - 44) * zoom / 100 + offset.height)
      }
      ZStack {
        (scheme == .dark
          ? Color(red: 0.1, green: 0.15, blue: 0.21) : Color(red: 0.89, green: 0.93, blue: 0.97))
        Canvas { ctx, size in
          let ink = Color.primary.opacity(0.08)
          for x in stride(from: 0.0, to: w, by: 18) {
            for y in stride(from: 0.0, to: h, by: 18) {
              ctx.fill(Path(ellipseIn: CGRect(x: x, y: y, width: 2, height: 2)), with: .color(ink))
            }
          }
          var edges = Path()
          for n in nodes {
            if let p = nodes.first(where: { $0.ID == n.Parent }) {
              edges.move(to: point(p))
              edges.addLine(to: point(n))
            }
          }
          ctx.stroke(edges, with: .color(ink), style: StrokeStyle(lineWidth: 14, lineCap: .round))
          ctx.stroke(
            edges, with: .color(Style.surface), style: StrokeStyle(lineWidth: 11, lineCap: .round))
          ctx.stroke(
            edges, with: .color(.secondary.opacity(0.5)),
            style: StrokeStyle(lineWidth: 1.5, dash: [3, 4]))
        }
        ForEach(nodes) { node in
          let here = current == node.ID
          let destination = target == node.ID
          let color: Color =
            node.Blocked ? .red : here ? .accentColor : destination ? .teal : .secondary
          ZStack {
            if here || destination {
              Circle().fill(color.opacity(0.18)).frame(width: 52, height: 52)
              Image(systemName: here ? "shippingbox.fill" : "mappin").foregroundStyle(.white).frame(
                width: 32, height: 32
              ).background(color, in: .circle).overlay(Circle().stroke(.white, lineWidth: 2))
            } else {
              Circle().fill(color).frame(width: 10, height: 10).overlay(
                Circle().stroke(Style.surface, lineWidth: 2))
            }
          }.overlay(alignment: .bottom) {
            if !compact
              && (here || destination || zoom > 1.2 || node.Kind == "safe" || node.Kind == "hub")
            {
              Text(node.Name).font(.caption.weight(.medium)).fixedSize().padding(.horizontal, 5)
                .padding(.vertical, 3).background(Style.surface, in: .capsule).offset(y: 19)
            }
          }.position(point(node)).zIndex(here ? 2 : destination ? 1 : 0)
        }
        if nodes.isEmpty { Text("暂无室内地图").foregroundStyle(.secondary) }
      }
    }.clipped()
  }
}
struct MapControls: View {
  @Environment(\.accessibilityReduceMotion) private var reduceMotion
  @Binding var zoom: CGFloat
  @Binding var offset: CGSize
  @Environment(\.accessibilityReduceTransparency) var opaque
  var buttons: some View {
    VStack(spacing: 4) {
      Button {
        zoom = min(3, zoom + 0.5)
      } label: {
        Image(systemName: "plus").frame(width: 44, height: 44)
      }.accessibilityLabel("放大")
      Button {
        zoom = max(1, zoom - 0.5)
        if zoom == 1 { offset = .zero }
      } label: {
        Image(systemName: "minus").frame(width: 44, height: 44)
      }.accessibilityLabel("缩小")
      Button {
        zoom = 1
        offset = .zero
      } label: {
        Image(systemName: "scope").frame(width: 44, height: 44)
      }.accessibilityLabel("复位")
    }.padding(4).transaction { if reduceMotion { $0.disablesAnimations = true } }
  }
  var body: some View {
    if opaque {
      buttons.background(Style.surface, in: .capsule)
    } else if #available(iOS 26, *) {
      GlassEffectContainer(spacing: 12) {
        buttons.glassEffect(.regular.interactive(), in: .capsule)
      }
    } else {
      buttons.background(.regularMaterial, in: .capsule)
    }
  }
}
struct Tracking: View {
  let id: String
  @EnvironmentObject var session: Session
  @State var zoom: CGFloat = 1
  @State var offset: CGSize = .zero
  @GestureState var drag: CGSize = .zero
  @State var sheet = true
  @State var detent: PresentationDetent = .height(258)
  @Environment(\.verticalSizeClass) var vertical
  @Environment(\.accessibilityReduceTransparency) var opaque
  var body: some View {
    Group {
      if let data = session.data, let record = data.mine.first(where: { $0.id == id }) {
        let o = record.Order
        VStack(spacing: 0) {
          Topology(
            nodes: data.Nodes.filter { $0.RegionID == o.RegionID }, current: record.Node?.ID,
            target: o.Destination, compact: false, zoom: zoom,
            offset: CGSize(width: offset.width + drag.width, height: offset.height + drag.height)
          )
          .contentShape(.rect).gesture(
            DragGesture().updating($drag) { value, state, _ in state = value.translation }.onEnded {
              value in
              offset.width += value.translation.width
              offset.height += value.translation.height
            }
          )
          .overlay(alignment: .trailing) {
            MapControls(zoom: $zoom, offset: $offset).padding(.trailing, 12)
          }
          .accessibilityElement(children: .contain).accessibilityLabel("室内拓扑 · " + record.position)
          if sheet && vertical != .compact {
            Color.clear.frame(height: 210)
          } else {
            ActionButton(title: o.Status + " · 查看订单详情", id: "expand") { sheet = true }.padding()
          }
        }.background(Style.base).navigationTitle((data.region(o.RegionID)?.Name ?? "") + " · 室内地图")
          .navigationBarTitleDisplayMode(.inline)
          .sheet(isPresented: $sheet) {
            OrderPanel(id: id)
              .presentationDetents([.height(258), .medium, .large], selection: $detent)
              .presentationDragIndicator(.visible)
              .presentationBackgroundInteraction(.enabled(upThrough: .height(258)))
              .presentationBackground(
                opaque ? AnyShapeStyle(Style.base) : AnyShapeStyle(.regularMaterial)
              )
              .notices()
          }
      } else {
        ContentUnavailableView("找不到可查看的订单", systemImage: "tray")
      }
    }.toolbar(.hidden, for: .tabBar)
  }
}

struct OrderPanel: View {
  let id: String
  @EnvironmentObject var session: Session
  @Environment(\.dismiss) var dismiss
  @State var detail: Record?
  @State var failure = false
  @State var feedback = false
  @State var cancel = false
  @State var confirm: String?
  var record: Record? { session.data?.mine.first { $0.id == id } }
  var body: some View {
    ScrollView {
      if let r = record {
        let o = r.Order
        VStack(alignment: .leading, spacing: 16) {
          HStack {
            Text(o.Status).font(.title.bold()).accessibilityIdentifier("status")
            Spacer()
            VStack(alignment: .trailing, spacing: 3) {
              Text(o.name).font(.subheadline)
              Text(o.ID).font(.caption2).foregroundStyle(.secondary).accessibilityIdentifier(
                "orderNumber")
            }
            Button {
              dismiss()
            } label: {
              Image(systemName: "xmark.circle.fill").font(.title2).foregroundStyle(.secondary)
                .frame(width: 44, height: 44)
            }.accessibilityLabel("收起详情")
          }
          if !o.done {
            Label(
              (r.Robot ?? (o.Cabinet.isEmpty ? "进度" : o.Cabinet)) + " · " + r.position,
              systemImage: "location.fill")
            if o.ETA > 0 {
              Text("预计 " + Format.time(o.ETA) + " 到达").font(.headline).monospacedDigit()
            } else if o.Status == "待调度" {
              Text("正在排队等待可用运力").font(.subheadline)
            }
          }
          actions(r)
          SyncStatus()
          VStack(alignment: .leading, spacing: 10) {
            Text(o.Address).font(.headline)
            Text(o.Size + " × \(o.Count)")
            if !o.Point.isEmpty {
              LabeledContent("取件点", value: session.data?.node(o.Point)?.Name ?? o.Point)
            }
            if session.courier && o.Status == "已接单", let code = r.PickupCode {
              LabeledContent("取件信息", value: code)
            }
            if !o.Cabinet.isEmpty {
              LabeledContent("柜体", value: o.Cabinet + " · " + o.Slot + " 号格口")
            }
            if let phase = r.Phase { Text(phase) }
            if !o.EarlyState.isEmpty { Text(o.EarlyState).foregroundStyle(Color.accentColor) }
            if !o.Reason.isEmpty { Text(o.Reason).foregroundStyle(.orange) }
            if !o.Note.isEmpty { Text("备注 · " + o.Note) }
            if !o.CancelReason.isEmpty {
              Text(
                o.CancelBy + "取消 · " + Format.time(o.CancelAt, date: true) + "\n取消原因 · "
                  + o.CancelReason)
            }
            if session.courier {
              LabeledContent("锁定佣金", value: Format.money(o.Fee))
            } else if !o.done && r.CanCancel != true {
              Text("当前进度无法取消订单").foregroundStyle(.secondary)
            }
          }.font(.subheadline).card()
          HStack {
            if !session.courier {
              if r.CanCancel == true {
                Button("取消订单", role: .destructive) { cancel = true }.accessibilityIdentifier(
                  "cancelOrder")
              }
              Spacer()
              Button("问题反馈") { feedback = true }
            } else if o.Status == "已接单" {
              Button("放弃任务", role: .destructive) { confirm = "giveup" }
              Spacer()
              Button("无法取件") { feedback = true }
            }
          }.frame(minHeight: 44)
          Text("订单进度").font(.title2.bold())
          if failure { Button("进度加载失败，点击重试") { Task { await load() } } }
          ForEach(detail?.Events ?? []) { event in
            HStack(alignment: .top) {
              Image(systemName: "circle.inset.filled").foregroundStyle(Color.accentColor).font(
                .footnote)
              VStack(alignment: .leading, spacing: 5) {
                Text(event.Message)
                Text(event.Kind + " · " + Format.time(event.At, date: true)).font(.footnote)
                  .foregroundStyle(.secondary)
              }
            }
          }
        }.padding(20)
          .confirmationDialog(
            "确认操作",
            isPresented: Binding(get: { confirm != nil }, set: { if !$0 { confirm = nil } }),
            titleVisibility: .visible, presenting: confirm
          ) { name in
            Button("确认继续") {
              Task {
                if await session.action(
                  id, name, body: ["Count": o.Count, "Weight": o.Count * 480])
                {
                  await load()
                }
              }
            }
          } message: { name in
            Text(prompt(name, o))
          }
          .sheet(isPresented: $cancel) { ReasonForm(order: o, cancel: true) }
          .sheet(isPresented: $feedback) { ReasonForm(order: o, cancel: false) }
      }
    }.task(id: record?.Order.Status) { await load() }.refreshable {
      await session.refresh()
      await load()
    }
  }
  func load() async {
    do {
      let value: Record = try await session.load(session.root + id + "/tracking")
      if !Task.isCancelled {
        detail = value
        failure = false
      }
    } catch { if !Task.isCancelled { failure = true } }
  }
  func prompt(_ name: String, _ o: Delivery) -> String {
    switch name {
    case "collect": return "请确认本人已到达指定柜体旁，完成后将关闭柜门。"
    case "pickup-confirm": return "已由工作人员核验，确认取件？"
    case "load-open": return "确认已到达柜体 " + o.Cabinet + " 的 " + o.Slot + " 号格口？"
    case "load-confirm": return "确认已装入 \(o.Count) 件并关门？"
    case "giveup": return "确认放弃该任务？"
    case "withdraw": return "确认撤回提前取件？"
    default: return "系统将寻找安全停靠点。请以后台确认的地点为准。"
    }
  }
  @ViewBuilder func actions(_ r: Record) -> some View {
    let o = r.Order
    if session.courier {
      if o.Status == "已接单" { action("核验并确认取件", "pickup-confirm") }
      if o.Status == "待装柜" && !o.Cabinet.isEmpty {
        if r.DoorOpen == true {
          action("确认装载并关门", "load-confirm")
        } else {
          action("申请开启指定格口", "load-open")
        }
      }
    } else if o.collectible {
      action(
        o.Kind == "waste" ? "确认投放并关盖" : o.Kind == "food" ? "授权开门并确认取餐" : "授权开门并确认取件", "collect")
    } else if o.Kind != "waste" && ["配送中", "待补送"].contains(o.Status) {
      if o.EarlyState.isEmpty && r.Phase != "楼内配送" {
        action(o.Kind == "food" ? "申请提前取餐" : "申请提前取件", "pickup-requests")
      } else if !o.Early.isEmpty {
        action("撤回提前取件", "withdraw")
      }
    } else if o.Kind == "waste", r.CanCancel == true,
      let now = session.data?.region(o.RegionID)?.Now
    {
      Text((o.ETA > 0 ? o.ETA : o.Deadline) < now ? "已超过预计到达时间，可取消订单。" : "确认投放前可取消订单。").font(
        .subheadline)
    }
  }
  func action(_ title: String, _ name: String) -> some View {
    ActionButton(title: title, id: name) { confirm = name }
  }
}

struct ReasonForm: View {
  let order: Delivery
  let cancel: Bool
  @EnvironmentObject var session: Session
  @Environment(\.dismiss) var dismiss
  @State var reason = ""
  @State var text = ""
  var reasons: [String] {
    (order.Kind == "waste" ? ["机器人超时未到", "已自行处理"] : ["等待时间太长", "已自行取件"]) + [
      "时间有变", "地址填错了", "重复下单", "其他",
    ]
  }
  var body: some View {
    let value = (!cancel || reason == "其他" ? text : reason).trimmingCharacters(
      in: .whitespacesAndNewlines)
    NavigationStack {
      Form {
        if cancel {
          Picker("取消原因", selection: $reason) { ForEach(reasons, id: \.self) { Text($0).tag($0) } }
            .pickerStyle(.inline)
        }
        if !cancel || reason == "其他" {
          TextField(cancel ? "请填写具体原因" : "请描述问题，勿填取件码", text: $text, axis: .vertical).lineLimit(
            3...6)
        }
        Button(cancel ? "确认取消" : "提交反馈", role: cancel ? .destructive : nil) {
          Task {
            let name = cancel ? "cancel" : session.courier ? "fail" : "feedback"
            if await session.action(order.ID, name, body: [cancel ? "CancelReason" : "Note": value])
            {
              dismiss()
            }
          }
        }.disabled(value.isEmpty || value.count > (cancel ? 120 : 80) || session.busy)
      }.navigationTitle(cancel ? "确认取消订单？" : "问题反馈").navigationBarTitleDisplayMode(.inline).toolbar
      { Button("返回") { dismiss() } }
    }.notices()
  }
}
