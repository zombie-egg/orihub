# Orihub 移动端验收记录

测试日期为 2026 年 12 月 18 日。iOS 连接 HTTPS 预览站，网页回归连接仓库原有的本机集成测试服务。预览站与本地测试的订单和班次不同。截图来自实际运行的应用与网页。

## 真机

在 Mac 上通过 Xcode 27.3 和 iOS 27.3 SDK 构建。iPhone 17 运行 iOS 27.2.1。开发签名使用 Xcode 自动管理的个人团队和描述文件。签名校验、安装、独立启动、主屏幕图标点击均已通过。首次启动由设备所有者完成开发者信任和网络授权。

| 测试 | 实际结果与证据 |
| --- | --- |
| 客户登录和外观 | 通过真实账号登录。检查了[浅色首页](ios-home.png)、[深色首页](ios-dark.png)、[订单列表](ios-orders.png)。深色使用 Debug 启动参数设置当前 App 的 SwiftUI 外观。 |
| 区域和常用地址 | 从[地址簿](ios-addresses.png)切到双创中心再恢复生活三区。[地图点选](ios-map.png)通过服务端核验。[区域外提示](ios-outside.png)阻止不可用地点保存。 |
| 快递 | 从[表单](ios-checkout.png)提交测试单 OHE99EBCEA6339，在[手机追踪页](ios-order.png)和[管理后台](admin-native.png)核对同一单号及“客户 iOS”来源。 |
| 快递员 | 用独立快递员账号打开[任务大厅](ios-courier.png)，接单、核验取件、申请指定格口、[确认装载](ios-load-confirm.png)、查看[佣金记录](ios-income.png)。后台确认完成后该笔佣金可结算，金额 100 分。 |
| 室内实时追踪 | 真机 Swift 客户端收到同一测试订单的 R1-P、R1-H、R1-S 三个节点。另用界面测试检查[配送中](ios-delivery.png)和[安全停靠](ios-early.png)。 |
| 提前取件 | 界面申请安全停靠，到一楼大厅后使用短时票据取件。[终态](ios-completed.png)为已完成，管理快照中不再有该订单的在途任务。旧任务撤销、票据不可重放另由服务端集成测试断言。 |
| 提前取餐 | 由模拟平台注入测试订单 OHDC8CE58E3650，经测试柜体装载，在手机上[申请提前取餐](ios-food.png)，到[东侧广场](ios-food-stop.png)后确认领取。后台显示已完成。 |
| 垃圾收运 | 通过[即时呼叫](ios-waste.png)创建 OH2B5CCC6C13FE，再经[取消弹层](ios-cancel.png)选择“已自行处理”，后台确认状态和原因。预览站当时没有可预约的未来班次。预约、容量限制和投放后不可取消通过本地接口与网页测试。 |
| 会话与实时连接 | 从下单页进入后台后返回，页面仍在。结束进程、再次启动，使用 Keychain 中的会话恢复。单独测试前后台切换后实时标志和最后更新时间继续刷新。 |
| 网络错误 | 仅在 Debug 测试中用 URLProtocol 返回断网错误，检查[错误提示](ios-offline.png)与重启恢复。未修改手机的无线设置。 |

第一轮真机接口测试使用更新前的服务器，该版本将所有客户提交的订单标为“客户 H5”。发现后增加了仅用于展示的来源标识。表中的界面订单是在更新后的服务上验证的。一次界面测试受到系统通知遮挡，重跑后通过。测试使用预览站的模拟调度、模拟外卖及模拟柜门。未调用线下设备或产生真实支付。

## iOS 27.3 模拟器

初次测试发现系统工具栏把自定义地址按钮限制为 36 点。将入口移到首页顶部安全区后，在以下三台模拟器上重新执行 testSimulatorLayout，全部通过。测试断言地址、快递和垃圾入口高度均至少 44 点，左右边界落在屏幕内。逐台检查了客户首页、快递表单、深色外观、订单追踪、快递员任务大厅和收益，并在结束后关闭三台模拟器。

| 设备 | 实测逻辑尺寸 | 运行截图 |
| --- | --- | --- |
| iPhone SE 第三代 | 375 × 667 | [首页](ios-sim-375.png) · [深色追踪](ios-sim-375-tracking.png) · [接单](ios-sim-375-courier.png) |
| iPhone 17e | 390 × 844 | [首页](ios-sim-390.png) · [表单](ios-sim-390-parcel.png) |
| iPhone 17 Pro Max | 440 × 956 | [首页](ios-sim-440.png) · [接单](ios-sim-440-courier.png) |

