package main

import (
	"fmt"
	"github.com/flipped-aurora/gin-vue-admin/server/utils"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"os"
	"strings"
	"time"
)

type SysUser struct {
	ID                uint
	Username          string `gorm:"size:48;uniqueIndex"`
	Password          string `json:"-"`
	NickName          string
	AuthorityId       uint
	RegionID, Address string
	Enabled           bool
	Fee               int
	Version           int `json:"-"`
}
type Region struct {
	MapPath                                                                                                     MapPath `gorm:"type:text;serializer:json"`
	MapRevision                                                                                                 uint
	ID                                                                                                          string `gorm:"size:40;primaryKey"`
	Name                                                                                                        string `gorm:"size:64;uniqueIndex"`
	Enabled, Food, Parcel, Waste, Auto                                                                          bool
	Wait, Retries, Batch, Reserve, DistanceWeight, BatteryWeight, UrgencyWeight, ParcelPrice, WastePrice, Cycle int
	Now                                                                                                         int64
	Speed                                                                                                       int
}
type Node struct {
	ID                                            string `gorm:"size:40;primaryKey"`
	RegionID, Name, Building, Floor, Kind, Parent string
	X, Y, Seconds                                 int
	Safe, Blocked                                 bool
}
type Robot struct {
	ID                                  string `gorm:"size:40;primaryKey"`
	RegionID, Node, Status, Fault, Next string
	Battery, Progress                   int
	Heartbeat                           int64
	Disabled                            bool
}
type Cabinet struct {
	ID                                      string `gorm:"size:40;primaryKey"`
	RegionID, Kind, Node, Home, Fault, Door string
	Capacity, Used                          int
	Locked, Clean, Disabled                 bool
}
type Route struct {
	ID                 string `gorm:"size:40;primaryKey"`
	RegionID           string
	Robot              string `gorm:"size:40;uniqueIndex"`
	Cabinet            string `gorm:"size:40;uniqueIndex"`
	Phase, Reason, Run string
	Paused             bool
	Since              int64
}
type Schedule struct {
	ID                                   string `gorm:"size:40;primaryKey"`
	RegionID, Name, Stops, Robot, Status string
	Start                                int64
	Reserve, Capacity, Used, Done        int
	Enabled                              bool
}
type Order struct {
	CancelBy, CancelReason, CancelFrom                                                                           string
	CancelAt                                                                                                     int64
	ID                                                                                                           string `gorm:"size:40;primaryKey"`
	External                                                                                                     string `gorm:"size:80;uniqueIndex"`
	RegionID                                                                                                     string `gorm:"index"`
	Owner, Courier                                                                                               uint
	Kind, Source, Address, Destination, Point, Size, Note, Status, Cabinet, Slot, Run, Reason, Early, EarlyState string
	Code, Tail, Secret                                                                                           string `json:"-"`
	Count, Fee, Price, Attempts                                                                                  int
	Created, Deadline, ETA, Until, Loaded, Expiry                                                                int64
}
type Task struct {
	ID                                             string `gorm:"size:40;primaryKey"`
	RegionID, OrderID, RouteID, Node, Status, Kind string
	Seq                                            int
	ETA                                            int64
}
type Event struct {
	ID                               uint
	RegionID, OrderID, Kind, Message string
	At                               int64
}
type Incident struct {
	ID                                                       uint
	RegionID, OrderID, Device, Reason, Status, Handler, Note string
	At                                                       int64
}
type Commission struct {
	ID               string `gorm:"size:40;primaryKey"`
	RegionID, Status string
	Courier          uint
	Amount           int
	Created, Updated int64
}
type Command struct {
	ID                                              string `gorm:"size:40;primaryKey"`
	RegionID, Device, OrderID, Slot, Action, Status string
	Expires, At                                     int64
}
type Receipt struct {
	ID          string `gorm:"size:120;primaryKey"`
	Result      string `gorm:"type:text"`
	Fingerprint string `gorm:"size:64"`
}
type Audit struct {
	ID                              uint
	RegionID, Actor, Action, Target string
	At                              int64
}
type Lock struct{ ID int }

var db *gorm.DB
var tz, _ = time.LoadLocation("Asia/Shanghai")

func id(prefix string) string {
	return prefix + strings.ToUpper(strings.ReplaceAll(uuid.NewString(), "-", "")[:12])
}
func check(err error) {
	if err != nil {
		panic(err)
	}
}

type problem struct {
	Code int
	Msg  string
}

