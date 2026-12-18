import Foundation

struct ServiceError: LocalizedError {
  let message: String
  var expired = false
  init(_ message: String, expired: Bool = false) {
    self.message = message
    self.expired = expired
  }
  var errorDescription: String? { message }
}
private struct Envelope<T: Decodable & Sendable>: Decodable { let code: Int, msg: String, data: T? }
private struct Failure: Decodable { let msg: String }

struct APIClient {
  static var endpoint: URL {
    #if DEBUG && targetEnvironment(simulator)
      if let path = ProcessInfo.processInfo.environment["ORIHUB_SIM_API"],
        let url = URL(string: path), ["127.0.0.1", "localhost"].contains(url.host ?? "")
      {
        return url
      }
    #endif
    let value = Bundle.main.object(forInfoDictionaryKey: "OrihubAPI") as? String
    guard let url = URL(string: value ?? ""), url.scheme == "https", url.host != nil else {
      preconditionFailure("Invalid Orihub HTTPS configuration")
    }
    return url
  }
  static let transport: URLSession = {
    let config = URLSessionConfiguration.ephemeral
    #if DEBUG
      if ProcessInfo.processInfo.arguments.contains("-OrihubOffline") {
        config.protocolClasses = [OfflineTransport.self]
      }
    #endif
    config.timeoutIntervalForRequest = 16
    config.urlCache = nil
    return URLSession(configuration: config, delegate: APITransportDelegate(), delegateQueue: nil)
  }()
  var token = ""
  func request(_ path: String, _ body: [String: Any]? = nil, key: String = UUID().uuidString) throws
    -> URLRequest
  {
    guard !path.contains(".."), !path.contains("://") else { throw ServiceError("接口路径无效") }
    var req = URLRequest(url: Self.endpoint.appendingPathComponent(path))
    req.setValue("ios", forHTTPHeaderField: "X-Orihub-Client")
    if !token.isEmpty { req.setValue(token, forHTTPHeaderField: "x-token") }
    if let body {
      req.httpMethod = "POST"
      req.httpBody = try JSONSerialization.data(withJSONObject: body)
      req.setValue("application/json", forHTTPHeaderField: "Content-Type")
      req.setValue(key, forHTTPHeaderField: "Idempotency-Key")
    }
    return req
  }
  func call<T: Decodable & Sendable>(
    _ path: String, _ body: [String: Any]? = nil, key: String = UUID().uuidString
  ) async throws -> T {
    let req = try request(path, body, key: key)
    let (data, response) = try await Self.transport.data(for: req)
    let status = (response as? HTTPURLResponse)?.statusCode ?? 0
    guard status == 200 else {
      let msg = (try? JSONDecoder().decode(Failure.self, from: data))?.msg
      throw ServiceError(msg ?? "服务暂不可用，请稍后重试", expired: status == 401 && !token.isEmpty)
    }
    let result = try JSONDecoder().decode(Envelope<T>.self, from: data)
    guard result.code == 0 else { throw ServiceError(result.msg) }
    if result.data == nil, let empty = Empty() as? T { return empty }
    guard let value = result.data else { throw ServiceError("服务未返回预期数据") }
    return value
  }
  func listen(_ receive: @escaping @MainActor (Snapshot) async throws -> Void) async throws {
    var req = try request("realtime/stream")
    req.setValue("text/event-stream", forHTTPHeaderField: "Accept")
    let (bytes, response) = try await Self.transport.bytes(for: req)
    let status = (response as? HTTPURLResponse)?.statusCode
    guard status == 200 else { throw ServiceError("实时连接中断", expired: status == 401) }
    for try await line in bytes.lines {
      try Task.checkCancellation()
      guard line.hasPrefix("data:") else { continue }
      let snapshot = try JSONDecoder().decode(Snapshot.self, from: Data(line.dropFirst(5).utf8))
      try await receive(snapshot)
    }
    throw ServiceError("连接已断开")
  }
}

#if DEBUG
  // Simulate a transport outage without changing any network settings on the device.
  private final class OfflineTransport: URLProtocol {
    override class func canInit(with request: URLRequest) -> Bool { true }
    override class func canonicalRequest(for request: URLRequest) -> URLRequest { request }
    override func startLoading() {
      client?.urlProtocol(self, didFailWithError: URLError(.notConnectedToInternet))
    }
    override func stopLoading() {}
  }
#endif

// API endpoints return JSON or SSE directly. Never forward session headers to a redirect target.
private final class APITransportDelegate: NSObject, URLSessionTaskDelegate {
  func urlSession(
    _ session: URLSession, task: URLSessionTask,
    willPerformHTTPRedirection response: HTTPURLResponse, newRequest request: URLRequest,
    completionHandler: @escaping (URLRequest?) -> Void
  ) {
    completionHandler(nil)
  }
}
