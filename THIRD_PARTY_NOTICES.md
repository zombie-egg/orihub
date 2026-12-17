# Orihub 的开源组件与来源

| 组件 | 版本与来源 | 许可 | 保留与改动 |
| --- | --- | --- | --- |
| Gin-Vue-Admin 社区版 | [v2.8.8](https://github.com/flipped-aurora/gin-vue-admin/tree/2242f5d6e133e96d1b359ac019bf54fa0e975dd5) · 2242f5d6e133e96d1b359ac019bf54fa0e975dd5 | [Apache-2.0](licenses/gin-vue-admin.LICENSE) | 选择性移植 Go common/request、response、JWT claims、bcrypt、JWT、UserService.Login、Casbin 模型和中间件、Gin Swagger，接入 Orihub 单区域账号、会话版本、Redis、自定义业务表和固定权限策略。移植 web asyncRouter、menuItem、bottomInfo、登录表单与表格分页，改用角色入口和校园菜单。未引入授权版、代码生成、云存储与演示模块。 |
| vue3-vant-mobile | [v3.9.1](https://github.com/vue-zone/vue3-vant-mobile/tree/0fdbf991e63b85b4e1b2a16bacff6f68e5688167) · 0fdbf991e63b85b4e1b2a16bacff6f68e5688167 | [MIT](licenses/vue3-vant-mobile.LICENSE) | 移植 App、TabBar、登录、routeCache、router、Pinia 用户状态和 Axios 处理器到 packages，保留加载进度、路由生命周期和 Vant 布局。改为分入口路由清单、分角色 token 和服务端推送。 |
| Vant | [4.9.21](https://github.com/youzan/vant) | [MIT](licenses/vant.LICENSE) | 原版 npm 组件，定制 CSS 变量和安全区。 |

Powered by Gin-Vue-Admin · Copyright flipped-aurora团队。Copyright 2019 北京翻转极光科技有限责任公司。保留后台原始 bottomInfo 组件与作者控制台声明。vue3-vant-mobile Copyright (c) 2022 Charlie Wang。两份源码的根目录没有独立 NOTICE。上述框架和组件归各自作者所有。

头像选择器及四个 SVG 来自用户提供的 avatar-picker.tsx。保留原有 Motion 变体，将预设整理成独立数据 URI，实现选择、预览、压缩和账号保存。组件使用 React、Motion、Tailwind 与 shadcn 目录约定，Card 是本地封装。没有引入第三方头像服务、图库素材或品牌 Logo。

依赖由 package-lock.json 和 server/go.mod、server/go.sum 锁定。随附 [npm 运行依赖许可汇编](licenses/npm.txt) 和 [Go 模块许可汇编](licenses/go.txt)。运行时数据库使用 MySQL 8.0，缓存使用 Redis 7 Alpine，由 Docker 单独提供。
