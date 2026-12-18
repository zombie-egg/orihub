import XCTest

@testable import Orihub

final class DomainTests: XCTestCase {
  func testPermissions() {
    let role: (Int) -> String? = {
      Account(ID: 1, Username: "test", NickName: "", AuthorityId: $0, RegionID: "").service
    }
    XCTAssertEqual(role(3), "customer")
    XCTAssertEqual(role(4), "courier")
    for other in [0, 1, 2, 5, 99] { XCTAssertNil(role(other)) }
  }
  func testRequest() throws {
    let api = APIClient(token: "test-session")
    let req = try api.request("customer/orders", ["Kind": "parcel"], key: "same-key")
    XCTAssertEqual(req.value(forHTTPHeaderField: "x-token"), "test-session")
    XCTAssertEqual(req.value(forHTTPHeaderField: "Idempotency-Key"), "same-key")
    XCTAssertEqual(req.httpMethod, "POST")
    XCTAssertEqual(req.value(forHTTPHeaderField: "X-Orihub-Client"), "ios")
    XCTAssertThrowsError(try api.request("../admin"))
    XCTAssertThrowsError(try api.request("https://example.org"))
  }
  func testCapacity() {
    let run = Run(
      ID: "test", RegionID: "test", Name: "", Stops: "", Status: "开放预约", Robot: "", Start: 100,
      Capacity: 1, Used: 0, Enabled: true)
    XCTAssertTrue(run.open(at: 99))
    XCTAssertFalse(run.open(at: 100))
    XCTAssertEqual(Format.money(100), "¥1.00")
  }
  @MainActor func testOfflineError() {
    let store = Session()
    store.fail(URLError(.notConnectedToInternet))
    XCTAssertEqual(store.message, "网络连接失败，请检查网络后重试。")
  }

  // Only run against a designated development environment with test accounts.
  @MainActor func testPreviewWorkflow() async throws {
    let env = ProcessInfo.processInfo.environment
    guard env["ORIHUB_PREVIEW_TEST"] == "1", APIClient.endpoint.host == "orihub.alag.cn",
      let student = env["ORIHUB_STUDENT"], let courier = env["ORIHUB_COURIER"]
    else { throw XCTSkip("Preview account tests are opt-in") }
    func login(_ name: String, _ password: String) async throws -> APIClient {
      let result: LoginResponse = try await APIClient().call(
        "auth/login", ["Username": name, "Password": password])
      return APIClient(token: result.Token)
    }
    let customer = try await login("student", student)
    let worker = try await login("courier", courier)
    let snapshot: Snapshot = try await customer.call("customer/snapshot")
    let a = try XCTUnwrap(snapshot.address)
    XCTAssertEqual(a.RegionID, "R1")
    guard a.RegionID == "R1", a.Available, !a.Destination.isEmpty else {
      throw XCTSkip("Needs test address in R1")
    }
    let point = try XCTUnwrap(
      snapshot.Nodes.first { $0.RegionID == a.RegionID && $0.Kind == "parcel" })
    func create(_ kind: String) async throws -> String {
      let body: [String: Any] = [
        "Kind": kind, "Point": kind == "parcel" ? point.ID : "", "Count": 1,
        "Code": kind == "parcel" ? "ios-test" : "", "Size": kind == "parcel" ? "小" : "其他垃圾",
        "AddressID": a.ID, "RegionID": a.RegionID, "Destination": a.Destination,
        "Note": "iOS 自动化测试",
      ]
      let key = UUID().uuidString
      let first: Outcome = try await customer.call("customer/orders", body, key: key)
      let duplicate: Outcome = try await customer.call("customer/orders", body, key: key)
      XCTAssertEqual(first.ID, duplicate.ID)
      let id = try XCTUnwrap(first.ID)
      print("Orihub test", kind, id)
      return id
    }
    let waste = try await create("waste")
    let _: Outcome = try await customer.call(
      "customer/orders/" + waste + "/cancel", ["CancelReason": "自动化测试结束"])
    let parcel = try await create("parcel")
    let job = "courier/tasks/" + parcel + "/"
    let path = "customer/orders/" + parcel + "/"
    let pool: Snapshot = try await worker.call("courier/snapshot")
    XCTAssertTrue(pool.Orders.contains { $0.id == parcel })
    for action in ["claim", "pickup-confirm", "load-open", "load-confirm"] {
      let _: Outcome = try await worker.call(job + action, ["Weight": 480, "Count": 1])
      let record: Record = try await customer.call(path + "tracking")
      print("Orihub test", action, record.Order.Status)
      if action != "claim" { XCTAssertEqual(record.CanCancel, false) }
    }
    let end = Date().addingTimeInterval(180)
    var requested = false
    var positions = Set<String>()
    var received = 0
    enum Stop: Error { case completed, timeout }
    do {
      try await customer.listen { snapshot in
        guard Date() < end else { throw Stop.timeout }
        guard let record = snapshot.mine.first(where: { $0.id == parcel }) else { return }
        received += 1
        if let node = record.Node?.ID, positions.insert(node).inserted {
          print("Orihub test SSE", node)
        }
        if !requested && record.Order.Status == "配送中" && record.Phase == "配送中" {
          let _: Outcome = try await customer.call(path + "pickup-requests", [:])
          requested = true
          print("Orihub test interception requested")
        }
        if record.Order.collectible {
          XCTAssertEqual(record.Order.Status, "提前待取")
          let ticket: Outcome = try await customer.call(path + "ticket", [:])
          let _: Outcome = try await customer.call(
            path + "collect", ["Token": try XCTUnwrap(ticket.Token)])
          throw Stop.completed
        }
      }
    } catch Stop.completed {}
    XCTAssertTrue(requested)
    XCTAssertGreaterThan(received, 1)
    XCTAssertFalse(positions.isEmpty)
    let done: Record = try await customer.call(path + "tracking")
    XCTAssertEqual(done.Order.Status, "已完成")
    XCTAssertEqual(done.Order.EarlyState, "提前取件成功")
    let income: Snapshot = try await worker.call("courier/snapshot")
    XCTAssertTrue(
      income.Finance?.contains { $0.ID == parcel && $0.Amount == 100 && $0.Status == "可结算" } == true
    )
    let _: Empty = try await worker.call("auth/logout", [:])
    let _: Empty = try await customer.call("auth/logout", [:])
  }
}
