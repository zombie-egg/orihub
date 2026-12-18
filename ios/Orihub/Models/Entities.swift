import Foundation

protocol Entity: Decodable, Identifiable { var ID: String { get } }
extension Entity { var id: String { self.ID } }

struct Account: Decodable {
  let ID: Int, Username: String, NickName: String, AuthorityId: Int, RegionID: String
  var service: String? {
    switch AuthorityId {
    case 3: return "customer"
    case 4: return "courier"
    default: return nil
    }
  }
}
struct Region: Entity {
  let ID, Name: String
  let Parcel, Waste: Bool
  let Now, ParcelPrice, WastePrice, Cycle: Int
  let MapPath: [[Double]]?
}
struct Node: Entity {
  let ID, Name, RegionID, Building, Floor, Kind, Parent: String
  let X, Y: Double
  let Blocked: Bool
  var label: String {
    [Building, Building.isEmpty || Floor.isEmpty ? "" : Floor + "层", Name].filter { !$0.isEmpty }
      .joined(separator: " ")
  }
}
struct Address: Entity {
  let ID, RegionID, Building, Floor, Room, Place, Destination: String
  let Selected, Available: Bool
  let Pin: [[Double]]?
  var label: String {
    [Building, Floor.isEmpty ? "" : Floor + "层", Room].filter { !$0.isEmpty }.joined(separator: " ")
  }
}
struct Run: Entity {
  let ID, RegionID, Name, Stops, Status, Robot: String
  let Start, Capacity, Used: Int
  let Enabled: Bool
  func open(at now: Int) -> Bool { Enabled && Status == "开放预约" && Start > now && Used < Capacity }
}
struct Delivery: Entity {
  let ID, RegionID, Kind, Address, Destination, Point, Status, Note, Size, Reason, Cabinet, Slot,
    Run, Early, EarlyState, CancelReason, CancelBy: String
  let Count, Created, ETA, Deadline, Price, Fee, Courier, CancelAt: Int
  var name: String { Kind == "parcel" ? "快递代取" : Kind == "food" ? "外卖配送" : "垃圾收运" }
  var icon: String {
    Kind == "parcel" ? "shippingbox.fill" : Kind == "food" ? "fork.knife" : "trash.fill"
  }
  var done: Bool { ["已完成", "已取消", "已退回"].contains(Status) }
  var collectible: Bool { ["到达待取", "等待投放", "提前待取"].contains(Status) }
}
struct History: Decodable, Identifiable {
  let ID, At: Int
  let Kind, Message: String
  var id: Int { self.ID }
}
struct Record: Decodable, Identifiable {
  let Order: Delivery
  let Node: LocationNode?
  let Phase, Robot, PickupCode: String?
  let CanCancel, DoorOpen: Bool?
  let Events: [History]?
  var id: String { Order.ID }
  var position: String {
    if Phase == "楼内配送" { return "楼内配送中" }
    if Order.Run.isEmpty && ["等待投放", "到达待取"].contains(Order.Status) { return Order.Address }
    return Node?.label ?? (Order.done ? "服务已结束" : "等待分配")
  }
}
typealias LocationNode = Node
struct Commission: Entity {
  let ID, Status: String
  let Amount, Updated: Int
}
struct Avatar: Decodable {
  let Preset, Revision: Int
  let Photo: String?
}
struct Snapshot: Decodable {
  let User: Account, Avatar: UserAvatar
  let Nodes: [Node], Regions: [Region], Orders: [Record]
  let Addresses: [Address]?, ServiceRegions: [String]?, ServiceBuildings: [String: [String]]?
  let Schedules: [Run]?, Finance: [Commission]?, Live: [String: String]?,
    Estimates: [String: [String: Int]]?
  var address: Address? { Addresses?.first { $0.Selected } }
  var current: Region? { region(User.RegionID) }
  func region(_ id: String) -> Region? { Regions.first { $0.ID == id } }
  func node(_ id: String) -> Node? { Nodes.first { $0.ID == id } }
  var runs: [Run] {
    (Schedules ?? []).filter { $0.RegionID == User.RegionID && $0.Enabled && $0.Status != "已完成" }
  }
  var mine: [Record] {
    User.AuthorityId == 3 ? Orders : Orders.filter { $0.Order.Courier == User.ID }
  }
}
typealias UserAvatar = Avatar
struct LoginResponse: Decodable { let Token: String, User: Account }
struct Outcome: Decodable { let ID, Warning, Token: String? }
struct Empty: Decodable {}
enum Format {
  static func time(_ unix: Int, date: Bool = false) -> String {
    guard unix > 0 else { return "待定" }
    let f = DateFormatter()
    f.locale = Locale(identifier: "zh_CN")
    f.timeZone = TimeZone(identifier: "Asia/Shanghai")
    f.dateFormat = date ? "M月d日 HH:mm" : "HH:mm"
    return f.string(from: Date(timeIntervalSince1970: Double(unix)))
  }
  static func money(_ cents: Int) -> String { String(format: "¥%.2f", Double(cents) / 100) }
}
