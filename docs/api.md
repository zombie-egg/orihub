# API 调用示例

[Swagger UI](http://127.0.0.1:8765/swagger/index.html) 读取 [OpenAPI](openapi.yaml)。如需修改描述，编辑 generate-openapi.mjs 后运行 `node docs/generate-openapi.mjs` 再构建。请求使用 JSON，业务字段使用 PascalCase。响应包含 code、msg、data，成功为 0。401 表示需要登录，403 为权限不足，404 为不存在，409 为业务冲突。时间为 Unix 秒，金额为整数分。

以下命令仅连接本机。登录后把令牌存在当前 shell 临时变量中，避免写入代码或输出到日志。

```sh
api=http://127.0.0.1:8765/api
token=$(curl -fsS "$api/auth/login" -H 'Content-Type: application/json' \
  -d '{"Username":"student","Password":"Orihub2026!"}' | node -p 'JSON.parse(require("fs").readFileSync(0)).data.Token')
curl -fsS "$api/customer/orders?page=1&pageSize=10" -H "x-token: $token"
curl -fsS "$api/customer/orders" -H "x-token: $token" \
  -H 'Content-Type: application/json' -H 'Idempotency-Key: example-parcel-01' \
  -d '{"RegionID":"R1","Kind":"parcel","Destination":"R1-A1","Point":"R1-P","Size":"小","Count":1,"Code":"TEST-A"}'
curl -fsS "$api/customer/orders" -H "x-token: $token" \
  -H 'Content-Type: application/json' -H 'Idempotency-Key: example-waste-01' \
  -d '{"RegionID":"R1","Kind":"waste","Destination":"R1-A1","Size":"其他垃圾","Count":1}'
curl -N "$api/realtime/stream" -H "x-token: $token"
```

按 Ctrl+C 结束订阅。预约垃圾时从 GET /customer/schedules 的返回中取班次 ID，写入请求字段 Run。HTTP 前缀均为 /api。业务写请求建议设置 Idempotency-Key，重试使用同一个键和同一份有效载荷，不同操作换键。

- GET /customer/orders/{id}/tracking 获取本人详情。POST /customer/orders/{id}/pickup-requests 申请提前取件，withdraw 撤回。安全停靠后向 ticket 发送空对象，将返回的 Token 提交给 collect。该令牌与登录令牌不同。
- 快递员使用 /courier/tasks/{id}/claim、pickup-confirm、load-open、load-confirm。最后一步提交 Count 与 Weight，单位为件和克。
- 后台模拟订单使用 POST /admin/food。设备身份通过 /devices/orders/{id}/load-open 提交 Cabinet、Tail，碰撞时补 External。load-confirm 还需 Cabinet、Count、Weight。模拟平台入口 /integrations/food/orders 与 /integrations/food/callbacks 只接受超级管理员演示会话。
- GET /auth/avatar 和 POST /auth/avatar 只读写本人。Preset 从 1 至 4 为默认头像，0 为图库。Photo 是 JPEG data URI，删除须设置 Delete 为 true 并指定默认头像。
- [可执行接口测试](../tests/api.mjs) 展示完整请求顺序、冲突和权限断言。测试脚本仅连接 8766 隔离服务。

## 订单取消

客户和管理员的订单视图返回 `CanCancel`。调用 `POST /api/customer/orders/{id}/cancel` 或 `POST /api/admin/orders/{id}/cancel`，提交 `{"CancelReason":"机器人超时未到"}`。选择「其他」时直接传入具体原因，长度为 1–120 字。取消后 `Order.Status` 为「已取消」，`CancelBy`、`CancelAt`、`CancelFrom`、`CancelReason` 分别记录来源、区域模拟时间、原状态和具体原因。快递员不可查看客户填写的取消原因。

服务端在写事务内校验最新状态。已装柜的外卖、已核验取件的快递、已投放的垃圾、结束的订单及柜门未关闭时均拒绝取消。取消与确认投放并发时，仅先成功的操作生效。使用同一个幂等键重试，不会重复释放容量。

## 地图标注

- 登录后的后台、客户与快递员可调用 `GET /api/auth/map-config`。返回 `Enabled`。启用时另含前端 JS Key，并设置仅用于同源高德代理的 HttpOnly 会话 Cookie。服务端只代理地图初始化与地点搜索。
- 运营后台调用 `POST /api/admin/region-map`。请求示例为 `{"RegionID":"R1","Region":{"MapRevision":0,"MapPath":[[110.04,18.51]]}}`，坐标仅作示例，使用 GCJ-02 经度、纬度。请求使用当前快照中的版本。空数组清空，单点定位，3–120 点组成简单多边形，无需重复首点。普通区域修改保留原标注。
- 成功返回新区域对象，版本加一。跨区域越权返回 403，非法图形或版本过期返回 409。快照按原授权范围返回标注。

## 个人信息与常用地址

通过 `POST /api/auth/nickname` 提交 `Name` 修改本人的显示姓名。客户快照中 `ServiceRegions` 是已开放且有启用机器人的区域 ID，`Addresses` 是当前账号的地址簿，`Selected` 表示正在使用，`Available` 表示区域覆盖，`Destination` 优先指向匹配的房间节点，未登记的房间指向本楼栋安全点。`ServiceBuildings` 按区域 ID 列出已开通楼栋。

- `POST /api/auth/locate` 提交 `{"Address":{"Pin":[[110.04,18.51]]}}`，返回覆盖该点的区域 ID，无覆盖时返回空字符串。
- `POST /api/auth/address` 提交 `{"Address":{"RegionID":"R1","Building":"A栋","Floor":"3","Room":"301","Place":"","Pin":[]}}`，编辑时附带 `Address.ID`。地图定位可带一个高德坐标点，手动选择区域时使用空数组。保存后自动选中。兼容之前按节点提交的请求。
- `POST /api/auth/address-select` 与 `POST /api/auth/address-delete` 提交本人地址的 `ID`。删除当前地址后自动选择剩余可用地址。
- 下单传入 `AddressID`。后端校验地址所有权、区域与坐标、启用机器人及楼栋安全点。楼层可选，房间号必填，整栋开通后无需登记房间。已提交的订单保留原地址。
- 模拟外卖在订单中传入 `"Address":{"Building":"A栋","Floor":"9","Room":"908"}`。已有房间节点仍支持通过 `Destination` 指定。

## iOS 客户端

原生客户端复用同一登录和角色权限体系。登录时省略 Kind，读取 User.AuthorityId，仅角色 3 和 4 进入应用。恢复会话时使用 Keychain 中的角色作为快照路径提示，以服务端验证的快照用户为准。SSE 路径为 `GET /api/realtime/stream`，带 `x-token`，消费 `snapshot` 事件。断线后尝试拉取角色快照，再重新订阅。

客户创建订单时可带 `X-Orihub-Client: ios`，后台来源显示为“客户 iOS”。无此请求头时沿用“客户 H5”。该标识仅用于展示，不能授权、选择用户或变更调度。订单重复提交使用同一 `Idempotency-Key`。取件先申请安全停靠点，实际停靠后获取短时票据并提交 collect，由服务端授权模拟柜门并清理旧任务。
