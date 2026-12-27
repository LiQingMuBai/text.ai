# TextAI 部署手册（0 基础运维版）

本目录是一个**开箱即用**的 TextAI 部署包。你不需要懂 Go、不需要编译代码，
只要会复制粘贴命令，就能把服务跑起来。

支持三种运行方式，任选其一即可：

| 方式 | 适用场景 | 额外依赖 | 推荐度 |
| --- | --- | --- | --- |
| **systemd** | 标准 Linux 服务器（CentOS / Ubuntu / Debian） | 无 | ⭐ 推荐 |
| **PM2** | 已经在用 PM2 管理服务的机器 | Node.js + npm | 一般 |
| **Docker** | 已经有 Docker 环境的机器 | Docker + Compose v2 | 一般 |

> 不知道选哪个？**选 systemd**。

---

## 0. 目录里都有什么

```
deploy/
├── README.md               ← 你正在看的这份文档
├── .env.example            ← 配置模板（安装时会自动复制成 .env）
├── SHA256SUMS              ← 程序文件的完整性校验值
├── bin/textai              ← 已经编译好的 Linux 程序（linux/amd64）
├── common.sh               ← 脚本公共函数库（不要手工执行）
├── install.sh              ← 【一键安装】
├── update.sh               ← 【一键升级】
├── backup.sh               ← 【一键备份】
├── restore.sh              ← 【一键恢复】
├── healthcheck.sh          ← 【一键体检】
├── uninstall.sh            ← 【一键卸载】
├── systemd/textai.service  ← systemd 服务定义
├── pm2/ecosystem.config.js ← PM2 进程定义
├── docker/Dockerfile       ← Docker 镜像定义
├── docker/docker-compose.yml
└── nginx/textai.conf       ← Nginx 反向代理配置模板
```

**重要：整个 `deploy/` 目录请放在服务器上一个固定位置并保留，不要删除**——
升级 / 备份 / 恢复脚本都依赖它。示例路径：`/root/textai-deploy`。

---

## 1. 开始前请准备好这些信息

| 项目 | 说明 | 示例 |
| --- | --- | --- |
| 服务器公网 IP | 你的云服务器 IP | `1.2.3.4` |
| 域名 | 已经解析到上面的 IP | `chat.example.com` |
| HTTPS 证书 | 稍后在第 5 节配置 | 由宝塔 / certbot 签发 |
| 管理员密码 | 后台登录用，建议 12 位以上 | 自己定 |

**服务器要求**：Linux x86_64（amd64），内存 ≥ 512MB，磁盘 ≥ 2GB。

**安全组 / 防火墙**：只放行 `22`（SSH）、`80`（HTTP）、`443`（HTTPS）。
程序自身的 `8090` 端口**不要**对外开放，让它只被本机的 Nginx 访问。

---

## 2. 把部署包传到服务器

在你的电脑上执行（把 `<服务器IP>` 换成实际 IP）：

```bash
# 可选：先打成一个压缩包
cd /Users/masion/TextAI
tar czf textai-deploy.tar.gz deploy

# 上传
scp textai-deploy.tar.gz root@<服务器IP>:/root/
```

然后登录服务器：

```bash
ssh root@<服务器IP>
```

在服务器上解压并进入目录：

```bash
cd /root
tar xzf textai-deploy.tar.gz          # 如果用 scp 传的是目录，这步跳过
mv deploy textai-deploy               # 重命名，方便记忆
cd textai-deploy

# 校验程序文件没在传输中损坏
sha256sum -c SHA256SUMS
# 看到 "bin/textai: OK" 就说明文件完好
```

给脚本加上执行权限：

```bash
chmod +x *.sh
```

---

## 3. 一键部署

### 方式 A：systemd（推荐）

```bash
cd /root/textai-deploy
sudo ./install.sh systemd
```

脚本会依次询问 3 个问题（不想填就直接回车，稍后编辑 `/opt/textai/.env` 补上）：

```
  1) 对外访问域名   [https://chat.example.com]: https://chat.example.com
  2) 后台管理员密码 [留空自动生成]           : 
  3) 允许嵌入挂件的站点(逗号分隔) [可留空]    : https://www.example.com
```

跑完后如果看到 `[  ok  ] 服务响应正常`，说明部署成功。
**如果第 2 项留空，脚本会生成一个随机密码并打印出来，请立刻保存。**

常用管理命令：

```bash
systemctl status textai      # 查看运行状态
systemctl restart textai     # 重启
systemctl stop textai        # 停止
journalctl -u textai -f      # 实时看日志（Ctrl+C 退出）
```

### 方式 B：PM2

先确认已有 Node.js 与 PM2：

```bash
node -v                       # 没输出就先装 Node.js
npm install -g pm2            # 没装 pm2 才需要执行
```

然后：

```bash
cd /root/textai-deploy
sudo ./install.sh pm2
```

常用管理命令：

```bash
pm2 list                     # 查看进程
pm2 logs textai              # 实时日志
pm2 restart textai           # 重启
pm2 stop textai              # 停止
```

