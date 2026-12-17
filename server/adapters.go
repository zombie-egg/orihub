package main

import "fmt"

type FoodPlatformAdapter interface {
	Receive(engine, Input) *Order
	Report(engine, *Order, string)
	Call(engine, *Order)
}
type MockFoodPlatformAdapter struct{}

var food FoodPlatformAdapter = MockFoodPlatformAdapter{}

func (MockFoodPlatformAdapter) Receive(e engine, x Input) *Order {
	x.Kind = "food"
	return e.create(x, nil)
}
func (MockFoodPlatformAdapter) Report(e engine, o *Order, s string) {
	e.event(o, "模拟回传", s+" · 已应答")
}
func (MockFoodPlatformAdapter) Call(e engine, o *Order) {
	e.event(o, "模拟电话", "已呼叫，平台应答成功")
}

type RobotAdapter interface {
	Move(engine, *Robot, string, int) bool
}
type CabinetAdapter interface {
	Door(engine, *Cabinet, *Order, bool)
	Lock(engine, *Cabinet, *Robot, bool)
}
type ElevatorAdapter interface{ Ride(engine, *Robot, Node) }
type mockDevice struct{}

var hardware mockDevice
var _ RobotAdapter = hardware
var _ CabinetAdapter = hardware
var _ ElevatorAdapter = hardware

func (e engine) command(device string, o *Order, action string, feedback func()) {
	c := &Command{ID: id("CMD"), RegionID: e.r.ID, Device: device, Action: action, Status: "已接收", At: e.r.Now, Expires: e.r.Now + 20}
	if o != nil {
		c.OrderID = o.ID
		c.Slot = o.Slot
	}
	add(e.tx, c)
	need(c.Expires > e.r.Now, "设备指令超时")
	feedback()
	c.Status = "反馈确认"
	save(e.tx, c)
	e.event(o, "设备反馈", device+" · "+action+" · 已确认")
	c.Status = "成功"
	save(e.tx, c)
}
func (mockDevice) Door(e engine, b *Cabinet, o *Order, open bool) {
	action := "关门"
	if open {
		action = "开门"
	}
	e.command(b.ID, o, action+" "+o.Slot, func() {
		if open {
			need(b.Door == "", "门未关闭")
			b.Door = o.ID
		} else {
			need(b.Door == o.ID, "门磁不匹配")
			b.Door = ""
		}
		save(e.tx, b)
	})
}
func (mockDevice) Lock(e engine, c *Cabinet, b *Robot, on bool) {
	a := "归还解锁"
	if on {
		a = "接柜锁紧"
	}
	e.command(c.ID, nil, a+" · "+b.ID, func() {
		need(c.Node == b.Node && c.Fault == "" && c.Door == "", "无法安全锁止")
		c.Locked = on
		save(e.tx, c)
	})
}
func (mockDevice) Ride(e engine, b *Robot, n Node) {
	e.command(b.ID, nil, "乘梯至 "+n.Floor+" 层", func() { need(b.Fault == "", "电梯异常") })
}
func (mockDevice) Move(e engine, b *Robot, to string, dt int) bool {
	if b.Node == to {
		return true
	}
	g := e.graph()
	path, _ := g.path(b.Node, to)
	if len(path) == 0 {
		b.Fault = "路线受阻"
		save(e.tx, b)
		e.incident(nil, b.ID, b.Fault)
		return false
	}
	n := g[path[0]]
	from := g[b.Node]
	if b.Next != n.ID {
		b.Next = n.ID
		b.Progress = 0
		e.command(b.ID, nil, "导航至 "+n.Name, func() {})
	}
	b.Progress += dt
	if b.Progress >= edge(from, n) {
		if n.Floor != from.Floor {
			hardware.Ride(e, b, n)
		}
		b.Node = n.ID
		b.Next = ""
		b.Progress = 0
		b.Battery--
		e.event(nil, "遥测", fmt.Sprintf("%s · %s · %d%%", b.ID, n.Name, b.Battery))
	}
	save(e.tx, b)
	return b.Node == to
}
