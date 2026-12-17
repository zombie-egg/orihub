package main

import (
	"fmt"

	"strings"
)

func (e engine) manual(o *Order, a string, x Input) {
	tx := e.tx
	route := e.route(o.Cabinet)
	if a == "dispatch" || a == "retry" && route == nil {
		need(o.Status == "待调度" && route == nil, "请选择待调度订单")
		items := []Order{*o}
		if o.Cabinet != "" {
			items = e.items(o.Cabinet)
		}
		e.dispatch(items, nil, x.Robot, true)
		return
	}
	need(route != nil && o.Status != "已完成" && o.Status != "已取消" && o.Status != "已退回", "订单未执行")
	b := e.bot(route.Robot)
	c := e.box(route.Cabinet)
	if a == "pause" || a == "takeover" {
		route.Paused = true
		b.Status = "暂停"
		if a == "takeover" {
			b.Status = "人工接管"
		}
		save(tx, b)
		save(tx, route)
		e.event(o, "调度", b.Status)
		return
	}
	need(c.Fault == "" && c.Door == "" && c.Clean && !c.Disabled && c.Kind == o.Kind && c.Used <= c.Capacity, "柜体异常，请先处理")
	switch a {
	case "resume", "retry":
		need(e.healthy(b) && b.Battery > e.r.Reserve && (!moving(route) || c.Locked), "请先恢复设备安全条件")
		route.Paused = false
		b.Status = route.Phase
		save(tx, b)
	case "reassign":
		need(route.Run == "" && x.Robot != "" && x.Robot != b.ID && route.Phase != "停靠" && route.Phase != "归还中", "当前不可改派")
		need(!moving(route) || route.Paused && c.Locked && b.Node == c.Node && b.Next == "" && e.node(c.Node).Safe && b.Fault != "离线" && b.Fault != "定位过期", "需在安全点暂停并确认交接")
		next, why := e.choose(c, e.tasks(route), x.Robot, "")
		need(next != nil, why)
		if c.Locked {
			hardware.Lock(e, c, b, false)
		}
		b.Status = "空闲"
		b.Next = ""
		b.Progress = 0
		save(tx, b)
		route.Robot = next.ID
		route.Paused = false
		route.Phase = "接柜中"
		route.Reason = why
		next.Status = route.Phase
		save(tx, next)
		for _, item := range e.items(c.ID) {
			e.event(&item, "改派", b.ID+" → "+next.ID+" · "+why)
		}
	case "redeliver":
		need(o.Status == "待补送" && o.Early == "", "仅支持待补送订单")
		cur := e.current(route)
		need(cur != nil, "无停靠任务")
		check(tx.Model(&Task{}).Where("route_id=? and order_id=? and status='计划'", route.ID, o.ID).Update("seq", cur.Seq+1).Error)
	default:
		permit(false)
	}
	save(tx, route)
	e.event(o, "调度", a+" · "+route.Robot)
	e.replan(route)
}
func moving(r *Route) bool { return r.Phase != "接柜中" && r.Phase != "锁紧确认" }
func (e engine) timeout(route *Route, t *Task, o *Order) {
	tx := e.tx
	o.Secret = ""
	o.Until = 0
	t.Status = "已超时"
	save(tx, t)
	if t.Kind == "拦截" {
		o.Early = ""
		o.EarlyState = "拦截超时，恢复原路线"
		e.event(o, "拦截", o.EarlyState)
		status := "配送中"
		if o.Attempts > 0 {
			status = "待补送"
		}
		e.state(o, status)
	} else {
		o.Attempts++
		if o.Attempts <= e.r.Retries && o.Kind != "waste" {
			e.state(o, "待补送")
			maxSeq := 0
			for _, a := range e.tasks(route) {
				maxSeq = max(maxSeq, a.Seq)
			}
			add(tx, &Task{ID: id("T"), RegionID: o.RegionID, OrderID: o.ID, RouteID: route.ID, Node: o.Destination, Kind: "补送", Seq: maxSeq + 1, Status: "计划"})
		} else {
			e.state(o, "退回中")
			e.incident(o, route.Cabinet, "超时未取或未投放，请人工跟进")
		}
	}
	e.finishStop(route)
}
func (e engine) advance(route *Route, dt int) {
	r := e.r
	tx := e.tx
	b := e.bot(route.Robot)
	c := e.box(route.Cabinet)
	if route.Paused {
		return
	}
	if !e.healthy(b) || b.Battery <= r.Reserve || c.Fault != "" || c.Door != "" || c.Disabled || !c.Clean || moving(route) && !c.Locked {
		route.Paused = true
		b.Status = "安全暂停"
		save(tx, b)
		save(tx, route)
		for _, o := range e.items(c.ID) {
			e.incident(&o, b.ID, "安全暂停 "+b.Fault+c.Fault)
		}
		return
	}
	if !moving(route) && c.Kind == "waste" && route.Run == "" && c.Used == 0 && e.current(route) == nil && e.releaseUncollectedModule(route, b, c) {
		return
	}
	phase := func(p string) { route.Phase = p; route.Since = r.Now; b.Status = p; save(tx, b); save(tx, route) }
	move := func(to string) bool {
		ok := hardware.Move(e, b, to, dt)
		if c.Locked && c.Node != b.Node {
			c.Node = b.Node
			save(tx, c)
		}
		return ok
	}
	switch route.Phase {
	case "接柜中":
		if move(c.Node) {
			phase("锁紧确认")
		}
	case "锁紧确认":
		hardware.Lock(e, c, b, true)
		for _, o := range e.items(c.ID) {
			e.event(&o, "锁紧", c.ID+" · 已确认")
			if o.Status == "接柜中" {
				if o.Kind == "waste" {
					e.state(&o, "收运中")
				} else {
					e.state(&o, "配送中")
				}
			}
		}
		phase("配送中")
		e.replan(route)
	case "配送中", "楼内配送":
		t := e.current(route)
		if t == nil {
			phase("归还中")
			return
		}
		if !move(t.Node) {
			return
		}
		n := e.node(t.Node)
		if !n.Safe || n.Blocked {
			e.incident(nil, b.ID, "禁止停靠")
			route.Paused = true
			save(tx, route)
			return
		}
		indoor := indoorSeconds(*t, *n)
		if indoor > 0 {
			if route.Phase != "楼内配送" {
				phase("楼内配送")
				return
			}
			if r.Now-route.Since < int64(indoor) {
				return
			}
		}
		t.Status = "停靠"
		save(tx, t)
		phase("停靠")
		if t.OrderID == "" {
			return
		}
		o := get[Order](tx, t.OrderID)
		o.ETA = r.Now
		o.Until = r.Now + int64(r.Wait)
		if t.Kind == "拦截" {
			o.EarlyState = "已到达 " + n.Name
			e.event(o, "拦截", o.EarlyState)
			e.state(o, "提前待取")
		} else if o.Kind == "waste" {
			e.state(o, "等待投放")
		} else {
			e.state(o, "到达待取")
			if o.Kind == "food" {
				food.Call(e, o)
			}
		}
		if indoor > 0 {
			e.event(o, "通知", "已到达指定房间")
		} else {
			e.event(o, "通知", "已安全停靠 · "+n.Name)
		}
	case "停靠":
		t := e.current(route)
		if t == nil {
			phase("配送中")
			return
		}
		if t.OrderID == "" {
			if r.Now-route.Since >= int64(r.Wait) {
				t.Status = "已完成"
				save(tx, t)
				phase("配送中")
			}
			return
		}
		o := get[Order](tx, t.OrderID)
		if r.Now >= o.Until {
			e.timeout(route, t, o)
		}
	case "归还中":
		if !move(c.Home) {
			return
		}
		hardware.Lock(e, c, b, false)
		for _, o := range e.items(c.ID) {
			if o.Status == "已收集" {
				e.state(&o, "已完成")
			} else {
				e.state(&o, "已退回")
				e.money(&o, "待审核")
			}
		}
		if route.Run != "" {
			s := e.run(route.Run)
			s.Status = "已完成"
			s.Done = s.Used
			save(tx, s)
		}
		if c.Kind == "waste" {
			c.Clean = c.Used == 0
		} else {
			c.Used = 0
		}
		save(tx, c)
		b.Status = "回充中"
		save(tx, b)
		remove(tx, route)
	}
}
func (e engine) tick(dt int) {
	tx := e.tx
	r := e.r
	r.Now += int64(dt)
	save(tx, r)
	check(tx.Model(&Robot{}).Where("region_id=? and fault not in ('离线','定位过期')", r.ID).Update("heartbeat", r.Now).Error)
	for _, b := range rows[Robot](tx, "region_id=? and disabled=0 and fault='' and (status in ('回充中','充电中') or (status='空闲' and battery<=?))", r.ID, r.Reserve+10) {
		if b.Status == "充电中" {
			b.Battery = min(100, b.Battery+dt*2)
			if b.Battery == 100 {
				b.Status = "空闲"
			}
		} else {
			b.Status = "回充中"
			a := rows[Node](tx, "region_id=? and kind='charge' and blocked=0", r.ID)
			if len(a) == 0 {
				e.incident(nil, b.ID, "缺少充电点")
			} else if hardware.Move(e, &b, a[0].ID, dt) {
				b.Status = "充电中"
			}
		}
		save(tx, &b)
	}
	for _, route := range rows[Route](tx, "region_id=?", r.ID) {
		e.advance(&route, dt)
	}
	for _, o := range rows[Order](tx, "region_id=? and deadline<? and reason='' and "+active, r.ID, r.Now) {
		e.incident(&o, o.Cabinet, "预计超时，等待处理")
	}
	e.queue()
}
func (e engine) fault(x Input) {
	tx := e.tx
	if x.Robot != "" {
		b := e.bot(x.Robot)
		b.Fault = x.Fault
		if b.Fault == "低电量" {
			b.Battery = 10
			if b.Status == "空闲" {
				b.Fault = ""
				b.Status = "回充中"
			}
		}
		if b.Fault == "" && x.Fault == "" {
			b.Heartbeat = e.r.Now
			if b.Battery <= e.r.Reserve {
				b.Battery = 90
			}
		}
		if x.Fault == "定位过期" {
			b.Heartbeat = e.r.Now - 60
		}
		save(tx, b)
		if x.Fault != "" {
			e.incident(nil, b.ID, x.Fault)
		}
	} else {
		c := e.box(x.Cabinet)
		c.Fault = x.Fault
		if x.Fault == "锁紧失败" {
			c.Locked = false
		}
		if x.Fault == "" {
			route := e.route(c.ID)
			if route != nil && moving(route) && !c.Locked {
				hardware.Lock(e, c, e.bot(route.Robot), true)
			}
		}
		save(tx, c)
		if x.Fault != "" {
			e.incident(nil, c.ID, x.Fault)
		}
	}
}
func (e engine) cancelRun(s *Schedule) {
	need(s.Status == "开放预约" || s.Status == "已延误", "执行中的班次不可取消")
	s.Status = "取消"
	s.Enabled = false
	for _, o := range rows[Order](e.tx, "run=? and status='已预约'", s.ID) {
		e.event(&o, "通知", "班次已取消，请重新预约")
		e.markCancelled(&o, "系统", "收运班次已取消")
	}
	s.Used = 0
	save(e.tx, s)
}
func (e engine) config(u *SysUser, a string, x Input) any {
	tx := e.tx
	r := e.r
	switch a {
	case "region-map":
		need(x.Region.MapPath != nil, "缺少地图标注，清空时请传空数组")
		need(x.Region.MapRevision == r.MapRevision, "区域地图已由其他人更新，请重新打开")
		validateMapPath(x.Region.MapPath)
		r.MapPath = x.Region.MapPath
		r.MapRevision++
		save(tx, r)
		return r
	case "region":
		v := x.Region
		need(v.Name != "" && v.Wait > 0 && v.Wait <= 600 && v.Retries >= 0 && v.Retries <= 5 && v.Reserve >= 10 && v.Reserve <= 70 && v.Batch >= 0 && v.Batch <= 300 && v.Cycle > 0 && v.ParcelPrice >= 0 && v.WastePrice >= 0, "请检查区域名称、价格、等待与安全参数")
		if r == nil {
			permit(u.AuthorityId == 1)
			validateMapPath(v.MapPath)
			v.MapRevision = 0
			v.ID = id("R")
			v.Now = defaults("", "").Now
			v.Speed = 1
			add(tx, &v)
			return v
		}
		v.MapPath = r.MapPath
		v.MapRevision = r.MapRevision
		v.ID = r.ID
		v.Speed = r.Speed
		v.Now = r.Now
		if !v.Enabled {
			need(len(rows[Order](tx, "region_id=? and "+active, r.ID))+len(rows[Route](tx, "region_id=?", r.ID)) == 0, "请先完成区域活跃任务")
		}
		save(tx, &v)
		*r = v
	case "topology":
		need(len(x.Nodes) > 0 && len(x.Nodes) <= 200, "限 1–200 个节点")
		seen := map[string]string{}
		for _, v := range x.Nodes {
			need(v.ID != "" && seen[v.ID] == "", "导入标识缺失或重复")
			old := v.ID
			v.ID = ""
			if v.Parent != "" {
				need(seen[v.Parent] != "", "请按父节点在前的顺序导入")
				v.Parent = seen[v.Parent]
			}
			n := e.config(u, "node", Input{Node: v}).(Node)
			seen[old] = n.ID
		}
		return seen
	case "node":
		n := x.Node
		n.RegionID = r.ID
		need(n.Name != "" && n.X >= 0 && n.X <= 100 && n.Y >= 0 && n.Y <= 100 && n.Seconds > 0 && n.Seconds <= 120, "请检查站点名称、坐标和通行秒数")
		need(n.Kind != "" && strings.Contains(",hub,room,food,parcel,waste,safe,charge,", ","+n.Kind+",") && !strings.Contains(n.Kind, ","), "未知节点类型")
		if n.ID == "" {
			n.ID = id("N")
		} else {
			old := e.node(n.ID)
			need(n.Kind == old.Kind && len(rows[Route](tx, "region_id=?", r.ID)) == 0, "运行中不可修改拓扑或改变节点类型")
		}
		if n.Kind == "room" {
			need(buildingKey(n.Building) != "" && n.Floor != "", "请配置楼栋和楼层")
			n.Safe = true
		}
		if n.Parent == "" {
			need(n.Kind == "hub", "请选择上级节点")
		} else {
			for p := n.Parent; p != ""; {
				need(p != n.ID, "路线不能成环")
				p = e.node(p).Parent
			}
		}
		save(tx, &n)
		return n
	case "robot":
		b := x.Bot
		if b.Disabled {
			need(len(rows[Schedule](tx, "robot=? and enabled=1 and status not in ('已完成','取消')", b.ID)) == 0, "请先变更预留该底盘的班次")
		}
		need(b.ID != "" && b.Battery >= 0 && b.Battery <= 100, "请检查编号与电量")
		e.node(b.Node)
		if len(rows[Robot](tx, "id=?", b.ID)) > 0 {
			old := get[Robot](tx, b.ID)
			if old.RegionID != r.ID {
				permit(u.AuthorityId == 1)
				need(len(rows[Schedule](tx, "robot=? and enabled=1 and status not in ('已完成','取消')", b.ID)) == 0 && old.Fault == "", "请先解除预留并恢复设备")
				add(tx, &Audit{RegionID: old.RegionID, Actor: u.Username, Action: "模拟调拨底盘至 " + r.Name, Target: b.ID, At: r.Now})
			}
			need(old.Status == "空闲", "执行中不可变更")
			b.Fault = old.Fault
		} else {
			b.Fault = ""
		}
		b.RegionID = r.ID
		b.Next = ""
		b.Progress = 0
		b.Status = "空闲"
		b.Heartbeat = r.Now
		save(tx, &b)
	case "cabinet":
		c := x.Box
		need(c.Kind == "food" || c.Kind == "parcel" || c.Kind == "waste", "未知柜体类型")
		need(c.ID != "" && c.Capacity > 0 && c.Capacity <= 100 && e.node(c.Home).Kind == c.Kind, "存放站类型不匹配或容量错误")
		c.Clean = true
		c.Fault = ""
		if len(rows[Cabinet](tx, "id=?", c.ID)) > 0 {
			old := get[Cabinet](tx, c.ID)
			if old.RegionID != r.ID {
				permit(u.AuthorityId == 1)
				need(old.Fault == "" && old.Door == "" && !old.Locked && old.Node == old.Home, "仅可调拨空闲柜体")
				add(tx, &Audit{RegionID: old.RegionID, Actor: u.Username, Action: "模拟调拨柜体至 " + r.Name, Target: c.ID, At: r.Now})
			}
			need(old.Used == 0 && old.Clean && old.Kind == c.Kind && len(rows[Route](tx, "cabinet=?", c.ID)) == 0, "柜体在用或类型改变")
			c.Fault = old.Fault
		}
		c.Node = c.Home
		c.RegionID = r.ID
		c.Door = ""
		c.Locked = false
		c.Used = 0
		save(tx, &c)
	case "clean":
		c := e.box(x.Cabinet)
		need(!c.Clean && c.Node == c.Home && c.Kind == "waste" && e.route(c.ID) == nil && c.Door == "", "仅可清洁已回站的垃圾模块")
		c.Clean = true
		c.Used = 0
		save(tx, c)
		e.event(nil, "清洁", c.ID+" 已清运、换袋并清洁")
	case "schedule":
		s := x.Schedule
		s.RegionID = r.ID
		s.Status = "开放预约"
		s.Used = 0
		s.Done = 0
		if s.ID == "" {
			s.ID = id("S")
		} else {
			old := e.run(s.ID)
			need(old.Status == "开放预约" || old.Status == "已延误" || old.Status == "取消", "班次已执行")
			s.Used = old.Used
		}
		if !s.Enabled {
			e.cancelRun(&s)
			break
		}
		need(s.Start > r.Now && s.Capacity >= max(1, s.Used) && s.Reserve > 0 && s.Name != "", "检查班次时间、容量和预留时长")
		need(!e.bot(s.Robot).Disabled, "底盘已禁用")
		need(len(rows[Cabinet](tx, "region_id=? and kind='waste' and disabled=0 and capacity>=?", r.ID, s.Capacity)) > 0, "缺少对应容量的垃圾模块")
		visited := map[string]bool{}
		for _, k := range strings.Split(s.Stops, ",") {
			need(!visited[k], "班次站点重复")
			visited[k] = true
			n := e.node(k)
			need(n.Safe && !n.Blocked && n.Kind == "safe", "请选择可停靠站点")
		}
		need(len(rows[Schedule](tx, "robot=? and id<>? and enabled=1 and status<>'已完成' and abs(start-?) < reserve+?", s.Robot, s.ID, s.Start, s.Reserve)) == 0, "预留时间冲突")
		for _, o := range rows[Order](tx, "run=? and status='已预约'", s.ID) {
			need(strings.Contains(","+s.Stops+",", ","+scheduleStop(e.node(o.Destination))+","), "不可移除有预约的站点")
			o.ETA = s.Start
			o.Deadline = s.Start + 300
			save(tx, &o)
			e.event(&o, "通知", "班次有变更，请查看时刻表")
		}
		save(tx, &s)
	case "staff":
		permit(u.AuthorityId == 1)
		v := x.User
		need((v.AuthorityId == 2 || v.AuthorityId == 4) && v.Fee >= 0 && v.Username != "" && v.NickName != "", "角色或人员信息错误")
		if v.ID == 0 {
			need(len(x.Password) >= 10 && len(x.Password) <= 72, "密码须为 10–72 字节")
			v.Password = hash(x.Password)
		} else {
			old := get[SysUser](tx, v.ID)
			permit(old.AuthorityId == v.AuthorityId)
			if !v.Enabled || r.ID != old.RegionID {
				need(len(rows[Order](tx, "courier=? and status in ('已接单','待装柜')", v.ID)) == 0, "人员尚有未交接任务")
			}
			v.Password = old.Password
			v.Version = old.Version + 1
		}
		v.RegionID = r.ID
		save(tx, &v)
	case "incident":
		i := get[Incident](tx, x.Number)
		permit(i.RegionID == r.ID)
		need(x.Note != "" && x.Handler != "", "请填写处理人及备注")
		i.Note = x.Note
		i.Handler = x.Handler
		i.Status = "处理中"
		if x.Action == "close" {
			i.Status = "已关闭"
		}
		save(tx, i)
	case "finance":
		c := get[Commission](tx, x.ID)
		permit(c.RegionID == r.ID)
		switch x.Action {
		case "approve":
			need(c.Status == "待审核" || c.Status == "待结算" && len(rows[Incident](tx, "order_id=?", c.ID)) > 0, "需要异常交接记录")
			c.Status = "可结算"
		case "settle":
			need(c.Status == "可结算", "尚不可结算")
			c.Status = "已结算"
		case "reverse":
			need(c.Status == "已结算" || c.Status == "待审核", "不可冲正")
			c.Status = "已冲正"
		default:
			permit(false)
		}
		c.Updated = r.Now
		save(tx, c)
		e.event(get[Order](tx, c.ID), "内部记账", c.Status)
	default:
		need(false, fmt.Sprintf("不支持的资源 %s", a))
	}
	return nil
}
