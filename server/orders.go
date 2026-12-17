package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"gorm.io/gorm"
	"regexp"
	"slices"
	"strings"
)

type engine struct {
	tx *gorm.DB
	r  *Region
}
type Input struct {
	Address                                                                                                                                                SavedAddress
	AddressID                                                                                                                                              string
	Nodes                                                                                                                                                  []Node
	ID, RegionID, Kind, External, Destination, Tail, Code, Size, Point, Note, Run, Token, Robot, Cabinet, Fault, Name, Handler, Action, Password, Username string
	Owner                                                                                                                                                  uint
	Count, Weight, Steps, Speed, Number                                                                                                                    int
	Region                                                                                                                                                 Region
	Node                                                                                                                                                   Node
	Bot                                                                                                                                                    Robot
	Box                                                                                                                                                    Cabinet
	User                                                                                                                                                   SysUser
	Schedule                                                                                                                                               Schedule
}

func (e engine) event(o *Order, k, s string) {
	key := ""
	if o != nil {
		key = o.ID
	}
	add(e.tx, &Event{RegionID: e.r.ID, OrderID: key, Kind: k, Message: s, At: e.r.Now})
}
func (e engine) incident(o *Order, d, s string) {
	key := ""
	if o != nil {
		key = o.ID
		o.Reason = s
		save(e.tx, o)
	}
	if len(rows[Incident](e.tx, "region_id=? and order_id=? and device=? and reason=? and status<>?", e.r.ID, key, d, s, "已关闭")) == 0 {
		add(e.tx, &Incident{RegionID: e.r.ID, OrderID: key, Device: d, Reason: s, Status: "待处理", At: e.r.Now})
		e.event(o, "异常", d+" "+s)
	}
}
func (e engine) state(o *Order, s string) {
	o.Status = s
	o.Reason = ""
	save(e.tx, o)
	e.event(o, "状态", s)
	if o.Kind == "food" {
		food.Report(e, o, s)
	}
}
func (e engine) node(key string) *Node {
	n := get[Node](e.tx, key)
	permit(n.RegionID == e.r.ID)
	return n
}
func (e engine) box(key string) *Cabinet {
	c := get[Cabinet](e.tx, key)
	permit(c.RegionID == e.r.ID)
	return c
}
func (e engine) bot(key string) *Robot {
	b := get[Robot](e.tx, key)
	permit(b.RegionID == e.r.ID)
	return b
}
func (e engine) run(key string) *Schedule {
	s := get[Schedule](e.tx, key)
	permit(s.RegionID == e.r.ID)
	return s
}
func (e engine) route(key string) *Route {
	a := rows[Route](e.tx, "cabinet=?", key)
	if len(a) == 0 {
		return nil
	}
	permit(a[0].RegionID == e.r.ID)
	return &a[0]
}

const active = "status not in ('已完成','已取消','已退回')"

