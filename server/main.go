package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/flipped-aurora/gin-vue-admin/server/middleware"
	"github.com/flipped-aurora/gin-vue-admin/server/model/common/response"
	"github.com/flipped-aurora/gin-vue-admin/server/model/system/request"
	"github.com/flipped-aurora/gin-vue-admin/server/utils"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/swaggo/files"
	"github.com/swaggo/gin-swagger"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	_ "time/tzdata"
)

var cache *redis.Client
var ctx = context.Background()
var hash = utils.BcryptHash

type UserService struct{}

// Adapted from GVA v2.8.8 service/system/sys_user.go
func (userService *UserService) Login(u *SysUser) (*SysUser, error) {
	var user SysUser
	err := db.Where("username = ?", u.Username).First(&user).Error
	if err == nil && user.Enabled && utils.BcryptCheck(u.Password, user.Password) {
		return &user, nil
	}
	return nil, errors.New("账号或密码错误，或账号尚未审核")
}
func body(c *gin.Context) Input {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 131072)
	var x Input
	if c.ShouldBindJSON(&x) != nil {
		panic(problem{400, "请求字段格式错误"})
	}
	return x
}
func login(c *gin.Context) {
	x := body(c)
	ip := c.ClientIP()
	if preview && c.GetHeader("X-Real-IP") != "" {
		ip = c.GetHeader("X-Real-IP")
	}
	key := "oh:login:" + ip
	n, err := cache.Incr(ctx, key).Result()
	check(err)
	if n == 1 {
		check(cache.Expire(ctx, key, time.Minute).Err())
	}
	need(n <= 90, "请求过于频繁")
	u, err := new(UserService).Login(&SysUser{Username: x.Username, Password: x.Password})
	if err != nil {
		response.NoAuth(err.Error(), c)
		return
	}
	if x.Kind != "" {
		permit(x.Kind == []string{"", "admin", "admin", "app", "courier", "device"}[u.AuthorityId])
	}
	j := utils.NewJWT()
	cl := j.CreateClaims(request.BaseClaims{ID: u.ID, Username: u.Username, NickName: u.NickName, AuthorityId: u.AuthorityId, UUID: uuid.New()})
	token, err := j.CreateToken(cl)
	check(err)
	check(cache.Set(ctx, "oh:"+cl.UUID.String(), u.Version, 12*time.Hour).Err())
	response.OkWithData(gin.H{"Token": token, "User": u}, c)
}
func auth(c *gin.Context) {
	cl, err := utils.NewJWT().ParseToken(c.GetHeader("x-token"))
	if err != nil {
		response.NoAuth("请先登录", c)
		c.Abort()
		return
	}
	key := "oh:" + cl.UUID.String()
	u := get[SysUser](db, cl.BaseClaims.ID)
	v, err := cache.Get(ctx, key).Int()
	if err != nil || !u.Enabled || u.Version != v || u.AuthorityId != cl.AuthorityId {
		response.NoAuth("会话已失效", c)
		c.Abort()
		return
	}
	c.Set("session", key)
	c.Set("user", u)
	c.Set("authority", int(u.AuthorityId))
	c.Next()
}
func modify(c *gin.Context, tx *gorm.DB, u *SysUser, x Input) any {
	a := c.Param("action")
	key := c.Param("id")
	area := strings.Split(c.Request.URL.Path, "/")[2]
	if area == "auth" {
		if a == "logout" {
			check(cache.Del(ctx, c.GetString("session")).Err())
			return nil
		}
		if a == "password" {
			need(len(x.Password) >= 10 && len(x.Password) <= 72, "密码须为 10–72 字节")
			u.Password = hash(x.Password)
			u.Version++
			save(tx, u)
			return nil
		}
		if a == "nickname" {
			permit(u.AuthorityId >= 1 && u.AuthorityId <= 4)
			u.NickName = field(x.Name, 24, true)
			save(tx, u)
			return true
		}
		return addressAction(tx, u, a, x)
	}
	var o *Order
	if key != "" {
		o = get[Order](tx, key)
		x.RegionID = o.RegionID
		if u.AuthorityId == 3 {
			permit(u.ID == o.Owner)
		}
	}
	if u.AuthorityId != 1 && u.AuthorityId != 3 {
		permit(x.RegionID == u.RegionID)
	}
	if area == "admin" && a == "region" && x.RegionID == "" {
		result := (engine{tx: tx}).config(u, a, x).(Region)
		add(tx, &Audit{RegionID: result.ID, Actor: u.Username, Action: a, Target: result.ID, At: result.Now})
		return result
	}
	r := get[Region](tx, x.RegionID)
	e := engine{tx, r}
	target := key
	if a == "region-map" {
		target = r.ID
	}
	if target == "" {
		target = x.ID + x.Robot + x.Cabinet + x.Box.ID + x.Bot.ID + x.Name
	}
	add(tx, &Audit{RegionID: r.ID, Actor: u.Username, Action: a, Target: target, At: r.Now})
	if o != nil {
		if area == "devices" {
			permit(a == "load-open" || a == "load-confirm" || a == "ticket" || a == "collect")
		}
		if area == "customer" && a == "pickup-requests" {
			a = "early"
		}
		out := e.action(o, u, a, x)
		if a == "collect" && o.EarlyState == "提前取件成功" {
			check(tx.Model(&Task{}).Where("order_id=? and status='计划'", o.ID).Update("status", "已撤销").Error)
			if rt := e.route(o.Cabinet); rt != nil {
				e.replan(rt)
			}
		}
		if a == "load-confirm" {
			e.queue()
		}
		return out
	}
	switch area {
	case "customer":
		permit(a == "orders")
		out := e.create(x, u)
		// Display-only attribution. Role, owner and capabilities come from the session.
		if c.GetHeader("X-Orihub-Client") == "ios" {
			out.Source = "客户 iOS"
			save(tx, out)
		}
		e.queue()
		return get[Order](tx, out.ID)
	case "integrations", "admin":
		if a == "food" || area == "integrations" && a == "orders" {
			if u.AuthorityId == 2 {
				permit(get[SysUser](tx, x.Owner).RegionID == r.ID)
			}
			return food.Receive(e, x)
		}
		if area == "integrations" {
			permit(a == "callbacks")
			found := rows[Order](tx, "region_id=? and external=? and kind='food'", r.ID, x.External)
			need(len(found) > 0, "未找到外部订单")
			return found[0].Status
		}
		if a == "dispatch" {
			e.queue()
			return nil
		}
		if a == "route-resume" {
			rt := e.route(x.Cabinet)
			need(rt != nil && rt.Paused, "无暂停路线")
			b := e.bot(rt.Robot)
			box := e.box(rt.Cabinet)
			need(e.healthy(b) && b.Battery > r.Reserve && box.Door == "" && box.Fault == "" && (!moving(rt) || box.Locked), "安全条件未恢复")
			rt.Paused = false
			b.Status = rt.Phase
			save(tx, b)
			save(tx, rt)
			return nil
		}
		return e.config(u, a, x)
	case "simulation":
		switch a {
		case "speed":
			need(x.Speed == 0 || x.Speed == 1 || x.Speed == 5 || x.Speed == 15, "速度不支持")
			r.Speed = x.Speed
			save(tx, r)
		case "step":
			need(x.Steps > 0 && x.Steps <= 300, "步进范围 1–300 秒")
			for x.Steps > 0 {
				dt := min(x.Steps, 5)
				e.tick(dt)
				x.Steps -= dt
			}
		case "fault":
			need(len(x.Fault) < 60, "故障类型过长")
			e.fault(x)
		default:
			permit(false)
		}
	default:
		permit(false)
	}
	return nil
}
func endpoint(c *gin.Context) {
	u := c.MustGet("user").(*SysUser)
	var out any
	if c.Request.Method == "GET" {
		check(db.Transaction(func(tx *gorm.DB) error { out = read(c, tx, u); return nil }))
	} else {
		x := body(c)
		key := c.GetHeader("Idempotency-Key")
		payload, err := json.Marshal(x)
		check(err)
		fingerprint := fmt.Sprintf("%x", sha256.Sum256(append([]byte(c.Request.URL.Path), payload...)))
		write(func(tx *gorm.DB) {
			user := get[SysUser](tx, u.ID)
			permit(user.Enabled && user.Version == u.Version)
			if key != "" {
				need(len(key) <= 64, "幂等键过长")
				key = fmt.Sprint(u.ID, "-", u.Version, "-", key)
				if found := rows[Receipt](tx, "id=?", key); len(found) > 0 {
					need(found[0].Fingerprint == fingerprint, "幂等键已用于不同请求")
					check(json.Unmarshal([]byte(found[0].Result), &out))
					return
				}
			}
			out = modify(c, tx, user, x)
			if key != "" && c.Param("action") != "locate" && c.Param("action") != "ticket" && c.Param("action") != "collect" {
				b, err := json.Marshal(out)
				check(err)
				add(tx, &Receipt{key, string(b), fingerprint})
			}
		})
	}
	response.OkWithData(out, c)
}
func stream(c *gin.Context) {
	u := c.MustGet("user").(*SysUser)
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-store")
	c.Header("X-Accel-Buffering", "no")
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		user := get[SysUser](db, u.ID)
		if !user.Enabled || user.Version != u.Version || cache.Exists(ctx, c.GetString("session")).Val() == 0 {
			return
		}
		var data gin.H
		check(db.Transaction(func(tx *gorm.DB) error { data = snapshot(tx, user, c.Query("region")); return nil }))
		c.SSEvent("snapshot", data)
		c.Writer.Flush()
		select {
		case <-c.Request.Context().Done():
			return
		case <-ticker.C:
		}
	}
}
func router() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	g := gin.New()
	check(g.SetTrustedProxies(nil))
	g.Use(func(c *gin.Context) {
		defer func() {
			if x := recover(); x != nil {
				p, ok := x.(problem)
				if !ok {
					log.Printf("request failed: %T", x)
					if testMode {
						log.Printf("test diagnostics %v", x)
					}
					p = problem{500, "事务未完成，请检查数据是否重复或重试"}
				}
				if !c.Writer.Written() {
					c.AbortWithStatusJSON(p.Code, response.Response{Code: p.Code, Msg: p.Msg})
				}
			}
		}()
		c.Header("X-Content-Type-Options", "nosniff")
		c.Next()
	})
	g.GET("/api/health", func(c *gin.Context) { response.Ok(c) })
	g.POST("/api/auth/login", login)
	g.GET("/_AMapService/*path", mapProxy)
	api := g.Group("/api", auth, middleware.CasbinHandler())
	api.GET("/realtime/stream", stream)
	for _, a := range []string{"admin", "customer", "courier", "devices"} {
		v := api.Group("/" + a)
		v.GET("/:resource", endpoint)
		resource := "orders"
		if a == "courier" {
			resource = "tasks"
		}
		v.GET("/"+resource+"/:id/tracking", endpoint)
		v.POST("/"+resource+"/:id/:action", endpoint)
		v.POST("/:action", endpoint)
	}
	api.GET("/auth/map-config", mapConfig)
	api.GET("/auth/avatar", avatarEndpoint)
	api.POST("/auth/avatar", avatarEndpoint)
	api.POST("/auth/:action", endpoint)
	api.POST("/simulation/:action", endpoint)
	api.POST("/integrations/food/:action", endpoint)
	if !preview {
		g.StaticFile("/openapi.yaml", "docs/openapi.yaml")
		g.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler, ginSwagger.URL("/openapi.yaml")))
	}
	g.GET("/", func(c *gin.Context) { c.File("deploy/index.html") })
	for _, base := range []string{"admin", "app", "courier"} {
		g.Static("/"+base+"/assets", filepath.Join("dist", base, "assets"))
	}
	g.NoRoute(func(c *gin.Context) {
		for _, a := range []string{"admin", "app", "courier"} {
			if c.Request.URL.Path == "/"+a {
				c.Redirect(302, "/"+a+"/")
				return
			}
			if strings.HasPrefix(c.Request.URL.Path, "/"+a+"/") {
				c.File("dist/" + a + "/index.html")
				return
			}
		}
		c.JSON(404, gin.H{"msg": "未找到资源"})
	})
	return g
}

