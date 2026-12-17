package main

import (
	"gorm.io/gorm"
	"math"
	"strings"
	"unicode"
	"unicode/utf8"
)

const outside = "机器人暂未部署该区域，敬请期待"

type SavedAddress struct {
	ID                                     string `gorm:"size:40;primaryKey"`
	Owner                                  uint   `gorm:"index" json:"-"`
	RegionID, Building, Floor, Room, Place string
	Pin                                    MapPath `gorm:"type:text;serializer:json"`
	Selected                               bool
}
type addressView struct {
	SavedAddress
	Available   bool
	Destination string
}

func field(value string, limit int, required bool) string {
	v := strings.TrimSpace(value)
	need(!required || v != "", "请填写完整信息")
	need(utf8.RuneCountInString(v) <= limit && strings.IndexFunc(v, unicode.IsControl) < 0, "请检查内容长度或特殊字符")
	return v
}

// A pin identifies a site, not a service radius. Polygons include their edges.
func containsPoint(path MapPath, p []float64) bool {
	if len(path) == 1 {
		return math.Hypot(path[0][0]-p[0], path[0][1]-p[1]) < 0.000001
	}
	inside := false
	for i, a := range path {
		b := path[(i+1)%len(path)]
		if math.Abs(orient(a, b, p)) < 1e-13 && p[0] >= min(a[0], b[0]) && p[0] <= max(a[0], b[0]) && p[1] >= min(a[1], b[1]) && p[1] <= max(a[1], b[1]) {
			return true
		}
		if (a[1] > p[1]) != (b[1] > p[1]) && p[0] < (b[0]-a[0])*(p[1]-a[1])/(b[1]-a[1])+a[0] {
			inside = !inside
		}
	}
	return inside
}
func serviceRegions(tx *gorm.DB) []Region {
	return rows[Region](tx.Order("id"), "enabled=1 AND (food=1 OR parcel=1 OR waste=1) AND EXISTS (SELECT 1 FROM robots WHERE robots.region_id=regions.id AND robots.disabled=0)")
}
func inService(regions []Region, a SavedAddress) bool {
	for _, r := range regions {
		if r.ID == a.RegionID && (len(a.Pin) == 0 || containsPoint(r.MapPath, a.Pin[0])) {
			return true
		}
	}
	return false
}

// A building's safe stop serves all its rooms. Only an exact match may
// replace the building stop with a more detailed route.
func buildingKey(name string) string {
	return strings.ToLower(strings.Join(strings.Fields(name), ""))
}

func buildingStop(n Node) bool {
	return n.Kind == "safe" && n.Safe && !n.Blocked && buildingKey(n.Building) != ""
}

func serviceBuildings(nodes []Node) map[string][]string {
	result := map[string][]string{}
	seen := map[string]bool{}
	for _, n := range nodes {
		if !buildingStop(n) {
			continue
		}
		key := n.RegionID + "\x00" + buildingKey(n.Building)
		if !seen[key] {
			result[n.RegionID] = append(result[n.RegionID], strings.TrimSpace(n.Building))
			seen[key] = true
		}
	}
	return result
}

func addressNode(a SavedAddress, nodes []Node) string {
	var stop Node
	key := buildingKey(a.Building)
	exact := ""
	count := 0
	for _, n := range nodes {
		if n.RegionID != a.RegionID || buildingKey(n.Building) != key {
			continue
		}
		if buildingStop(n) {
			// Stable across snapshots and checkout, even if the database order changes.
			sameFloor := a.Floor != "" && n.Floor == a.Floor
			bestFloor := a.Floor != "" && stop.Floor == a.Floor
			if stop.ID == "" || (sameFloor && !bestFloor) || (sameFloor == bestFloor && n.ID < stop.ID) {
				stop = n
			}
		}
		if n.Kind == "room" && (a.Floor == "" || n.Floor == a.Floor) && strings.EqualFold(strings.TrimSpace(n.Name), a.Room) {
			count++
			exact = n.ID
		}
	}
	if stop.ID == "" {
		return ""
	}
	if count == 1 {
		return exact
	}
	return stop.ID
}

func scheduleStop(n *Node) string {
	if n.Kind == "safe" {
		return n.ID
	}
	return n.Parent
}