### 方式 C：Docker

先确认已有 Docker：

```bash
docker version
docker compose version
```

然后：

```bash
cd /root/textai-deploy
sudo ./install.sh docker
```

常用管理命令：

```bash
docker ps                    # 查看容器
docker logs -f textai        # 实时日志
docker restart textai        # 重启
```

> Docker 模式下，数据库保存在名为 `textai-data` 的数据卷里，
> 删容器不会丢数据；配置文件仍是 `/root/textai-deploy/.env`。

---

## 4. 检查配置

无论哪种方式，配置都在 `.env` 文件里（systemd/PM2 是 `/opt/textai/.env`，Docker 是 `/root/textai-deploy/.env`）：

```bash
sudo vi /opt/textai/.env          # Docker 模式请改成 /root/textai-deploy/.env
```

**必须核对的 3 项**：

| 配置项 | 要改成什么 |
| --- | --- |
| `TEXTAI_PUBLIC_URL` | 你的真实域名，`https://` 开头，结尾不要带 `/` |
| `TEXTAI_ALLOWED_ORIGINS` | 允许嵌入聊天挂件的网站域名，多个用英文逗号隔开，**严禁填 `*`** |
| `TEXTAI_ADMIN_PASSWORD` | 后台管理员密码（首次启动后修改此项无效，需在后台改） |

改完保存，重启服务：

```bash
sudo systemctl restart textai     # 方式 A
# sudo pm2 restart textai         # 方式 B
# docker restart textai           # 方式 C
```

> `TEXTAI_JWT_SECRET` 已经由安装脚本随机生成，不要动它。
> `TEXTAI_ADDR=127.0.0.1:8090` 表示只监听本机，这是正确的，不要改成 `0.0.0.0`。

---

## 5. 配置 Nginx 反向代理 + HTTPS

这一步让外网能通过域名访问，并让 WebSocket 正常工作（聊天必须是 WebSocket）。

### 5.1 安装 Nginx

```bash
# Ubuntu / Debian
apt update && apt install -y nginx
# CentOS / Rocky
yum install -y nginx

systemctl enable --now nginx
```

### 5.2 放置配置文件

把部署包里的模板复制过去：

```bash
sudo cp /root/textai-deploy/nginx/textai.conf /etc/nginx/conf.d/textai.conf
sudo vi /etc/nginx/conf.d/textai.conf
```

**把文件里所有的 `chat.example.com` 换成你的真实域名**（共 4 处：
`server_name` 2 处、证书路径 2 处），并把证书路径改成你自己的。

### 5.3 检查并生效

```bash
sudo nginx -t                     # 必须显示 syntax is ok / test is successful
sudo systemctl reload nginx
```

### 5.4 证书说明

模板里证书路径写的是 `/etc/letsencrypt/live/<域名>/`。如果你用**宝塔面板**
签发证书，路径通常在 `/www/server/panel/vhost/cert/<域名>/`，
把 `ssl_certificate` 改成 `.../fullchain.pem`、`ssl_certificate_key` 改成
`.../privkey.pem` 即可。

> 安全组记得放行 `80` 和 `443`，否则外网打不开。

---

## 6. 验收测试

在服务器上执行（把域名换成你的）：

```bash
# 1) 健康检查，应返回 200 和 {"status":"ok",...}
curl -i https://chat.example.com/api/v1/health

# 2) 首页，应返回 200
curl -I https://chat.example.com/

# 3) 挂件脚本，应返回 200 且 Content-Type 含 javascript
curl -I https://chat.example.com/widget.js

# 4) WebSocket 路由，返回 401 说明反代已正确转发（没有 token 就会 401，这是对的）
curl -i -N -H "Connection: Upgrade" -H "Upgrade: websocket" \
     -H "Sec-WebSocket-Version: 13" -H "Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==" \
     https://chat.example.com/ws
```

再用浏览器做一次人工验证：

1. 打开 `https://chat.example.com/admin/`，用管理员账号登录；
2. 打开 `https://chat.example.com/demo.html`，在右下角输入框发一条消息；
3. 回到后台，应该能看到这条会话并回复。

三件事都正常 = 部署完成。

### 嵌入到你的网站

在任意网页里加一行即可（把 `data-site` 换成后台创建的站点标识）：

```html
<script src="https://chat.example.com/widget.js" data-site="demo-site" async></script>
```

> 该网站的域名必须出现在 `.env` 的 `TEXTAI_ALLOWED_ORIGINS` 里，否则连接会被拒绝。

---

## 7. 日常运维

### 7.1 升级版本

拿到新的部署包（或新的 `bin/textai`）后：

```bash
cd /root/textai-deploy
sudo ./update.sh
```

脚本会自动：校验新程序 → 备份旧程序（`textai.bak.时间戳`）→ 替换 →
重启 → 健康检查 → 比对线上程序哈希。任何一步失败都会明确提示。

回滚到上一版：

