package main

import (
	"fmt"
	"slices"
	"sort"
	"strings"
)

type graph map[string]Node

func (e engine) graph() graph {
	g := graph{}
	for _, n := range rows[Node](e.tx, "region_id=?", e.r.ID) {
		g[n.ID] = n
	}
	return g
}
func edge(a, b Node) int {
	if a.Parent == b.ID {
		return a.Seconds
	}
	return b.Seconds
}

// The editable topology is a rooted tree. Each pair has at most one simple path.
func (g graph) path(a, b string) ([]string, int) {
	if g[a].ID == "" || g[b].ID == "" || g[a].Blocked || g[b].Blocked {
		return nil, 999999
	}
	q := []string{a}
	seen := map[string]bool{a: true}
	paths := map[string][]string{a: {}}
	cost := map[string]int{}
	for len(q) > 0 {
		cur := q[0]
		q = q[1:]
		if cur == b {
			return paths[cur], cost[cur]
		}
		for k, n := range g {
			if seen[k] || n.Blocked || n.Parent != cur && g[cur].Parent != k {
				continue
			}
			seen[k] = true
			paths[k] = append(slices.Clone(paths[cur]), k)
			cost[k] = cost[cur] + edge(g[cur], n)
			q = append(q, k)
		}
	}
	return nil, 999999
}
func (e engine) healthy(b *Robot) bool {
	return b.RegionID == e.r.ID && !b.Disabled && b.Fault == "" && e.r.Now-b.Heartbeat <= 30
}
func (e engine) current(r *Route) *Task {
	a := rows[Task](e.tx.Order("seq").Limit(1), "route_id=? and status in ('计划','停靠')", r.ID)
	if len(a) == 0 {
		return nil
	}
	return &a[0]
}
func (e engine) tasks(r *Route) []Task {
	return rows[Task](e.tx.Order("seq"), "route_id=? and status in ('计划','停靠')", r.ID)
}
func (e engine) finishStop(r *Route) {
	r.Phase = "配送中"
	r.Since = e.r.Now
	save(e.tx, r)
	e.replan(r)
}

