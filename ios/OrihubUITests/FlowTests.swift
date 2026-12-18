import XCTest

final class FlowTests: XCTestCase {
  @MainActor func capture(_ name: String, _ app: XCUIApplication) {
    let shot = XCTAttachment(screenshot: app.screenshot())
    shot.name = name
    shot.lifetime = .keepAlways
    add(shot)
  }
  @MainActor func testLaunchAndResume() throws {
    continueAfterFailure = false
    let app = XCUIApplication()
    app.launch()
    let login = app.buttons["login"]
    let tabs = app.tabBars.firstMatch
    XCTAssertTrue(login.waitForExistence(timeout: 6) || tabs.waitForExistence(timeout: 10))
    capture("launch", app)
    XCUIDevice.shared.press(.home)
    let icon = XCUIApplication(bundleIdentifier: "com.apple.springboard").icons["Orihub"]
    if icon.waitForExistence(timeout: 3) && icon.isHittable {
      print("Orihub icon visible")
      icon.tap()
    } else {
      app.activate()
    }
    XCTAssertTrue(app.wait(for: .runningForeground, timeout: 10))
    XCTAssertTrue(login.exists || tabs.exists)
  }
  @MainActor func testCustomerScreens() throws {
    let env = ProcessInfo.processInfo.environment
    guard let password = env["ORIHUB_STUDENT"] else {
      throw XCTSkip("Use a dedicated test account")
    }
    continueAfterFailure = false
    let app = XCUIApplication()
    app.launch()
    if app.textFields["username"].waitForExistence(timeout: 5) {
      app.textFields["username"].tap()
      app.textFields["username"].typeText("student")
      let field = app.secureTextFields["password"]
      field.tap()
      field.typeText(password)
      app.buttons["login"].tap()
    }
    XCTAssertTrue(app.buttons["addresses"].waitForExistence(timeout: 12))
    XCTAssertGreaterThanOrEqual(app.buttons["addresses"].frame.height, 44)
    capture("customer", app)
    app.buttons["addresses"].tap()
    XCTAssertTrue(app.navigationBars["常用地址"].waitForExistence(timeout: 5))
    capture("addresses", app)
    app.buttons["完成"].tap()
    app.buttons["parcel"].tap()
    XCTAssertTrue(app.textFields["pickupCode"].waitForExistence(timeout: 5))
    capture("checkout", app)
    XCUIDevice.shared.press(.home)
    app.activate()
    XCTAssertTrue(app.textFields["pickupCode"].waitForExistence(timeout: 10))
    app.terminate()
    app.launchArguments += ["-OrihubDark"]
    app.launch()
    XCTAssertTrue(app.buttons["addresses"].waitForExistence(timeout: 12))
    capture("restored", app)
    app.tabBars.buttons["订单"].tap()
    XCTAssertTrue(app.navigationBars["我的订单"].waitForExistence(timeout: 5))
    capture("orders", app)
  }
}

