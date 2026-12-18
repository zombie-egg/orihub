import SwiftUI

@MainActor final class Session: ObservableObject {
  @Published private(set) var data: Snapshot?
  @Published private(set) var busy = false
  @Published private(set) var live = false
  @Published private(set) var updated: Date?
  @Published var message: String?
  @Published var restoring = true
  @Published private(set) var canRetryRestore = false
  private var stream: Task<Void, Never>?
  private var client = APIClient()
  private var revision = 0
  var courier: Bool { data?.User.AuthorityId == 4 }
  var root: String { courier ? "courier/tasks/" : "customer/orders/" }
  var service: String { courier ? "courier" : "customer" }
  func fail(_ error: Error) {
    guard !Task.isCancelled else { return }
    if let err = error as? ServiceError, err.expired {
      clear()
      message = "登录已过期，请重新登录"
      return
    }
    message = error is URLError ? "网络连接失败，请检查网络后重试。" : error.localizedDescription
  }
  private func accept(_ snapshot: Snapshot) {
    guard snapshot.User.service != nil else {
      clear()
      return
    }
    canRetryRestore = false
    data = snapshot
    updated = Date()
  }
  func restore() async {
    guard !busy else { return }
    busy = true
    canRetryRestore = false
    defer {
      restoring = false
      busy = false
    }
    guard let token = Keychain.read() else { return }
    let parts = token.split(separator: "|", maxSplits: 1)
    guard parts.count == 2, ["customer", "courier"].contains(String(parts[0])) else {
      clear()
      return
    }
    client.token = String(parts[1])
    do {
      let info: Snapshot = try await client.call(String(parts[0]) + "/snapshot")
      guard info.User.service == String(parts[0]) else {
        clear()
        return
      }
      accept(info)
      connect()
    } catch {
      fail(error)
      canRetryRestore = !client.token.isEmpty
    }
  }
  private func fetch(_ account: Account) async throws {
    guard let role = account.service else { throw ServiceError("请使用客户或快递员账号") }
    let info: Snapshot = try await client.call(role + "/snapshot")
    guard info.User.ID == account.ID, info.User.service == role else {
      throw ServiceError("账号信息发生变化，请重新登录")
    }
    try Keychain.save(role + "|" + client.token)
    accept(info)
    connect()
  }
  func login(_ username: String, _ password: String) async {
    guard !busy else { return }
    busy = true
    defer { busy = false }
    do {
      let login: LoginResponse = try await APIClient().call(
        "auth/login",
        ["Username": username.trimmingCharacters(in: .whitespaces), "Password": password])
      client.token = login.Token
      try await fetch(login.User)
    } catch { fail(error) }
  }
  func refresh() async {
    guard data != nil else { return }
    let version = revision
    do {
      let snapshot: Snapshot = try await client.call(service + "/snapshot")
      if revision == version { accept(snapshot) }
    } catch { fail(error) }
  }
  func pause() {
    stream?.cancel()
    stream = nil
    live = false
  }
  func connect() {
    pause()
    guard let id = data?.User.ID else { return }
    let api = client
    let version = revision
    stream = Task { [weak self] in
      var delay = 1
      while !Task.isCancelled {
        do {
          try await api.listen { [weak self] value in
            guard let self, self.revision == version, !Task.isCancelled, value.User.ID == id else {
              return
            }
            self.live = true
            self.accept(value)
          }
        } catch {
          guard !Task.isCancelled, let self, self.revision == version else { return }
          self.live = false
          if (error as? ServiceError)?.expired == true {
            self.fail(error)
            return
          }
          if let info: Snapshot = try? await api.call(self.service + "/snapshot"),
            self.revision == version, !Task.isCancelled
          {
            self.accept(info)
            delay = 1
          }
          try? await Task.sleep(for: .seconds(delay))
          delay = min(12, delay * 2)
        }
      }
    }
  }
  func logout() async {
    let api = client
    clear()
    let _: Empty? = try? await api.call("auth/logout", [:])
  }
  func clear() {
    pause()
    revision += 1
    client = APIClient()
    Keychain.clear()
    canRetryRestore = false
    data = nil
    updated = nil
  }
  func load<T: Decodable & Sendable>(_ path: String) async throws -> T {
    try await client.call(path)
  }
  func send(_ path: String, _ body: [String: Any]) async throws -> String {
    try await client.call(path, body)
  }
  @discardableResult func perform<T: Decodable & Sendable>(
    _ path: String, _ body: [String: Any], as type: T.Type, key: String = UUID().uuidString,
    refresh: Bool = true
  ) async -> T? {
    guard !busy else { return nil }
    busy = true
    defer { busy = false }
    do {
      let result: T = try await client.call(path, body, key: key)
      if refresh { await self.refresh() }
      return result
    } catch {
      fail(error)
      return nil
    }
  }
  func action(_ id: String, _ name: String, body: [String: Any] = [:]) async -> Bool {
    guard !busy else { return false }
    busy = true
    defer { busy = false }
    let path = root + id + "/"
    do {
      var payload = body
      if name == "collect" {
        let result: Outcome = try await client.call(path + "ticket", [:])
        guard let token = result.Token else { throw ServiceError("没有可用授权") }
        payload["Token"] = token
      }
      let response: Outcome = try await client.call(path + name, payload)
      await refresh()
      if let warning = response.Warning {
        message = warning
        return false
      }
      return true
    } catch {
      await refresh()
      fail(error)
      return false
    }
  }
}
