package main

import (
	"bytes"
	"encoding/base64"
	"image/jpeg"
	"net/http"
	"strings"
	"time"

	"github.com/flipped-aurora/gin-vue-admin/server/model/common/response"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Avatar struct {
	ID       uint
	Preset   int
	Revision int64
	Photo    []byte `json:"-" gorm:"type:mediumblob"`
}

func avatarInfo(tx *gorm.DB, u *SysUser, full bool) Avatar {
	var a Avatar
	if !full {
		tx = tx.Select("id,preset,revision")
	}
	check(tx.Where("id=?", u.ID).Limit(1).Find(&a).Error)
	if a.ID == 0 {
		a.ID = u.ID
		a.Preset = int((u.ID-1)%4) + 1
	}
	return a
}
func avatarEndpoint(c *gin.Context) {
	u := c.MustGet("user").(*SysUser)
	if c.Request.Method == "GET" {
		a := avatarInfo(db, u, true)
		photo := ""
		if len(a.Photo) > 0 {
			photo = "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(a.Photo)
		}
		c.Header("Cache-Control", "private, no-store")
		response.OkWithData(gin.H{"Preset": a.Preset, "Photo": photo, "Revision": a.Revision}, c)
		return
	}
	var x struct {
		Preset int
		Photo  string
		Delete bool
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 512<<10)
	if c.ShouldBindJSON(&x) != nil || x.Preset < 0 || x.Preset > 4 {
		panic(problem{400, "头像参数错误或图片过大"})
	}
	var encoded bytes.Buffer
	if x.Photo != "" {
		need(x.Preset == 0 && strings.HasPrefix(x.Photo, "data:image/jpeg;base64,"), "请提交 JPG 方图")
		raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(x.Photo, "data:image/jpeg;base64,"))
		need(err == nil, "图片数据不完整")
		cfg, err := jpeg.DecodeConfig(bytes.NewReader(raw))
		need(err == nil && cfg.Width == cfg.Height && cfg.Width >= 64 && cfg.Width <= 512, "头像需为 64–512 像素的 JPG 方图")
		img, err := jpeg.Decode(bytes.NewReader(raw))
		need(err == nil, "图片解码失败")
		check(jpeg.Encode(&encoded, img, &jpeg.Options{Quality: 90}))
	}
	write(func(tx *gorm.DB) {
		current := get[SysUser](tx, u.ID)
		permit(current.Enabled && current.Version == u.Version && u.AuthorityId != 5)
		a := avatarInfo(tx, current, true)
		a.Preset = x.Preset
		if x.Delete {
			a.Photo = nil
		} else if encoded.Len() > 0 {
			a.Photo = encoded.Bytes()
		}
		need(a.Preset != 0 || len(a.Photo) > 0, "请先从图库选择图片")
		a.Revision = time.Now().UnixMilli()
		save(tx, &a)
		add(tx, &Audit{RegionID: current.RegionID, Actor: current.Username, Action: "更新头像", At: time.Now().Unix()})
	})
	response.Ok(c)
}
