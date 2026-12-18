import MapKit
import SwiftUI

struct Addresses: View {
  @EnvironmentObject var session: Session
  @Environment(\.dismiss) var dismiss
  @State var edit: Address?
  @State var editing = false
  @State var remove: Address?
  var body: some View {
    NavigationStack {
      List {
        if let data = session.data {
          ForEach(data.Addresses ?? []) { a in
            HStack {
              Button {
                Task {
                  if await session.perform("auth/address-select", ["ID": a.ID], as: Bool.self)
                    == true
                  {
                    dismiss()
                  }
                }
              } label: {
                HStack {
                  Image(systemName: a.Selected ? "checkmark.circle.fill" : "circle")
                    .foregroundStyle(Color.accentColor)
                  VStack(alignment: .leading, spacing: 6) {
                    Text(data.region(a.RegionID)?.Name ?? "区域已关闭").font(.headline)
                    Text(a.label)
                    if !a.Place.isEmpty {
                      Text(a.Place).font(.footnote).foregroundStyle(.secondary)
                    }
                    if !a.Available {
                      Text("机器人暂未部署该区域，敬请期待").font(.footnote).foregroundStyle(.orange)
                    }
                  }
                }.frame(maxWidth: .infinity, minHeight: 52, alignment: .leading).contentShape(.rect)
              }.buttonStyle(.plain).accessibilityIdentifier("address-" + a.ID)
              Button {
                edit = a
                editing = true
              } label: {
                Image(systemName: "pencil").frame(width: 44, height: 44)
              }.buttonStyle(.borderless).accessibilityLabel("编辑地址")
            }.swipeActions { Button("删除", role: .destructive) { remove = a } }
          }
          Button {
            edit = nil
            editing = true
          } label: {
            Label("添加常用地址", systemImage: "plus.circle.fill").frame(minHeight: 44)
          }
        }
      }.navigationTitle("常用地址").toolbar { Button("完成") { dismiss() } }
        .navigationDestination(isPresented: $editing) {
          if let data = session.data { EditAddress(data: data, address: edit, done: { dismiss() }) }
        }
        .alert(
          "删除这个地址？", isPresented: Binding(get: { remove != nil }, set: { if !$0 { remove = nil } }),
          presenting: remove
        ) { address in
          Button("删除", role: .destructive) {
            Task { await session.perform("auth/address-delete", ["ID": address.ID], as: Bool.self) }
          }
          Button("保留", role: .cancel) {}
        } message: { _ in
          Text("已提交的订单不受影响。")
        }
    }.notices()
  }
}

struct ServiceMap: View {
  let regions: [Region]
  let pin: [[Double]]
  var pick: (([Double]) -> Void)?
  func coordinates(_ path: [[Double]]) -> [CLLocationCoordinate2D] {
    path.compactMap {
      $0.count == 2 ? CLLocationCoordinate2D(latitude: $0[1], longitude: $0[0]) : nil
    }
  }
  var body: some View {
    MapReader { proxy in
      Map {
        ForEach(regions) { r in
          let points = coordinates(r.MapPath ?? [])
          if points.count > 2 {
            MapPolygon(coordinates: points).foregroundStyle(Color.accentColor.opacity(0.14)).stroke(
              Color.accentColor, lineWidth: 2)
          }
          if let first = points.first {
            Annotation(r.Name, coordinate: first) {
              Button {
                pick?([first.longitude, first.latitude])
              } label: {
                Image(systemName: "mappin.circle.fill").font(.title).symbolRenderingMode(.palette)
                  .foregroundStyle(Color.accentColor, .white).frame(width: 44, height: 44)
              }.accessibilityLabel(r.Name).accessibilityIdentifier("site-" + r.ID)
            }
          }
        }
        if let point = coordinates(pin).first { Marker("所选地址", coordinate: point) }
      }.accessibilityIdentifier("serviceMap").mapControls {
        MapCompass()
        MapScaleView()
      }
      .onTapGesture { p in
        if let c = proxy.convert(p, from: .local) { pick?([c.longitude, c.latitude]) }
      }
    }
  }
}

struct EditAddress: View {
  let data: Snapshot
  let address: Address?
  let done: () -> Void
  @EnvironmentObject var session: Session
  @State private var region: String
  @State private var building: String
  @State private var floor: String
  @State private var room: String
  @State private var place: String
  @State private var pin: [[Double]]
  @State private var checking = false
  @State private var outside = false
  init(data: Snapshot, address: Address?, done: @escaping () -> Void) {
    self.data = data
    self.address = address
    self.done = done
    _region = State(
      initialValue: address?.RegionID ?? data.current?.ID ?? data.Regions.first?.ID ?? "")
    _building = State(initialValue: address?.Building ?? "")
    _floor = State(initialValue: address?.Floor ?? "")
    _room = State(initialValue: address?.Room ?? "")
    _place = State(initialValue: address?.Place ?? "")
    _pin = State(initialValue: address?.Pin ?? [])
  }
  func select(_ id: String, _ path: [[Double]]) {
    if region != id {
      building = ""
      floor = ""
      room = ""
      place = ""
    }
    region = id
    pin = path
    outside = false
  }
  func locate(_ point: [Double]) {
    guard !checking else { return }
    checking = true
    Task {
      defer { checking = false }
      do {
        let id = try await session.send("auth/locate", ["Address": ["Pin": [point]]])
        if id.isEmpty {
          pin = [point]
          outside = true
        } else {
          select(id, [point])
        }
      } catch { session.fail(error) }
    }
  }
  var body: some View {
    let unavailable = outside || data.ServiceRegions?.contains(region) != true
    Form {
      Section("服务区域") {
        Picker("区域", selection: Binding(get: { region }, set: { select($0, []) })) {
          ForEach(data.Regions) { Text($0.Name).tag($0.ID) }
        }
        if data.Regions.contains(where: { !($0.MapPath ?? []).isEmpty }) {
          ServiceMap(regions: data.Regions, pin: pin, pick: locate).frame(height: 220)
            .listRowInsets(EdgeInsets()).disabled(checking).buttonStyle(.plain)
          if checking { ProgressView("正在核对服务范围") }
          if !pin.isEmpty { Button("清除地图选点") { select(region, []) } }
          Text("点选区域标记或地图位置。仅配置站点的区域请直接点选标记。").font(.footnote).foregroundStyle(.secondary)
        }
        if unavailable { Text("机器人暂未部署该区域，敬请期待").foregroundStyle(.orange) }
      }
      Section("楼栋与房间") {
        TextField("位置说明（选填）", text: $place)
        HStack {
          TextField("楼栋", text: $building)
          Menu("已开通楼栋") {
            ForEach(data.ServiceBuildings?[region] ?? [], id: \.self) { b in
              Button(b) { building = b }
            }
          }
        }
        TextField("楼层（选填）", text: $floor)
        TextField("房间号", text: $room)
      }
      Button("保存并使用") {
        let fields: [String: Any] = [
          "ID": address?.ID ?? "", "RegionID": region, "Building": building, "Room": room,
          "Floor": floor, "Place": place, "Pin": pin,
        ]
        Task {
          if await session.perform("auth/address", ["Address": fields], as: String.self) != nil {
            done()
          }
        }
      }.disabled(unavailable || checking || building.isEmpty || room.isEmpty || session.busy)
    }.navigationTitle(address == nil ? "新增地址" : "编辑地址").navigationBarTitleDisplayMode(.inline)
  }
}
