import SwiftUI

struct Home: View {
  @Environment(\.dynamicTypeSize) private var typeSize
  let data: Snapshot
  @Binding var tab: Int
  @EnvironmentObject var session: Session
  var active: [Record] {
    data.mine.filter { !$0.Order.done && $0.Order.RegionID == data.current?.ID }.sorted {
      $0.Order.collectible && !$1.Order.collectible
    }
  }
  var body: some View {
    ScrollView {
      VStack(alignment: .leading, spacing: Style.section) {
        Text("首页").font(.largeTitle.bold()).accessibilityAddTraits(.isHeader)
        if let region = data.current {
          if data.address?.Available == false {
            Label("机器人暂未部署该区域，敬请期待", systemImage: "info.circle").foregroundStyle(.orange)
          }
          if let record = active.first {
            NavigationLink {
              Tracking(id: record.id)
            } label: {
              hero(record, region)
            }.buttonStyle(.plain)
          } else {
            Button {
              tab = 1
            } label: {
              hero(nil, region)
            }.buttonStyle(.plain)
          }
          if typeSize.isAccessibilitySize {
            VStack(spacing: 12) { services(region) }
          } else {
            HStack(spacing: 12) { services(region) }
          }
          HStack {
            Text("固定收运时刻表").font(.title2.bold())
            Spacer()
            Text(region.Name).font(.footnote).foregroundStyle(.secondary)
          }
          VStack(spacing: 12) {
            ForEach(data.runs) { run in
              if run.open(at: region.Now) && region.Waste {
                NavigationLink {
                  Checkout(parcel: false, run: run.ID)
                } label: {
                  schedule(run)
                }.buttonStyle(.plain)
              } else {
                schedule(run)
              }
            }
            if data.runs.isEmpty { Text("暂无开放班次").foregroundStyle(.secondary).card() }
          }
        } else {
          Button("选择服务地址") { tab = 3 }
        }
        SyncStatus()
      }.padding(Style.gap)
    }.background(Style.base).navigationTitle("首页").refreshable { await session.refresh() }
  }
  private func schedule(_ run: Run) -> some View {
    VStack(alignment: .leading, spacing: 12) {
      HStack {
        Text(run.Name).font(.headline)
        Spacer()
        Badge(label: run.Status)
      }
      HStack {
        Text(Format.time(run.Start, date: true)).monospacedDigit()
        Spacer()
        Text("余 \(max(0,run.Capacity-run.Used)) / \(run.Capacity) 份").font(.subheadline)
      }
      Text(
        run.Stops.split(separator: ",").map { stop in
          let key = String(stop)
          return (data.node(key)?.Name ?? key) + " "
            + Format.time(data.Estimates?[run.ID]?[key] ?? 0)
        }.joined(separator: " → ")
      ).font(.footnote).foregroundStyle(.secondary)
      if let node = data.Live?[run.ID] {
        Label(data.node(node)?.label ?? node, systemImage: "location.fill").font(
          .subheadline)
      }
    }.card()

  }
  @ViewBuilder func services(_ region: Region) -> some View {
    ForEach([true, false], id: \.self) { parcel in
      let enabled = parcel ? region.Parcel : region.Waste
      NavigationLink {
        Checkout(parcel: parcel)
      } label: {
        VStack(alignment: .leading, spacing: 8) {
          HStack {
            ServiceIcon(
              icon: parcel ? "shippingbox.fill" : "trash.fill", color: parcel ? .accentColor : .teal
            )
            Spacer()
            Image(systemName: "chevron.right").foregroundStyle(.secondary).font(.footnote)
          }
          Text(parcel ? "快递代取" : "垃圾收运").font(.headline)
          Text(enabled ? (parcel ? "驿站取件送到门" : "立即呼叫或预约") : "服务暂停").font(.footnote)
            .foregroundStyle(.secondary)
        }.card()
      }.buttonStyle(.plain).accessibilityIdentifier(parcel ? "parcel" : "waste").disabled(!enabled)
    }
  }
  func hero(_ record: Record?, _ region: Region) -> some View {
    VStack(alignment: .leading, spacing: 0) {
      Topology(
        nodes: data.Nodes.filter { $0.RegionID == region.ID }, current: record?.Node?.ID,
        target: record?.Order.Destination ?? data.address?.Destination, compact: true
      ).frame(height: 140).accessibilityHidden(true)
      VStack(alignment: .leading, spacing: 8) {
        HStack {
          Text(record?.Order.name ?? "暂无进行中订单").font(.title2.bold())
          Spacer()
          if let record { Badge(label: record.Order.Status) }
          Image(systemName: "chevron.right").foregroundStyle(.secondary).font(.footnote)
        }
        if let record {
          Text(record.position).foregroundStyle(.secondary).font(.subheadline)
          Text(record.Order.ETA > 0 ? "预计 " + Format.time(record.Order.ETA) + " 到达" : "等待调度 · 查看进度")
            .foregroundStyle(Color.accentColor).font(.headline)
        } else {
          Text("查看全部订单").foregroundStyle(Color.accentColor).font(.subheadline)
        }
      }.padding(Style.gap)
    }.background(Style.surface).clipShape(.rect(cornerRadius: Style.radius))
  }
}