// The indoor leg is simulated without publishing private room numbers in the graph.
func indoorSeconds(task Task, node Node) int {
	if (task.Kind == "到门" || task.Kind == "补送") && node.Kind == "safe" {
		return node.Seconds
	}
	return 0
}
func (e engine) replan(r *Route) {
	g := e.graph()
	start := e.box(r.Cabinet).Node
	eta := e.r.Now
	if r.Phase == "接柜中" {
		b := e.bot(r.Robot)
		_, d := g.path(b.Node, start)
		eta += int64(d + 1)
	}
	for _, t := range e.tasks(r) {
		_, d := g.path(start, t.Node)
		eta += int64(d + indoorSeconds(t, g[t.Node]))
		t.ETA = eta
		save(e.tx, &t)
		if t.OrderID != "" {
			o := get[Order](e.tx, t.OrderID)
			if o.Early == "" || o.Early == t.Node {
				o.ETA = eta
				save(e.tx, o)
			}
		}
		eta += 10
		start = t.Node
	}
}
func (e engine) plan(items []Order, s *Schedule) []Task {
	tasks := []Task{}
	push := func(node, key, kind string) {
		tasks = append(tasks, Task{ID: id("T"), RegionID: e.r.ID, OrderID: key, Node: node, Status: "计划", Kind: kind, Seq: len(tasks) + 1})
	}
	if s != nil {
		for _, n := range strings.Split(s.Stops, ",") {
			empty := true
			for _, o := range items {
				if scheduleStop(e.node(o.Destination)) == n {
					push(n, o.ID, "班次")
					empty = false
				}
			}
			if empty {
				push(n, "", "固定停靠")
			}
		}
	} else {
		g := e.graph()
		sort.SliceStable(items, func(i, j int) bool {
			a, b := g[items[i].Destination], g[items[j].Destination]
			return a.Building+a.Floor < b.Building+b.Floor
		})
		for _, o := range items {
			push(o.Destination, o.ID, "到门")
		}
	}
	return tasks
}
func (e engine) choose(c *Cabinet, tasks []Task, wanted, run string) (*Robot, string) {
	if c.RegionID != e.r.ID || !c.Clean || c.Disabled || c.Fault != "" || c.Door != "" || c.Used > c.Capacity || len(tasks) == 0 {
		return nil, "模块未清洁、不可用、门未关闭或容量不足"
	}
	g := e.graph()
	start := c.Node
	duration, energy := 0, 0
	for _, t := range tasks {
		n := g[t.Node]
		path, d := g.path(start, t.Node)
		if !n.Safe || d >= 999999 || !g[c.Node].Safe || !g[c.Home].Safe {
			return nil, "路线受阻或目标禁止停靠"
		}
		duration += d + e.r.Wait + indoorSeconds(t, n)
		energy += len(path)
		start = t.Node
	}
	path, dist := g.path(start, c.Home)
	if dist >= 999999 {
		return nil, "回站路线不可用"
	}
	duration += dist
	energy += len(path)
	best := -1 << 30
	var pick *Robot
	why := "无空闲底盘，检查心跳、电量与班次预留"
	bots := rows[Robot](e.tx.Order("id"), "region_id=? and status='空闲'", e.r.ID)
	reserved := rows[Schedule](e.tx, "region_id=? and enabled=1 and status not in ('已完成','取消')", e.r.ID)
	for _, b := range bots {
		if wanted != "" && wanted != b.ID || !e.healthy(&b) || b.Next != "" {
			continue
		}
		p, d := g.path(b.Node, c.Node)
		if d >= 999999 || b.Battery <= energy+len(p)+e.r.Reserve {
			continue
		}
		ok := true
		for _, s := range reserved {
			if s.ID != run && s.Robot == b.ID && s.Start-int64(s.Reserve) <= e.r.Now+int64(d+duration) {
				ok = false
			}
		}
		if !ok {
			continue
		}
		score := b.Battery*e.r.BatteryWeight - d*e.r.DistanceWeight - duration + len(bots)
		if score > best {
			best = score
			v := b
			pick = &v
			why = fmt.Sprintf("评分 %d · 接柜 %ds · 电量 %d%% · 区域空闲 %d · 含等待预算 %ds", score, d, b.Battery, len(bots), duration)
		}
	}
	return pick, why
}
func (e engine) dispatch(items []Order, s *Schedule, wanted string, manual bool) bool {
	tx := e.tx
	r := e.r
	var c *Cabinet
	run := ""
	kind := "waste"
	used := 0
	if s != nil {
		run = s.ID
		wanted = s.Robot
	}
	if len(items) > 0 {
		kind = items[0].Kind
	}
	for _, o := range items {
		used += o.Count
	}
	fail := func(msg string) bool {
		if manual {
			need(false, msg)
		}
		for _, o := range items {
			if o.Reason != msg {
				o.Reason = msg
				save(tx, &o)
				e.event(&o, "等待", msg)
			}
		}
		if s != nil && s.Status != "已延误" {
			s.Status = "已延误"
			save(tx, s)
			e.incident(nil, s.Robot, "班次延误 "+s.Name+" · "+msg)
		}
		return false
	}
	if kind == "waste" {
		for _, b := range rows[Cabinet](tx.Order("id"), "region_id=? and kind='waste' and disabled=0 and clean=1 and used=0 and capacity>=? and fault='' and door=''", r.ID, used) {
			if e.route(b.ID) == nil && b.Home == b.Node && !b.Locked {
				c = &b
				break
			}
		}
		if c == nil {
			return fail("等待可用垃圾模块或清洁确认，可改约下一班")
		}
		if s == nil && len(rows[Schedule](tx, "region_id=? and enabled=1 and status in ('开放预约','已延误') and start<=? + reserve", r.ID, r.Now+int64(180+len(items)*r.Wait))) > 0 {
			return fail("为固定班次预留垃圾模块，请排队或预约")
		}
	} else {
		c = e.box(items[0].Cabinet)
		if e.route(c.ID) != nil || c.Node != c.Home || c.Locked || kind != c.Kind {
			return fail("柜体已占用或类型不符")
		}
		for _, o := range items {
			if o.Status != "待调度" || o.Kind != kind || o.Cabinet != c.ID {
				return fail("同柜尚有未完成装载")
			}
		}
	}
	if c.Used > c.Capacity || used > c.Capacity {
		return fail("超出容量")
	}
	tasks := e.plan(items, s)
	bot, why := e.choose(c, tasks, wanted, run)
	if bot == nil {
		return fail(why)
	}
	route := &Route{id("RT"), r.ID, bot.ID, c.ID, "接柜中", why, run, false, r.Now}
	add(tx, route)
	bot.Status = route.Phase
	save(tx, bot)
	if s != nil {
		s.Status = "收运中"
		save(tx, s)
	}
	if kind == "waste" {
		c.Used = used
		save(tx, c)
	}
	for i, o := range items {
		if kind == "waste" {
			o.Cabinet = c.ID
			o.Slot = fmt.Sprint(i + 1)
		}
		e.state(&o, "接柜中")
		e.event(&o, "派单", bot.ID+" · "+why)
	}
	for _, t := range tasks {
		t.RouteID = route.ID
		add(tx, &t)
	}
	e.replan(route)
	return true
}
func (e engine) queue() {
	r := e.r
	tx := e.tx
	if !r.Enabled {
		return
	}
	for _, s := range rows[Schedule](tx.Order("start"), "region_id=? and enabled=1 and status in ('开放预约','已延误') and start<=?", r.ID, r.Now) {
		e.dispatch(rows[Order](tx, "run=? and status='已预约'", s.ID), &s, "", false)
	}
	// Only unladen, closed slots may be released after a batch expires.
	for _, o := range rows[Order](tx, "region_id=? and status='待装柜' and cabinet=''", r.ID) {
		if e.tryAllocate(&o) {
			o.Reason = ""
			save(tx, &o)
			if o.Kind == "food" {
				food.Report(e, &o, "重新分柜 "+o.Cabinet+" / "+o.Slot)
			}
		}
	}
	if !r.Auto {
		return
	}
	pending := rows[Order](tx.Order("created,id"), "region_id=? and status='待调度' and run=''", r.ID)
	priority := func(o Order) int64 { return (r.Now-o.Created)*int64(r.UrgencyWeight) + r.Now - o.Deadline }
	sort.SliceStable(pending, func(i, j int) bool { return priority(pending[i]) > priority(pending[j]) })
	seen := map[string]bool{}
	for _, o := range pending {
		if seen[o.Cabinet] {
			continue
		}
		seen[o.Cabinet] = true
		if o.Kind == "waste" {
			group := []Order{o}
			for _, x := range pending {
				if x.ID != o.ID && x.Kind == "waste" && x.Destination == o.Destination && x.Address == o.Address && x.Count+o.Count <= 8 {
					group = append(group, x)
					break
				}
			}
			if !e.dispatch(group, nil, "", false) && len(group) > 1 {
				e.dispatch([]Order{o}, nil, "", false)
			}
		} else {
			items := e.items(o.Cabinet)
			if len(items) > 1 && e.box(o.Cabinet).Door == "" && r.Now-o.Loaded >= int64(r.Batch) {
				for _, pending := range items {
					if pending.Status != "待装柜" || pending.Loaded != 0 {
						continue
					}
					e.release(&pending)
					pending.Cabinet = ""
					pending.Slot = ""
					pending.Reason = "合单等待到期，等待重新分柜"
					save(tx, &pending)
					e.event(&pending, "分柜", pending.Reason)
				}
				items = e.items(o.Cabinet)
			}
			if len(items) == 1 && r.Now-o.Loaded < int64(r.Batch) && o.Deadline-r.Now > 120 {
				continue
			}
			e.dispatch(items, nil, "", false)
		}
	}
}
func (e engine) intercept(o *Order, action string) {
	tx := e.tx
	r := e.route(o.Cabinet)
	need(r != nil, "未找到执行路线")
	if action == "withdraw" {
		need(o.Early != "" && o.Status != "提前待取", "目前不可撤回")
		check(tx.Model(&Task{}).Where("route_id=? and order_id=? and kind='拦截' and status='计划'", r.ID, o.ID).Update("status", "已撤回").Error)
		o.Early = ""
		o.EarlyState = "已撤回"
		save(tx, o)
		e.event(o, "拦截", "已撤回")
		e.replan(r)
		return
	}
	if o.Early != "" {
		return
	}
	need((o.Status == "配送中" || o.Status == "待补送") && o.EarlyState == "" && !r.Paused && r.Phase == "配送中", "当前不可提前取件，请等待原配送")
	b := e.bot(r.Robot)
	need(e.healthy(b), "设备异常")
	g := e.graph()
	cur := e.current(r)
	need(cur != nil && cur.Kind != "拦截", "已有拦截计划")
	path, _ := g.path(b.Node, cur.Node)
	for _, k := range path {
		n := g[k]
		if n.Kind != "safe" || !n.Safe || n.Blocked || n.Floor != g[b.Node].Floor {
			continue
		}
		_, d := g.path(b.Node, k)
		for _, scheduled := range rows[Schedule](tx, "robot=? and enabled=1 and status in ('开放预约','已延误')", b.ID) {
			need(scheduled.Start-int64(scheduled.Reserve) > e.r.Now+int64((len(e.tasks(r))+1)*e.r.Wait+d+90), "将影响班次预留")
		}
		for _, t := range e.tasks(r) {
			if t.OrderID != "" && t.OrderID != o.ID {
				other := get[Order](tx, t.OrderID)
				need(max(t.ETA, e.r.Now+int64(d))+int64(e.r.Wait) <= other.Deadline, "将影响其他订单时限")
			}
		}
		e.event(o, "拦截", "已申请")
		o.Early = k
		o.EarlyState = "已接受 · " + n.Name
		o.ETA = e.r.Now + int64(d)
		save(tx, o)
		add(tx, &Task{id("T"), o.RegionID, o.ID, r.ID, k, "计划", "拦截", cur.Seq - 1, o.ETA})
		e.event(o, "拦截", o.EarlyState)
		return
	}
	need(false, "前方没有同层安全停靠点，请等待到门")
}
