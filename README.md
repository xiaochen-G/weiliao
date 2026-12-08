# 微聊 Weiliao

微聊是一个可以自己部署的多房间社交聊天系统。服务端用 Go 编写，前端页面、样式和脚本全部内嵌在同一个二进制里；数据保存在 SQLite 和本地数据目录中，不需要另外安装数据库、Redis 或 Docker。

适合个人、朋友小圈子、社团或小团队放在一台小服务器上使用。1 核 CPU、1GB 内存通常就够起步，磁盘大小主要取决于图片、语音、视频和文件保存多少。

## 功能

- 注册、登录，注册使用服务端生成的 4 位图片验证码，不依赖 Cloudflare
- 默认官方群聊：所有注册用户自动加入
- 私聊、群聊、好友申请、通讯录、备注、拉黑
- 文字、图片、语音、视频、文件消息
- 引用回复、撤回、转发、@ 群成员、搜索
- 未读数、私聊已读、置顶、免打扰
- 群公告、群头像、邀请链接、管理员、踢人、重新加回
- 朋友圈：发文字、图片、视频，点赞和评论
- 灵魂匹配、个人资料、头像、签名、地区、认证徽章
- 站长管理后台：查看用户、消息和群聊，禁用用户、删除消息
- 手机和电脑浏览器都能用

> 微聊不包含音视频通话和支付功能。

## 快速开始一：下载二进制运行

到 GitHub Releases 下载 Linux amd64 版本：

<https://github.com/xiaochen-G/weiliao/releases>

在服务器上执行（把文件名换成你实际下载的文件名）：

```bash
chmod +x weiliao-linux-amd64
CHATROOM_ADMIN_PASSWORD='换成你自己的强密码' ./weiliao-linux-amd64
```

看到类似下面的日志，说明已经启动：

```text
listening on 127.0.0.1:8090
```

程序默认只监听本机 `127.0.0.1:8090`。先在服务器本机检查：

```bash
curl http://127.0.0.1:8090/api/health
```

正常会返回：

```json
{"ok":true}
```

第一次运行时，当前目录下会自动创建 `data/`，数据库和上传文件都放在里面。不要在程序运行时直接删除这个目录。

如果只是临时在局域网测试，可以让它监听所有网卡：

```bash
CHATROOM_ADDR=0.0.0.0:8090 \
CHATROOM_ADMIN_PASSWORD='换成你自己的强密码' \
./weiliao-linux-amd64
```

然后访问 `http://服务器IP:8090`。正式公开使用时，更推荐按下面的方法用 Caddy 反向代理并启用 HTTPS，不要长期裸奔 HTTP。

## 快速开始二：自己编译

需要 Go 1.26 或更新版本：

```bash
git clone https://github.com/xiaochen-G/weiliao.git
cd weiliao
go build -trimpath -ldflags "-s -w" -o weiliao .
CHATROOM_ADMIN_PASSWORD='换成你自己的强密码' ./weiliao
```

运行测试：

```bash
go test ./...
go vet ./...
```

## 环境变量

| 环境变量 | 默认值 | 说明 |
| --- | --- | --- |
| `CHATROOM_DATA` | `./data` | 数据目录。数据库是 `chat.db`，头像、图片、语音、视频、文件也在这个目录里 |
| `CHATROOM_ADDR` | `127.0.0.1:8090` | 监听地址。正式部署建议保持本机监听，再用 Caddy/Nginx 反代 |
| `CHATROOM_ADMIN_PASSWORD` | 随机生成并打印到日志 | 站长后台 `/admin` 的密码。强烈建议自己设置一个强密码 |
| `CHATROOM_TURNSTILE_SECRET` | 空 | 可选。配置后，带 Turnstile token 的注册请求可以走 Cloudflare Turnstile；不配置也能用图片验证码注册 |

注意：当前网页注册默认使用图片验证码。即使不配置 Turnstile，也能正常注册。

## 用 systemd 开机自启

下面以 Debian/Ubuntu、安装目录 `/opt/weiliao` 为例。

### 1. 创建运行用户和目录

```bash
sudo useradd --system --home /opt/weiliao --shell /usr/sbin/nologin weiliao
sudo mkdir -p /opt/weiliao/data
sudo cp weiliao-linux-amd64 /opt/weiliao/weiliao
sudo chmod +x /opt/weiliao/weiliao
sudo chown -R weiliao:weiliao /opt/weiliao
```

如果提示用户已经存在，可以忽略 `useradd` 的报错，继续后面的命令。

### 2. 写环境变量文件

```bash
sudo tee /etc/weiliao.env >/dev/null <<'EOF'
CHATROOM_DATA=/opt/weiliao/data
CHATROOM_ADDR=127.0.0.1:8090
CHATROOM_ADMIN_PASSWORD=换成你自己的强密码
EOF
sudo chmod 600 /etc/weiliao.env
```

请务必把示例密码换掉。这个文件里有后台密码，不要公开、不要提交到 GitHub。

### 3. 安装服务文件

仓库里已经有 `weiliao.service`：

```bash
sudo cp weiliao.service /etc/systemd/system/weiliao.service
sudo systemctl daemon-reload
sudo systemctl enable --now weiliao
sudo systemctl status weiliao
```

