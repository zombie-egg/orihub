package main

import (
	"fmt"
	"github.com/flipped-aurora/gin-vue-admin/server/model/common/request"
	"github.com/flipped-aurora/gin-vue-admin/server/model/common/response"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"strings"
	"time"
)

func scope(tx *gorm.DB, u *SysUser, region string) *gorm.DB {
	if u.AuthorityId != 1 && u.AuthorityId != 3 {
		if region != "" {
			permit(region == u.RegionID)
		}
		region = u.RegionID
	}
	switch u.AuthorityId {
	case 3:
		tx = tx.Where("owner=?", u.ID)
	case 4:
		tx = tx.Where("kind='parcel' and (courier=? or status='待接单')", u.ID)
	case 5:
		tx = tx.Where("kind='food' and status in ('待装柜','到达待取')")
	}
	if region != "" {
		tx = tx.Where("region_id=?", region)
	}
	return tx
}
func orderView(tx *gorm.DB, u *SysUser, o Order, detail bool) gin.H {
	result := gin.H{}
	if u.AuthorityId <= 3 {
		result["CanCancel"] = o.canCancel()
	}
	if u.AuthorityId == 4 {
		o.Reason = ""
		o.CancelReason = ""
		if o.Courier != u.ID {
			o.Fee = u.Fee
			o.Note = ""
		} else if o.Status == "已接单" {
			result["PickupCode"] = o.Code
		}
		o.Address = strings.Split(o.Address, " ")[0]
		o.Destination = ""
		o.Owner = 0
	}
	if u.AuthorityId == 5 {
		o.Address = ""
		o.Owner = 0
		o.Destination = ""
		o.Note = ""
	}
	if u.AuthorityId == 3 {
		o.Courier = 0
		o.Fee = 0
	}
	result["Order"] = o
	if detail && u.AuthorityId != 5 {
		q := tx.Order("id desc")
		if u.AuthorityId > 2 {
			q = q.Where("kind not in ('佣金','内部记账','模拟回传','异常')")
		}
		result["Events"] = rows[Event](q, "order_id=?", o.ID)
	}
	if o.Cabinet != "" && o.Status != "已完成" && o.Status != "已取消" && o.Status != "已退回" && u.AuthorityId != 5 {
		c := get[Cabinet](tx, o.Cabinet)
		result["Node"] = get[Node](tx, c.Node)
		result["DoorOpen"] = c.Door == o.ID
		if c.Door != "" {
			result["CanCancel"] = false
		}
		if routes := rows[Route](tx, "cabinet=?", c.ID); len(routes) > 0 {
			r := routes[0]
			b := get[Robot](tx, r.Robot)
			if u.AuthorityId <= 2 {
				result["Robot"] = b.ID
				result["Phase"] = r.Phase
			}
			if c.Locked {
				result["Robot"] = b.ID
				result["Phase"] = b.Status
			}
		}
	}
	return result
}
func snapshot(tx *gorm.DB, u *SysUser, region string) gin.H {
	admin := u.AuthorityId <= 2
	if u.AuthorityId != 1 && u.AuthorityId != 3 {
		if region != "" {
			permit(region == u.RegionID)
		}
		region = u.RegionID
	}
	data := gin.H{"User": u, "Avatar": avatarInfo(tx, u, false)}
	allowed := "1=1"
	var bind []any
	if u.AuthorityId == 3 {
		allowed = "enabled=1"
	} else if u.AuthorityId > 1 {
		allowed = "id=?"
		bind = []any{u.RegionID}
	}
	data["Regions"] = rows[Region](tx.Order("id"), allowed, bind...)
	q := "1=1"
	var args []any
	if region != "" {
		q = "region_id=?"
		args = []any{region}
	}
	if u.AuthorityId == 3 {
		q += " and region_id in (select id from regions where enabled=1)"
	}
	nodes := rows[Node](tx.Order("id"), q, args...)
	data["Nodes"] = nodes
	if admin || u.AuthorityId == 3 {
		data["ServiceBuildings"] = serviceBuildings(nodes)
	}
	if u.AuthorityId == 3 {
		regions := serviceRegions(tx)
		open := []string{}
		for _, r := range regions {
			open = append(open, r.ID)
		}
		data["ServiceRegions"] = open
		data["Addresses"] = book(tx, u, regions, nodes)
	}
	orders := rows[Order](scope(tx.Order("created desc,id"), u, region), "1=1")
	views := []gin.H{}
	for _, o := range orders {
		views = append(views, orderView(tx, u, o, false))
	}
	data["Orders"] = views
	if admin || u.AuthorityId == 3 {
		runs := rows[Schedule](tx.Order("start"), q, args...)
		data["Schedules"] = runs
		live := gin.H{}
		estimates := map[string]map[string]int64{}
		for _, s := range runs {
			e := engine{tx, get[Region](tx, s.RegionID)}
			estimates[s.ID] = e.timetable(s)
			if s.Status == "收运中" {
				b := get[Robot](tx, s.Robot)
				live[s.ID] = b.Node
			}
		}
		data["Live"] = live
		data["Estimates"] = estimates
	}
	if admin {
		data["Robots"] = rows[Robot](tx.Order("id"), q, args...)
		data["Cabinets"] = rows[Cabinet](tx.Order("id"), q, args...)
		data["Routes"] = rows[Route](tx, q, args...)
		data["Tasks"] = rows[Task](tx.Order("seq").Where("status in ('计划','停靠')"), q, args...)
		data["Incidents"] = rows[Incident](tx.Order("id desc"), q, args...)
		data["Logs"] = rows[Event](tx.Order("id desc").Limit(100), q, args...)
		data["Audits"] = rows[Audit](tx.Order("id desc").Limit(100), q, args...)
		data["Commands"] = rows[Command](tx.Order("at desc").Limit(60), q, args...)
		data["Staff"] = rows[SysUser](tx.Order("id").Where("authority_id in (2,4)"), q, args...)
		data["Customers"] = rows[SysUser](tx.Select("id,nick_name").Where("authority_id=3 and enabled=1"), q, args...)
		stats := []gin.H{}
		for _, r := range data["Regions"].([]Region) {
			if region != "" && region != r.ID {
				continue
			}
			t := time.Unix(r.Now, 0).In(tz)
			start := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, tz).Unix()
			var summary struct{ Today, Food, Parcel, Waste, Pending, Active int }
			check(tx.Raw("SELECT count(if(created>=?,1,null)) today,count(if(kind='food' and created>=?,1,null)) food,count(if(kind='parcel' and created>=?,1,null)) parcel,count(if(kind='waste' and created>=?,1,null)) waste,count(if(status='待调度',1,null)) pending,count(if(status not in ('已退回','已完成'),1,null)) active FROM orders WHERE region_id=? and status<>'已取消'", start, start, start, start, r.ID).Scan(&summary).Error)
			stats = append(stats, gin.H{"RegionID": r.ID, "Stats": summary})
		}
		data["Stats"] = stats
	}
	if admin || u.AuthorityId == 4 {
		f := tx.Order("created desc")
		if !admin {
			f = f.Where("courier=?", u.ID)
		}
		data["Finance"] = rows[Commission](f, q, args...)
	}
	return data
}
func read(c *gin.Context, tx *gorm.DB, u *SysUser) any {
	reg := c.Query("region")
	key := c.Param("id")
	if key != "" {
		o := get[Order](tx, key)
		permit(len(rows[Order](scope(tx, u, reg), "id=?", key)) == 1)
		return orderView(tx, u, *o, true)
	}
	resource := c.Param("resource")
	if resource == "orders" || resource == "tasks" {
		var p request.PageInfo
		check(c.ShouldBindQuery(&p))
		var total int64
		q := scope(tx.Model(&Order{}), u, reg)
		if p.Keyword != "" {
			q = q.Where("id like ?", "%"+p.Keyword+"%")
		}
		for _, k := range []string{"status", "kind"} {
			if v := c.Query(k); v != "" {
				q = q.Where(k+"=?", v)
			}
		}
		check(q.Count(&total).Error)
		data := []gin.H{}
		for _, o := range rows[Order](q.Order("created desc").Scopes(p.Paginate()), "1=1") {
			data = append(data, orderView(tx, u, o, false))
		}
		return response.PageResult{List: data, Total: total, Page: p.Page, PageSize: p.PageSize}
	}
	d := snapshot(tx, u, reg)
	if resource == "snapshot" {
		return d
	}
	for k, v := range d {
		if strings.EqualFold(k, resource) || k == "Finance" && resource == "commissions" {
			return v
		}
	}
	panic(problem{404, fmt.Sprint("不存在的资源 ", resource)})
}

// Static station estimates are replaced by the active route when available.
func (e engine) timetable(s Schedule) map[string]int64 {
	times := map[string]int64{}
	g := e.graph()
	boxes := rows[Cabinet](e.tx.Order("id").Limit(1), "region_id=? and kind='waste' and disabled=0", s.RegionID)
	if len(boxes) == 0 {
		return times
	}
	pos := boxes[0].Home
	_, approach := g.path(get[Robot](e.tx, s.Robot).Node, pos)
	eta := s.Start + int64(approach+1)
	for _, n := range strings.Split(s.Stops, ",") {
		_, d := g.path(pos, n)
		if d >= 999999 || approach >= 999999 {
			break
		}
		eta += int64(d)
		times[n] = eta
		eta += int64(e.r.Wait)
		pos = n
	}
	for _, rt := range rows[Route](e.tx, "run=?", s.ID) {
		for _, t := range e.tasks(&rt) {
			times[t.Node] = t.ETA
		}
	}
	return times
}
