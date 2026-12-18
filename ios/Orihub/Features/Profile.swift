import PhotosUI
import SwiftUI

struct Profile: View {
  let data: Snapshot
  @EnvironmentObject var session: Session
  @State private var addresses = false
  @State private var rename = false
  @State private var change = false
  @State private var logout = false
  @State private var avatar = false
  @State private var name = ""
  @State private var password = ""
  @State private var photo: UIImage?
  var body: some View {
    List {
      Section {
        HStack(spacing: 16) {
          Button {
            avatar = true
          } label: {
            Group {
              if data.Avatar.Preset == 0, let photo {
                Image(uiImage: photo).resizable()
              } else {
                Image("Face\(max(1,data.Avatar.Preset))").resizable()
              }
            }
            .scaledToFill().frame(width: 68, height: 68).clipShape(.circle)
            .overlay(alignment: .bottomTrailing) {
              Image(systemName: "camera.fill").font(.caption).padding(6).background(
                Style.surface, in: .circle)
            }
          }.buttonStyle(.borderless).accessibilityLabel("更换头像")
          VStack(alignment: .leading, spacing: 6) {
            Text(data.User.NickName).font(.title2.bold())
            Text((session.courier ? "快递员" : "客户") + " · " + (data.current?.Name ?? ""))
              .foregroundStyle(.secondary).font(.subheadline)
          }
        }.padding(.vertical, 6)
      }
      Section {
        Button {
          name = data.User.NickName
          rename = true
        } label: {
          Label("修改姓名", systemImage: "person")
        }
        if session.courier {
          if let r = data.current, !(r.MapPath ?? []).isEmpty {
            NavigationLink {
              ServiceMap(regions: [r], pin: []).navigationTitle(r.Name)
            } label: {
              Label("服务区域", systemImage: "map")
            }
          }
        } else {
          Button {
            addresses = true
          } label: {
            Label("常用地址", systemImage: "mappin.and.ellipse")
          }
        }
        Button {
          password = ""
          change = true
        } label: {
          Label("修改密码", systemImage: "lock")
        }
      }.foregroundStyle(.primary)
      Section {
        Button("退出登录", role: .destructive) { logout = true }.accessibilityIdentifier("logout")
      }
      SyncStatus().listRowBackground(Color.clear)
    }.navigationTitle("我的").environment(\.defaultMinListRowHeight, 48)
      .task(id: data.Avatar.Revision) {
        if let a: Avatar = try? await session.load("auth/avatar"), let value = a.Photo,
          let bytes = Data(base64Encoded: String(value.split(separator: ",").last ?? ""))
        {
          photo = UIImage(data: bytes)
        }
      }
      .sheet(isPresented: $addresses) { Addresses() }
      .sheet(isPresented: $avatar) {
        AvatarPicker(saved: photo).presentationDetents([.medium, .large])
      }
      .alert("修改姓名", isPresented: $rename) {
        TextField("姓名", text: $name)
        Button("保存") {
          Task { await session.perform("auth/nickname", ["Name": name], as: Bool.self) }
        }
        Button("取消", role: .cancel) {}
      }
      .alert("修改密码", isPresented: $change) {
        SecureField("新密码，10–72 字节", text: $password)
        Button("修改并退出") {
          Task {
            defer { password = "" }
            if await session.perform(
              "auth/password", ["Password": password], as: Empty.self, refresh: false) != nil
            {
              session.clear()
            }
          }
        }
        Button("取消", role: .cancel) { password = "" }
      }
      .alert("确认退出登录？", isPresented: $logout) {
        Button("确认退出", role: .destructive) { Task { await session.logout() } }
        Button("取消", role: .cancel) {}
      }
  }
}
struct AvatarPicker: View {
  let saved: UIImage?
  @Environment(\.dismiss) var dismiss
  @EnvironmentObject var session: Session
  @State var picked: PhotosPickerItem?
  @State var preview: UIImage?
  func save(_ index: Int, _ photo: Data? = nil) {
    var body: [String: Any] = ["Preset": index]
    if let photo { body["Photo"] = "data:image/jpeg;base64," + photo.base64EncodedString() }
    Task { if await session.perform("auth/avatar", body, as: Empty.self) != nil { dismiss() } }
  }
  var body: some View {
    NavigationStack {
      ScrollView {
        VStack(spacing: 20) {
          HStack(spacing: 12) {
            ForEach(1..<5) { n in
              Button {
                save(n)
              } label: {
                Image("Face\(n)").resizable().scaledToFit().clipShape(.circle).overlay(
                  Circle().stroke(
                    session.data?.Avatar.Preset == n ? Color.accentColor : .clear, lineWidth: 3))
              }.accessibilityLabel("默认头像 \(n)")
            }
          }
          PhotosPicker(selection: $picked, matching: .images) {
            Label("从图库选择", systemImage: "photo.on.rectangle")
          }.buttonStyle(.bordered)
          if let preview {
            Image(uiImage: preview).resizable().frame(width: 104, height: 104).clipShape(.circle)
            Button("使用这张照片") {
              if let bytes = preview.jpegData(compressionQuality: 0.82) { save(0, bytes) }
            }.primary()
          } else if let saved {
            Button {
              save(0)
            } label: {
              HStack {
                Image(uiImage: saved).resizable().frame(width: 44, height: 44).clipShape(.circle)
                Text("使用上次上传的照片")
              }
            }
          }
        }.padding(20)
      }.navigationTitle("更换头像").navigationBarTitleDisplayMode(.inline).toolbar {
        Button("关闭") { dismiss() }
      }
    }.notices().task(id: picked) {
      guard let picked else { return }
      guard let bytes = try? await picked.loadTransferable(type: Data.self),
        let image = UIImage(data: bytes)
      else {
        session.message = "无法读取这张照片"
        return
      }
      let format = UIGraphicsImageRendererFormat()
      format.scale = 1
      let scale = 384 / min(image.size.width, image.size.height)
      let w = image.size.width * scale
      let h = image.size.height * scale
      preview = UIGraphicsImageRenderer(size: CGSize(width: 384, height: 384), format: format).image
      { _ in image.draw(in: CGRect(x: (384 - w) / 2, y: (384 - h) / 2, width: w, height: h)) }
    }
  }
}