var preview = os.Getenv("ORIHUB_MODE") == "preview"
var testMode = os.Getenv("ORIHUB_ISOLATED_TEST") == "yes"

func connect() {
	if (!preview && os.Getenv("ORIHUB_MODE") != "demo") || os.Getenv("FOOD_MODE") != "mock" || len(os.Getenv("JWT_KEY")) < 32 {
		log.Fatal("仅允许 demo 或 preview + mock，JWT_KEY 至少 32 字节")
	}
	dsn := "orihub:" + os.Getenv("MYSQL_PASSWORD") + "@tcp(127.0.0.1:13376)/orihub_demo?charset=utf8mb4&parseTime=True&loc=Asia%2FShanghai"
	redisAddr := "127.0.0.1:16376"
	if os.Getenv("ORIHUB_CONTAINER") == "yes" {
		dsn = strings.Replace(dsn, "127.0.0.1:13376", "mysql:3306", 1)
		redisAddr = "redis:6379"
	}
	if preview {
		if testMode || os.Getenv("DEMO_PASSWORD") != "" || len(os.Getenv("MYSQL_PASSWORD")) < 24 {
			log.Fatal("预览环境须独立配置凭据，禁止测试模式和通用密码")
		}
		dsn = strings.Replace(dsn, "/orihub_demo?", "/orihub_preview?", 1)
		if os.Getenv("ORIHUB_CONTAINER") != "yes" {
			dsn = strings.Replace(dsn, ":13376)", ":23376)", 1)
			redisAddr = "127.0.0.1:26376"
		}
	}
	index := 0
	if testMode {
		dsn = strings.Replace(dsn, "/orihub_demo?", "/orihub_test?", 1)
		index = 2
	}
	var err error
	db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent), TranslateError: true})
	check(err)
	cache = redis.NewClient(&redis.Options{Addr: redisAddr, DB: index})
	check(cache.Ping(ctx).Err())
}
func cycle() {
	defer func() {
		if v := recover(); v != nil {
			log.Printf("simulation rolled back %T", v)
		}
	}()
	write(func(tx *gorm.DB) {
		for _, r := range rows[Region](tx, "enabled=1 and speed>0") {
			(engine{tx, &r}).tick(r.Speed)
		}
	})
}
func main() {
	connect()
	migrate()
	seed()
	importAddresses()
	if len(os.Args) > 1 && os.Args[1] == "migrate" {
		return
	}
	g := router()
	go func() {
		for range time.Tick(time.Second) {
			cycle()
		}
	}()
	addr := "127.0.0.1:8765"
	if os.Getenv("ORIHUB_CONTAINER") == "yes" {
		addr = "0.0.0.0:8765"
	}
	if preview && os.Getenv("ORIHUB_CONTAINER") != "yes" {
		addr = "127.0.0.1:18765"
	}
	if testMode {
		addr = "127.0.0.1:8766"
	}
	log.Println("Orihub", os.Getenv("ORIHUB_MODE"), addr)
	check(g.Run(addr))
}
