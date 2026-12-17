package main

import "strings"

// A robot travelling to collect waste is still empty for this order.
// A parcel, however, is already in the courier's custody at pickup-confirm.
func (o Order) canCancel() bool {
	if o.Loaded != 0 {
		return false
	}
	switch o.Kind {
	case "waste":
		switch o.Status {
		case "已预约", "待调度", "接柜中", "收运中", "等待投放":
			return true
		}
	case "parcel":
		return o.Status == "待接单" || o.Status == "已接单"
	case "food":
		return o.Status == "待装柜"
	}
	return false
}

func (e engine) markCancelled(o *Order, by, reason string) {
	o.CancelBy, o.CancelReason, o.CancelFrom, o.CancelAt = by, reason, o.Status, e.r.Now
	o.Code, o.Tail, o.Secret = "", "", ""
	o.Until, o.Expiry, o.ETA = 0, 0, 0
	e.state(o, "已取消")
	e.event(o, "取消", by+"取消 · "+o.CancelFrom+" → 已取消")
}

func (e engine) cancelOrder(o *Order, by, reason string) {
	need(o.canCancel(), "订单已交接、开始运输或已结束，无法取消")
	reason = strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(reason, "\r", " "), "\n", " "))
	need(reason != "" && reason != "其他", "请选择或填写取消原因")
	reason = field(reason, 120, true)
	if o.Run != "" {
		s := e.run(o.Run)
		need(s.Used >= o.Count, "班次容量异常")
		s.Used -= o.Count
		save(e.tx, s)
	}
	e.release(o)
	if o.Kind == "waste" && o.Cabinet != "" {
		e.withdrawCollection(o)
	}
	e.markCancelled(o, by, reason)
}

// Keep unrelated orders and public timetable stops intact. If the robot is
// already carrying the module, return it through the normal safety checks.
func (e engine) withdrawCollection(o *Order) {
	route := e.route(o.Cabinet)
	need(route != nil && route.Run == o.Run, "收运路线已变更，请刷新重试")
	tasks := e.tasks(route)
	var target *Task
	for i := range tasks {
		if tasks[i].OrderID == o.ID {
			target = &tasks[i]
			break
		}
	}
	need(target != nil, "收运任务已变更，请刷新重试")
	current := target.ID == tasks[0].ID
	target.Status = "已撤销"
	save(e.tx, target)
	if route.Run != "" {
		// Retain the last stop for this station even with no reservations.
		other := false
		for _, t := range tasks {
			if t.ID != target.ID && t.Node == target.Node {
				other = true
				break
			}
		}
		if !other {
			status := "计划"
			if current && route.Phase == "停靠" {
				status = "停靠"
			}
			add(e.tx, &Task{ID: id("T"), RegionID: o.RegionID, RouteID: route.ID, Node: target.Node, Kind: "固定停靠", Status: status, Seq: target.Seq, ETA: target.ETA})
			e.replan(route)
			return
		}
	}
	if !current {
		e.replan(route)
		return
	}
	b := e.bot(route.Robot)
	if len(tasks) == 1 {
		if !moving(route) {
			if !route.Paused {
				e.releaseUncollectedModule(route, b, e.box(route.Cabinet))
			}
			return
		}
		route.Phase = "归还中"
	} else if route.Phase == "楼内配送" || route.Phase == "停靠" {
		route.Phase = "配送中"
	} else {
		e.replan(route)
		return
	}
	route.Since = e.r.Now
	if !route.Paused {
		b.Status = route.Phase
		save(e.tx, b)
	}
	save(e.tx, route)
	e.replan(route)
}

// With no collection tasks and the module still at home, cancel the pickup.
// For a paused route this runs only after an operator has cleared the pause.
func (e engine) releaseUncollectedModule(route *Route, b *Robot, c *Cabinet) bool {
	if c.Locked || c.Node != c.Home || c.Used != 0 {
		return false
	}
	b.Status = "空闲"
	b.Next, b.Progress = "", 0
	save(e.tx, b)
	remove(e.tx, route)
	return true
}