补测时真机 UI 自动化认证被取消，已停止手机操作。最后的地址按钮布局修订通过了三种模拟器尺寸测试、iPhone 目标编译和签名校验，未重新安装到手机。上面的真机记录对应修订前已成功安装并运行的版本。模拟器运行时 27.3 保留在本机 Xcode 中。

## 两个移动网页

| 入口 | 实际页面 |
| --- | --- |
| [客户版](https://orihub.alag.cn/app/) | [首页](app-home.png) · [深色首页](app-dark.png) · [订单](app-list.png) · [室内地图](app-tracking.png) |
| [快递员版](https://orihub.alag.cn/courier/) | [接单](courier-home.png) · [深色模式](courier-dark.png) · [收益](courier-income.png) |

`./orihub test` 覆盖三端构建、ESLint、TypeScript、Go vet、Go 测试、接口和 Chromium 业务回归。检查了 320、360、375、390、430、440 宽度及 844 横屏，覆盖地址表单缩至 305 高度、输入法聚焦、身份隔离、抢单并发、装柜、预约、取消、异常、重启和幂等。另用 Playwright WebKit 执行 `tests/mobile.mjs` 与 `tests/keyboard.mjs --webkit`，检查浅深色、减少动态效果、触控区域、地图控件及输入聚焦缩放。网页截图取自 393 × 852 的 WebKit 视口。上述浏览器测试与 iOS 真机测试分开统计。

## 原生工程与复测

[打开 Xcode 工程](../../ios/Orihub.xcodeproj)，按[根目录说明](../../README.md)设置签名与网络。App 内不存储测试口令。XCTest 写入业务数据的测试需要在开发环境单独启用，默认不创建订单。

- `OrihubTests/DomainTests` 检查角色、容量时间边界、金额、请求头及网络错误。`testPreviewWorkflow` 要求在预览环境显式设置测试进程变量 `ORIHUB_PREVIEW_TEST=1` 和专用的 `ORIHUB_STUDENT`、`ORIHUB_COURIER` 测试口令。该测试会创建订单、交接和结算模拟佣金。
- `OrihubUITests/FlowTests` 使用 XCUITest 操作实际界面。指定预览账户并显式启用 `ORIHUB_UI_PREVIEW=1` 后可验证地址、重连、下单、收运与取消。交接和拦截测试还需要通过 `ORIHUB_TEST_ORDER` 指定本次创建的测试单号。请勿对他人订单执行。命令行由本地受保护的环境注入对应 `TEST_RUNNER_` 前缀变量。不要提交个人配置、测试运行包或日志。
- 先运行 `./orihub test` 初始化已有集成测试环境，再用 `xcrun simctl list devices available` 查询设备，并执行 `ios/check-layout.sh <模拟器UDID> [更多UDID]`。脚本仅面向专用测试模拟器，用 8766 端口连接同一套 Go 服务，执行后在 .local 留下 xcresult。脚本不会清空模拟器或数据库。

## 设计与边界

界面参照 [Apple HIG](https://developer.apple.com/design/human-interface-guidelines/)、[布局](https://developer.apple.com/design/human-interface-guidelines/layout)、[文字](https://developer.apple.com/design/human-interface-guidelines/typography)和[标签栏](https://developer.apple.com/design/human-interface-guidelines/tab-bars)的原则，使用系统字体、Dynamic Type、安全区、独立角色导航和系统面板。控件采用[材质规范](https://developer.apple.com/design/human-interface-guidelines/materials)、[Liquid Glass](https://developer.apple.com/documentation/TechnologyOverviews/liquid-glass)和[自定义视图玻璃效果](https://developer.apple.com/documentation/swiftui/applying-liquid-glass-to-custom-views)中的设计方式。iOS 26 起使用原生玻璃容器、按钮和系统导航。较早版本使用原生材质及标准按钮。室内图使用服务端拓扑，地理选址使用后台已有点或围栏。模拟坐标及节点不能用作真实设备的 GPS 轨迹。

实际操作中没有观察到崩溃或持续卡顿。没有进行长时间耗电、帧率量化或 iOS 17–25 全版本实机回归。真机测试不包含打开个人图库、修改真实账号密码或对真实柜门发指令。
