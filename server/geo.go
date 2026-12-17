package main

import (
	"bytes"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/flipped-aurora/gin-vue-admin/server/model/common/response"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// GCJ-02 [longitude,latitude] pairs. No coordinates means the region is unmapped.
// These values do not enter the indoor routing graph.
type MapPath [][]float64

func orient(a, b, c []float64) float64 {
	return (b[0]-a[0])*(c[1]-a[1]) - (b[1]-a[1])*(c[0]-a[0])
}
func crosses(a, b, c, d []float64) bool {
	for i := 0; i < 2; i++ {
		if max(a[i], b[i]) < min(c[i], d[i]) || max(c[i], d[i]) < min(a[i], b[i]) {
			return false
		}
	}
	return orient(a, b, c)*orient(a, b, d) <= 0 && orient(c, d, a)*orient(c, d, b) <= 0
}
func validateMapPath(path MapPath) {
	n := len(path)
	need(n == 0 || n == 1 || n >= 3 && n <= 120, "请选择一个点或用 3–120 个顶点圈选")
	for i, p := range path {
		need(len(p) == 2 && math.Abs(p[0]) <= 180 && math.Abs(p[1]) <= 85, "无效的地图坐标")
		for _, q := range path[:i] {
			need(math.Hypot(p[0]-q[0], p[1]-q[1]) > 0.0000001, "区域顶点重复")
		}
	}
	if n < 3 {
		return
	}
	area := 0.
	for i, p := range path {
		next := path[(i+1)%n]
		area += orient(path[0], p, next)
		for j := i + 2; j < n; j++ {
			if i == 0 && j == n-1 {
				continue
			}
			need(!crosses(p, next, path[j], path[(j+1)%n]), "区域边界相交，请撤销后重新选点")
		}
	}
	need(math.Abs(area) > 1e-12, "请圈选有效面积")
}

func mapConfigured() bool {
	return os.Getenv("AMAP_WEB_KEY") != "" && os.Getenv("AMAP_JS_CODE") != ""
}
func mapConfig(c *gin.Context) {
	permit(c.GetInt("authority") <= 4)
	c.Header("Cache-Control", "no-store")
	if !mapConfigured() {
		response.OkWithData(gin.H{"Enabled": false}, c)
		return
	}
	// Only the browser key is needed by the SDK. Separate scoped cookie for JSONP.
	ticket := uuid.NewString()
	check(cache.Set(ctx, "oh-map:"+ticket, c.GetString("session"), 12*time.Hour).Err())
	c.SetSameSite(http.SameSiteStrictMode)
	c.SetCookie("oh_map", ticket, 43200, "/_AMapService", "", preview || c.Request.TLS != nil, true)
	response.OkWithData(gin.H{"Enabled": true, "WebKey": os.Getenv("AMAP_WEB_KEY")}, c)
}

var mapHTTP = &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
var callbackName = regexp.MustCompile(`^[A-Za-z_$][A-Za-z0-9_$.]{0,120}$`)
var mapHosts = map[string]string{
	"/v3/place/text": "restapi.amap.com",
	"/v3/log/init":   "restapi.amap.com",
}

func mapProxy(c *gin.Context) {
	path := c.Param("path")
	host, allowed := mapHosts[path]
	permit(allowed && mapConfigured())
	ticket, err := c.Cookie("oh_map")
	permit(err == nil && len(ticket) == 36)
	session, err := cache.Get(ctx, "oh-map:"+ticket).Result()
	permit(err == nil && cache.Exists(ctx, session).Val() == 1)
	limitKey := "oh-map-usage:" + session
	count, err := cache.Incr(ctx, limitKey).Result()
	check(err)
	if count == 1 {
		check(cache.Expire(ctx, limitKey, time.Minute).Err())
	}
	if count > 120 {
		c.Status(429)
		return
	}
	args := c.Request.URL.Query()
	for k := range args {
		if strings.EqualFold(k, "jscode") || strings.EqualFold(k, "key") {
			args.Del(k)
		}
	}
	if callbacks, ok := args["callback"]; ok {
		permit(len(callbacks) == 1 && callbackName.MatchString(callbacks[0]))
	}
	args.Set("key", os.Getenv("AMAP_WEB_KEY"))
	secret := os.Getenv("AMAP_JS_CODE")
	args.Set("jscode", secret)
	dest := url.URL{Scheme: "https", Host: host, Path: path, RawQuery: args.Encode()}
	req, err := http.NewRequestWithContext(c.Request.Context(), http.MethodGet, dest.String(), nil)
	if err != nil {
		c.Status(502)
		return
	}
	req.Header.Set("Referer", c.GetHeader("Referer"))
	res, err := mapHTTP.Do(req)
	if err != nil {
		c.Status(502)
		return
	}
	defer res.Body.Close()
	buf, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if err != nil || res.StatusCode != 200 || bytes.Contains(buf, []byte(secret)) {
		c.Status(502)
		return
	}
	content := "application/json; charset=utf-8"
	if args.Get("callback") != "" {
		content = "application/javascript; charset=utf-8"
	}
	c.Header("Cache-Control", "no-store")
	c.Data(http.StatusOK, content, buf)
}