看到 `active (running)` 就是启动成功。查看日志：

```bash
sudo journalctl -u weiliao -f
```

重启或停止：

```bash
sudo systemctl restart weiliao
sudo systemctl stop weiliao
```

## 用 Caddy 反代并启用 HTTPS

先准备一个域名，例如 `chat.example.com`，把它的 DNS A 记录指向服务器公网 IP，并确保服务器防火墙/安全组放行 80 和 443 端口。

安装 Caddy 后，编辑 `/etc/caddy/Caddyfile`：

```caddyfile
chat.example.com {
    reverse_proxy 127.0.0.1:8090
}
```

把 `chat.example.com` 换成你自己的域名，然后重载 Caddy：

```bash
sudo systemctl reload caddy
```

Caddy 会自动申请和续期 HTTPS 证书。等 DNS 生效后，浏览器打开：

```text
https://chat.example.com
```

就能看到聊天室。管理后台在：

```text
https://chat.example.com/admin
```

后台密码就是 `CHATROOM_ADMIN_PASSWORD`。

## 第一次使用

1. 打开你的聊天室域名，点“注册 / 登录”，再点“去注册”。
2. 填用户名、密码和图片里的 4 位验证码。看不清就点验证码图片换一张。
3. 第一个注册的用户会自动成为默认官方群聊的群主，所以部署好后请先自己注册，不要把空站地址先发给别人。
4. 注册后会自动进入默认群聊。可以搜索用户、发好友申请、建群、发朋友圈。
5. 打开 `/admin`，用站长密码登录后台，检查用户、消息和群聊管理是否正常。

## 数据备份

最重要的数据都在 `CHATROOM_DATA` 指向的目录里，默认部署时是：

```text
/opt/weiliao/data/
```

里面包括 SQLite 数据库 `chat.db`，以及头像、图片、语音、视频、文件。备份时建议先停服务，再打包整个目录，避免数据库正在写入时复制到不一致状态：

```bash
sudo systemctl stop weiliao
sudo tar -czf weiliao-backup-$(date +%F).tar.gz -C /opt/weiliao data
sudo systemctl start weiliao
```

恢复时先停服务，把备份里的 `data/` 解压回 `/opt/weiliao/data`，确认权限属于 `weiliao` 用户，再启动服务：

```bash
sudo systemctl stop weiliao
sudo tar -xzf weiliao-backup-YYYY-MM-DD.tar.gz -C /opt/weiliao
sudo chown -R weiliao:weiliao /opt/weiliao/data
sudo systemctl start weiliao
```

请把备份放到另一台机器或云盘里。只把备份留在同一台服务器上，硬盘坏了还是会一起丢。

升级程序时，先备份数据，再替换 `/opt/weiliao/weiliao` 二进制并重启服务。不要删除 `data/`。

## 常见问题

### 打开域名显示 502

通常是微聊程序没运行，或 Caddy 反代端口写错。先检查：

```bash
sudo systemctl status weiliao
curl http://127.0.0.1:8090/api/health
sudo journalctl -u weiliao -n 100 --no-pager
```

### 浏览器打不开，curl 本机却正常

检查域名 DNS 是否指向这台服务器，80/443 端口是否放行，Caddy 是否正在运行：

```bash
sudo systemctl status caddy
sudo journalctl -u caddy -n 100 --no-pager
```

### 注册时验证码不对

验证码 5 分钟有效，而且核对一次就会作废。输错后点图片换一张，再重新输入。不要连续快速刷新很多次，取图有频率限制。

### 忘记后台密码

修改 `/etc/weiliao.env` 里的 `CHATROOM_ADMIN_PASSWORD`，然后重启：

```bash
sudo systemctl restart weiliao
```

如果没有设置这个变量，程序每次启动会随机生成后台密码并打印到日志里。正式部署请固定设置。

### 上传图片或文件失败

先看文件大小：头像和群头像最大 2MB，图片消息最大 10MB，语音最大 2MB，视频和文件最大 50MB。再检查数据目录权限和磁盘空间：

```bash
df -h
sudo ls -ld /opt/weiliao/data
sudo journalctl -u weiliao -n 100 --no-pager
```

### 程序启动时报端口被占用

说明 8090 端口已经被别的程序占用。换一个端口，并同步修改 Caddy 的 `reverse_proxy` 地址。例如在 `/etc/weiliao.env` 里改成：

```text
CHATROOM_ADDR=127.0.0.1:18090
```

Caddy 里也要改成 `reverse_proxy 127.0.0.1:18090`，然后分别重启微聊、重载 Caddy。

## 安全提醒

- 正式公开使用请启用 HTTPS。
- 后台密码要足够强，不要和聊天账号密码相同。
- `/etc/weiliao.env` 权限保持 `600`，不要把真实密码写进公开仓库或教程截图。
- 定期备份整个数据目录，并把备份放到服务器之外。
- 不要把数据目录直接暴露为静态文件目录；程序会通过自己的接口提供头像和媒体文件。

## 许可证

MIT License。详见 [LICENSE](LICENSE)。
