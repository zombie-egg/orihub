package main

import "testing"

func TestTopology(t *testing.T) {
	g := graph{"H": {ID: "H"}, "S": {ID: "S", Parent: "H", Seconds: 7}, "A": {ID: "A", Parent: "S", Seconds: 8}, "B": {ID: "B", Parent: "H", Seconds: 10}}
	p, d := g.path("A", "B")
	if d != 25 || len(p) != 3 || p[0] != "S" || p[2] != "B" {
		t.Fatalf("path %v, duration %d", p, d)
	}
	n := g["S"]
	n.Blocked = true
	g["S"] = n
	if p, _ := g.path("B", "A"); p != nil {
		t.Error("blocked route")
	}
	if _, d := g.path("A", "A"); d != 0 {
		t.Error("same stop")
	}
}
func TestTelemetryGate(t *testing.T) {
	e := engine{r: &Region{ID: "R1", Now: 60}}
	for _, v := range []Robot{{RegionID: "R2", Heartbeat: 60}, {RegionID: "R1", Heartbeat: 1}, {RegionID: "R1", Heartbeat: 60, Disabled: true}, {RegionID: "R1", Heartbeat: 60, Fault: "离线"}} {
		if e.healthy(&v) {
			t.Errorf("unsafe robot: %v", v)
		}
	}
	if !e.healthy(&Robot{RegionID: "R1", Heartbeat: 60}) {
		t.Error("healthy robot rejected")
	}
}

func TestBuildingCoverage(t *testing.T) {
	hall := Node{ID: "H", RegionID: "R", Kind: "safe", Building: "A栋", Safe: true, Floor: "1", Seconds: 8}
	room := Node{ID: "301", RegionID: "R", Kind: "room", Building: "A栋", Safe: true, Floor: "3", Name: "301", Parent: "H"}
	upper := hall
	upper.ID, upper.Floor = "U", "9"
	a := SavedAddress{RegionID: "R", Building: "a 栋", Room: "908"}
	if addressNode(a, []Node{hall}) != hall.ID {
		t.Fatal("a building with no room nodes should serve all rooms")
	}
	nodes := []Node{upper, room, hall}
	if len(serviceBuildings(nodes)["R"]) != 1 {
		t.Fatal("multiple stops must list one building")
	}
	for _, test := range []struct{ region, building, floor, room, want string }{
		{"R", "A栋", "9", "908", "U"},
		{"R", "A栋", "", "908", "H"},
		{"R", "A栋", "", "301", "301"},
		{"R", "A栋", "9", "301", "U"},
		{"R", "B栋", "3", "301", ""},
		{"other", "A栋", "3", "301", ""},
	} {
		addr := SavedAddress{RegionID: test.region, Building: test.building, Floor: test.floor, Room: test.room}
		if got := addressNode(addr, nodes); got != test.want {
			t.Errorf("address %+v routed to %q, want %q", addr, got, test.want)
		}
	}
	if scheduleStop(&room) != hall.ID || scheduleStop(&hall) != hall.ID || indoorSeconds(Task{Kind: "班次"}, hall) != 0 || indoorSeconds(Task{Kind: "到门"}, hall) != 8 {
		t.Fatal("scheduled and indoor routes must differ")
	}
	hall.Blocked = true
	a.Room = "301"
	if addressNode(a, []Node{hall, room}) != "" {
		t.Fatal("a closed building should not serve listed rooms")
	}
}
