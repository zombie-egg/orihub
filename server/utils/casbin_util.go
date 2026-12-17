// Adapted from GVA v2.8.8, fixed Orihub policies
package utils

import (
	"sync"

	"github.com/casbin/casbin/v2"
	"github.com/casbin/casbin/v2/model"
)

var (
	syncedCachedEnforcer *casbin.SyncedCachedEnforcer
	once                 sync.Once
)

// GetCasbin 获取casbin实例
func GetCasbin() *casbin.SyncedCachedEnforcer {
	once.Do(func() {
		text := `
		[request_definition]
		r = sub, obj, act
		
		[policy_definition]
		p = sub, obj, act
		
		[role_definition]
		g = _, _
		
		[policy_effect]
		e = some(where (p.eft == allow))
		
		[matchers]
		m = r.sub == p.sub && keyMatch2(r.obj,p.obj) && r.act == p.act
		`
		m, err := model.NewModelFromString(text)

		if err != nil {
			panic(err)
		}
		syncedCachedEnforcer, err = casbin.NewSyncedCachedEnforcer(m)
		if err != nil {
			panic(err)
		}
		for sub, paths := range map[string][]string{"1": {"admin", "simulation", "integrations"}, "2": {"admin", "simulation"}, "3": {"customer"}, "4": {"courier"}, "5": {"devices"}} {
			for _, path := range append(paths, "auth", "realtime") {
				for _, method := range []string{"GET", "POST"} {
					_, err = syncedCachedEnforcer.AddPolicy(sub, "/"+path+"/*", method)
					if err != nil {
						panic(err)
					}
				}
			}
		}
	})
	return syncedCachedEnforcer
}