func need(b bool, msg string) {
	if !b {
		panic(problem{409, msg})
	}
}
func permit(b bool) {
	if !b {
		panic(problem{403, "没有对应区域或操作权限"})
	}
}
func get[T any](tx *gorm.DB, key any) *T {
	var x T
	res := tx.Where("id = ?", key).Limit(1).Find(&x)
	check(res.Error)
	if res.RowsAffected == 0 {
		panic(problem{404, "记录不存在"})
	}
	return &x
}
func rows[T any](tx *gorm.DB, q string, args ...any) []T {
	a := []T{}
	check(tx.Where(q, args...).Find(&a).Error)
	return a
}
func save(tx *gorm.DB, v any)   { check(tx.Save(v).Error) }
func add(tx *gorm.DB, v any)    { check(tx.Create(v).Error) }
func remove(tx *gorm.DB, v any) { check(tx.Delete(v).Error) }
func write(fn func(*gorm.DB)) {
	check(db.Transaction(func(tx *gorm.DB) error {
		var lock Lock
		check(tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&lock, 1).Error)
		fn(tx)
		return nil
	}))
}
func migrate() {
	check(db.AutoMigrate(&SavedAddress{}, &Avatar{}, &Lock{}, &SysUser{}, &Region{}, &Node{}, &Robot{}, &Cabinet{}, &Route{}, &Schedule{}, &Order{}, &Task{}, &Event{}, &Incident{}, &Commission{}, &Command{}, &Receipt{}, &Audit{}))
	check(db.FirstOrCreate(&Lock{1}).Error)
}
func defaults(key, name string) *Region {
	return &Region{ID: key, Name: name, Enabled: true, Food: true, Parcel: true, Waste: true, Auto: true, Wait: 90, Retries: 1, Batch: 12, Reserve: 20, DistanceWeight: 3, BatteryWeight: 2, UrgencyWeight: 4, ParcelPrice: 300, WastePrice: 150, Cycle: 7, Now: time.Now().Unix(), Speed: 1}
}
func seed() {
	if len(rows[Region](db, "1=1")) != 0 {
		return
	}
	passwords := map[string]string{}
	if preview {
		data, err := os.ReadFile("bootstrap.txt")
		check(err)
		seen := map[string]bool{}
		for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
			pair := strings.Fields(line)
			need(len(pair) == 2 && len(pair[1]) >= 20 && len(pair[1]) <= 72 && !seen[pair[1]], "需要独立随机初始密码")
			passwords[pair[0]] = pair[1]
			seen[pair[1]] = true
		}
	}
	write(func(tx *gorm.DB) {
		for i, u := range []struct {
			login, name string
			role        uint
			region      string
		}{
			{"admin", "平台管理员", 1, ""}, {"manager", "三区运营", 2, "R1"}, {"student", "林同学", 3, "R1"}, {"student2", "陈同学", 3, "R2"}, {"courier", "小周", 4, "R1"}, {"courier2", "小张", 4, "R1"}, {"courier3", "小吴", 4, "R2"}, {"terminal", "模拟柜机", 5, "R1"}, {"terminal2", "中心柜机", 5, "R2"}} {
			key := u.region + "-A1"
			if u.role != 3 {
				key = ""
			}
			password := os.Getenv("DEMO_PASSWORD")
			if preview {
				password = passwords[u.login]
			}
			need(password != "", "缺少初始密码")
			add(tx, &SysUser{uint(i + 1), u.login, utils.BcryptHash(password), u.name, u.role, u.region, key, true, 100, 1})
		}
		for i, name := range []string{"生活三区", "双创中心"} {
			key := fmt.Sprint("R", i+1)
			r := defaults(key, name)
			add(tx, r)
			for _, v := range []struct {
				suffix, title, kind, parent string
				x, y                        int
			}{
				{"H", "运力中心", "hub", "", 44, 50}, {"F", "集中装餐点", "food", "H", 14, 28}, {"P", "快递驿站", "parcel", "H", 14, 74}, {"W", "分类收集点", "waste", "H", 45, 86}, {"C", "充电站", "charge", "H", 43, 15}, {"S", "东侧广场", "safe", "H", 66, 50},
				{"A", "一楼大厅", "safe", "S", 68, 20}, {"A1", "301", "room", "A", 87, 14}, {"A2", "502", "room", "A", 87, 33}, {"B", "南门大厅", "safe", "S", 68, 78}, {"B1", "201", "room", "B", 87, 78}} {
				b, f := "", "1"
				if v.suffix[0] == 'A' || v.suffix[0] == 'B' {
					b = string(v.suffix[0]) + "栋"
					if i == 1 {
						b = "创新" + b
					}
					if v.kind == "room" {
						f = v.title[:1]
					}
				}
				p := ""
				if v.parent != "" {
					p = key + "-" + v.parent
				}
				add(tx, &Node{key + "-" + v.suffix, key, v.title, b, f, v.kind, p, v.x, v.y, 8, true, false})
			}
			for j := 1; j <= 4; j++ {
				add(tx, &Robot{ID: fmt.Sprintf("OR-%d0%d", i+1, j), RegionID: key, Node: key + "-H", Status: "空闲", Battery: 100 - j*4, Heartbeat: r.Now})
			}
			for j, k := range []string{"food", "parcel", "waste", "food", "parcel"} {
				h := key + "-" + strings.ToUpper(k[:1])
				add(tx, &Cabinet{ID: fmt.Sprintf("%s-%d0%d", strings.ToUpper(k[:1]), i+1, j+1), RegionID: key, Kind: k, Node: h, Home: h, Capacity: 8, Clean: true})
			}
			t := time.Now().In(tz)
			// Keep isolated test runs away from the fixed shift reservation window.
			if testMode {
				t = t.Add(24 * time.Hour)
			}
			for j, h := range []int{8, 21} {
				start := time.Date(t.Year(), t.Month(), t.Day(), h, 0, 0, 0, tz)
				if start.Before(t) {
					start = start.AddDate(0, 0, 1)
				}
				add(tx, &Schedule{ID: id("S"), RegionID: key, Name: []string{"早班收运", "晚班收运"}[j], Stops: key + "-A," + key + "-B", Robot: fmt.Sprintf("OR-%d04", i+1), Status: "开放预约", Start: start.Unix(), Reserve: 600, Capacity: 8, Enabled: true})
			}
			e := engine{tx, r}
			e.create(Input{Kind: "food", External: "MOCK-" + key + "01", Owner: uint(3 + i), Destination: key + "-A1", Tail: "9527", Count: 1}, nil)
			e.create(Input{Kind: "parcel", Point: key + "-P", Destination: key + "-B1", Code: "DEMO123", Size: "小", Count: 1}, get[SysUser](tx, uint(3+i)))
		}
	})
}