extension FlowTests {
  @MainActor func startPreview() throws -> XCUIApplication {
    guard ProcessInfo.processInfo.environment["ORIHUB_UI_PREVIEW"] == "1" else {
      throw XCTSkip("Requires designated preview accounts")
    }
    continueAfterFailure = false
    let app = XCUIApplication()
    app.launch()
    return app
  }
  @MainActor func tap(_ target: XCUIElement) {
    XCTAssertTrue(target.waitForExistence(timeout: 10))
    target.tap()
  }
  @MainActor func logout(_ app: XCUIApplication) {
    tap(app.tabBars.buttons["我的"])
    tap(app.buttons["logout"])
    tap(app.buttons["确认退出"])
    XCTAssertTrue(app.textFields["username"].waitForExistence(timeout: 10))
  }
  @MainActor func login(_ app: XCUIApplication, _ user: String) throws {
    let password = try XCTUnwrap(ProcessInfo.processInfo.environment["ORIHUB_" + user.uppercased()])
    let username = app.textFields["username"]
    tap(username)
    username.typeText(user)
    let field = app.secureTextFields["password"]
    tap(field)
    field.typeText(password)
    tap(app.buttons["login"])
    XCTAssertTrue(app.tabBars.firstMatch.waitForExistence(timeout: 12))
  }
  @MainActor func testRegions() throws {
    let app = try startPreview()
    if app.textFields["username"].waitForExistence(timeout: 3) { try login(app, "student") }
    let select = app.buttons["addresses"]
    for name in ["双创中心", "生活三区"] {
      tap(select)
      let row = app.buttons.matching(
        NSPredicate(format: "identifier BEGINSWITH 'address-' AND label CONTAINS %@", name)
      ).firstMatch
      tap(row)
      XCTAssertTrue(app.navigationBars["常用地址"].waitForNonExistence(timeout: 10))
      XCTAssertTrue(select.label.contains(name))
      capture(name == "双创中心" ? "region2" : "region1", app)
    }
  }
  @MainActor func testPostParcel() throws {
    let app = try startPreview()
    if app.textFields["username"].waitForExistence(timeout: 3) { try login(app, "student") }
    tap(app.buttons["parcel"])
    let field = app.textFields["pickupCode"]
    tap(field)
    field.typeText("IOS-123\n")
    let consent = app.switches["consent"]
    XCTAssertTrue(consent.waitForExistence(timeout: 6))
    consent.coordinate(withNormalizedOffset: CGVector(dx: 0.92, dy: 0.5)).tap()
    tap(app.buttons["submit"])
    tap(app.buttons["提交订单"])
    let number = app.staticTexts["orderNumber"]
    XCTAssertTrue(number.waitForExistence(timeout: 12))
    print("Created UI test parcel", number.label)
    capture("parcel-tracking", app)
  }
  @MainActor func testHandoff() throws {
    guard ProcessInfo.processInfo.environment["ORIHUB_TEST_ORDER"] != nil else {
      throw XCTSkip("Requires test order")
    }
    let id = try XCTUnwrap(ProcessInfo.processInfo.environment["ORIHUB_TEST_ORDER"])
    let app = try startPreview()
    if app.buttons["addresses"].waitForExistence(timeout: 5) { logout(app) }
    if app.textFields["username"].waitForExistence(timeout: 3) { try login(app, "courier") }
    let claim = app.buttons["claim-" + id]
    if claim.waitForExistence(timeout: 5) {
      capture("courier", app)
      tap(claim)
      tap(app.buttons["确认接单"])
    } else {
      tap(app.tabBars.buttons["任务"])
      tap(app.buttons["order-" + id])
    }
    let number = app.staticTexts["orderNumber"]
    XCTAssertTrue(number.waitForExistence(timeout: 12))
    XCTAssertEqual(number.label, id)
    for action in ["pickup-confirm", "load-open", "load-confirm"] {
      if app.buttons[action].waitForExistence(timeout: 5) {
        capture(action, app)
        tap(app.buttons[action])
        tap(app.buttons["确认继续"])
      }
    }
    let status = app.staticTexts["status"]
    let waiter = XCTNSPredicateExpectation(
      predicate: NSPredicate(format: "label IN %@", ["待调度", "配送中", "接柜中", "接柜", "待出发"]),
      object: status)
    XCTAssertEqual(XCTWaiter.wait(for: [waiter], timeout: 15), .completed)
    capture("handoff", app)
    app.terminate()
    app.launch()
    tap(app.tabBars.buttons["收益"])
    capture("income", app)
    logout(app)
    try login(app, "student")
  }
  @MainActor func testIntercept() throws {
    guard ProcessInfo.processInfo.environment["ORIHUB_TEST_ORDER"] != nil else {
      throw XCTSkip("Requires test order")
    }
    let id = try XCTUnwrap(ProcessInfo.processInfo.environment["ORIHUB_TEST_ORDER"])
    let app = try startPreview()
    tap(app.tabBars.buttons["订单"])
    tap(app.buttons["order-" + id])
    XCTAssertTrue(app.buttons["pickup-requests"].waitForExistence(timeout: 65))
    capture("delivery", app)
    tap(app.buttons["pickup-requests"])
    tap(app.buttons["确认继续"])
    XCTAssertTrue(app.buttons["collect"].waitForExistence(timeout: 60))
    capture("early", app)
    tap(app.buttons["collect"])
    tap(app.buttons["确认继续"])
    let waiter = XCTNSPredicateExpectation(
      predicate: NSPredicate(format: "label == '已完成'"), object: app.staticTexts["status"])
    XCTAssertEqual(XCTWaiter.wait(for: [waiter], timeout: 12), .completed)
    capture("completed", app)
  }
}

extension FlowTests {
  @MainActor func testWasteAndCancel() throws {
    let app = try startPreview()
    if app.textFields["username"].waitForExistence(timeout: 3) { try login(app, "student") }
    tap(app.buttons["waste"])
    capture("waste", app)
    tap(app.buttons["submit"])
    tap(app.buttons["提交订单"])
    let number = app.staticTexts["orderNumber"]
    XCTAssertTrue(number.waitForExistence(timeout: 12))
    print("Created UI test waste", number.label)
    let status = app.staticTexts["status"]
    XCTAssertTrue(status.exists)
    capture("waste-created", app)
    status.swipeUp()
    tap(app.buttons["cancelOrder"])
    capture("cancellation", app)
    let reason = app.descendants(matching: .any).matching(NSPredicate(format: "label == '已自行处理'"))
      .firstMatch
    tap(reason)
    tap(app.buttons["确认取消"])
    let waiter = XCTNSPredicateExpectation(
      predicate: NSPredicate(format: "label == '已取消'"), object: status)
    XCTAssertEqual(XCTWaiter.wait(for: [waiter], timeout: 12), .completed)
    capture("cancelled", app)
  }