func (e engine) items(c string) []Order {
	return rows[Order](e.tx.Order("created,id"), "cabinet=? and "+active, c)
}
func (e engine) allocate(o *Order) {
	need(e.tryAllocate(o), "暂无匹配的清洁柜体或格口，请等待回柜或调整包裹数量")
}
func (e engine) tryAllocate(o *Order) bool {
	n := e.node(o.Destination)
	boxes := rows[Cabinet](e.tx.Order("used desc, id"), "region_id=? and kind=? and clean=1 and disabled=0 and fault='' and used+?<=capacity", o.RegionID, o.Kind, o.Count)
	for _, b := range boxes {
		if b.Door != "" || b.Node != b.Home || b.Locked || e.route(b.ID) != nil || e.node(b.Home).Blocked {
			continue
		}
		if o.Kind == "parcel" && o.Point != b.Home {
			continue
		}
		slots := map[string]bool{}
		ok := true
		for _, a := range e.items(b.ID) {
			if o.Run != a.Run || o.Kind != "waste" && e.node(a.Destination).Building != n.Building || a.Loaded > 0 && e.r.Now-a.Loaded >= int64(e.r.Batch) {
				ok = false
				break
			}
			slots[a.Slot] = true
		}
		if !ok {
			continue
		}
		for i := 1; i <= b.Capacity; i++ {
			slot := fmt.Sprintf("%02d", i)
			if slots[slot] || o.Size == "大" && i%2 == 1 {
				continue
			}
			o.Cabinet = b.ID
			o.Slot = slot
			b.Used += o.Count
			save(e.tx, &b)
			e.event(o, "分柜", fmt.Sprintf("%s · %s 号格口", b.ID, slot))
			return true
		}
	}
	return false
}
func (e engine) create(x Input, u *SysUser) *Order {
	r := e.r
	a := SavedAddress{RegionID: r.ID}
	if u != nil {
		if x.AddressID != "" {
			a = ownAddress(e.tx, u, x.AddressID)
			need(a.RegionID == r.ID, "地址所属区域已改变，请重新选择")
		}
		need(inService(serviceRegions(e.tx), a), outside)
	} else if x.Destination == "" || x.Address.Building != "" {
		a.Building, a.Floor, a.Room = x.Address.Building, x.Address.Floor, x.Address.Room
		a.normalizeUnit()
	}
	need(r.Enabled, "区域暂停服务")
	nodes := rows[Node](e.tx, "region_id=?", r.ID)
	if a.Building == "" {
		// Legacy orders may still specify a room node directly.
		need(x.Destination != "", "请选择送达地址")
		room := e.node(x.Destination)
		need(room.Kind == "room", "请选择有效的房间地址")
		a.Building, a.Floor, a.Room = room.Building, room.Floor, room.Name
	}
	nodeID := addressNode(a, nodes)
	need(nodeID != "", "该楼栋暂未开通配送，请更换楼栋")
	need(x.Destination == "" || nodeID == x.Destination, "地址已变更，请重新确认房间")
	n := e.node(nodeID)
	need(n.Safe && !n.Blocked, "当前路线无法安全停靠，请稍后再试")
	if a.Floor == "" && n.Kind == "room" {
		a.Floor = n.Floor
	}
	need(x.Count > 0 && x.Count <= 8 && len(x.Note) <= 500, "数量应为 1–8，请检查备注长度")
	o := &Order{ID: id("OH"), RegionID: r.ID, Kind: x.Kind, Destination: n.ID, Address: a.display(), Created: r.Now, Count: x.Count, Source: "客户 H5", Note: x.Note, Size: x.Size, Deadline: r.Now + 1800}
	o.External = o.ID
	switch x.Kind {
	case "food":
		permit(u == nil)
		need(r.Food && regexp.MustCompile("^[0-9]{4}$").MatchString(x.Tail) && regexp.MustCompile("^[a-zA-Z0-9_-]{2,64}$").MatchString(x.External), "请检查服务开关、外部单号与四位尾号")
		owner := get[SysUser](e.tx, x.Owner)
		need(owner.AuthorityId == 3 && owner.Enabled, "请选择有效客户")
		prev := rows[Order](e.tx, "external=?", x.External)
		if len(prev) > 0 {
			permit(prev[0].RegionID == r.ID)
			return &prev[0]
		}
		o.Owner = x.Owner
		o.Tail = x.Tail
		o.External = x.External
		o.Source = "模拟平台"
		o.Deadline = r.Now + 600
		e.allocate(o)
		add(e.tx, o)
		e.state(o, "待装柜")
		food.Report(e, o, "分柜 "+o.Cabinet+" / "+o.Slot)
	case "parcel":
		permit(u != nil && u.AuthorityId == 3)
		need(r.Parcel && len(x.Code) > 0 && len(x.Code) <= 60 && slices.Contains([]string{"小", "中", "大"}, x.Size), "请检查快递开关、取件信息及尺寸")
		p := e.node(x.Point)
		need(p.Kind == "parcel" && !p.Blocked, "取件点无效")
		o.Owner = u.ID
		o.Point = p.ID
		o.Code = x.Code
		o.Price = r.ParcelPrice
		add(e.tx, o)
		e.state(o, "待接单")
	case "waste":
		permit(u != nil && u.AuthorityId == 3)
		need(r.Waste && x.Size != "" && len(x.Size) < 60, "请选择已开放的收运类型")
		o.Owner = u.ID
		o.Price = r.WastePrice
		o.Run = x.Run
		add(e.tx, o)
		e.event(o, "申请", "待确认")
		if o.Run != "" {
			s := e.run(o.Run)
			need(s.Enabled && s.Start > r.Now && s.Used+o.Count <= s.Capacity, "班次已关闭、发车或容量不足")
			need(slices.Contains(strings.Split(s.Stops, ","), scheduleStop(n)), "该班次不经过此地址所在站点")
			s.Used += o.Count
			save(e.tx, s)
			o.Deadline = s.Start + 300
			o.ETA = s.Start
			e.state(o, "已预约")
		} else {
			e.state(o, "待调度")
			o.Reason = "正在匹配运力，可取消或改约下一班"
			save(e.tx, o)
		}
	default:
		need(false, "业务类型错误")
	}
	return o
}
func (e engine) release(o *Order) {
	if o.Cabinet == "" {
		return
	}
	b := e.box(o.Cabinet)
	need(b.Door == "", "请先确认柜门关闭")
	b.Used -= o.Count
	need(b.Used >= 0, "容量异常")
	save(e.tx, b)
}
func (e engine) money(o *Order, status string) {
	if o.Kind != "parcel" {
		return
	}
	if status == "待结算" {
		add(e.tx, &Commission{o.ID, o.RegionID, status, o.Courier, o.Fee, e.r.Now, e.r.Now})
	} else {
		a := get[Commission](e.tx, o.ID)
		if a.Status != "待结算" {
			return
		}
		a.Status = status
		a.Updated = e.r.Now
		save(e.tx, a)
	}
	e.event(o, "佣金", status)
}
func (e engine) action(o *Order, u *SysUser, action string, x Input) any {
	tx := e.tx
	r := e.r
	admin := u.AuthorityId <= 2
	customer := u.AuthorityId == 3 && u.ID == o.Owner
	courier := u.AuthorityId == 4 && u.ID == o.Courier && o.Kind == "parcel"
	terminal := u.AuthorityId == 5 && o.Kind == "food" && x.Cabinet == o.Cabinet
	switch action {
	case "claim":
		permit(u.AuthorityId == 4 && o.Kind == "parcel")
		need(o.Status == "待接单" && r.Enabled, "该任务已被领取或暂停")
		o.Courier = u.ID
		o.Fee = u.Fee
		e.state(o, "已接单")
	case "pickup-confirm":
		permit(courier)
		need(o.Status == "已接单", "订单尚未领取或已取件")
		e.allocate(o)
		o.Code = ""
		e.event(o, "核验", "工作人员核验取件完成")
		e.state(o, "待装柜")
	case "fail", "giveup":
		permit(courier)
		need(o.Status == "已接单", "已取件，需人工介入")
		if action == "fail" {
			e.incident(o, "", "取件失败 "+x.Note)
		}
		o.Courier = 0
		o.Fee = 0
		e.state(o, "待接单")
	case "load-open":
		permit(courier || ((admin || terminal) && o.Kind == "food"))
		need(o.Status == "待装柜" && o.Cabinet != "", "当前不可装柜，请等待重新分柜")
		b := e.box(o.Cabinet)
		need(b.Node == b.Home && b.Door == "" && !b.Disabled && b.Fault == "" && e.route(b.ID) == nil, "柜体忙或异常")
		if o.Kind == "food" {
			need(x.Cabinet == b.ID && o.Tail == x.Tail, "柜体或尾号不匹配")
			same := rows[Order](tx, "cabinet=? and tail=? and status='待装柜'", b.ID, x.Tail)
			need(len(same) == 1 || o.External == x.External, "尾号重复，请输入完整外部单号")
		}
		hardware.Door(e, b, o, true)
	case "load-confirm":
		permit(courier || ((admin || terminal) && o.Kind == "food"))
		need(o.Status == "待装柜", "装柜已处理")
		b := e.box(o.Cabinet)
		need(b.Door == o.ID && b.Fault == "", "未收到开门反馈或设备异常")
		hardware.Door(e, b, o, false)
		if x.Weight <= 0 || x.Weight > 30000 || x.Count != o.Count {
			e.incident(o, b.ID, "称重或装载数量不符，重新核验")
			return map[string]string{"Warning": "装载不符，已关门，请重新核验"}
		}
		e.event(o, "称重", fmt.Sprintf("%dg · %d 件 · mock://%s", x.Weight, x.Count, o.ID))
		o.Loaded = r.Now
		o.Tail = ""
		if courier {
			e.state(o, "已交接")
			e.money(o, "待结算")
		} else {
			e.state(o, "已装柜")
		}
		e.state(o, "待调度")
	case "cancel":
		permit(admin || customer)
		need(slices.Contains([]string{"待接单", "已接单", "已预约", "待装柜"}, o.Status) || o.Kind == "waste" && o.Status == "待调度" && o.Cabinet == "", "已交接或正在执行，无法取消")
		need(o.Kind != "parcel" || o.Status != "待装柜", "已取件，请反馈给工作人员")
		if o.Run != "" {
			s := e.run(o.Run)
			s.Used -= o.Count
			save(tx, s)
		}
		e.release(o)
		o.Code = ""
		o.Tail = ""
		e.state(o, "已取消")
	case "feedback":
		permit(customer)
		need(strings.TrimSpace(x.Note) != "" && len(x.Note) <= 400, "请填写反馈")
		e.incident(o, "", "客户反馈 "+x.Note)
	case "early", "withdraw":
		permit(customer && o.Kind != "waste")
		e.intercept(o, action)
	case "ticket", "collect":
		permit(customer || terminal && o.Status == "到达待取")
		need(o.Status == "到达待取" || o.Status == "等待投放" || o.Status == "提前待取", "尚未安全到达")
		b := e.box(o.Cabinet)
		route := e.route(b.ID)
		need(route != nil && route.Phase == "停靠" && !route.Paused && b.Door == "" && b.Locked && b.Fault == "", "设备未安全停靠")
		bot := e.bot(route.Robot)
		need(e.healthy(bot) && bot.Node == b.Node && e.node(b.Node).Safe && !e.node(b.Node).Blocked && o.Until > r.Now, "停靠已失效")
		t := e.current(route)
		need(t != nil && t.OrderID == o.ID && t.Node == b.Node, "地址或授权不符")
		if action == "ticket" {
			raw := make([]byte, 24)
			_, err := rand.Read(raw)
			check(err)
			token := hex.EncodeToString(raw)
			o.Secret = ticketDigest(token, o, u)
			o.Expiry = r.Now + 25
			save(tx, o)
			return map[string]string{"Token": token}
		}
		need(x.Token != "" && o.Expiry > r.Now && o.Secret == ticketDigest(x.Token, o, u), "授权失效，请重新确认")
		o.Secret = ""
		hardware.Door(e, b, o, true)
		hardware.Door(e, b, o, false)
		if o.Kind == "waste" {
			e.event(o, "投放", fmt.Sprintf("已关盖 · 占用 %d / %d", b.Used, b.Capacity))
			e.state(o, "已收集")
		} else {
			if o.Early != "" {
				o.Early = ""
				o.EarlyState = "提前取件成功"
				e.event(o, "拦截", o.EarlyState)
			}
			e.release(o)
			e.state(o, "已完成")
			e.money(o, "可结算")
		}
		t.Status = "已完成"
		save(tx, t)
		e.finishStop(route)
	case "dispatch", "reassign", "pause", "resume", "takeover", "retry", "redeliver":
		permit(admin)
		e.manual(o, action, x)
	default:
		permit(false)
	}
	return map[string]string{"ID": o.ID, "Status": o.Status}
}

func ticketDigest(token string, o *Order, u *SysUser) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprintf("%s|%s|%s|%s|%d", token, o.ID, o.Cabinet, o.Slot, u.ID))))
}
