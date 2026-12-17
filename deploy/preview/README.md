# 隔离预览部署

该配置用于三端功能演示。预览库和设备均为模拟数据。真实订单、开锁、收费、电话及线下服务不在部署范围内。

## 首次部署

1. 在可信机器的项目根目录运行 `python3 deploy/preview/init.py /安全目录/orihub`。脚本从进程环境读取可选的 `AMAP_WEB_KEY` 和 `AMAP_JS_CODE`，生成独立的数据库密码、JWT 签名密钥和每个账号的随机初始密码。已有文件时会退出。保管好配置和账号文件，勿上传仓库。
2. 使用 Node 22+、Go 1.24+、Docker，在 Linux amd64 构建部署镜像。使用实际提交作为版本。服务器为其他架构时需调整构建目标。

```sh
npm ci
npm run build
mkdir -p .local/linux
(cd server && CGO_ENABLED=0 GOARCH=amd64 GOOS=linux go build -trimpath -ldflags="-s -w" -o ../.local/linux/orihub .)
cp /etc/ssl/certs/ca-certificates.crt .local/linux/
docker build -f deploy/Dockerfile -t "orihub:$(git rev-parse HEAD)" .
```

3. 用加密连接把镜像送到服务器并用 `docker load` 导入。在独立的 `/opt/orihub` 目录放置 `compose.yaml`、`.env`、`bootstrap.txt`。目录归 root，权限 0700。配置文件权限 0600，`bootstrap.txt` 属于 65532:65532 且权限为 0400。将 `.env` 中的 `ORIHUB_IMAGE` 设为已导入的镜像名和标签。初始化口令只在新库首次写入时读取，已有账号通过应用内功能修改密码。
4. 在该目录执行 `docker compose -p orihub-preview up -d --wait`，容器启动后等待应用迁移和初始化完成。用 `curl -fsS --retry 15 --retry-all-errors --retry-delay 2 http://127.0.0.1:18765/api/health` 确认就绪后再接入 Nginx。MySQL 和 Redis 只连接项目内部网络。Web 端口只绑定回环地址。
5. 使用本目录中的独立 Nginx 站点文件。首次签发证书前只启用 80 端口的 ACME 路径，确保目录 `/var/www/orihub-acme` 存在。使用 Certbot Webroot 为该域名签发证书，续期成功后执行 `nginx -t && systemctl reload nginx`。启用完整站点前先检查端口、域名和证书路径。每次变更先验证配置，验证成功才平滑重载。保留同机其他站点及默认证书配置。

## 后续维护

在 `/opt/orihub` 中使用 `docker compose -p orihub-preview ps` 检查服务。发布更新前备份数据库与配置。导入新镜像后修改 `ORIHUB_IMAGE`，执行 `docker compose -p orihub-preview up --no-deps -d web`。检查三端登录、刷新、地图和事件流。回退时恢复兼容的镜像版本与配置，涉及不兼容迁移时还要恢复对应数据备份。不要删除数据卷。
