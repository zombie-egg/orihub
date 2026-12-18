import SwiftUI

struct Checkout: View {
  let parcel: Bool
  @EnvironmentObject var session: Session
  @State private var point = ""
  @State private var code = ""
  @State private var size: String
  @State private var note = ""
  @State private var run: String
  @State private var count = 1
  @State private var consent = false
  @State private var addresses = false
  @State private var confirm = false
  @State private var scheduled: Bool
  @State private var created: String?
  @State private var key = UUID().uuidString
  @Environment(\.dismiss) var dismiss
  init(parcel: Bool, run: String = "") {
    self.parcel = parcel
    _size = State(initialValue: parcel ? "小" : "其他垃圾")
    _run = State(initialValue: run)
    _scheduled = State(initialValue: !run.isEmpty)
  }
  var body: some View {
    Group {
      if let created {
        Tracking(id: created)
      } else if let data = session.data, let region = data.current {
        let points = data.Nodes.filter {
          $0.RegionID == region.ID && $0.Kind == "parcel" && !$0.Blocked
        }
        let runs = data.runs.filter { $0.open(at: region.Now) }
        Form {
          Section(parcel ? "送达地址" : "收运地址") {
            Button {
              addresses = true
            } label: {
              HStack {
                ServiceIcon(icon: "mappin.and.ellipse")
                VStack(alignment: .leading) {
                  Text(region.Name).font(.subheadline).foregroundStyle(.secondary)
                  Text(data.address?.label ?? "选择常用地址").foregroundStyle(.primary)
                }
                Spacer()
                Image(systemName: "chevron.right")
              }
            }
            if let a = data.address, !a.Available || a.Destination.isEmpty {
              Text(!a.Available ? "机器人暂未部署该区域，敬请期待" : "该楼栋暂未开通配送，请更换楼栋").foregroundStyle(.orange)
            }
          }
          Section {
            if parcel {
              Picker("服务点", selection: $point) { ForEach(points) { Text($0.Name).tag($0.ID) } }
              TextField("取件信息（测试码）", text: $code).autocorrectionDisabled()
                .textInputAutocapitalization(.never).accessibilityIdentifier("pickupCode")
            } else {
              Picker("方式", selection: $scheduled) {
                Text("立即呼叫").tag(false)
                Text("预约班次").tag(true)
              }.pickerStyle(.segmented)
              if scheduled {
                Picker("班次", selection: $run) {
                  Text("请选择").tag("")
                  ForEach(runs) {
                    Text(Format.time($0.Start, date: true) + " · 余 \($0.Capacity-$0.Used) 份").tag(
                      $0.ID)
                  }
                }
                if runs.isEmpty {
                  Text("暂无可预约班次，可改为立即呼叫").font(.footnote).foregroundStyle(.secondary)
                }
              }
            }
            Picker(parcel ? "包裹大小" : "垃圾类型", selection: $size) {
              ForEach(parcel ? ["小", "中", "大"] : ["其他垃圾", "可回收物", "厨余垃圾"], id: \.self) {
                Text($0).tag($0)
              }
            }
            Stepper("数量  \(count)", value: $count, in: 1...8)
            TextField("备注（选填，请勿填写隐私信息）", text: $note)
          }
          Section {
            if parcel {
              Toggle("授权接单快递员使用取件信息", isOn: $consent).accessibilityIdentifier("consent")
            } else {
              Text("请提前打包。运力不足时将排队，可取消后预约下一班。").font(.subheadline).foregroundStyle(.secondary)
            }
            LabeledContent(
              "模拟服务费", value: Format.money(parcel ? region.ParcelPrice : region.WastePrice))
          }
          Section {
            ActionButton(title: "确认下单", id: "submit") {
              guard let a = data.address, a.Available, !a.Destination.isEmpty else {
                addresses = true
                return
              }
              guard note.count <= 100 else {
                session.message = "备注限 100 字"
                return
              }
              if parcel
                && (point.isEmpty || code.trimmingCharacters(in: .whitespaces).isEmpty
                  || code.count > 40 || !consent)
              {
                session.message = "请选择服务点，填写 40 字以内的取件信息并授权"
                return
              }
              if scheduled && !runs.contains(where: { $0.ID == run }) {
                session.message = "请选择可用班次"
                return
              }
              confirm = true
            }.listRowBackground(Color.clear).listRowInsets(EdgeInsets())
          }
        }.scrollDismissesKeyboard(.interactively)
          .onChange(of: region.ID, initial: true) { old, new in
            point = points.first?.ID ?? ""
            if old != new {
              run = ""
              scheduled = false
            }
          }
          .navigationTitle(parcel ? "快递代取" : "垃圾收运").navigationBarTitleDisplayMode(.inline)
          .sheet(isPresented: $addresses) { Addresses() }
          .alert("确认提交服务订单？", isPresented: $confirm) {
            Button("返回修改", role: .cancel) {}
            Button("提交订单") { if let a = data.address { Task { await order(a) } } }
          } message: {
            Text(region.Name + " · " + (data.address?.label ?? "") + " · \(count) 件")
          }
      }
    }.toolbar(.hidden, for: .tabBar)
  }
  func order(_ a: Address) async {
    let payload: [String: Any] = [
      "AddressID": a.ID, "RegionID": a.RegionID, "Destination": a.Destination,
      "Kind": parcel ? "parcel" : "waste", "Point": parcel ? point : "", "Size": size,
      "Code": code.trimmingCharacters(in: .whitespaces), "Count": count, "Note": note,
      "Run": scheduled ? run : "",
    ]
    let result = await session.perform("customer/orders", payload, as: Outcome.self, key: key)
    if let id = result?.ID { created = id }
  }
}
