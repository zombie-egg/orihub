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