func (a *SavedAddress) normalizeUnit() {
	a.Building = field(a.Building, 40, true)
	a.Room = field(a.Room, 40, true)
	a.Floor = strings.TrimSuffix(field(a.Floor, 12, false), "层")
}

func (a SavedAddress) display() string {
	parts := []string{a.Building}
	if a.Floor != "" {
		parts = append(parts, a.Floor+"层")
	}
	return strings.Join(append(parts, a.Room), " ")
}
func book(tx *gorm.DB, u *SysUser, regions []Region, nodes []Node) []addressView {
	items := []addressView{}
	for _, a := range rows[SavedAddress](tx.Order("selected desc,id"), "owner=?", u.ID) {
		items = append(items, addressView{a, inService(regions, a), addressNode(a, nodes)})
	}
	return items
}
func importAddresses() {
	write(func(tx *gorm.DB) {
		for _, u := range rows[SysUser](tx, "authority_id=3 AND address <> '' AND NOT EXISTS (SELECT 1 FROM saved_addresses WHERE owner=sys_users.id)") {
			for _, n := range rows[Node](tx, "id=? AND region_id=? AND kind='room'", u.Address, u.RegionID) {
				add(tx, &SavedAddress{ID: id("AD"), Owner: u.ID, RegionID: n.RegionID, Building: n.Building, Floor: n.Floor, Room: n.Name, Selected: true})
			}
		}
	})
}
func ownAddress(tx *gorm.DB, u *SysUser, key string) SavedAddress {
	found := rows[SavedAddress](tx, "id=? AND owner=?", key, u.ID)
	permit(len(found) == 1)
	return found[0]
}
func selectAddress(tx *gorm.DB, u *SysUser, a SavedAddress) {
	check(tx.Model(&SavedAddress{}).Where("owner=? AND selected=1", u.ID).Update("selected", false).Error)
	u.Address = ""
	if a.ID != "" {
		a.Selected = true
		save(tx, &a)
		u.RegionID = a.RegionID
		u.Address = addressNode(a, rows[Node](tx, "region_id=?", a.RegionID))
	}
	save(tx, u)
}
func addressAction(tx *gorm.DB, u *SysUser, action string, x Input) any {
	permit(u.AuthorityId == 3)
	regions := serviceRegions(tx)
	if action == "address-delete" {
		a := ownAddress(tx, u, x.ID)
		remove(tx, &a)
		if a.Selected {
			var next SavedAddress
			for _, other := range rows[SavedAddress](tx.Order("id"), "owner=?", u.ID) {
				if inService(regions, other) {
					next = other
					break
				}
			}
			selectAddress(tx, u, next)
		}
		return true
	}
	if action == "address-select" {
		a := ownAddress(tx, u, x.ID)
		need(inService(regions, a), outside)
		selectAddress(tx, u, a)
		return true
	}
	permit(action == "address" || action == "locate")
	a := x.Address
	need(len(a.Pin) <= 1, "请选择一个地址")
	validateMapPath(a.Pin)
	if action == "locate" {
		need(len(a.Pin) == 1, "请在地图上选点")
		for _, r := range regions {
			if containsPoint(r.MapPath, a.Pin[0]) {
				return r.ID
			}
		}
		return ""
	}
	if a.ID != "" {
		a.ID = ownAddress(tx, u, a.ID).ID
	}
	if x.Destination != "" && a.ID == "" {
		n := get[Node](tx, x.Destination)
		need(n.RegionID == x.RegionID && n.Kind == "room" && n.Safe && !n.Blocked, "请选择有效的地址节点")
		a = SavedAddress{RegionID: n.RegionID, Building: n.Building, Room: n.Name, Floor: n.Floor}
	}
	need(inService(regions, a), outside)
	a.Owner = u.ID
	a.normalizeUnit()
	a.Place = field(a.Place, 100, false)
	for _, other := range rows[SavedAddress](tx, "owner=? AND region_id=?", u.ID, a.RegionID) {
		if buildingKey(other.Building) == buildingKey(a.Building) && other.Floor == a.Floor && strings.EqualFold(other.Room, a.Room) && other.Place == a.Place && other.ID != a.ID {
			if x.Destination != "" {
				a.ID = other.ID
				break
			}
			need(false, "地址已存在，请直接选择")
		}
	}
	if a.ID == "" {
		a.ID = id("AD")
	}
	selectAddress(tx, u, a)
	return a.ID
}