  @MainActor func testNetworkFailure() throws {
    continueAfterFailure = false
    let app = XCUIApplication()
    app.launchArguments.append("-OrihubOffline")
    app.launch()
    let alert = app.alerts.firstMatch
    if !alert.waitForExistence(timeout: 4) {
      let name = app.textFields["username"]
      tap(name)
      name.typeText("offline")
      let password = app.secureTextFields["password"]
      tap(password)
      password.typeText("offline")
      tap(app.buttons["login"])
    }
    XCTAssertTrue(alert.staticTexts["网络连接失败，请检查网络后重试。"].waitForExistence(timeout: 6))
    capture("offline", app)
    app.terminate()
    app.launchArguments = []
    app.launch()
    XCTAssertTrue(
      app.tabBars.firstMatch.waitForExistence(timeout: 8) || app.buttons["login"].exists)
  }
}

extension FlowTests {
  @MainActor func testMapAndReconnect() throws {
    let app = try startPreview()
    if app.textFields["username"].waitForExistence(timeout: 3) { try login(app, "student") }
    let status = app.staticTexts["connection"]
    let predicate = NSPredicate(format: "label == '实时更新'")
    XCTAssertEqual(
      XCTWaiter.wait(
        for: [XCTNSPredicateExpectation(predicate: predicate, object: status)], timeout: 12),
      .completed)
    let stamp = app.staticTexts["lastUpdate"]
    let before = stamp.label
    XCUIDevice.shared.press(.home)
    app.activate()
    XCTAssertEqual(
      XCTWaiter.wait(
        for: [XCTNSPredicateExpectation(predicate: predicate, object: status)], timeout: 12),
      .completed)
    let changed = XCTNSPredicateExpectation(
      predicate: NSPredicate(format: "label != %@", before), object: stamp)
    XCTAssertEqual(XCTWaiter.wait(for: [changed], timeout: 10), .completed)
    tap(app.buttons["addresses"])
    tap(app.buttons["添加常用地址"])
    let map = app.maps.firstMatch
    XCTAssertTrue(map.waitForExistence(timeout: 10))
    capture("map", app)
    map.coordinate(withNormalizedOffset: CGVector(dx: 0.18, dy: 0.45)).tap()
    XCTAssertTrue(app.staticTexts["机器人暂未部署该区域，敬请期待"].waitForExistence(timeout: 8))
    capture("outside", app)
    tap(app.buttons["清除地图选点"])
    let marker = app.descendants(matching: .any).matching(identifier: "site-R1").firstMatch
    tap(marker)
    XCTAssertTrue(app.buttons["清除地图选点"].waitForExistence(timeout: 8))
    XCTAssertFalse(app.staticTexts["机器人暂未部署该区域，敬请期待"].exists)
    capture("pin", app)
  }
}

#if targetEnvironment(simulator)
  extension FlowTests {
    @MainActor func testSimulatorLayout() throws {
      let env = ProcessInfo.processInfo.environment
      guard env["ORIHUB_SIM_LAYOUT"] == "1" else {
        throw XCTSkip("Needs the local test server and demo accounts")
      }
      continueAfterFailure = false
      let app = XCUIApplication()
      app.launchEnvironment["ORIHUB_SIM_API"] = "http://127.0.0.1:8766/api/"
      app.launchArguments = ["-AppleLanguages", "(zh-Hans)", "-AppleLocale", "zh_CN"]
      app.launch()
      if !app.buttons["addresses"].waitForExistence(timeout: 5) {
        if app.tabBars.firstMatch.exists { logout(app) }
        capture("login", app)
        try login(app, "student")
      }
      capture("home", app)
      let screen = app.frame
      print("Orihub simulator screen", Int(screen.width), Int(screen.height))
      let parcel = app.buttons["parcel"]
      let waste = app.buttons["waste"]
      for control in [parcel, waste, app.buttons["addresses"]] {
        XCTAssertTrue(control.waitForExistence(timeout: 8))
        XCTAssertGreaterThanOrEqual(control.frame.minX, 0)
        XCTAssertLessThanOrEqual(control.frame.maxX, screen.width + 1)
        XCTAssertGreaterThanOrEqual(control.frame.height, 44, control.identifier)
      }
      tap(parcel)
      XCTAssertTrue(app.textFields["pickupCode"].waitForExistence(timeout: 8))
      capture("parcel", app)
      app.terminate()
      app.launchArguments.append("-OrihubDark")
      app.launch()
      XCTAssertTrue(app.buttons["addresses"].waitForExistence(timeout: 12))
      capture("dark", app)
      tap(app.tabBars.buttons["订单"])
      let row = app.buttons.matching(NSPredicate(format: "identifier BEGINSWITH 'order-'"))
        .firstMatch
      tap(row)
      XCTAssertTrue(app.staticTexts["orderNumber"].waitForExistence(timeout: 8))
      capture("tracking", app)
      app.terminate()
      app.launchArguments.removeLast()
      app.launch()
      logout(app)
      try login(app, "courier")
      XCTAssertTrue(app.navigationBars["任务大厅"].waitForExistence(timeout: 10))
      capture("courier", app)
      tap(app.tabBars.buttons["收益"])
      capture("income", app)
      logout(app)
    }
  }
#endif