```bash
sudo ls -l /opt/textai/textai.bak.*        # 找到备份
sudo cp /opt/textai/textai.bak.<时间戳> /opt/textai/textai
sudo systemctl restart textai
```

### 7.2 备份

```bash
cd /root/textai-deploy
sudo ./backup.sh                    # 备份到 ./backups/
sudo ./backup.sh /mnt/nfs/backups    # 备份到指定目录
```

产物：`textai-backup-年月日时分秒.tar.gz`，内含数据库与配置文件。

建议加一条定时任务（每天凌晨 3 点）：

```bash
sudo crontab -e
# 粘贴下面这行后保存
0 3 * * * /root/textai-deploy/backup.sh /opt/textai-backups >/dev/null 2>&1
```

### 7.3 恢复

```bash
cd /root/textai-deploy
sudo ./restore.sh backups/textai-backup-20260101-030000.tar.gz
```

脚本会自动停服 → 覆盖数据库 → 起服 → 健康检查。

### 7.4 健康巡检

```bash
sudo ./healthcheck.sh
```

### 7.5 查看日志

| 方式 | 命令 |
| --- | --- |
| systemd | `journalctl -u textai -n 200 --no-pager` |
| PM2 | `pm2 logs textai --lines 200` |
| Docker | `docker logs textai --tail 200` |

### 7.6 卸载

```bash
cd /root/textai-deploy
sudo ./uninstall.sh              # 移除服务，保留数据与配置
sudo ./uninstall.sh --purge      # 连数据一起删除（不可恢复，谨慎）
```

---

## 8. 出问题怎么办

| 现象 | 排查方向 |
| --- | --- |
| 服务起不来 | 看日志。最常见原因是 `TEXTAI_JWT_SECRET` 少于 32 个字符（生产模式强制校验）。 |
| 域名打不开，接口 502 | 后端没在跑，或 `.env` 里的端口与 Nginx 里 `upstream` 的端口不一致。先 `curl http://127.0.0.1:8090/api/v1/health`。 |
| 聊天一直转圈、发不出消息 | WebSocket 没通。检查 Nginx 配置里 `Upgrade` / `Connection` 那两行是否被误删。 |
| 挂件在第三方网站上不显示 | 该网站域名没加进 `TEXTAI_ALLOWED_ORIGINS`。 |
| 改了配置不生效 | 改完 `.env` 必须重启服务。 |
| 后台密码忘了 | 用安装脚本生成的新密码可在安装时的输出里找到；否则删掉数据库重新初始化（会丢历史会话）。 |
| HTTPS 证书报错 | `nginx -t` 看具体路径；确认安全组放行了 80/443。 |

---

## 9. 参数速查表

配置项全部位于 `.env`：

| 参数 | 默认值 | 说明 |
| --- | --- | --- |
| `TEXTAI_ADDR` | `127.0.0.1:8090` | 监听地址，生产环境保持只监听本机 |
| `TEXTAI_PUBLIC_URL` | `https://chat.example.com` | 对外访问地址，必须与浏览器地址一致 |
| `TEXTAI_ENV` | `production` | 生产必须为 production（开启 HSTS + 密钥强度校验） |
| `TEXTAI_JWT_SECRET` | 自动生成 | 登录凭证签名密钥，≥ 32 字节，严禁外泄 |
| `TEXTAI_JWT_TTL` | `12h` | 后台登录态有效期 |
| `TEXTAI_DB_PATH` | `./data/textai.db` | SQLite 数据库文件 |
| `TEXTAI_ALLOWED_ORIGINS` | — | 允许嵌入挂件的域名白名单，禁用 `*` |
| `TEXTAI_ADMIN_USER` / `TEXTAI_ADMIN_PASSWORD` | `admin` | 首次启动创建的后台管理员，之后修改无效 |
| `TEXTAI_DEFAULT_SITE_KEY` / `TEXTAI_DEFAULT_SITE_NAME` | `demo-site` | 首次启动创建的站点 |
| `TEXTAI_MAX_CONCURRENT` | `100` | 每客服并发接待上限 |
| `TEXTAI_WS_IDLE_TIMEOUT` | `60s` | WebSocket 空闲超时 |
| `TEXTAI_QUEUE_TIMEOUT` | `10m` | 排队超时自动结束，`0` 关闭 |
| `TEXTAI_OPEN_TIMEOUT` | `30m` | 进行中会话在访客离线且空闲超时后自动结束，`0` 关闭 |
| `TEXTAI_CAPTCHA_ENABLED` | `true` | 后台登录验证码开关 |

---

## 10. 一张图记住全部操作

```bash
# 安装（三选一）
sudo ./install.sh systemd

# 日常
sudo ./healthcheck.sh              # 体检
sudo ./update.sh                   # 升级
sudo ./backup.sh                   # 备份
sudo ./restore.sh <备份包>          # 恢复
sudo ./uninstall.sh                # 卸载

# 服务控制（systemd 模式）
systemctl status|restart|stop textai
journalctl -u textai -f
```
