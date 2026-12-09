// weiliao — 多房间社交聊天室（Go + WebSocket + SQLite，单二进制部署）。
//
// 路由：
//
//	GET  /                  聊天室页面（内联 index.html）
//	GET  /ws                WebSocket 入口（必须登录会话，无会话 401；加入房间收发该房消息）
//	GET  /api/health        健康检查 {"ok":true}
//	POST /api/register      注册 {username, password, captcha_id, captcha_code}（4 位图片验证码；也可带 turnstile_token 走可选的 Turnstile；两者都没有时拒绝；注册得随机 5 位 UID，自动进默认群聊）
//	GET  /api/register/code  取一张注册验证码图 {id, image}（5 分钟有效、核对一次即作废；每 IP 每分钟 20 次）
//	POST /api/login         登录 {username, password}
//	POST /api/logout        登出（清会话 + 清 cookie）
//	GET  /api/me            当前登录用户资料（含 uid）
//	POST /api/profile       改显示名 / 签名 / 地区（登录态）
//	POST /api/avatar        上传头像（登录态，multipart，≤2MB）
//	GET  /avatars/<文件>    头像文件（防路径穿越）
//	POST /api/upload/image  上传图片消息（登录态，multipart，image/*，≤10MB）
//	GET  /images/<文件>     图片消息文件（防路径穿越）
//	POST /api/upload/voice  上传语音条（登录态，multipart，audio/*，≤2MB，duration ≤ 60 秒）
//	GET  /voice/<文件>      语音条文件（防路径穿越）
//	POST /api/upload/video  上传视频（登录态，multipart，video/*，≤50MB；朋友圈与聊天消息共用）
//	GET  /videos/<文件>     视频文件（防路径穿越；支持 Range，<video> 可拖进度）
//	POST /api/upload/file   上传聊天文件（登录态，multipart，≤50MB；挡可执行类型）
//	GET  /files/<文件>      聊天文件下载（防路径穿越；一律以附件形式下发）
//	GET  /api/search?q=     搜用户（按用户名模糊或 5 位 UID 精确）
//	POST /api/friends/request  发好友申请 {to（用户名或 UID）, message（打招呼 1-200 字）}
//	GET  /api/friends/requests 收到的 + 发出的待处理好友申请
//	POST /api/friends/accept  同意好友申请 {request_id}（建双向好友 + 私聊房）
//	POST /api/friends/decline 拒绝好友申请 {request_id}
//	GET  /api/friends       我的通讯录（每人带 remark 备注与 hide_moments 不看他）
//	POST /api/friends/remove 删好友 {friend_id}（私聊房保留但不可再发）
//	POST /api/friends/remark 设备注 {friend_id, remark}（0-20 字，空串 = 清除；仅好友）
//	POST /api/friends/hide_moments 不看他的朋友圈 {friend_id, hide}（hide 0/1；仅好友）
//	POST /api/rooms         创建群聊 {name, member_ids（须全是好友）}
//	GET  /api/rooms         我加入的房间列表（默认群聊置顶；每间带未读数 unread、是否管理员 is_admin 与管理员列表 admins）
//	POST /api/rooms/read    标为已读 {room_id}（登录态，须是成员；进房间时调）
//	GET  /api/room/members?room_id= 房间成员（含群内昵称、群主与管理员标记）
//	GET  /api/room/info?room_id= 群聊资料（群名/头像/邀请码/是否创建者/是否管理员/我的群内昵称；群聊与默认群）
//	POST /api/room/kick    踢人 {room_id, user_id}（群主或管理员；不能踢自己/群主；管理员不能踢其他管理员）
//	GET  /api/room/kicked?room_id= 已移出成员列表（群主或管理员可见）
//	POST /api/room/unkick  把被移出的人重新加回群聊 {room_id, user_id}（群主或管理员；只对在移出名单里的人；加回后对方直接恢复成员身份）
//	POST /api/room/rename  改群名 {room_id, name}（群主或管理员）
//	POST /api/room/avatar  换群头像（群主或管理员，multipart 图片 ≤2MB）
//	POST /api/room/admin   任命/撤销管理员 {room_id, user_id, is_admin}（仅群主；仅群聊与默认群）
//	POST /api/room/nick    设我在本群的昵称 {room_id, nick}（群成员，空串 = 清除）
//	GET  /api/room/invite?code= 邀请链接的群信息（登录态；未登录先去登录）
//	POST /api/room/join    用邀请码进群 {code}（已在群里则直接返回 room_id）
//	GET  /join/<邀请码>     邀请链接入口（前端路由；未登录先登录，登录后自动弹出加入确认）
//	POST /api/moments       发朋友圈 {content（≤1000 字，可空）, images: [url]（≤9 张，须是 /images/ 链接）}
//	GET  /api/moments?before=<id>&limit=20 朋友圈列表（好友 + 自己，倒序分页）
//	POST /api/moments/:id/like    点赞/取消赞切换
//	POST /api/moments/:id/comment 评论 {content（≤500 字）, reply_to_user_id?}
//	POST /api/moments/comment/delete 删自己的评论 {comment_id}
//	DELETE /api/moments/:id      删自己的朋友圈
//	GET  /api/moments/user?user_id=<id>&before=<id>&limit=20 某一个人的朋友圈（本人或好友可见；不存在 404，非好友 403；设了“不看他”则返回空列表 + hidden_by_setting）
//	GET  /api/user/profile?user_id=<id> 某个人的资料（头像/昵称/UID/签名/地区/认证徽章 + 是否本人/是否好友 + 我给他的备注/不看他 + 我有没有授认证资格）
//	POST /api/user/badge     给用户设置/清除认证徽章 {user_id, badge（≤10 字，空串 = 清除）}（v22：调用者须是任意一个群的群主或管理员）
//	POST /api/match         灵魂匹配：随机匹配一位在线用户（复用已有匹配房）
//	POST /api/admin/delete  管理员软删除一条消息 {id, password}
//
// 房间：默认群聊“微聊官方聊天室”（type='default'，所有注册用户自动加入）；
//
//	群聊（type='group'，创建者拉好友建）；私聊（type='private'，好友通过后建）；
//	灵魂匹配（type='match'，匹配成功后建）。消息一律带 room_id，只在房成员间收发。
//	非好友之间没有私聊房，唯一能发给对方的一条消息就是好友申请里附的打招呼。
//
// 环境变量：
//
//	CHATROOM_DATA            数据目录，默认 ./data（数据库 data/chat.db，头像 data/avatars/，图片 data/images/，语音 data/voice/，视频 data/videos/，文件 data/files/）
//	CHATROOM_ADMIN_PASSWORD  管理密码；未设置时随机生成并打印到日志
//	CHATROOM_TURNSTILE_SECRET 可选的 Cloudflare Turnstile 密钥；不设置也能用图片验证码注册
//	CHATROOM_ADDR            监听地址，默认 127.0.0.1:8090
package main

import (
	"bytes"
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"html"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"io"
	"io/fs"
	"log"
	"math/big"
	randv2 "math/rand/v2"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"golang.org/x/crypto/bcrypt"
	_ "modernc.org/sqlite"
)

//go:embed index.html
var indexHTML []byte

//go:embed home.html
var homeHTML []byte // 简洁版首页（/ 显示，点进入聊天室到 /app）

//go:embed admin.html
var adminHTML []byte // 站长后台页面（/admin；CSS/JS 内嵌在二进制中）

//go:embed static
var staticFS embed.FS

const (
	maxContentLen  = 2000
	historyLimit   = 100
	rateWindow     = 10 * time.Second
	rateMax        = 5
	writeWait      = 10 * time.Second
	pongWait       = 30 * time.Second // v31：原 60s——断线静默时最长 60s 才发现，改 30s 更快重连
	pingPeriod     = 20 * time.Second // v31：原 54s——须小于 pongWait；20s 一次心跳，流量可忽略
	maxMessageSize = 64 * 1024

	// 用户系统
	minUsernameLen     = 2
	maxUsernameLen     = 20
	minPasswordLen     = 6
	maxPasswordLen     = 64
	maxDisplayLen      = 20
	maxSignature       = 100
	maxRegionLen       = 50 // 地区最多 50 字（v12：介绍页显示）
	maxRemarkLen       = 20 // 好友备注最多 20 字（v12）
	sessionTTL         = 30 * 24 * time.Hour
	sessionCookie      = "chatroom_session"
	adminSessionCookie = "chatroom_admin"   // v18：站长后台会话 cookie（与聊天用户会话分开）
	adminSessionTTL    = 7 * 24 * time.Hour // v18：后台会话有效期 7 天
	maxAvatarSize      = 2 * 1024 * 1024
	registerWindow     = time.Hour
	registerMax        = 5
	loginMaxFail       = 5
	loginLockTime      = 10 * time.Minute
	turnstileURL       = "https://challenges.cloudflare.com/turnstile/v0/siteverify"

	// 社交功能
	maxFriendReqMsg = 200 // 好友申请附的打招呼，最多 200 字（非好友间唯一可发的一条消息）
	maxRoomName     = 20  // 群聊名最多 20 字
	maxGroupNickLen = 20  // 群内昵称最多 20 字（空 = 用全局昵称）
	inviteCodeLen   = 16  // 群邀请码长度（URL 安全字符，a-zA-Z0-9）
	defaultRoomName = "微聊官方聊天室"

	// 图片 / 语音消息
	maxImageSize       = 10 * 1024 * 1024 // 图片消息上限 10MB
	maxVoiceSize       = 2 * 1024 * 1024  // 语音条上限 2MB
	maxVoiceSeconds    = 60.0             // 语音条最长 60 秒（硬上限）
	maxVideoSize       = 50 * 1024 * 1024 // 视频上限 50MB（v13 朋友圈；v15 聊天消息共用）
	maxFileSize        = 50 * 1024 * 1024 // 聊天文件上限 50MB（v15）
	maxAnnouncementLen = 500              // 群公告最多 500 字（v13）
	recallWindow       = 2 * time.Minute  // 撤回有效期：发出 2 分钟内（v13）
	uploadWindow       = time.Minute      // 上传限流：每 IP 每分钟
	uploadMax          = 10               // 上传限流：每 IP 每分钟最多 10 次

	// 朋友圈
	maxMomentContent = 1000 // 朋友圈文字最多 1000 字（可空）
	maxMomentImages  = 9    // 朋友圈图片最多 9 张
	maxMomentComment = 500  // 朋友圈评论最多 500 字
	momentListLimit  = 20   // 朋友圈列表每页 20 条
)

var usernameRe = regexp.MustCompile(`^[\p{Han}a-zA-Z0-9_]+$`)

// ---------- 数据库 ----------

type store struct {
	db            *sql.DB
	mu            sync.Mutex // 串行化写操作，避免 SQLite 锁竞争
	defaultRoomID int64      // 默认群聊“微聊官方聊天室”的 id，启动时建出
}

type message struct {
	ID        int64         `json:"id"`
	Nick      string        `json:"nick"`
	Content   string        `json:"content"`
	CreatedAt int64         `json:"created_at"`
	Avatar    string        `json:"avatar,omitempty"`
	UserID    int64         `json:"user_id,omitempty"`
	RoomID    int64         `json:"room_id,omitempty"`
	Kind      string        `json:"kind"`                  // text | image | voice | video | file（旧消息默认 text）
	Meta      string        `json:"meta,omitempty"`        // JSON：图片可存宽高，语音存 {"duration": 秒数}
	Recalled  int           `json:"recalled,omitempty"`    // v13：1 = 已撤回（内容不再下发）
	Read      int           `json:"read,omitempty"`        // v28：1 = 对方已读（仅私聊/匹配房里自己发的消息）
	Role      string        `json:"role,omitempty"`        // v18：发消息人在本房的身份：creator = 群主，admin = 管理员，空 = 普通成员（v22：只在群聊/默认群里算；私聊/匹配房一律不返回 role）
	Badge     string        `json:"badge,omitempty"`       // v22：用户级认证徽章（users.badge；私聊/匹配房只认它，群聊里 role 优先）
	ReplyToID int64         `json:"reply_to_id,omitempty"` // v13：引用的消息 id
	ReplyTo   *replySummary `json:"reply_to,omitempty"`    // v13：被引用的消息摘要
	Mentions  []mentionRef  `json:"mentions,omitempty"`    // v13：@ 的人（带昵称，供前端高亮）
}

// replySummary：被引用的消息摘要（渲染在回复上方）。
type replySummary struct {
	ID       int64  `json:"id"`
	Nick     string `json:"nick"`
	Content  string `json:"content"`
	Kind     string `json:"kind"`
	Meta     string `json:"meta,omitempty"`     // v15：文件消息的原始文件名（引用预览用；撤回时不下发）
	Recalled int    `json:"recalled,omitempty"` // 被引用的消息已被撤回
	Deleted  int    `json:"deleted,omitempty"`  // 被引用的消息已被删除/不存在
}

// mentionRef：一条消息里 @ 的某个人（id + 昵称）。
type mentionRef struct {
	UserID int64  `json:"user_id"`
	Nick   string `json:"nick"`
}

// mentionsToDB：@ 的用户 id 列表 → 库里存的 ",3,10,"（去重、排序；空串 = 没 @ 人）。
// 用逗号包起来，SQL 里 LIKE '%,3,%' 可精确匹配单个 id，不会把 3 误匹配成 13/30。
func mentionsToDB(ids []int64) string {
	seen := map[int64]bool{}
	var uniq []int64
	for _, id := range ids {
		if id <= 0 || seen[id] {
			continue
		}
		seen[id] = true
		uniq = append(uniq, id)
	}
	if len(uniq) == 0 {
		return ""
	}
	sort.Slice(uniq, func(i, j int) bool { return uniq[i] < uniq[j] })
	var b strings.Builder
	b.WriteString(",")
	for i, id := range uniq {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString(strconv.FormatInt(id, 10))
	}
	b.WriteString(",")
	return b.String()
}

// mentionsFromDB：库里存的 ",3,10," → id 列表。
func mentionsFromDB(s string) []int64 {
	var out []int64
	for _, p := range strings.Split(s, ",") {
		if p == "" {
			continue
		}
		if id, err := strconv.ParseInt(p, 10, 64); err == nil && id > 0 {
			out = append(out, id)
		}
	}
	return out
}

// toSummary：一条完整消息 → 引用摘要（撤回的消息内容清空）。
func (m *message) toSummary() *replySummary {
	if m == nil {
		return nil
	}
	if m.Recalled != 0 {
		return &replySummary{ID: m.ID, Nick: m.Nick, Kind: m.Kind, Recalled: 1}
	}
	return &replySummary{ID: m.ID, Nick: m.Nick, Content: m.Content, Kind: m.Kind, Meta: m.Meta}
}

// validateMentions：校验 @ 的用户 id 列表（去重；每人必须都是该房成员）。
// 返回去重后的 id、带昵称的 mentionRef；任一人不是成员返回 ok=false。
func (s *store) validateMentions(roomID int64, ids []int64) ([]int64, []mentionRef, bool) {
	uniq := map[int64]bool{}
	var clean []int64
	for _, mid := range ids {
		if mid > 0 && !uniq[mid] {
			uniq[mid] = true
			clean = append(clean, mid)
		}
	}
	if len(clean) == 0 {
		return nil, nil, true
	}
	for _, mid := range clean {
		ok, _ := s.isRoomMember(roomID, mid)
		if !ok {
			return nil, nil, false
		}
	}
	var refs []mentionRef
	if nicks, _ := s.userDisplayNames(clean); len(nicks) > 0 {
		for _, mid := range clean {
			if nick, ok := nicks[mid]; ok {
				refs = append(refs, mentionRef{UserID: mid, Nick: nick})
			}
		}
	}
	return clean, refs, true
}

type user struct {
	ID           int64
	Username     string
	PasswordHash string
	DisplayName  string
	Avatar       string
	Signature    string
	Region       string // 地区（v12：介绍页显示；“我”的资料编辑里可改）
	CreatedAt    int64
	UID          string // 随机 5 位用户 ID（10000–99999），唯一
	Disabled     int    // v18：1 = 已禁用（登录与发消息均 403；不删数据、不踢出群）
	Badge        string // v22：用户认证徽章（空 = 无认证；显示在名称后面）
}

func (u *user) public() map[string]interface{} {
	return map[string]interface{}{
		"user_id":      u.ID,
		"username":     u.Username,
		"uid":          u.UID,
		"display_name": u.DisplayName,
		"avatar":       u.Avatar,
		"signature":    u.Signature,
		"region":       u.Region,
		"badge":        u.Badge, // v23：/api/me 与 /api/profile 保存回包都带 badge，“我”页名字后挂徽章用
	}
}

// randomUID：随机 5 位用户 ID（10000–99999）。
func randomUID() string {
	var b [4]byte
	if _, err := rand.Read(b[:]); err != nil {
		// crypto/rand 极少失败，退化为时间种子
		return strconv.Itoa(10000 + int(time.Now().UnixNano()%90000))
	}
	n := int(b[0])<<24 | int(b[1])<<16 | int(b[2])<<8 | int(b[3])
	if n < 0 {
		n = -n
	}
	return strconv.Itoa(10000 + n%90000)
}

// randomInviteCode：随机群邀请码（16 位 URL 安全字符 a-zA-Z0-9，难猜）。
func randomInviteCode() string {
	const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	var b [inviteCodeLen]byte
	if _, err := rand.Read(b[:]); err != nil {
		// crypto/rand 极少失败，退化为时间种子
		n := time.Now().UnixNano()
		out := make([]byte, inviteCodeLen)
		for i := range out {
			out[i] = alphabet[int(n>>uint(i*5))%len(alphabet)]
		}
		return string(out)
	}
	out := make([]byte, inviteCodeLen)
	for i, v := range b {
		out[i] = alphabet[int(v)%len(alphabet)]
	}
	return string(out)
}

func openStore(dataDir string) (*store, error) {
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Join(dataDir, "avatars"), 0o755); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Join(dataDir, "images"), 0o755); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Join(dataDir, "voice"), 0o755); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Join(dataDir, "videos"), 0o755); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Join(dataDir, "files"), 0o755); err != nil {
		return nil, err
	}
	dbPath := filepath.Join(dataDir, "chat.db")
	db, err := sql.Open("sqlite", "file:"+dbPath+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &store{db: db}
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS messages (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		nick TEXT NOT NULL,
		content TEXT NOT NULL,
		created_at INTEGER NOT NULL,
		deleted INTEGER NOT NULL DEFAULT 0
	)`)
	if err != nil {
		db.Close()
		return nil, err
	}
	// v1.1 迁移：messages 加 user_id 列（已登录用户的消息记 user_id，游客 NULL）
	if !columnExists(db, "messages", "user_id") {
		if _, err := db.Exec(`ALTER TABLE messages ADD COLUMN user_id INTEGER`); err != nil {
			db.Close()
			return nil, err
		}
	}
	// 社交版迁移：messages 加 room_id 列（消息归属房间；0 = 未迁移的旧消息）
	if !columnExists(db, "messages", "room_id") {
		if _, err := db.Exec(`ALTER TABLE messages ADD COLUMN room_id INTEGER NOT NULL DEFAULT 0`); err != nil {
			db.Close()
			return nil, err
		}
	}
	// 图片/语音版迁移：messages 加 kind 与 meta 列（kind=text/image/voice，旧文字消息默认 text；v15 新增 video/file，kind 列无约束，直接入库）
	if !columnExists(db, "messages", "kind") {
		if _, err := db.Exec(`ALTER TABLE messages ADD COLUMN kind TEXT NOT NULL DEFAULT 'text'`); err != nil {
			db.Close()
			return nil, err
		}
	}
	if !columnExists(db, "messages", "meta") {
		if _, err := db.Exec(`ALTER TABLE messages ADD COLUMN meta TEXT NOT NULL DEFAULT ''`); err != nil {
			db.Close()
			return nil, err
		}
	}
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT UNIQUE NOT NULL,
		password_hash TEXT NOT NULL,
		display_name TEXT NOT NULL,
		avatar TEXT NOT NULL DEFAULT '',
		signature TEXT NOT NULL DEFAULT '',
		created_at INTEGER NOT NULL
	)`)
	if err != nil {
		db.Close()
		return nil, err
	}
	// 社交版迁移：users 加 uid 列（随机 5 位用户 ID，唯一）。
	// 注意：SQLite 不允许给非空表直接 ADD 一个 UNIQUE 列，须先加普通列再建唯一索引。
	if !columnExists(db, "users", "uid") {
		if _, err := db.Exec(`ALTER TABLE users ADD COLUMN uid TEXT`); err != nil {
			db.Close()
			return nil, err
		}
	}
	if _, err := db.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS idx_users_uid ON users(uid)`); err != nil {
		db.Close()
		return nil, err
	}
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS sessions (
		token TEXT PRIMARY KEY,
		user_id INTEGER NOT NULL,
		created_at INTEGER NOT NULL,
		expires_at INTEGER NOT NULL
	)`)
	if err != nil {
		db.Close()
		return nil, err
	}
	// 社交版新表：好友申请、好友、房间、房间成员
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS friend_requests (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		from_user_id INTEGER NOT NULL,
		to_user_id INTEGER NOT NULL,
		message TEXT NOT NULL DEFAULT '',
		status TEXT NOT NULL DEFAULT 'pending',
		created_at INTEGER NOT NULL
	)`)
	if err != nil {
		db.Close()
		return nil, err
	}
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS friends (
		user_id INTEGER NOT NULL,
		friend_id INTEGER NOT NULL,
		created_at INTEGER NOT NULL,
		PRIMARY KEY (user_id, friend_id)
	)`)
	if err != nil {
		db.Close()
		return nil, err
	}
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS rooms (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		type TEXT NOT NULL DEFAULT 'group',
		creator_id INTEGER NOT NULL DEFAULT 0,
		created_at INTEGER NOT NULL
	)`)
	if err != nil {
		db.Close()
		return nil, err
	}
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS room_members (
		room_id INTEGER NOT NULL,
		user_id INTEGER NOT NULL,
		joined_at INTEGER NOT NULL,
		PRIMARY KEY (room_id, user_id)
	)`)
	if err != nil {
		db.Close()
		return nil, err
	}
	// v8 迁移：群聊管理。rooms 加 avatar（群头像）与 invite_code（邀请码）列；
	// room_members 加 nick（群内昵称，空 = 用全局昵称）列。全部幂等。
	if !columnExists(db, "rooms", "avatar") {
		if _, err := db.Exec(`ALTER TABLE rooms ADD COLUMN avatar TEXT NOT NULL DEFAULT ''`); err != nil {
			db.Close()
			return nil, err
		}
	}
	if !columnExists(db, "rooms", "invite_code") {
		if _, err := db.Exec(`ALTER TABLE rooms ADD COLUMN invite_code TEXT NOT NULL DEFAULT ''`); err != nil {
			db.Close()
			return nil, err
		}
	}
	if !columnExists(db, "room_members", "nick") {
		if _, err := db.Exec(`ALTER TABLE room_members ADD COLUMN nick TEXT NOT NULL DEFAULT ''`); err != nil {
			db.Close()
			return nil, err
		}
	}
	// 踢出记录：被踢出的人不能用邀请链接重新进群（“不能再进”要落到实处，否则
	// 邀请链接会让踢人形同虚设）。v26：移出名单有解封入口（/api/room/unkick），
	// 重新加回后对方直接恢复成员身份，也就不再受这条记录限制。
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS room_kicked (
		room_id INTEGER NOT NULL,
		user_id INTEGER NOT NULL,
		kicked_at INTEGER NOT NULL DEFAULT 0,
		PRIMARY KEY (room_id, user_id)
	)`); err != nil {
		db.Close()
		return nil, err
	}
	// 邀请码唯一索引（只对非空码生效；空码 = 无邀请链接，如默认群聊）。
	if _, err := db.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS idx_rooms_invite_code ON rooms(invite_code) WHERE invite_code != ''`); err != nil {
		db.Close()
		return nil, err
	}
	// 回填已有群聊（type='group'）：没有邀请码的补一个；创建者缺失（0 或已不在成员里）
	// 的取最早加入的成员为创建者。默认群聊不参与（无创建者、无邀请链接）。
	{
		rows, err := db.Query(`SELECT id, creator_id, COALESCE(invite_code, '') FROM rooms WHERE type = 'group'`)
		if err != nil {
			db.Close()
			return nil, err
		}
		type grp struct {
			id         int64
			creatorID  int64
			inviteCode string
		}
		var groups []grp
		for rows.Next() {
			var g grp
			if err := rows.Scan(&g.id, &g.creatorID, &g.inviteCode); err == nil {
				groups = append(groups, g)
			}
		}
		rows.Close()
		for _, g := range groups {
			if g.inviteCode == "" {
				// 撞码几乎不可能，仍重试几次
				for tries := 0; tries < 20; tries++ {
					code := randomInviteCode()
					_, err := db.Exec(`UPDATE rooms SET invite_code = ? WHERE id = ? AND invite_code = ''`, code, g.id)
					if err == nil {
						break
					}
					if !strings.Contains(err.Error(), "UNIQUE") {
						db.Close()
						return nil, err
					}
				}
			}
			// 创建者缺失或已不在成员里：取最早加入的成员
			var isMember int
			if g.creatorID > 0 {
				_ = db.QueryRow(`SELECT COUNT(*) FROM room_members WHERE room_id = ? AND user_id = ?`, g.id, g.creatorID).Scan(&isMember)
			}
			if g.creatorID <= 0 || isMember == 0 {
				var earliest int64
				err := db.QueryRow(`SELECT user_id FROM room_members WHERE room_id = ? ORDER BY joined_at ASC, user_id ASC LIMIT 1`, g.id).Scan(&earliest)
				if err == nil && earliest > 0 {
					if _, err := db.Exec(`UPDATE rooms SET creator_id = ? WHERE id = ?`, earliest, g.id); err != nil {
						db.Close()
						return nil, err
					}
				}
			}
		}
	}
	// v9 迁移：朋友圈。新建 moments / moment_images / moment_likes / moment_comments 表。
	// 旧库无朋友圈数据，新表建出即空。全部幂等。
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS moments (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		content TEXT NOT NULL DEFAULT '',
		created_at INTEGER NOT NULL
	)`); err != nil {
		db.Close()
		return nil, err
	}
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS moment_images (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		moment_id INTEGER NOT NULL,
		url TEXT NOT NULL,
		sort_order INTEGER NOT NULL DEFAULT 0
	)`); err != nil {
		db.Close()
		return nil, err
	}
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS moment_likes (
		moment_id INTEGER NOT NULL,
		user_id INTEGER NOT NULL,
		created_at INTEGER NOT NULL,
		PRIMARY KEY (moment_id, user_id)
	)`); err != nil {
		db.Close()
		return nil, err
	}
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS moment_comments (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		moment_id INTEGER NOT NULL,
		user_id INTEGER NOT NULL,
		content TEXT NOT NULL,
		reply_to_user_id INTEGER NOT NULL DEFAULT 0,
		created_at INTEGER NOT NULL
	)`); err != nil {
		db.Close()
		return nil, err
	}
	// 给 uid 为空的老用户补随机 5 位 UID（撞号重试）
	rows, err := db.Query(`SELECT id FROM users WHERE uid IS NULL OR uid = ''`)
	if err != nil {
		db.Close()
		return nil, err
	}
	var noUID []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err == nil {
			noUID = append(noUID, id)
		}
	}
	rows.Close()
	for _, id := range noUID {
		for tries := 0; tries < 20; tries++ {
			uid := randomUID()
			_, err := db.Exec(`UPDATE users SET uid = ? WHERE id = ?`, uid, id)
			if err == nil {
				break
			}
			if !strings.Contains(err.Error(), "UNIQUE") {
				db.Close()
				return nil, err
			}
		}
	}
	// 建出默认群聊“微聊官方聊天室”（type='default'），所有注册用户自动加入
	var defaultID int64
	err = db.QueryRow(`SELECT id FROM rooms WHERE type = 'default' LIMIT 1`).Scan(&defaultID)
	if err == sql.ErrNoRows {
		res, err := db.Exec(`INSERT INTO rooms (name, type, creator_id, created_at) VALUES (?, 'default', 0, ?)`,
			defaultRoomName, time.Now().Unix())
		if err != nil {
			db.Close()
			return nil, err
		}
		defaultID, _ = res.LastInsertId()
	} else if err != nil {
		db.Close()
		return nil, err
	}
	s.defaultRoomID = defaultID
	// 旧消息（room_id 为 0/NULL）全部划归默认群聊
	if _, err := db.Exec(`UPDATE messages SET room_id = ? WHERE room_id IS NULL OR room_id = 0`, defaultID); err != nil {
		db.Close()
		return nil, err
	}
	// 所有已有用户补进默认群聊成员
	if _, err := db.Exec(`INSERT OR IGNORE INTO room_members (room_id, user_id, joined_at)
		SELECT ?, id, ? FROM users`, defaultID, time.Now().Unix()); err != nil {
		db.Close()
		return nil, err
	}
	// v16：默认群聊（微聊官方聊天室）建群时 creator_id=0，无群主，无人能管（踢人/改名/公告都要求群主）。
	// 归属给该群成员里 id 最大的用户。
	// 规则用“成员里 id 最大者”，不写死用户 id；creator_id 已非 0 时不动（幂等）。
	{
		var cid int
		_ = db.QueryRow(`SELECT creator_id FROM rooms WHERE type = 'default' LIMIT 1`).Scan(&cid)
		if cid == 0 {
			var latest int64
			err := db.QueryRow(`SELECT MAX(user_id) FROM room_members WHERE room_id = ?`, defaultID).Scan(&latest)
			if err == nil && latest > 0 {
				if _, err := db.Exec(`UPDATE rooms SET creator_id = ? WHERE id = ? AND creator_id = 0`, latest, defaultID); err != nil {
					db.Close()
					return nil, err
				}
			}
		}
	}
	// v11 迁移：未读数。新建 room_reads 表（room_id, user_id, last_read_msg_id）。
	// 回填：每个已有成员的 last_read_msg_id = 该房间当前最新未删除消息 id
	// （加入前的旧消息不算未读；新成员加入时由各加入点位建行，水位同样取当时最新消息）。
	// 全部幂等：表已存在不重建；已有水位行不覆盖（INSERT OR IGNORE）。
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS room_reads (
		room_id INTEGER NOT NULL,
		user_id INTEGER NOT NULL,
		last_read_msg_id INTEGER NOT NULL DEFAULT 0,
		PRIMARY KEY (room_id, user_id)
	)`); err != nil {
		db.Close()
		return nil, err
	}
	if _, err := db.Exec(`INSERT OR IGNORE INTO room_reads (room_id, user_id, last_read_msg_id)
		SELECT rm.room_id, rm.user_id, COALESCE((SELECT MAX(id) FROM messages WHERE room_id = rm.room_id AND deleted = 0), 0)
		FROM room_members rm`); err != nil {
		db.Close()
		return nil, err
	}
	// v12 迁移：介绍页。users 加 region（地区）列；friends 加 remark（备注）与
	// hide_moments（不看他的朋友圈）列。全部幂等；旧库接管时默认空/0。
	if !columnExists(db, "users", "region") {
		if _, err := db.Exec(`ALTER TABLE users ADD COLUMN region TEXT NOT NULL DEFAULT ''`); err != nil {
			db.Close()
			return nil, err
		}
	}
	if !columnExists(db, "friends", "remark") {
		if _, err := db.Exec(`ALTER TABLE friends ADD COLUMN remark TEXT NOT NULL DEFAULT ''`); err != nil {
			db.Close()
			return nil, err
		}
	}
	if !columnExists(db, "friends", "hide_moments") {
		if _, err := db.Exec(`ALTER TABLE friends ADD COLUMN hide_moments INTEGER NOT NULL DEFAULT 0`); err != nil {
			db.Close()
			return nil, err
		}
	}
	// v13 迁移：撤回 / 引用 / @ / 置顶 / 免打扰 / 群公告 / 视频朋友圈 / 拉黑。
	// messages 加 recalled（已撤回）、reply_to_id（引用）、mentions（@ 的用户 id，存 ",3,10,"）。
	if !columnExists(db, "messages", "recalled") {
		if _, err := db.Exec(`ALTER TABLE messages ADD COLUMN recalled INTEGER NOT NULL DEFAULT 0`); err != nil {
			db.Close()
			return nil, err
		}
	}
	if !columnExists(db, "messages", "reply_to_id") {
		if _, err := db.Exec(`ALTER TABLE messages ADD COLUMN reply_to_id INTEGER NOT NULL DEFAULT 0`); err != nil {
			db.Close()
			return nil, err
		}
	}
	if !columnExists(db, "messages", "mentions") {
		if _, err := db.Exec(`ALTER TABLE messages ADD COLUMN mentions TEXT NOT NULL DEFAULT ''`); err != nil {
			db.Close()
			return nil, err
		}
	}
	// room_members 加 muted（消息免打扰）。
	if !columnExists(db, "room_members", "muted") {
		if _, err := db.Exec(`ALTER TABLE room_members ADD COLUMN muted INTEGER NOT NULL DEFAULT 0`); err != nil {
			db.Close()
			return nil, err
		}
	}
	// rooms 加 announcement（群公告）与 announcement_at（设置时间）。
	if !columnExists(db, "rooms", "announcement") {
		if _, err := db.Exec(`ALTER TABLE rooms ADD COLUMN announcement TEXT NOT NULL DEFAULT ''`); err != nil {
			db.Close()
			return nil, err
		}
	}
	if !columnExists(db, "rooms", "announcement_at") {
		if _, err := db.Exec(`ALTER TABLE rooms ADD COLUMN announcement_at INTEGER NOT NULL DEFAULT 0`); err != nil {
			db.Close()
			return nil, err
		}
	}
	// moment_images 加 media_kind（image | video，旧图片默认 image）。
	if !columnExists(db, "moment_images", "media_kind") {
		if _, err := db.Exec(`ALTER TABLE moment_images ADD COLUMN media_kind TEXT NOT NULL DEFAULT 'image'`); err != nil {
			db.Close()
			return nil, err
		}
	}
	// 置顶：每人每房一条（复合主键）。
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS room_pins (
		user_id INTEGER NOT NULL,
		room_id INTEGER NOT NULL,
		PRIMARY KEY (user_id, room_id)
	)`); err != nil {
		db.Close()
		return nil, err
	}
	// 拉黑：user_id 拉黑了 blocked_user_id（复合主键；好友关系不断）。
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS blocked (
		user_id INTEGER NOT NULL,
		blocked_user_id INTEGER NOT NULL,
		PRIMARY KEY (user_id, blocked_user_id)
	)`); err != nil {
		db.Close()
		return nil, err
	}
	// v16 迁移：群管理员。room_admins（room_id, user_id 复合主键；granted_by 任命者，granted_at 任命时间）。
	// 管理员由群主（创建者）任命/撤销；权限与群主相同（踢人/改名/换头像/发公告），但不能踢群主与其他管理员、不能任命他人。
	// 群主本人不在 room_admins 里（他本来就是管理者）；被踢出群时管理员身份一并清掉（见 kickMember）。
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS room_admins (
		room_id INTEGER NOT NULL,
		user_id INTEGER NOT NULL,
		granted_by INTEGER NOT NULL DEFAULT 0,
		granted_at INTEGER NOT NULL DEFAULT 0,
		PRIMARY KEY (room_id, user_id)
	)`); err != nil {
		db.Close()
		return nil, err
	}
	// v18 迁移：用户禁用（users.disabled；0 = 正常，1 = 已禁用；后台“人员管理”用）。
	if !columnExists(db, "users", "disabled") {
		if _, err := db.Exec(`ALTER TABLE users ADD COLUMN disabled INTEGER NOT NULL DEFAULT 0`); err != nil {
			db.Close()
			return nil, err
		}
	}
	// v22 迁移：用户认证徽章（users.badge；空 = 无认证；最多 10 字由 /api/user/badge 校验；显示在名称后面）。
	if !columnExists(db, "users", "badge") {
		if _, err := db.Exec(`ALTER TABLE users ADD COLUMN badge TEXT NOT NULL DEFAULT ''`); err != nil {
			db.Close()
			return nil, err
		}
	}
	return s, nil
}

func columnExists(db *sql.DB, table, column string) bool {
	rows, err := db.Query(`PRAGMA table_info(` + table + `)`)
	if err != nil {
		return false
	}
	defer rows.Close()
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt interface{}
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			return false
		}
		if name == column {
			return true
		}
	}
	return false
}

func (s *store) insert(roomID int64, nick, content, kind, meta string, ts int64, userID int64, replyToID int64, mentions string) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var uid interface{}
	if userID > 0 {
		uid = userID
	}
	if kind == "" {
		kind = "text"
	}
	res, err := s.db.Exec(`INSERT INTO messages (nick, content, created_at, deleted, user_id, room_id, kind, meta, recalled, reply_to_id, mentions) VALUES (?, ?, ?, 0, ?, ?, ?, ?, 0, ?, ?)`, nick, content, ts, uid, roomID, kind, meta, replyToID, mentions)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// messageByID：取一条消息的完整行（含头像、撤回/引用/@ 字段；不存在返回 nil）。
func (s *store) messageByID(id int64) (*message, error) {
	row := s.db.QueryRow(`SELECT m.id, m.nick, m.content, m.created_at,
		COALESCE(m.user_id, 0), COALESCE(u.avatar, ''), COALESCE(m.room_id, 0),
		COALESCE(m.kind, 'text'), COALESCE(m.meta, ''),
		COALESCE(m.recalled, 0), COALESCE(m.reply_to_id, 0), COALESCE(m.mentions, ''), m.deleted
		FROM messages m LEFT JOIN users u ON m.user_id = u.id WHERE m.id = ?`, id)
	var m message
	var deleted int
	var mentionsStr string
	err := row.Scan(&m.ID, &m.Nick, &m.Content, &m.CreatedAt, &m.UserID, &m.Avatar, &m.RoomID, &m.Kind, &m.Meta, &m.Recalled, &m.ReplyToID, &mentionsStr, &deleted)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if deleted != 0 {
		return nil, nil
	}
	if m.Recalled != 0 {
		m.Content = "" // 撤回的消息内容不再下发
	}
	m.Mentions = nil
	ids := mentionsFromDB(mentionsStr)
	if len(ids) > 0 {
		nicks, _ := s.userDisplayNames(ids)
		for _, mid := range ids {
			if nick, ok := nicks[mid]; ok {
				m.Mentions = append(m.Mentions, mentionRef{UserID: mid, Nick: nick})
			}
		}
	}
	if m.ReplyToID > 0 {
		m.ReplyTo = s.replySummaryFor(m.ReplyToID)
	}
	return &m, nil
}

// userDisplayNames：批量取一批用户的显示名（id → display_name）。
func (s *store) userDisplayNames(ids []int64) (map[int64]string, error) {
	out := map[int64]string{}
	if len(ids) == 0 {
		return out, nil
	}
	ph := make([]string, len(ids))
	args := make([]interface{}, len(ids))
	for i, id := range ids {
		ph[i] = "?"
		args[i] = id
	}
	rows, err := s.db.Query(`SELECT id, display_name FROM users WHERE id IN (`+strings.Join(ph, ",")+`)`, args...)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var name string
		if err := rows.Scan(&id, &name); err == nil {
			out[id] = name
		}
	}
	return out, nil
}

// replySummaryFor：被引用的消息摘要（不存在/已删除 → Deleted=1；已撤回 → 内容清空 + Recalled=1）。
func (s *store) replySummaryFor(id int64) *replySummary {
	var nick, content, kind string
	var recalled, deleted int
	err := s.db.QueryRow(`SELECT nick, content, COALESCE(kind, 'text'), COALESCE(recalled, 0), deleted FROM messages WHERE id = ?`, id).
		Scan(&nick, &content, &kind, &recalled, &deleted)
	if err == sql.ErrNoRows {
		return &replySummary{ID: id, Deleted: 1}
	}
	if err != nil {
		return &replySummary{ID: id, Deleted: 1}
	}
	if deleted != 0 {
		return &replySummary{ID: id, Nick: nick, Kind: kind, Deleted: 1}
	}
	if recalled != 0 {
		return &replySummary{ID: id, Nick: nick, Kind: kind, Recalled: 1}
	}
	return &replySummary{ID: id, Nick: nick, Content: content, Kind: kind}
}

// enrichMessages：给一批已取出的消息补引用摘要与 @ 昵称（批量查，避免逐条查询）。
// 注意：调用前先把 rows 收完（单连接池下 rows 未关时再发查询会死锁）。
func (s *store) enrichMessages(list []message) {
	if len(list) == 0 {
		return
	}
	// 引用摘要
	replyIDs := map[int64]bool{}
	for i := range list {
		if list[i].ReplyToID > 0 {
			replyIDs[list[i].ReplyToID] = true
		}
	}
	if len(replyIDs) > 0 {
		var ids []int64
		for id := range replyIDs {
			ids = append(ids, id)
		}
		ph := make([]string, len(ids))
		args := make([]interface{}, len(ids))
		for i, id := range ids {
			ph[i] = "?"
			args[i] = id
		}
		rows, err := s.db.Query(`SELECT id, nick, content, COALESCE(kind, 'text'), COALESCE(recalled, 0), deleted FROM messages WHERE id IN (`+strings.Join(ph, ",")+`)`, args...)
		if err == nil {
			sumByID := map[int64]*replySummary{}
			for rows.Next() {
				var r replySummary
				var deleted int
				if err := rows.Scan(&r.ID, &r.Nick, &r.Content, &r.Kind, &r.Recalled, &deleted); err == nil {
					if deleted != 0 {
						r.Content = ""
						r.Deleted = 1
					} else if r.Recalled != 0 {
						r.Content = ""
					}
					cp := r
					sumByID[r.ID] = &cp
				}
			}
			rows.Close()
			for i := range list {
				if list[i].ReplyToID > 0 {
					if sum, ok := sumByID[list[i].ReplyToID]; ok {
						list[i].ReplyTo = sum
					} else {
						list[i].ReplyTo = &replySummary{ID: list[i].ReplyToID, Deleted: 1}
					}
				}
			}
		} else {
			for i := range list {
				if list[i].ReplyToID > 0 {
					list[i].ReplyTo = &replySummary{ID: list[i].ReplyToID, Deleted: 1}
				}
			}
		}
	}
	// @ 昵称：先把每条消息的 mentions 字符串解析出来，批量查一次用户表
	idsByMsg := make([][]int64, len(list))
	allIDs := map[int64]bool{}
	for i := range list {
		// mentions 字段在 recent() 里以原始字符串形式暂存在 Meta 之外的隐藏位——
		// 这里直接从 list[i] 的 Mentions（已由 recent 解析成 []mentionRef 骨架）取 id。
		for _, mr := range list[i].Mentions {
			idsByMsg[i] = append(idsByMsg[i], mr.UserID)
			allIDs[mr.UserID] = true
		}
	}
	if len(allIDs) > 0 {
		var ids []int64
		for id := range allIDs {
			ids = append(ids, id)
		}
		nicks, _ := s.userDisplayNames(ids)
		for i := range list {
			for j := range list[i].Mentions {
				if nick, ok := nicks[list[i].Mentions[j].UserID]; ok {
					list[i].Mentions[j].Nick = nick
				}
			}
		}
	}
}

// recallMessage：撤回一条消息。返回房间 id 与撤回者昵称。
// 错误：sql.ErrNoRows = 不存在；errNotMine = 不是自己的；errTooLate = 超过 2 分钟；errAlreadyRecalled = 已撤回过。
// v18：群聊/默认群的群主或管理员可以撤回群里任何人的消息，且不受 2 分钟限制；
// 普通成员仍只能撤自己的、2 分钟内；私聊/匹配房仍只认发消息的人自己（2 分钟内）。
var (
	errNotMine         = errors.New("not your message")
	errTooLate         = errors.New("recall window passed")
	errAlreadyRecalled = errors.New("already recalled")
)

func (s *store) recallMessage(id, userID int64) (int64, string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var ownerID, roomID int64
	var nick string
	var createdAt int64
	var recalled, deleted int
	err := s.db.QueryRow(`SELECT user_id, room_id, nick, created_at, COALESCE(recalled, 0), deleted FROM messages WHERE id = ?`, id).
		Scan(&ownerID, &roomID, &nick, &createdAt, &recalled, &deleted)
	if err == sql.ErrNoRows || deleted != 0 {
		return 0, "", sql.ErrNoRows
	}
	if err != nil {
		return 0, "", err
	}
	if recalled != 0 {
		return 0, "", errAlreadyRecalled
	}
	// v18：群主/管理员先行——群里任何人的消息都能撤，不受时间限制（私聊/匹配房 canManageRoom 恒 false，走下面的分支）。
	if can, err := s.canManageRoom(roomID, userID); err != nil {
		return 0, "", err
	} else if can {
		// 管理员撤回：不校验时间与归属
	} else if ownerID == userID {
		if time.Now().Unix()-createdAt > int64(recallWindow/time.Second) {
			return 0, "", errTooLate
		}
	} else {
		return 0, "", errNotMine
	}
	if _, err := s.db.Exec(`UPDATE messages SET recalled = 1 WHERE id = ?`, id); err != nil {
		return 0, "", err
	}
	return roomID, nick, nil
}

// deleteMessageByAdmin：群主/管理员删除群里一条消息（软删除，不留占位、不发系统消息）。
// 错误：sql.ErrNoRows = 不存在或已删除；errNotGroup = 私聊/匹配房；errNotManager = 不是群主/管理员。
// 与撤回（recallMessage）是两条路：撤回留“X 撤回了一条消息”占位，删除彻底消失。
var (
	errNotGroup   = errors.New("not a group room")
	errNotManager = errors.New("not a room manager")
)

func (s *store) deleteMessageByAdmin(id, userID int64) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var roomID int64
	var deleted int
	err := s.db.QueryRow(`SELECT room_id, deleted FROM messages WHERE id = ?`, id).Scan(&roomID, &deleted)
	if err == sql.ErrNoRows || deleted != 0 {
		return 0, sql.ErrNoRows
	}
	if err != nil {
		return 0, err
	}
	// 私聊/匹配房不开放删除（请用撤回）；只有 group/default 房能删。
	ri, err := s.roomByID(roomID)
	if err != nil {
		return 0, err
	}
	if ri == nil {
		return 0, sql.ErrNoRows
	}
	if ri.Type != "group" && ri.Type != "default" {
		return 0, errNotGroup
	}
	if can, err := s.canManageRoom(roomID, userID); err != nil {
		return 0, err
	} else if !can {
		return 0, errNotManager
	}
	if _, err := s.db.Exec(`UPDATE messages SET deleted = 1 WHERE id = ? AND deleted = 0`, id); err != nil {
		return 0, err
	}
	return roomID, nil
}

// senderRoles：批量算一批发送者在某房里的身份（v18 管理员徽章用）。
// 只在群聊/默认群里算（按本房的群主/管理员）；私聊/匹配房一律不返回 role
// （v22：私聊里没有群，挂“群主/管理员”徽章没有意义）。返回 user_id → "creator" / "admin"，普通成员不在 map 里。
func (s *store) senderRoles(roomID int64, userIDs []int64) map[int64]string {
	out := map[int64]string{}
	if len(userIDs) == 0 {
		return out
	}
	ri, err := s.roomByID(roomID)
	if err != nil || ri == nil {
		return out
	}
	if ri.Type == "group" || ri.Type == "default" {
		admins, _ := s.roomAdminIDs(roomID)
		adminSet := map[int64]bool{}
		for _, id := range admins {
			adminSet[id] = true
		}
		for _, uid := range userIDs {
			if uid == ri.CreatorID {
				out[uid] = "creator"
			} else if adminSet[uid] {
				out[uid] = "admin"
			}
		}
		return out
	}
	// v22：私聊/匹配房不带身份徽章——不管发消息人是不是别的群的群主/管理员，
	// 这里一律不返回 role，前端就不挂徽章。群聊/默认群的分支在上面已返回。
	return out
}

// userBadges：批量取一批用户的认证徽章（users.badge；空 = 无认证，不进 map）。v22。
func (s *store) userBadges(userIDs []int64) map[int64]string {
	out := map[int64]string{}
	if len(userIDs) == 0 {
		return out
	}
	ph := make([]string, len(userIDs))
	args := make([]interface{}, len(userIDs))
	for i, id := range userIDs {
		ph[i] = "?"
		args[i] = id
	}
	rows, err := s.db.Query(`SELECT id, COALESCE(badge, '') FROM users WHERE id IN (`+strings.Join(ph, ",")+`)`, args...)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var b string
		if err := rows.Scan(&id, &b); err == nil && b != "" {
			out[id] = b
		}
	}
	return out
}

// canGrantBadge：某人能不能给用户授认证——是任意一个群（group/default）的群主或管理员。v22。
// canModerate：官方群（默认群）的群主或管理员才有站内管理权（改 ID、封禁）。
// 官方群群主满足；普通群主/管理员不满足（只管自己的群，不管全站）。
func (s *store) canModerate(userID int64) (bool, error) {
	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM rooms WHERE creator_id = ? AND type = 'default'`, userID).Scan(&n); err != nil {
		return false, err
	}
	if n > 0 {
		return true, nil
	}
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM room_admins ra JOIN rooms r ON r.id = ra.room_id WHERE ra.user_id = ? AND r.type = 'default'`, userID).Scan(&n); err != nil {
		return false, err
	}
	return n > 0, nil
}

// setUID：改用户的公开 ID（资料页显示的数字 ID）。唯一性由 idx_users_uid 保证，撞号返回 UNIQUE 错误。
func (s *store) setUID(userID int64, uid string) error {
	_, err := s.db.Exec(`UPDATE users SET uid = ? WHERE id = ?`, uid, userID)
	return err
}

// setDisabled：封禁（1）/ 解封（0）用户，与站长后台 /api/admin/user/disable 共用同一标志位。
// 登录时拦（403）、发消息时拦（WS 报错），与 v18 行为一致。
func (s *store) setDisabled(userID int64, disabled int) error {
	_, err := s.db.Exec(`UPDATE users SET disabled = ? WHERE id = ?`, disabled, userID)
	return err
}

// deleteSessionsForUser：删掉某用户全部登录会话（封禁后旧 cookie 立即失效；配合断开在线连接）。
func (s *store) deleteSessionsForUser(userID int64) {
	s.db.Exec(`DELETE FROM sessions WHERE user_id = ?`, userID)
}

func (s *store) canGrantBadge(userID int64) (bool, error) {
	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM rooms WHERE creator_id = ? AND type IN ('group', 'default')`, userID).Scan(&n); err != nil {
		return false, err
	}
	if n > 0 {
		return true, nil
	}
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM room_admins WHERE user_id = ?`, userID).Scan(&n); err != nil {
		return false, err
	}
	return n > 0, nil
}

// isUserDisabled：某用户是否已被站长禁用（v18 人员管理）。
func (s *store) isUserDisabled(userID int64) (bool, error) {
	var n int
	err := s.db.QueryRow(`SELECT COALESCE(disabled, 0) FROM users WHERE id = ?`, userID).Scan(&n)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return n != 0, err
}

// isBlocked：a 是否拉黑了 b。
func (s *store) isBlocked(a, b int64) (bool, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM blocked WHERE user_id = ? AND blocked_user_id = ?`, a, b).Scan(&n)
	return n > 0, err
}

// blockedEitherWay：a 与 b 之间任一方拉黑了另一方（朋友圈互相不可见用）。
func (s *store) blockedEitherWay(a, b int64) (bool, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM blocked WHERE (user_id = ? AND blocked_user_id = ?) OR (user_id = ? AND blocked_user_id = ?)`, a, b, b, a).Scan(&n)
	return n > 0, err
}

// mentionedAfter：某房间里、水位之后，是否有未删除的 @ 了某用户的消息。
func (s *store) mentionedAfter(roomID, userID int64) (bool, error) {
	pat := "%," + strconv.FormatInt(userID, 10) + ",%"
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM messages m WHERE m.room_id = ? AND m.deleted = 0
		AND m.id > COALESCE((SELECT last_read_msg_id FROM room_reads WHERE room_id = ? AND user_id = ?), 0)
		AND m.mentions LIKE ?`, roomID, roomID, userID, pat).Scan(&n)
	return n > 0, err
}

func (s *store) recent(roomID int64, limit int) ([]message, error) {
	rows, err := s.db.Query(`SELECT m.id, m.nick, m.content, m.created_at,
		COALESCE(m.user_id, 0), COALESCE(u.avatar, ''), COALESCE(m.room_id, 0),
		COALESCE(m.kind, 'text'), COALESCE(m.meta, ''),
		COALESCE(m.recalled, 0), COALESCE(m.reply_to_id, 0), COALESCE(m.mentions, '')
		FROM messages m LEFT JOIN users u ON m.user_id = u.id
		WHERE m.deleted = 0 AND m.room_id = ? ORDER BY m.id DESC LIMIT ?`, roomID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []message
	for rows.Next() {
		var m message
		var mentionsStr string
		if err := rows.Scan(&m.ID, &m.Nick, &m.Content, &m.CreatedAt, &m.UserID, &m.Avatar, &m.RoomID, &m.Kind, &m.Meta, &m.Recalled, &m.ReplyToID, &mentionsStr); err != nil {
			return nil, err
		}
		if m.Recalled != 0 {
			m.Content = "" // 撤回的消息内容不再下发
		}
		// mentions 先解析成 id 骨架（Nick 为空），enrichMessages 再批量补昵称
		for _, mid := range mentionsFromDB(mentionsStr) {
			m.Mentions = append(m.Mentions, mentionRef{UserID: mid})
		}
		out = append(out, m)
	}
	// 倒序回正序（时间升序）
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	if out == nil {
		out = []message{}
	}
	// v18：补发消息人身份（群主/管理员徽章用；一批消息只算一次）
	if len(out) > 0 {
		seen := map[int64]bool{}
		var senders []int64
		for i := range out {
			if out[i].UserID > 0 && !seen[out[i].UserID] {
				seen[out[i].UserID] = true
				senders = append(senders, out[i].UserID)
			}
		}
		roles := s.senderRoles(roomID, senders)
		for i := range out {
			if r, ok := roles[out[i].UserID]; ok {
				out[i].Role = r
			}
		}
		// v22：补用户认证徽章（私聊/匹配房只认它，群聊里 role 优先——前端按 role → badge 顺序取）。
		badges := s.userBadges(senders)
		for i := range out {
			if b, ok := badges[out[i].UserID]; ok {
				out[i].Badge = b
			}
		}
	}
	// 补引用摘要与 @ 昵称（rows 已关，不会死锁）
	s.enrichMessages(out)
	return out, nil
}

// softDelete：软删除一条消息，返回它所在的房间 id（用于只向该房广播删除）。
func (s *store) softDelete(id int64) (roomID int64, ok bool, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	err = s.db.QueryRow(`SELECT COALESCE(room_id, 0) FROM messages WHERE id = ?`, id).Scan(&roomID)
	if err == sql.ErrNoRows {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	res, err := s.db.Exec(`UPDATE messages SET deleted = 1 WHERE id = ? AND deleted = 0`, id)
	if err != nil {
		return 0, false, err
	}
	n, err := res.RowsAffected()
	return roomID, n > 0, err
}

// createUser：建用户，随机生成唯一 5 位 UID，并自动加入默认群聊。
// 先查用户名是否已存在（持写锁，无竞态），循环里 UNIQUE 冲突只可能是 UID 撞号，直接重试。
func (s *store) createUser(username, passwordHash string, ts int64) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var exists int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM users WHERE username = ?`, username).Scan(&exists); err != nil {
		return 0, err
	}
	if exists > 0 {
		return 0, errors.New("UNIQUE constraint failed: users.username")
	}
	for tries := 0; tries < 20; tries++ {
		uid := randomUID()
		res, err := s.db.Exec(`INSERT INTO users (username, password_hash, display_name, avatar, signature, created_at, uid)
			VALUES (?, ?, ?, '', '', ?, ?)`, username, passwordHash, username, ts, uid)
		if err == nil {
			id, _ := res.LastInsertId()
			if s.defaultRoomID > 0 {
				s.db.Exec(`INSERT OR IGNORE INTO room_members (room_id, user_id, joined_at) VALUES (?, ?, ?)`,
					s.defaultRoomID, id, ts)
				// 新用户进默认群：水位取当时最新消息（此前的群消息不算未读）
				s.initReadRow(s.defaultRoomID, id)
				// 全新安装时，第一个注册用户成为默认群群主；已有群主时不改。
				s.db.Exec(`UPDATE rooms SET creator_id = ? WHERE id = ? AND creator_id = 0`, id, s.defaultRoomID)
			}
			return id, nil
		}
		if !strings.Contains(err.Error(), "UNIQUE") {
			return 0, err
		}
		// 只是 UID 撞号，换一个重试
	}
	return 0, errors.New("could not allocate a unique uid")
}

func (s *store) userByUsername(username string) (*user, error) {
	row := s.db.QueryRow(`SELECT id, username, password_hash, display_name, avatar, signature, created_at,
		COALESCE(uid, ''), COALESCE(region, ''), COALESCE(disabled, 0) FROM users WHERE username = ?`, username)
	var u user
	err := row.Scan(&u.ID, &u.Username, &u.PasswordHash, &u.DisplayName, &u.Avatar, &u.Signature, &u.CreatedAt, &u.UID, &u.Region, &u.Disabled)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (s *store) userByUID(uid string) (*user, error) {
	row := s.db.QueryRow(`SELECT id, username, password_hash, display_name, avatar, signature, created_at,
		COALESCE(uid, ''), COALESCE(region, '') FROM users WHERE uid = ?`, uid)
	var u user
	err := row.Scan(&u.ID, &u.Username, &u.PasswordHash, &u.DisplayName, &u.Avatar, &u.Signature, &u.CreatedAt, &u.UID, &u.Region)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (s *store) userByID(id int64) (*user, error) {
	row := s.db.QueryRow(`SELECT id, username, password_hash, display_name, avatar, signature, created_at,
		COALESCE(uid, ''), COALESCE(region, ''), COALESCE(disabled, 0), COALESCE(badge, '') FROM users WHERE id = ?`, id)
	var u user
	err := row.Scan(&u.ID, &u.Username, &u.PasswordHash, &u.DisplayName, &u.Avatar, &u.Signature, &u.CreatedAt, &u.UID, &u.Region, &u.Disabled, &u.Badge)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// escapeLike：转义 LIKE 模式里的通配符（%、_、\），防止用户输入的 %/_ 扩大匹配范围。
func escapeLike(q string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return r.Replace(q)
}

// searchUsers：按用户名模糊或 5 位 UID 精确搜用户（不含密码哈希）。
func (s *store) searchUsers(q string, limit int) ([]map[string]interface{}, error) {
	q = strings.TrimSpace(q)
	if q == "" {
		return []map[string]interface{}{}, nil
	}
	var rows *sql.Rows
	var err error
	if len(q) == 5 && isAllDigits(q) {
		rows, err = s.db.Query(`SELECT id, username, COALESCE(uid, ''), display_name, avatar, signature
			FROM users WHERE uid = ? LIMIT ?`, q, limit)
	} else {
		rows, err = s.db.Query(`SELECT id, username, COALESCE(uid, ''), display_name, avatar, signature
			FROM users WHERE username LIKE ? ORDER BY username LIMIT ?`, "%"+q+"%", limit)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []map[string]interface{}{}
	for rows.Next() {
		var id int64
		var username, uid, displayName, avatar, signature string
		if err := rows.Scan(&id, &username, &uid, &displayName, &avatar, &signature); err != nil {
			return nil, err
		}
		out = append(out, map[string]interface{}{
			"user_id": id, "username": username, "uid": uid,
			"display_name": displayName, "avatar": avatar, "signature": signature,
		})
	}
	return out, nil
}

func isAllDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func (s *store) updateProfile(id int64, displayName, signature, region *string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if displayName != nil {
		if _, err := s.db.Exec(`UPDATE users SET display_name = ? WHERE id = ?`, *displayName, id); err != nil {
			return err
		}
	}
	if signature != nil {
		if _, err := s.db.Exec(`UPDATE users SET signature = ? WHERE id = ?`, *signature, id); err != nil {
			return err
		}
	}
	if region != nil {
		if _, err := s.db.Exec(`UPDATE users SET region = ? WHERE id = ?`, *region, id); err != nil {
			return err
		}
	}
	return nil
}

func (s *store) setAvatar(id int64, avatar string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.db.Exec(`UPDATE users SET avatar = ? WHERE id = ?`, avatar, id)
	return err
}

// ---------- 好友与房间 ----------

type friendRequest struct {
	ID           int64  `json:"id"`
	FromUserID   int64  `json:"from_user_id"`
	ToUserID     int64  `json:"to_user_id"`
	Message      string `json:"message"`
	Status       string `json:"status"`
	CreatedAt    int64  `json:"created_at"`
	FromUsername string `json:"from_username,omitempty"`
	FromUID      string `json:"from_uid,omitempty"`
	FromDisplay  string `json:"from_display_name,omitempty"`
	FromAvatar   string `json:"from_avatar,omitempty"`
	ToUsername   string `json:"to_username,omitempty"`
	ToUID        string `json:"to_uid,omitempty"`
	ToDisplay    string `json:"to_display_name,omitempty"`
	ToAvatar     string `json:"to_avatar,omitempty"`
}

func (s *store) isFriend(a, b int64) (bool, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM friends WHERE user_id = ? AND friend_id = ?`, a, b).Scan(&n)
	return n > 0, err
}

// pendingRequestBetween：两人之间任意方向的待处理申请（有则返回，不区分方向）。
func (s *store) pendingRequestBetween(a, b int64) (*friendRequest, error) {
	row := s.db.QueryRow(`SELECT id, from_user_id, to_user_id, message, status, created_at
		FROM friend_requests
		WHERE status = 'pending' AND ((from_user_id = ? AND to_user_id = ?) OR (from_user_id = ? AND to_user_id = ?))
		ORDER BY id DESC LIMIT 1`, a, b, b, a)
	var fr friendRequest
	err := row.Scan(&fr.ID, &fr.FromUserID, &fr.ToUserID, &fr.Message, &fr.Status, &fr.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &fr, nil
}

func (s *store) createFriendRequest(fromID, toID int64, message string, ts int64) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	res, err := s.db.Exec(`INSERT INTO friend_requests (from_user_id, to_user_id, message, status, created_at)
		VALUES (?, ?, ?, 'pending', ?)`, fromID, toID, message, ts)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *store) requestByID(id int64) (*friendRequest, error) {
	row := s.db.QueryRow(`SELECT id, from_user_id, to_user_id, message, status, created_at
		FROM friend_requests WHERE id = ?`, id)
	var fr friendRequest
	err := row.Scan(&fr.ID, &fr.FromUserID, &fr.ToUserID, &fr.Message, &fr.Status, &fr.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &fr, nil
}

// incomingRequests：我收到的待处理申请（带申请人名片）。
func (s *store) incomingRequests(userID int64) ([]friendRequest, error) {
	rows, err := s.db.Query(`SELECT fr.id, fr.from_user_id, fr.to_user_id, fr.message, fr.status, fr.created_at,
		u.username, COALESCE(u.uid, ''), u.display_name, u.avatar
		FROM friend_requests fr JOIN users u ON fr.from_user_id = u.id
		WHERE fr.to_user_id = ? AND fr.status = 'pending' ORDER BY fr.id DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []friendRequest{}
	for rows.Next() {
		var fr friendRequest
		if err := rows.Scan(&fr.ID, &fr.FromUserID, &fr.ToUserID, &fr.Message, &fr.Status, &fr.CreatedAt,
			&fr.FromUsername, &fr.FromUID, &fr.FromDisplay, &fr.FromAvatar); err != nil {
			return nil, err
		}
		out = append(out, fr)
	}
	return out, nil
}

// outgoingRequests：我发出的待处理申请（带对方名片）。
func (s *store) outgoingRequests(userID int64) ([]friendRequest, error) {
	rows, err := s.db.Query(`SELECT fr.id, fr.from_user_id, fr.to_user_id, fr.message, fr.status, fr.created_at,
		u.username, COALESCE(u.uid, ''), u.display_name, u.avatar
		FROM friend_requests fr JOIN users u ON fr.to_user_id = u.id
		WHERE fr.from_user_id = ? AND fr.status = 'pending' ORDER BY fr.id DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []friendRequest{}
	for rows.Next() {
		var fr friendRequest
		if err := rows.Scan(&fr.ID, &fr.FromUserID, &fr.ToUserID, &fr.Message, &fr.Status, &fr.CreatedAt,
			&fr.ToUsername, &fr.ToUID, &fr.ToDisplay, &fr.ToAvatar); err != nil {
			return nil, err
		}
		out = append(out, fr)
	}
	return out, nil
}

// acceptRequest：收件人同意申请。建双向好友 + 复用/新建两人的私聊房，返回私聊房 id。
func (s *store) acceptRequest(reqID, userID int64, ts int64) (roomID int64, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	var fromID, toID int64
	var status string
	err = tx.QueryRow(`SELECT from_user_id, to_user_id, status FROM friend_requests WHERE id = ?`, reqID).
		Scan(&fromID, &toID, &status)
	if err == sql.ErrNoRows {
		return 0, sql.ErrNoRows
	}
	if err != nil {
		return 0, err
	}
	if toID != userID {
		return 0, errors.New("not the recipient")
	}
	if status != "pending" {
		return 0, errors.New("already handled")
	}
	if _, err := tx.Exec(`UPDATE friend_requests SET status = 'accepted' WHERE id = ?`, reqID); err != nil {
		return 0, err
	}
	if _, err := tx.Exec(`INSERT OR IGNORE INTO friends (user_id, friend_id, created_at) VALUES (?, ?, ?)`, fromID, toID, ts); err != nil {
		return 0, err
	}
	if _, err := tx.Exec(`INSERT OR IGNORE INTO friends (user_id, friend_id, created_at) VALUES (?, ?, ?)`, toID, fromID, ts); err != nil {
		return 0, err
	}
	roomID, err = s.getOrCreatePairRoomTx(tx, "private", fromID, toID, ts)
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return roomID, nil
}

func (s *store) declineRequest(reqID, userID int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	var toID int64
	var status string
	err := s.db.QueryRow(`SELECT to_user_id, status FROM friend_requests WHERE id = ?`, reqID).Scan(&toID, &status)
	if err == sql.ErrNoRows {
		return sql.ErrNoRows
	}
	if err != nil {
		return err
	}
	if toID != userID {
		return errors.New("not the recipient")
	}
	if status != "pending" {
		return errors.New("already handled")
	}
	_, err = s.db.Exec(`UPDATE friend_requests SET status = 'declined' WHERE id = ?`, reqID)
	return err
}

// friendsList：我的通讯录（好友名片列表）。
func (s *store) friendsList(userID int64) ([]map[string]interface{}, error) {
	rows, err := s.db.Query(`SELECT u.id, u.username, COALESCE(u.uid, ''), u.display_name, u.avatar, u.signature,
		COALESCE(u.badge, ''), COALESCE(f.remark, ''), COALESCE(f.hide_moments, 0)
		FROM friends f JOIN users u ON f.friend_id = u.id
		WHERE f.user_id = ? ORDER BY u.display_name`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []map[string]interface{}{}
	for rows.Next() {
		var id int64
		var username, uid, displayName, avatar, signature, badge, remark string
		var hideMoments int
		if err := rows.Scan(&id, &username, &uid, &displayName, &avatar, &signature, &badge, &remark, &hideMoments); err != nil {
			return nil, err
		}
		out = append(out, map[string]interface{}{
			"user_id": id, "username": username, "uid": uid,
			"display_name": displayName, "avatar": avatar, "signature": signature, "badge": badge,
			"remark": remark, "hide_moments": hideMoments,
		})
	}
	return out, nil
}

// friendSetting：我对某好友的设置（备注 / 不看他的朋友圈）与是否好友。
// 非好友时 remark=”、hide=false、isFriend=false。
func (s *store) friendSetting(userID, friendID int64) (remark string, hide bool, isFriend bool, err error) {
	var hideInt int
	err = s.db.QueryRow(`SELECT COALESCE(remark, ''), COALESCE(hide_moments, 0) FROM friends WHERE user_id = ? AND friend_id = ?`, userID, friendID).Scan(&remark, &hideInt)
	if err == sql.ErrNoRows {
		return "", false, false, nil
	}
	if err != nil {
		return "", false, false, err
	}
	return remark, hideInt != 0, true, nil
}

func (s *store) removeFriend(userID, friendID int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.db.Exec(`DELETE FROM friends WHERE (user_id = ? AND friend_id = ?) OR (user_id = ? AND friend_id = ?)`,
		userID, friendID, friendID, userID); err != nil {
		return err
	}
	return nil
}

type roomInfo struct {
	ID           int64    `json:"id"`
	Name         string   `json:"name"`
	Type         string   `json:"type"`
	CreatorID    int64    `json:"creator_id"`
	CreatedAt    int64    `json:"created_at"`
	MemberCount  int      `json:"member_count"`
	LastMsgAt    int64    `json:"last_msg_at"`
	CanChat      bool     `json:"can_chat"` // 私聊房：双方仍是好友才可发；其余房恒 true
	PeerID       int64    `json:"peer_id,omitempty"`
	PeerName     string   `json:"peer_name,omitempty"`
	PeerUID      string   `json:"peer_uid,omitempty"`
	PeerAvatar   string   `json:"peer_avatar,omitempty"`
	Avatar       string   `json:"avatar,omitempty"`       // 群头像 URL（仅群聊有；空 = 默认图标）
	Unread       int      `json:"unread"`                 // 未读数（v11：别人发的、id 大于已读水位的未删除消息）
	Pinned       bool     `json:"pinned,omitempty"`       // v13：我置顶了这间房
	Muted        bool     `json:"muted,omitempty"`        // v13：我把这间房设了免打扰
	Mentioned    bool     `json:"mentioned,omitempty"`    // v13：水位之后有 @ 我的未读消息
	Announcement string   `json:"announcement,omitempty"` // v13：群公告（仅群聊）
	LastMsg      *lastMsg `json:"last_msg,omitempty"`     // v20：该房最新一条未删除消息（没有则为空）
	IsAdmin      bool     `json:"is_admin,omitempty"`     // v16：我是该房管理员
	Admins       []int64  `json:"admins,omitempty"`       // v16：该房管理员 id 列表
}

// lastMsg：房间最新消息摘要（v20，聊天列表预览用）。
type lastMsg struct {
	ID        int64  `json:"id"`
	UserID    int64  `json:"user_id"`
	Sender    string `json:"sender"`
	Kind      string `json:"kind"`
	Content   string `json:"content"`
	CreatedAt int64  `json:"created_at"`
	Preview   string `json:"preview"`
}

// truncateRunes：按 rune 截到 n 字以内（中文按字算，不按字节）。
func truncateRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n])
}

// messagePreview：列表预览文案（v20）。text 用正文（截 30 字）；其余类型用固定文案；
// 已撤回的一律显示占位文案。content 参数是 text 的正文或文件消息的原文件名（按 kind 取）。
func messagePreview(kind, content, meta string, recalled int) string {
	if recalled != 0 {
		return "[撤回了一条消息]"
	}
	switch kind {
	case "image":
		return "[图片]"
	case "voice":
		return "[语音]"
	case "video":
		return "[视频]"
	case "file":
		if fn := fileNameFromMeta(meta); fn != "" {
			return "[文件] " + html.EscapeString(fn)
		}
		return "[文件]"
	default:
		return truncateRunes(content, 30)
	}
}

// lastMessage：某房最新一条未删除消息的摘要（没有则返回 nil）。只查一条，不批量。
func (s *store) lastMessage(roomID int64) *lastMsg {
	var m lastMsg
	var content, meta, kind string
	var recalled int
	err := s.db.QueryRow(`SELECT m.id, COALESCE(m.user_id, 0), m.nick, COALESCE(m.kind, 'text'),
		m.content, COALESCE(m.meta, ''), m.created_at, COALESCE(m.recalled, 0)
		FROM messages m WHERE m.room_id = ? AND m.deleted = 0 ORDER BY m.id DESC LIMIT 1`,
		roomID).Scan(&m.ID, &m.UserID, &m.Sender, &kind, &content, &meta, &m.CreatedAt, &recalled)
	if err != nil {
		return nil
	}
	m.Kind = kind
	if kind == "text" {
		m.Content = truncateRunes(content, 30)
	} else if kind == "file" {
		m.Content = fileNameFromMeta(meta)
	}
	m.Preview = messagePreview(kind, content, meta, recalled)
	return &m
}

// getOrCreatePairRoomTx：在事务内复用/新建两人房（type='private' 或 'match'）。房名取对方显示名（前端展示用）。
func (s *store) getOrCreatePairRoomTx(tx *sql.Tx, roomType string, a, b int64, ts int64) (int64, error) {
	var roomID int64
	err := tx.QueryRow(`SELECT r.id FROM rooms r
		WHERE r.type = ? AND (SELECT COUNT(*) FROM room_members WHERE room_id = r.id) = 2
		AND EXISTS (SELECT 1 FROM room_members WHERE room_id = r.id AND user_id = ?)
		AND EXISTS (SELECT 1 FROM room_members WHERE room_id = r.id AND user_id = ?)
		LIMIT 1`, roomType, a, b).Scan(&roomID)
	if err == nil {
		return roomID, nil
	}
	if err != sql.ErrNoRows {
		return 0, err
	}
	// 房名：取对方（b）的显示名；私聊/匹配房展示时前端会用对方名片覆盖
	var name string
	if err := tx.QueryRow(`SELECT display_name FROM users WHERE id = ?`, b).Scan(&name); err != nil {
		name = ""
	}
	res, err := tx.Exec(`INSERT INTO rooms (name, type, creator_id, created_at) VALUES (?, ?, ?, ?)`,
		name, roomType, a, ts)
	if err != nil {
		return 0, err
	}
	roomID, _ = res.LastInsertId()
	if _, err := tx.Exec(`INSERT OR IGNORE INTO room_members (room_id, user_id, joined_at) VALUES (?, ?, ?), (?, ?, ?)`,
		roomID, a, ts, roomID, b, ts); err != nil {
		return 0, err
	}
	// 新房无消息，水位为 0（复用旧房时成员与水位行早已存在，不受影响）
	if _, err := tx.Exec(`INSERT OR IGNORE INTO room_reads (room_id, user_id, last_read_msg_id) VALUES (?, ?, 0), (?, ?, 0)`,
		roomID, a, roomID, b); err != nil {
		return 0, err
	}
	return roomID, nil
}

// createGroupRoom：创建群聊（type='group'），创建者 + 选的好友为成员；同时生成唯一邀请码。
func (s *store) createGroupRoom(name string, creatorID int64, memberIDs []int64, ts int64) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	var roomID int64
	for tries := 0; tries < 20; tries++ {
		code := randomInviteCode()
		res, err := tx.Exec(`INSERT INTO rooms (name, type, creator_id, created_at, avatar, invite_code) VALUES (?, 'group', ?, ?, '', ?)`,
			name, creatorID, ts, code)
		if err == nil {
			roomID, _ = res.LastInsertId()
			break
		}
		if !strings.Contains(err.Error(), "UNIQUE") {
			return 0, err
		}
		// 只是邀请码撞号，换一个重试
	}
	if roomID == 0 {
		return 0, errors.New("could not allocate a unique invite code")
	}
	if _, err := tx.Exec(`INSERT OR IGNORE INTO room_members (room_id, user_id, joined_at) VALUES (?, ?, ?)`,
		roomID, creatorID, ts); err != nil {
		return 0, err
	}
	if _, err := tx.Exec(`INSERT OR IGNORE INTO room_reads (room_id, user_id, last_read_msg_id) VALUES (?, ?, 0)`,
		roomID, creatorID); err != nil {
		return 0, err
	}
	for _, mid := range memberIDs {
		if mid == creatorID {
			continue
		}
		if _, err := tx.Exec(`INSERT OR IGNORE INTO room_members (room_id, user_id, joined_at) VALUES (?, ?, ?)`,
			roomID, mid, ts); err != nil {
			return 0, err
		}
		if _, err := tx.Exec(`INSERT OR IGNORE INTO room_reads (room_id, user_id, last_read_msg_id) VALUES (?, ?, 0)`,
			roomID, mid); err != nil {
			return 0, err
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return roomID, nil
}

// myRooms：我加入的房间列表。置顶的排最上面（置顶的先按最新消息时间排），
// 其余默认群聊置顶、再按最新消息时间倒序。
// 注意：先把 rows 全收完再关掉，之后才做对方名片/好友查询——
// 单连接池（MaxOpenConns=1）下，rows 未关时再发查询会死锁。
func (s *store) myRooms(userID int64) ([]roomInfo, error) {
	mentionPat := "%," + strconv.FormatInt(userID, 10) + ",%"
	rows, err := s.db.Query(`SELECT r.id, r.name, r.type, r.creator_id, r.created_at,
		(SELECT COUNT(*) FROM room_members WHERE room_id = r.id) AS mc,
		COALESCE((SELECT MAX(created_at) FROM messages WHERE room_id = r.id AND deleted = 0), r.created_at) AS lm,
		COALESCE(r.avatar, ''),
		(SELECT COUNT(*) FROM messages m WHERE m.room_id = r.id AND m.deleted = 0 AND m.user_id IS NOT NULL AND m.user_id != ?
		AND m.id > COALESCE((SELECT last_read_msg_id FROM room_reads WHERE room_id = r.id AND user_id = ?), 0)) AS unread,
		EXISTS (SELECT 1 FROM room_pins WHERE room_id = r.id AND user_id = ?) AS pinned,
		COALESCE((SELECT muted FROM room_members WHERE room_id = r.id AND user_id = ?), 0) AS muted,
		EXISTS (SELECT 1 FROM messages m2 WHERE m2.room_id = r.id AND m2.deleted = 0
		AND m2.id > COALESCE((SELECT last_read_msg_id FROM room_reads WHERE room_id = r.id AND user_id = ?), 0)
		AND m2.mentions LIKE ?) AS mentioned,
		COALESCE(r.announcement, '')
		FROM rooms r JOIN room_members rm ON rm.room_id = r.id
		WHERE rm.user_id = ?
		ORDER BY pinned DESC, CASE WHEN r.type = 'default' THEN 0 ELSE 1 END, lm DESC`,
		userID, userID, userID, userID, userID, mentionPat, userID)
	if err != nil {
		return nil, err
	}
	out := []roomInfo{}
	for rows.Next() {
		var ri roomInfo
		var pinned, muted, mentioned int
		if err := rows.Scan(&ri.ID, &ri.Name, &ri.Type, &ri.CreatorID, &ri.CreatedAt, &ri.MemberCount, &ri.LastMsgAt, &ri.Avatar, &ri.Unread, &pinned, &muted, &mentioned, &ri.Announcement); err != nil {
			rows.Close()
			return nil, err
		}
		ri.CanChat = true
		ri.Pinned = pinned != 0
		ri.Muted = muted != 0
		ri.Mentioned = mentioned != 0
		out = append(out, ri)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// v20：每房补最新一条未删除消息（列表预览用；rows 已关，逐房单查一条）。
	for i := range out {
		out[i].LastMsg = s.lastMessage(out[i].ID)
	}
	// v16：每房补管理员信息（仅群聊与默认群有管理员；私聊/匹配房无此概念）。
	for i := range out {
		ri := &out[i]
		if ri.Type != "group" && ri.Type != "default" {
			continue
		}
		if ids, err := s.roomAdminIDs(ri.ID); err == nil {
			ri.Admins = ids
			for _, id := range ids {
				if id == userID {
					ri.IsAdmin = true
					break
				}
			}
		}
	}
	// 再补私聊/匹配房的对方名片与好友状态
	for i := range out {
		ri := &out[i]
		if ri.Type != "private" && ri.Type != "match" {
			continue
		}
		var peerID int64
		var peerName, peerUID, peerAvatar string
		err := s.db.QueryRow(`SELECT u.id, u.display_name, COALESCE(u.uid, ''), u.avatar
			FROM room_members rm JOIN users u ON rm.user_id = u.id
			WHERE rm.room_id = ? AND rm.user_id != ? LIMIT 1`, ri.ID, userID).
			Scan(&peerID, &peerName, &peerUID, &peerAvatar)
		if err != nil {
			continue
		}
		ri.PeerID, ri.PeerName, ri.PeerUID, ri.PeerAvatar = peerID, peerName, peerUID, peerAvatar
		ri.Name = peerName
		if ri.Type == "private" {
			ok, _ := s.isFriend(userID, peerID)
			ri.CanChat = ok
			// v12 备注：私聊房名优先显示我给对方起的备注（没有备注时显示昵称）。
			// 匹配房没有备注（对方不是好友），不参与。
			if ok {
				if remark, _, _, err := s.friendSetting(userID, peerID); err == nil && remark != "" {
					ri.Name = remark
				}
			}
		}
	}
	if out == nil {
		out = []roomInfo{}
	}
	return out, nil
}

func (s *store) roomByID(roomID int64) (*roomInfo, error) {
	row := s.db.QueryRow(`SELECT r.id, r.name, r.type, r.creator_id, r.created_at,
		(SELECT COUNT(*) FROM room_members WHERE room_id = r.id),
		COALESCE(r.avatar, '')
		FROM rooms r WHERE r.id = ?`, roomID)
	var ri roomInfo
	err := row.Scan(&ri.ID, &ri.Name, &ri.Type, &ri.CreatorID, &ri.CreatedAt, &ri.MemberCount, &ri.Avatar)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	ri.CanChat = true
	return &ri, nil
}

func (s *store) isRoomMember(roomID, userID int64) (bool, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM room_members WHERE room_id = ? AND user_id = ?`, roomID, userID).Scan(&n)
	return n > 0, err
}

// ---------- 群管理员（v16） ----------
// isRoomAdmin：某人是不是某房的管理员（room_admins 里有行；群主本人不在表里，查群主用 creator_id）。
func (s *store) isRoomAdmin(roomID, userID int64) (bool, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM room_admins WHERE room_id = ? AND user_id = ?`, roomID, userID).Scan(&n)
	return n > 0, err
}

// roomAdminIDs：某房全部管理员 id（按任命时间先后；无管理员时返回空列表）。
func (s *store) roomAdminIDs(roomID int64) ([]int64, error) {
	rows, err := s.db.Query(`SELECT user_id FROM room_admins WHERE room_id = ? ORDER BY granted_at ASC, user_id ASC`, roomID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []int64{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, nil
}

// canManageRoom：某人能不能管理某房（群主或管理员；仅 group/default 房，私聊/匹配房一律不能）。
func (s *store) canManageRoom(roomID, userID int64) (bool, error) {
	ri, err := s.roomByID(roomID)
	if err != nil || ri == nil {
		return false, err
	}
	if ri.Type != "group" && ri.Type != "default" {
		return false, nil
	}
	if ri.CreatorID == userID {
		return true, nil
	}
	return s.isRoomAdmin(roomID, userID)
}

// setRoomAdmin：任命/撤销管理员（isAdmin=true 任命，false 撤销；撤销不存在的行视为成功，幂等）。
func (s *store) setRoomAdmin(roomID, userID, grantedBy int64, isAdmin bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if isAdmin {
		_, err := s.db.Exec(`INSERT OR IGNORE INTO room_admins (room_id, user_id, granted_by, granted_at) VALUES (?, ?, ?, ?)`,
			roomID, userID, grantedBy, time.Now().Unix())
		return err
	}
	_, err := s.db.Exec(`DELETE FROM room_admins WHERE room_id = ? AND user_id = ?`, roomID, userID)
	return err
}

func (s *store) roomMembers(roomID int64) ([]map[string]interface{}, error) {
	rows, err := s.db.Query(`SELECT u.id, u.username, COALESCE(u.uid, ''), u.display_name, u.avatar, u.signature,
		COALESCE(u.badge, ''),
		COALESCE(rm.nick, ''),
		CASE WHEN rm.user_id = r.creator_id THEN 1 ELSE 0 END,
		EXISTS (SELECT 1 FROM room_admins ra WHERE ra.room_id = rm.room_id AND ra.user_id = rm.user_id)
		FROM room_members rm JOIN users u ON rm.user_id = u.id
		JOIN rooms r ON r.id = rm.room_id
		WHERE rm.room_id = ? ORDER BY u.display_name`, roomID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []map[string]interface{}{}
	for rows.Next() {
		var id int64
		var username, uid, displayName, avatar, signature, badge, groupNick string
		var isCreator, isAdmin int
		if err := rows.Scan(&id, &username, &uid, &displayName, &avatar, &signature, &badge, &groupNick, &isCreator, &isAdmin); err != nil {
			return nil, err
		}
		out = append(out, map[string]interface{}{
			"user_id": id, "username": username, "uid": uid,
			"display_name": displayName, "avatar": avatar, "signature": signature, "badge": badge,
			"group_nick": groupNick, "is_creator": isCreator == 1, "is_admin": isAdmin == 1,
		})
	}
	return out, nil
}

// ---------- 未读数（v11） ----------
// 未读口径：某房间里别人发的、id 大于已读水位（last_read_msg_id）的未删除消息。
// 自己发的消息不算未读；游客时代 user_id 为 NULL 的旧消息也不算。
// 水位语义：进房间即标为已读（推到该房最新消息）；在房间里时新到的消息直接算已读。

// initReadRow：某用户刚加入某房间时建已读水位行，水位 = 该房间当前最新未删除消息 id
// （加入前的旧消息不算未读）。行已存在则不动（INSERT OR IGNORE）。
// 注意：本函数不加锁（单条语句原子执行）；调用点若已持 s.mu 也安全。
func (s *store) initReadRow(roomID, userID int64) {
	_, _ = s.db.Exec(`INSERT OR IGNORE INTO room_reads (room_id, user_id, last_read_msg_id)
		VALUES (?, ?, COALESCE((SELECT MAX(id) FROM messages WHERE room_id = ? AND deleted = 0), 0))`,
		roomID, userID, roomID)
}

// markRead：把某用户在某房间的已读水位推到该房间最新一条未删除消息。
func (s *store) markRead(roomID, userID int64) {
	s.markReadMany(roomID, []int64{userID})
}

// markReadMany：批量推已读水位（在该房间里的人：新消息直接算已读）。
func (s *store) markReadMany(roomID int64, userIDs []int64) {
	if len(userIDs) == 0 {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var maxID int64
	_ = s.db.QueryRow(`SELECT COALESCE(MAX(id), 0) FROM messages WHERE room_id = ? AND deleted = 0`, roomID).Scan(&maxID)
	for _, uid := range userIDs {
		_, _ = s.db.Exec(`INSERT OR REPLACE INTO room_reads (room_id, user_id, last_read_msg_id) VALUES (?, ?, ?)`, roomID, uid, maxID)
	}
}

// unreadCount：某用户在某房间的未读数。
func (s *store) unreadCount(roomID, userID int64) (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM messages m
		WHERE m.room_id = ? AND m.deleted = 0 AND m.user_id IS NOT NULL AND m.user_id != ?
		AND m.id > COALESCE((SELECT last_read_msg_id FROM room_reads WHERE room_id = ? AND user_id = ?), 0)`,
		roomID, userID, roomID, userID).Scan(&n)
	return n, err
}

// v28：私聊已读回执。
// roomType：房间类型（default/group/private/match）。
func (s *store) roomType(roomID int64) string {
	var t string
	_ = s.db.QueryRow(`SELECT COALESCE(type, '') FROM rooms WHERE id = ?`, roomID).Scan(&t)
	return t
}

// isDMRoom：是不是一对一房间（私聊/匹配房；只有这种房间才发已读回执）。
func (s *store) isDMRoom(roomID int64) bool {
	t := s.roomType(roomID)
	return t == "private" || t == "match"
}

// readWatermark：某用户在某房的已读水位。
func (s *store) readWatermark(roomID, userID int64) int64 {
	var w int64
	_ = s.db.QueryRow(`SELECT COALESCE(last_read_msg_id, 0) FROM room_reads WHERE room_id = ? AND user_id = ?`, roomID, userID).Scan(&w)
	return w
}

// peerWatermark：私聊/匹配房里对方的已读水位（两人房里除 viewerID 外的那个成员；不是两人房返回 0）。
func (s *store) peerWatermark(roomID, viewerID int64) int64 {
	ids, err := s.roomMemberIDs(roomID)
	if err != nil || len(ids) != 2 {
		return 0
	}
	for _, id := range ids {
		if id != viewerID {
			return s.readWatermark(roomID, id)
		}
	}
	return 0
}

// enrichReadReceipts：给历史消息补对方已读标记（仅私聊/匹配房、仅自己发的消息、id <= 对方水位）。
func (s *store) enrichReadReceipts(roomID, viewerID int64, msgs []message) {
	if !s.isDMRoom(roomID) {
		return
	}
	w := s.peerWatermark(roomID, viewerID)
	if w <= 0 {
		return
	}
	for i := range msgs {
		if msgs[i].UserID == viewerID && msgs[i].ID <= w {
			msgs[i].Read = 1
		}
	}
}

// ---------- 群聊管理（v8） ----------

// groupInfo：群聊资料（仅 type='group'）。
type groupInfo struct {
	ID             int64  `json:"id"`
	Name           string `json:"name"`
	Type           string `json:"type"`
	CreatorID      int64  `json:"creator_id"`
	Avatar         string `json:"avatar"`
	MemberCount    int    `json:"member_count"`
	InviteCode     string `json:"invite_code"`
	CreatedAt      int64  `json:"created_at"`
	Announcement   string `json:"announcement,omitempty"`    // v13：群公告
	AnnouncementAt int64  `json:"announcement_at,omitempty"` // v13：公告设置时间
}

// groupInfoByID：取群聊资料；不是群聊/默认群或不存在返回 nil。
// （v16：默认群也可进群资料页——群主与管理员在里面管理；邀请码只在群聊上有，默认群为空。）
func (s *store) groupInfoByID(roomID int64) (*groupInfo, error) {
	row := s.db.QueryRow(`SELECT r.id, r.name, r.type, r.creator_id,
		COALESCE(r.avatar, ''),
		(SELECT COUNT(*) FROM room_members WHERE room_id = r.id),
		COALESCE(r.invite_code, ''), r.created_at,
		COALESCE(r.announcement, ''), COALESCE(r.announcement_at, 0)
		FROM rooms r WHERE r.id = ? AND r.type IN ('group', 'default')`, roomID)
	var gi groupInfo
	err := row.Scan(&gi.ID, &gi.Name, &gi.Type, &gi.CreatorID, &gi.Avatar,
		&gi.MemberCount, &gi.InviteCode, &gi.CreatedAt, &gi.Announcement, &gi.AnnouncementAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &gi, nil
}

// groupInfoByInviteCode：按邀请码取群聊；码无效或不是群聊返回 nil。
func (s *store) groupInfoByInviteCode(code string) (*groupInfo, error) {
	if code == "" {
		return nil, nil
	}
	row := s.db.QueryRow(`SELECT r.id, r.name, r.type, r.creator_id,
		COALESCE(r.avatar, ''),
		(SELECT COUNT(*) FROM room_members WHERE room_id = r.id),
		COALESCE(r.invite_code, ''), r.created_at
		FROM rooms r WHERE r.invite_code = ? AND r.type = 'group'`, code)
	var gi groupInfo
	err := row.Scan(&gi.ID, &gi.Name, &gi.Type, &gi.CreatorID, &gi.Avatar,
		&gi.MemberCount, &gi.InviteCode, &gi.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &gi, nil
}

// roomMemberIDs：房间全部成员 id（用于向成员广播 rooms_changed）。
func (s *store) roomMemberIDs(roomID int64) ([]int64, error) {
	rows, err := s.db.Query(`SELECT user_id FROM room_members WHERE room_id = ?`, roomID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []int64{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, nil
}

// getGroupNick：取某人在某群的群内昵称（空 = 未设，用全局昵称）。
func (s *store) getGroupNick(roomID, userID int64) (string, error) {
	var nick string
	err := s.db.QueryRow(`SELECT COALESCE(nick, '') FROM room_members WHERE room_id = ? AND user_id = ?`,
		roomID, userID).Scan(&nick)
	if err == sql.ErrNoRows {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return nick, nil
}

// setGroupNick：设/清某人在某群的群内昵称（空串 = 清除）。调用方保证是成员。
func (s *store) setGroupNick(roomID, userID int64, nick string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	res, err := s.db.Exec(`UPDATE room_members SET nick = ? WHERE room_id = ? AND user_id = ?`,
		nick, roomID, userID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// kickMember：把某人移出群（删成员行；其消息历史保留；同时记一笔踢出记录，
// 被踢者之后用邀请链接也进不来——见 openStore 里的 room_kicked 表说明）。
func (s *store) kickMember(roomID, userID int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	res, err := s.db.Exec(`DELETE FROM room_members WHERE room_id = ? AND user_id = ?`, roomID, userID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	_, _ = s.db.Exec(`INSERT OR IGNORE INTO room_kicked (room_id, user_id, kicked_at) VALUES (?, ?, ?)`,
		roomID, userID, time.Now().Unix())
	// 被踢出群：水位行一并清掉（重进时再建）；管理员身份也一并清掉（不再是成员就不该留管理权）
	_, _ = s.db.Exec(`DELETE FROM room_reads WHERE room_id = ? AND user_id = ?`, roomID, userID)
	_, _ = s.db.Exec(`DELETE FROM room_admins WHERE room_id = ? AND user_id = ?`, roomID, userID)
	return nil
}

// kickedMember：已移出成员的一行（给群主/管理员看的移出名单）。
type kickedMember struct {
	UserID      int64  `json:"user_id"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	Avatar      string `json:"avatar"`
	UID         string `json:"uid"`
	KickedAt    int64  `json:"kicked_at"`
}

// kickedMembers：列出某群的已移出成员（按移出时间倒序）。
func (s *store) kickedMembers(roomID int64) ([]kickedMember, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.db.Query(`SELECT k.user_id, u.username, u.display_name, COALESCE(u.avatar, ''), COALESCE(u.uid, ''), k.kicked_at
		FROM room_kicked k JOIN users u ON u.id = k.user_id
		WHERE k.room_id = ? ORDER BY k.kicked_at DESC`, roomID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []kickedMember{}
	for rows.Next() {
		var m kickedMember
		if err := rows.Scan(&m.UserID, &m.Username, &m.DisplayName, &m.Avatar, &m.UID, &m.KickedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, nil
}

// unkickMember：把某人从移出名单里放回来，并直接恢复成员身份（消息历史本来就
// 保留；水位重建，加入前的群消息不算未读）。不在名单里返回 sql.ErrNoRows。
func (s *store) unkickMember(roomID, userID int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	res, err := s.db.Exec(`DELETE FROM room_kicked WHERE room_id = ? AND user_id = ?`, roomID, userID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	_, _ = s.db.Exec(`INSERT OR IGNORE INTO room_members (room_id, user_id, joined_at) VALUES (?, ?, ?)`,
		roomID, userID, time.Now().Unix())
	s.initReadRow(roomID, userID)
	return nil
}

// renameGroupRoom：改群名（群聊与默认群）。
func (s *store) renameGroupRoom(roomID int64, name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	res, err := s.db.Exec(`UPDATE rooms SET name = ? WHERE id = ? AND type IN ('group', 'default')`, name, roomID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// setRoomAvatar：改群头像 URL（群聊与默认群）。
func (s *store) setRoomAvatar(roomID int64, avatar string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	res, err := s.db.Exec(`UPDATE rooms SET avatar = ? WHERE id = ? AND type IN ('group', 'default')`, avatar, roomID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// errKicked：用户曾被踢出该群，邀请加入时拒绝（“不能再进”）。
var errKicked = errors.New("kicked from this group")

// joinGroupByInvite：用邀请码进群；已在群里返回 already=true（不重复加成员、不报错）；
// 曾被踢出返回 errKicked。
func (s *store) joinGroupByInvite(roomID, userID int64, ts int64) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var kicked int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM room_kicked WHERE room_id = ? AND user_id = ?`,
		roomID, userID).Scan(&kicked); err == nil && kicked > 0 {
		return false, errKicked
	}
	res, err := s.db.Exec(`INSERT OR IGNORE INTO room_members (room_id, user_id, joined_at) VALUES (?, ?, ?)`,
		roomID, userID, ts)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	if n > 0 {
		// 刚进群：水位取当时最新消息（加入前的群消息不算未读）
		s.initReadRow(roomID, userID)
	}
	return n == 0, nil
}

// ---------- 朋友圈 ----------

type momentLikeView struct {
	UserID int64  `json:"user_id"`
	Nick   string `json:"display_name"`
}

type momentCommentView struct {
	ID            int64  `json:"id"`
	UserID        int64  `json:"user_id"`
	Nick          string `json:"display_name"`
	Content       string `json:"content"`
	ReplyToUserID int64  `json:"reply_to_user_id,omitempty"`
	ReplyToNick   string `json:"reply_to_display_name,omitempty"`
	CreatedAt     int64  `json:"created_at"`
}

type momentView struct {
	ID        int64               `json:"id"`
	UserID    int64               `json:"user_id"`
	Nick      string              `json:"display_name"`
	Avatar    string              `json:"avatar"`
	Content   string              `json:"content"`
	CreatedAt int64               `json:"created_at"`
	Images    []string            `json:"images"`
	MediaKind string              `json:"media_kind,omitempty"` // v13：image | video（video 时 images 里只有 1 条视频 URL）
	Likes     []momentLikeView    `json:"likes"`
	LikedByMe bool                `json:"liked_by_me"`
	Comments  []momentCommentView `json:"comments"`
}

// momentMedia：发朋友圈时的一条媒体（图片或视频）。
type momentMedia struct {
	URL  string
	Kind string // image | video
}

// createMoment：发朋友圈（文字 + 媒体列表），返回朋友圈 id。
func (s *store) createMoment(userID int64, content string, media []momentMedia, ts int64) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	res, err := tx.Exec(`INSERT INTO moments (user_id, content, created_at) VALUES (?, ?, ?)`, userID, content, ts)
	if err != nil {
		return 0, err
	}
	mid, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	for i, m := range media {
		if m.Kind == "" {
			m.Kind = "image"
		}
		if _, err := tx.Exec(`INSERT INTO moment_images (moment_id, url, sort_order, media_kind) VALUES (?, ?, ?, ?)`, mid, m.URL, i, m.Kind); err != nil {
			return 0, err
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return mid, nil
}

// momentAuthor：朋友圈作者 id（不存在返回 0）。
func (s *store) momentAuthor(momentID int64) (int64, error) {
	var author int64
	err := s.db.QueryRow(`SELECT user_id FROM moments WHERE id = ?`, momentID).Scan(&author)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	return author, err
}

// momentVisibleTo：朋友圈对某用户是否可见（作者本人或作者的好友）。
// v13：任一方拉黑了另一方都不可见（互相不可见）。
func (s *store) momentVisibleTo(momentID, userID int64) (bool, error) {
	author, err := s.momentAuthor(momentID)
	if err != nil || author == 0 {
		return false, err
	}
	if author == userID {
		return true, nil
	}
	blocked, err := s.blockedEitherWay(author, userID)
	if err != nil {
		return false, err
	}
	if blocked {
		return false, nil
	}
	return s.isFriend(author, userID)
}

// visibleMomentAuthors：某用户发现页可见的作者 id（我 + 没被我“不看他”的好友）。
// v13：任一方拉黑的对方排除（互相不可见）。
func (s *store) visibleMomentAuthors(userID int64) ([]int64, error) {
	rows, err := s.db.Query(`SELECT friend_id FROM friends WHERE user_id = ? AND COALESCE(hide_moments, 0) = 0`, userID)
	if err != nil {
		return nil, err
	}
	visible := []int64{userID}
	for rows.Next() {
		var fid int64
		if err := rows.Scan(&fid); err == nil {
			visible = append(visible, fid)
		}
	}
	rows.Close()
	// 排除与我有拉黑关系的人（任一方向）
	brows, err := s.db.Query(`SELECT blocked_user_id FROM blocked WHERE user_id = ?
		UNION SELECT user_id FROM blocked WHERE blocked_user_id = ?`, userID, userID)
	if err != nil {
		return visible, nil // 拉黑表不存在（旧库未迁移）时按旧行为返回，不报错
	}
	blocked := map[int64]bool{}
	for brows.Next() {
		var bid int64
		if err := brows.Scan(&bid); err == nil {
			blocked[bid] = true
		}
	}
	brows.Close()
	out := visible[:0]
	for _, id := range visible {
		if id != userID && blocked[id] {
			continue
		}
		out = append(out, id)
	}
	return out, nil
}

// momentLikes：某条朋友圈的点赞列表（带昵称，按时间）。
func (s *store) momentLikes(momentID int64) ([]momentLikeView, error) {
	rows, err := s.db.Query(`SELECT l.user_id, u.display_name FROM moment_likes l JOIN users u ON l.user_id = u.id WHERE l.moment_id = ? ORDER BY l.created_at`, momentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []momentLikeView{}
	for rows.Next() {
		var lv momentLikeView
		if err := rows.Scan(&lv.UserID, &lv.Nick); err != nil {
			return nil, err
		}
		out = append(out, lv)
	}
	return out, nil
}

// listMoments：朋友圈列表（我 + 我的好友，倒序；before>0 时只取 id < before 的；返回 hasMore）。
// 注意：单连接池下不要在 rows 遍历里嵌套查库——先收完 rows，再批量取图片 / 点赞 / 评论。
func (s *store) listMoments(userID int64, beforeID int64, limit int) ([]momentView, bool, error) {
	if limit <= 0 || limit > 50 {
		limit = momentListLimit
	}
	// 可见作者：我 + 我的好友（好友表双向各一行，取我这一侧即可）。
	// v12：设了“不看他”的好友不出现在发现页（hide_moments = 1 的排除）。
	// v13：任一方拉黑的对方也不出现在发现页。
	visible, err := s.visibleMomentAuthors(userID)
	if err != nil {
		return nil, false, err
	}
	ph := make([]string, len(visible))
	args := make([]interface{}, 0, len(visible)+2)
	for i, id := range visible {
		ph[i] = "?"
		args = append(args, id)
	}
	q := `SELECT m.id, m.user_id, u.display_name, COALESCE(u.avatar, ''), m.content, m.created_at
		FROM moments m JOIN users u ON m.user_id = u.id
		WHERE m.user_id IN (` + strings.Join(ph, ",") + `)`
	if beforeID > 0 {
		q += ` AND m.id < ?`
		args = append(args, beforeID)
	}
	q += ` ORDER BY m.id DESC LIMIT ?`
	args = append(args, limit+1)
	mrows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, false, err
	}
	list := []momentView{}
	for mrows.Next() {
		var mv momentView
		if err := mrows.Scan(&mv.ID, &mv.UserID, &mv.Nick, &mv.Avatar, &mv.Content, &mv.CreatedAt); err != nil {
			mrows.Close()
			return nil, false, err
		}
		mv.Images = []string{}
		mv.Likes = []momentLikeView{}
		mv.Comments = []momentCommentView{}
		list = append(list, mv)
	}
	mrows.Close()
	hasMore := len(list) > limit
	if hasMore {
		list = list[:limit]
	}
	if err := s.hydrateMoments(list, userID); err != nil {
		return nil, false, err
	}
	return list, hasMore, nil
}

// hydrateMoments：给已取出的朋友圈列表批量补图片 / 点赞 / 评论（与 liked_by_me）。
// 注意：单连接池下不要在 rows 遍历里嵌套查库——调用前先收完 rows。
func (s *store) hydrateMoments(list []momentView, viewerID int64) error {
	if len(list) == 0 {
		return nil
	}
	ids := make([]int64, len(list))
	for i := range list {
		ids[i] = list[i].ID
	}
	idPh := make([]string, len(ids))
	idArgs := make([]interface{}, len(ids))
	for i, id := range ids {
		idPh[i] = "?"
		idArgs[i] = id
	}
	inList := strings.Join(idPh, ",")
	// 图片 / 视频（media_kind：image | video；一条朋友圈要么多图、要么 1 个视频）
	irows, err := s.db.Query(`SELECT moment_id, url, COALESCE(media_kind, 'image') FROM moment_images WHERE moment_id IN (`+inList+`) ORDER BY moment_id, sort_order`, idArgs...)
	if err != nil {
		return err
	}
	imgByID := map[int64][]string{}
	kindByID := map[int64]string{}
	for irows.Next() {
		var mid int64
		var url, kind string
		if err := irows.Scan(&mid, &url, &kind); err == nil {
			imgByID[mid] = append(imgByID[mid], url)
			if kind == "video" {
				kindByID[mid] = "video"
			}
		}
	}
	irows.Close()
	// 点赞（带昵称）
	lrows, err := s.db.Query(`SELECT l.moment_id, l.user_id, u.display_name FROM moment_likes l JOIN users u ON l.user_id = u.id WHERE l.moment_id IN (`+inList+`) ORDER BY l.moment_id, l.created_at`, idArgs...)
	if err != nil {
		return err
	}
	likeByID := map[int64][]momentLikeView{}
	for lrows.Next() {
		var mid, uid int64
		var nick string
		if err := lrows.Scan(&mid, &uid, &nick); err == nil {
			likeByID[mid] = append(likeByID[mid], momentLikeView{UserID: uid, Nick: nick})
		}
	}
	lrows.Close()
	// 评论（带昵称与被回复人昵称）
	crows, err := s.db.Query(`SELECT c.id, c.moment_id, c.user_id, u.display_name, c.content, c.reply_to_user_id, COALESCE(ru.display_name, ''), c.created_at
		FROM moment_comments c JOIN users u ON c.user_id = u.id LEFT JOIN users ru ON c.reply_to_user_id = ru.id
		WHERE c.moment_id IN (`+inList+`) ORDER BY c.moment_id, c.id`, idArgs...)
	if err != nil {
		return err
	}
	cmtByID := map[int64][]momentCommentView{}
	for crows.Next() {
		var cv momentCommentView
		var mid int64
		if err := crows.Scan(&cv.ID, &mid, &cv.UserID, &cv.Nick, &cv.Content, &cv.ReplyToUserID, &cv.ReplyToNick, &cv.CreatedAt); err == nil {
			cmtByID[mid] = append(cmtByID[mid], cv)
		}
	}
	crows.Close()
	for i := range list {
		if imgs, ok := imgByID[list[i].ID]; ok {
			list[i].Images = imgs
		}
		if kind, ok := kindByID[list[i].ID]; ok {
			list[i].MediaKind = kind
		}
		if likes, ok := likeByID[list[i].ID]; ok {
			list[i].Likes = likes
			for _, l := range likes {
				if l.UserID == viewerID {
					list[i].LikedByMe = true
					break
				}
			}
		}
		if cmts, ok := cmtByID[list[i].ID]; ok {
			list[i].Comments = cmts
		}
	}
	return nil
}

// listUserMoments：某一个人的朋友圈（倒序；before>0 时只取 id < before 的；返回 hasMore）。
// 可见性由调用方先验（本人或好友）；本函数只按作者过滤。
func (s *store) listUserMoments(viewerID, targetID int64, beforeID int64, limit int) ([]momentView, bool, error) {
	if limit <= 0 || limit > 50 {
		limit = momentListLimit
	}
	q := `SELECT m.id, m.user_id, u.display_name, COALESCE(u.avatar, ''), m.content, m.created_at
		FROM moments m JOIN users u ON m.user_id = u.id
		WHERE m.user_id = ?`
	args := []interface{}{targetID}
	if beforeID > 0 {
		q += ` AND m.id < ?`
		args = append(args, beforeID)
	}
	q += ` ORDER BY m.id DESC LIMIT ?`
	args = append(args, limit+1)
	mrows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, false, err
	}
	list := []momentView{}
	for mrows.Next() {
		var mv momentView
		if err := mrows.Scan(&mv.ID, &mv.UserID, &mv.Nick, &mv.Avatar, &mv.Content, &mv.CreatedAt); err != nil {
			mrows.Close()
			return nil, false, err
		}
		mv.Images = []string{}
		mv.Likes = []momentLikeView{}
		mv.Comments = []momentCommentView{}
		list = append(list, mv)
	}
	mrows.Close()
	hasMore := len(list) > limit
	if hasMore {
		list = list[:limit]
	}
	if err := s.hydrateMoments(list, viewerID); err != nil {
		return nil, false, err
	}
	return list, hasMore, nil
}

// momentViewByID：取一条朋友圈的完整视图（作者 + 图片 + 点赞 + 评论），供发帖后回显。
func (s *store) momentViewByID(momentID, viewerID int64) (*momentView, error) {
	var mv momentView
	err := s.db.QueryRow(`SELECT m.id, m.user_id, u.display_name, COALESCE(u.avatar, ''), m.content, m.created_at
		FROM moments m JOIN users u ON m.user_id = u.id WHERE m.id = ?`, momentID).Scan(&mv.ID, &mv.UserID, &mv.Nick, &mv.Avatar, &mv.Content, &mv.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	mv.Images = []string{}
	mv.Likes = []momentLikeView{}
	mv.Comments = []momentCommentView{}
	irows, err := s.db.Query(`SELECT url, COALESCE(media_kind, 'image') FROM moment_images WHERE moment_id = ? ORDER BY sort_order`, momentID)
	if err != nil {
		return nil, err
	}
	for irows.Next() {
		var u, kind string
		if err := irows.Scan(&u, &kind); err == nil {
			mv.Images = append(mv.Images, u)
			if kind == "video" {
				mv.MediaKind = "video"
			}
		}
	}
	irows.Close()
	likes, err := s.momentLikes(momentID)
	if err != nil {
		return nil, err
	}
	mv.Likes = likes
	for _, l := range likes {
		if l.UserID == viewerID {
			mv.LikedByMe = true
			break
		}
	}
	crows, err := s.db.Query(`SELECT c.id, c.user_id, u.display_name, c.content, c.reply_to_user_id, COALESCE(ru.display_name, ''), c.created_at
		FROM moment_comments c JOIN users u ON c.user_id = u.id LEFT JOIN users ru ON c.reply_to_user_id = ru.id
		WHERE c.moment_id = ? ORDER BY c.id`, momentID)
	if err != nil {
		return nil, err
	}
	for crows.Next() {
		var cv momentCommentView
		if err := crows.Scan(&cv.ID, &cv.UserID, &cv.Nick, &cv.Content, &cv.ReplyToUserID, &cv.ReplyToNick, &cv.CreatedAt); err == nil {
			mv.Comments = append(mv.Comments, cv)
		}
	}
	crows.Close()
	return &mv, nil
}

// toggleMomentLike：点赞/取消赞切换，返回切换后是否已赞。
func (s *store) toggleMomentLike(momentID, userID int64, ts int64) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM moment_likes WHERE moment_id = ? AND user_id = ?`, momentID, userID).Scan(&n); err != nil {
		return false, err
	}
	if n > 0 {
		_, err := s.db.Exec(`DELETE FROM moment_likes WHERE moment_id = ? AND user_id = ?`, momentID, userID)
		return false, err
	}
	_, err := s.db.Exec(`INSERT INTO moment_likes (moment_id, user_id, created_at) VALUES (?, ?, ?)`, momentID, userID, ts)
	return true, err
}

// addMomentComment：给朋友圈加评论，返回评论 id。
func (s *store) addMomentComment(momentID, userID int64, content string, replyToUserID int64, ts int64) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	res, err := s.db.Exec(`INSERT INTO moment_comments (moment_id, user_id, content, reply_to_user_id, created_at) VALUES (?, ?, ?, ?, ?)`, momentID, userID, content, replyToUserID, ts)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// momentCommentByID：取一条评论（带昵称与被回复人昵称），返回评论 + 所属朋友圈 id。
func (s *store) momentCommentByID(commentID int64) (*momentCommentView, int64, error) {
	var cv momentCommentView
	var mid int64
	err := s.db.QueryRow(`SELECT c.id, c.moment_id, c.user_id, u.display_name, c.content, c.reply_to_user_id, COALESCE(ru.display_name, ''), c.created_at
		FROM moment_comments c JOIN users u ON c.user_id = u.id LEFT JOIN users ru ON c.reply_to_user_id = ru.id
		WHERE c.id = ?`, commentID).Scan(&cv.ID, &mid, &cv.UserID, &cv.Nick, &cv.Content, &cv.ReplyToUserID, &cv.ReplyToNick, &cv.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, 0, nil
	}
	return &cv, mid, err
}

// deleteMomentComment：删自己的评论（不是自己的返回 ErrNoRows）。
func (s *store) deleteMomentComment(commentID, userID int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	res, err := s.db.Exec(`DELETE FROM moment_comments WHERE id = ? AND user_id = ?`, commentID, userID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// deleteMoment：删自己的朋友圈（连同图片/点赞/评论一起删；不是自己的返回 ErrNoRows）。
func (s *store) deleteMoment(momentID, userID int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.Exec(`DELETE FROM moments WHERE id = ? AND user_id = ?`, momentID, userID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	if _, err := tx.Exec(`DELETE FROM moment_images WHERE moment_id = ?`, momentID); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM moment_likes WHERE moment_id = ?`, momentID); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM moment_comments WHERE moment_id = ?`, momentID); err != nil {
		return err
	}
	return tx.Commit()
}

// matchPartnerIDs：我已有的灵魂匹配房对方 id 集合（匹配时排除，不重复配同一人）。
func (s *store) matchPartnerIDs(userID int64) (map[int64]bool, error) {
	rows, err := s.db.Query(`SELECT DISTINCT rm.user_id FROM room_members rm
		WHERE rm.room_id IN (
			SELECT r.id FROM rooms r JOIN room_members m ON m.room_id = r.id
			WHERE r.type = 'match' AND m.user_id = ?
		) AND rm.user_id != ?`, userID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64]bool{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, nil
}

// getOrCreateMatchRoom：复用/新建我与对方的灵魂匹配房。
func (s *store) getOrCreateMatchRoom(a, b int64, ts int64) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	roomID, err := s.getOrCreatePairRoomTx(tx, "match", a, b, ts)
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return roomID, nil
}

// ---------- 会话 ----------

func newSessionToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func (s *store) createSession(userID int64, now time.Time) (string, error) {
	token, err := newSessionToken()
	if err != nil {
		return "", err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err = s.db.Exec(`INSERT INTO sessions (token, user_id, created_at, expires_at) VALUES (?, ?, ?, ?)`,
		token, userID, now.Unix(), now.Add(sessionTTL).Unix())
	if err != nil {
		return "", err
	}
	return token, nil
}

// userByToken：会话有效才返回用户；过期会话顺手删掉。
func (s *store) userByToken(token string) (*user, error) {
	var userID, expiresAt int64
	err := s.db.QueryRow(`SELECT user_id, expires_at FROM sessions WHERE token = ?`, token).Scan(&userID, &expiresAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if expiresAt <= time.Now().Unix() {
		s.mu.Lock()
		s.db.Exec(`DELETE FROM sessions WHERE token = ?`, token)
		s.mu.Unlock()
		return nil, nil
	}
	return s.userByID(userID)
}

func (s *store) deleteSession(token string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.db.Exec(`DELETE FROM sessions WHERE token = ?`, token)
}

func setSessionCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		MaxAge:   int(sessionTTL / time.Second),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}

func clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}

// ---------- 限流 ----------

// windowLimiter：通用滑动窗口限流（注册、登录锁共用模式）。
type windowLimiter struct {
	mu     sync.Mutex
	window time.Duration
	max    int
	hits   map[string][]time.Time
}

func newWindowLimiter(window time.Duration, max int) *windowLimiter {
	return &windowLimiter{window: window, max: max, hits: map[string][]time.Time{}}
}

func (r *windowLimiter) allow(ip string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now()
	cutoff := now.Add(-r.window)
	ts := r.hits[ip]
	kept := ts[:0]
	for _, t := range ts {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	if len(kept) >= r.max {
		r.hits[ip] = kept
		return false
	}
	r.hits[ip] = append(kept, now)
	return true
}

// loginGuard：登录失败锁定（同 IP 连续失败 5 次锁 10 分钟）。
type loginGuard struct {
	mu     sync.Mutex
	fails  map[string]int
	locked map[string]time.Time
}

func newLoginGuard() *loginGuard {
	return &loginGuard{fails: map[string]int{}, locked: map[string]time.Time{}}
}

func (g *loginGuard) isLocked(ip string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	until, ok := g.locked[ip]
	if !ok {
		return false
	}
	if time.Now().After(until) {
		delete(g.locked, ip)
		g.fails[ip] = 0
		return false
	}
	return true
}

func (g *loginGuard) recordFail(ip string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.fails[ip]++
	if g.fails[ip] >= loginMaxFail {
		g.locked[ip] = time.Now().Add(loginLockTime)
		g.fails[ip] = 0
	}
}

func (g *loginGuard) recordSuccess(ip string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	delete(g.fails, ip)
	delete(g.locked, ip)
}

// ---------- Turnstile ----------

var tsClient = &http.Client{Timeout: 10 * time.Second}

func verifyTurnstile(secret, token, remoteIP string) bool {
	if secret == "" || token == "" {
		return false
	}
	form := url.Values{}
	form.Set("secret", secret)
	form.Set("response", token)
	if remoteIP != "" {
		form.Set("remoteip", remoteIP)
	}
	resp, err := tsClient.PostForm(turnstileURL, form)
	if err != nil {
		log.Printf("turnstile verify request failed: %v", err)
		return false
	}
	defer resp.Body.Close()
	var res struct {
		Success    bool     `json:"success"`
		ErrorCodes []string `json:"error-codes"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		log.Printf("turnstile verify decode failed: %v", err)
		return false
	}
	if !res.Success && len(res.ErrorCodes) > 0 {
		log.Printf("turnstile verify failed: %v", res.ErrorCodes)
	}
	return res.Success
}

// ---------- 注册图片验证码 ----------
//
// 注册默认用服务端发的 4 位数字图片验证码，不依赖第三方服务：
//
//	GET  /api/register/code  → {"ok":true, "id": "...", "image": "data:image/png;base64,..."}
//	POST /api/register       → {"username", "password", "captcha_id", "captcha_code"}
//
// 验证码由服务端生成、只存服务端（图里数字带抖动、错位与噪点；取图接口不返回数字本身）；
// 5 分钟有效、核对一次即作废（对错都作废，错了要重新取图）；没带验证码字段时才走可选的 Turnstile。
const (
	captchaLen     = 4
	captchaTTL     = 5 * time.Minute
	captchaWidth   = 132
	captchaHeight  = 48
	captchaMaxKept = 5000
)

// digitGlyphs：5x7 点阵数字字模（行优先，每行 5 位，1=落笔）。
var digitGlyphs = [10][7]string{
	{"01110", "10001", "10001", "10001", "10001", "10001", "01110"}, // 0
	{"00100", "01100", "00100", "00100", "00100", "00100", "01110"}, // 1
	{"01110", "10001", "00001", "00110", "01000", "10000", "11111"}, // 2
	{"11111", "00010", "00100", "00010", "00001", "10001", "01110"}, // 3
	{"00010", "00110", "01010", "10010", "11111", "00010", "00010"}, // 4
	{"11111", "10000", "11110", "00001", "00001", "10001", "01110"}, // 5
	{"00110", "01000", "10000", "11110", "10001", "10001", "01110"}, // 6
	{"11111", "00001", "00010", "00100", "01000", "01000", "01000"}, // 7
	{"01110", "10001", "10001", "01110", "10001", "10001", "01110"}, // 8
	{"01110", "10001", "10001", "01111", "00001", "00010", "01100"}, // 9
}

var captchaInk = []color.RGBA{
	{30, 64, 175, 255},  // 深蓝
	{134, 25, 143, 255}, // 紫红
	{13, 116, 128, 255}, // 深青
	{153, 27, 27, 255},  // 暗红
}

// renderCaptchaPNG 把 4 位数字画成带抖动与噪点的 PNG（纯标准库，无外部字体依赖）。
func renderCaptchaPNG(code string) ([]byte, error) {
	img := image.NewRGBA(image.Rect(0, 0, captchaWidth, captchaHeight))
	draw.Draw(img, img.Bounds(), &image.Uniform{color.RGBA{247, 247, 251, 255}}, image.Point{}, draw.Src)
	// 干扰线：2 条随机折线
	for i := 0; i < 2; i++ {
		c := color.RGBA{180, 180, 200, 255}
		x, y := randv2.IntN(20), randv2.IntN(captchaHeight)
		for s := 0; s < 6; s++ {
			nx, ny := x+randv2.IntN(30), y+randv2.IntN(21)-10
			if ny < 0 {
				ny = 0
			}
			if ny >= captchaHeight {
				ny = captchaHeight - 1
			}
			drawLine(img, x, y, nx, ny, c)
			x, y = nx, ny
		}
	}
	// 噪点
	for i := 0; i < 140; i++ {
		img.Set(randv2.IntN(captchaWidth), randv2.IntN(captchaHeight), color.RGBA{170, 170, 190, 255})
	}
	// 数字：每位 5x7 点阵放大 3 倍，带随机上下抖动与逐行错位
	const scale = 3
	const step = 29
	for i, ch := range code {
		d := int(ch - '0')
		if d < 0 || d > 9 {
			continue
		}
		ink := captchaInk[randv2.IntN(len(captchaInk))]
		slant := randv2.IntN(3) - 1 // 每行错位 -1/0/1
		ox := 12 + i*step
		oy := 11 + randv2.IntN(7) - 3
		for row := 0; row < 7; row++ {
			for col := 0; col < 5; col++ {
				if digitGlyphs[d][row][col] != '1' {
					continue
				}
				px := ox + col*scale + row*slant
				py := oy + row*scale
				for dy := 0; dy < scale; dy++ {
					for dx := 0; dx < scale; dx++ {
						img.Set(px+dx, py+dy, ink)
					}
				}
			}
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// drawLine：Bresenham 直线（只用于验证码干扰线）。
func drawLine(img *image.RGBA, x0, y0, x1, y1 int, c color.RGBA) {
	dx := x1 - x0
	if dx < 0 {
		dx = -dx
	}
	dy := y1 - y0
	if dy < 0 {
		dy = -dy
	}
	sx := 1
	if x1 < x0 {
		sx = -1
	}
	sy := 1
	if y1 < y0 {
		sy = -1
	}
	err := dx - dy
	for {
		img.Set(x0, y0, c)
		if x0 == x1 && y0 == y1 {
			return
		}
		e2 := 2 * err
		if e2 > -dy {
			err -= dy
			x0 += sx
		}
		if e2 < dx {
			err += dx
			y0 += sy
		}
	}
}

type captchaEntry struct {
	code      string
	expiresAt time.Time
}

type captchaStore struct {
	mu      sync.Mutex
	entries map[string]captchaEntry
}

func newCaptchaStore() *captchaStore {
	return &captchaStore{entries: map[string]captchaEntry{}}
}

func (s *captchaStore) sweepLocked(now time.Time) {
	for id, e := range s.entries {
		if now.After(e.expiresAt) {
			delete(s.entries, id)
		}
	}
}

// issue 生成一个 4 位验证码，返回 id 与 data URL 图片（数字本身只存服务端）。
func (s *captchaStore) issue() (string, string, error) {
	var digits [captchaLen]byte
	for i := range digits {
		n, err := rand.Int(rand.Reader, big.NewInt(10))
		if err != nil {
			return "", "", err
		}
		digits[i] = byte('0' + n.Int64())
	}
	code := string(digits[:])
	var idBytes [12]byte
	if _, err := rand.Read(idBytes[:]); err != nil {
		return "", "", err
	}
	id := hex.EncodeToString(idBytes[:])
	img, err := renderCaptchaPNG(code)
	if err != nil {
		return "", "", err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sweepLocked(time.Now())
	if len(s.entries) >= captchaMaxKept {
		s.entries = map[string]captchaEntry{}
	}
	s.entries[id] = captchaEntry{code: code, expiresAt: time.Now().Add(captchaTTL)}
	return id, "data:image/png;base64," + base64.StdEncoding.EncodeToString(img), nil
}

// verify 核对一次即作废（对错都作废）；过期、不存在、长度不对都返回 false。
func (s *captchaStore) verify(id, code string) bool {
	if id == "" || code == "" || len(code) != captchaLen {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.entries[id]
	delete(s.entries, id)
	if !ok || time.Now().After(e.expiresAt) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(e.code), []byte(code)) == 1
}

// handleRegisterCode：GET /api/register/code，取一张新的验证码图（点图可刷新）。
func handleRegisterCode(cs *captchaStore, rl *windowLimiter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		ip := clientIP(r)
		if !rl.allow(ip) {
			writeErr(w, http.StatusTooManyRequests, "取图太频繁，稍后再试")
			return
		}
		id, img, err := cs.issue()
		if err != nil {
			log.Printf("captcha issue failed: %v", err)
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "id": id, "image": img})
	}
}

// ---------- Hub（在线客户端） ----------

type onlineUser struct {
	Nick      string `json:"nick"`
	Avatar    string `json:"avatar,omitempty"`
	Signature string `json:"signature,omitempty"`
	UserID    int64  `json:"user_id,omitempty"`
	UID       string `json:"uid,omitempty"`
}

type hub struct {
	mu      sync.Mutex
	clients map[*client]bool
}

func newHub() *hub {
	return &hub{clients: map[*client]bool{}}
}

func (h *hub) add(c *client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.clients[c] = true
}

func (h *hub) remove(c *client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.clients, c)
}

func (h *hub) users() []onlineUser {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]onlineUser, 0, len(h.clients))
	for c := range h.clients {
		out = append(out, onlineUser{Nick: c.nick, Avatar: c.avatar, Signature: c.signature, UserID: c.userID, UID: c.uid})
	}
	return out
}

// broadcast：发给全部在线客户端（在线用户列表等全局事件）。
func (h *hub) broadcast(payload []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.clients {
		select {
		case c.send <- payload:
		default:
			// 客户端收得慢就跳过，不阻塞广播
		}
	}
}

// broadcastToRoom：只发给当前在该房间的客户端（房间消息、房间系统通知、删消息）。
func (h *hub) broadcastToRoom(roomID int64, payload []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.clients {
		if c.roomID != roomID {
			continue
		}
		select {
		case c.send <- payload:
		default:
		}
	}
}

// sendToUser：只发给指定用户的所有在线连接（好友申请通知、好友通过通知等）。
func (h *hub) sendToUser(userID int64, payload []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.clients {
		if c.userID != userID {
			continue
		}
		select {
		case c.send <- payload:
		default:
		}
	}
}

// kickFromRoom：把指定用户在指定房间的所有在线连接踢出（roomID 清零并推送 kicked 事件，
// 客户端收到后退出该房并刷新房间列表；服务端之后的消息/加入校验本就会拦住他）。
func (h *hub) kickFromRoom(userID, roomID int64) {
	b, _ := json.Marshal(map[string]interface{}{"type": "kicked", "room_id": roomID})
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.clients {
		if c.userID != userID || c.roomID != roomID {
			continue
		}
		c.roomID = 0
		select {
		case c.send <- b:
		default:
		}
	}
}

// disconnectUser：封禁时断开指定用户的所有在线连接（先推 banned 事件，客户端收到后提示；
// 会话已被删，连接断开后 onclose 会因 /api/me 401 回到登录页）。
func (h *hub) disconnectUser(userID int64) {
	b, _ := json.Marshal(map[string]interface{}{"type": "banned"})
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.clients {
		if c.userID != userID {
			continue
		}
		select {
		case c.send <- b:
		default:
		}
		c.conn.Close()
	}
}

// usersInRoom：当前在指定房间的在线用户 id（每人一次；v11 未读用）。
func (h *hub) usersInRoom(roomID int64) []int64 {
	seen := map[int64]bool{}
	var out []int64
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.clients {
		if c.roomID == roomID && !seen[c.userID] {
			seen[c.userID] = true
			out = append(out, c.userID)
		}
	}
	return out
}

// unreadTargets：某房间的成员里，在线、但没有任何连接在该房间的用户（每人一次）。
// 发消息者本人不算；在该房间里的人不算（他们直接看消息，不算未读）。
// 调用方算好未读数后用 sendUnread 推送。
func (h *hub) unreadTargets(roomID int64, memberIDs []int64, senderID int64) []int64 {
	memberSet := map[int64]bool{}
	for _, id := range memberIDs {
		memberSet[id] = true
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	inRoom := map[int64]bool{}
	for c := range h.clients {
		if c.roomID == roomID {
			inRoom[c.userID] = true
		}
	}
	seen := map[int64]bool{}
	var out []int64
	for c := range h.clients {
		if c.userID == senderID || !memberSet[c.userID] || inRoom[c.userID] || seen[c.userID] {
			continue
		}
		seen[c.userID] = true
		out = append(out, c.userID)
	}
	return out
}

// sendUnread：把某房间的未读数推给指定用户的所有在线连接（带服务端算好的权威计数，
// 前端收到后直接覆盖本地计数——多设备收到同一事件也不会重复累加）。
// v13：mentioned=true 表示水位之后有 @ 该用户的未读消息（前端在房间行显示“@我”）。
// v20：last_msg 是该房最新消息摘要（不在房里的人靠它实时更新列表预览；可为空）。
func (h *hub) sendUnread(userID, roomID int64, n int, mentioned bool, lm *lastMsg) {
	b, _ := json.Marshal(map[string]interface{}{"type": "unread", "room_id": roomID, "unread": n, "mentioned": mentioned, "last_msg": lm})
	h.sendToUser(userID, b)
}

// v28：私聊已读回执——某人已读水位推进后，通知房内另一方（只在私聊/匹配房里发，调用方先验房间类型）。
func (h *hub) broadcastRead(roomID, userID, lastRead int64) {
	b, _ := json.Marshal(map[string]interface{}{"type": "read", "room_id": roomID, "user_id": userID, "last_read_msg_id": lastRead})
	h.broadcastToRoom(roomID, b)
}

func (h *hub) broadcastUsers() {
	users := h.users()
	b, _ := json.Marshal(map[string]interface{}{
		"type":  "users",
		"count": len(users),
		"users": users,
	})
	h.broadcast(b)
}

func (h *hub) broadcastSystem(roomID int64, content string) {
	b, _ := json.Marshal(map[string]interface{}{
		"type":    "system",
		"content": html.EscapeString(content),
		"room_id": roomID,
	})
	h.broadcastToRoom(roomID, b)
}

// updateUser：用户改资料（显示名/签名/头像）后，刷新其所有在线连接的身份并广播用户列表。
func (h *hub) updateUser(userID int64, nick, avatar, signature string) {
	h.mu.Lock()
	for c := range h.clients {
		if c.userID == userID {
			c.nick = nick
			c.avatar = avatar
			c.signature = signature
		}
	}
	h.mu.Unlock()
	h.broadcastUsers()
}

// ---------- 客户端连接 ----------

type client struct {
	hub       *hub
	conn      *websocket.Conn
	send      chan []byte
	nick      string // 已转义的显示名
	avatar    string // 头像 URL
	signature string // 签名
	userID    int64  // 注册用户 id（必 > 0；未登录不接受连接）
	uid       string // 随机 5 位用户 ID
	roomID    int64  // 当前所在房间（0 = 未加入任何房间）
	ip        string
	dataDir   string // 数据目录（v15：WS 发视频/文件时校验文件确实存在）
}

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin:     func(r *http.Request) bool { return true },
}

type wsIn struct {
	Type      string  `json:"type"`
	Content   string  `json:"content"`
	RoomID    int64   `json:"room_id"`
	Kind      string  `json:"kind"`        // chat 消息类型：text（默认）| image | voice | video | file
	Meta      string  `json:"meta"`        // 媒体消息的 JSON（语音：{"duration": 秒数}；图片：可空）
	ReplyToID int64   `json:"reply_to_id"` // v13：引用的消息 id（可选）
	Mentions  []int64 `json:"mentions"`    // v13：@ 的用户 id 列表（可选；仅群聊有效）
}

func clientIP(r *http.Request) string {
	// 服务只监听 127.0.0.1，前面是 Caddy；取 X-Forwarded-For 首个，否则 RemoteAddr。
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		if ip := strings.TrimSpace(strings.Split(xff, ",")[0]); ip != "" {
			return ip
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func serveWS(h *hub, st *store, rl *windowLimiter, dataDir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 必须登录：握手前校验会话 cookie，无效/过期直接 401，拒绝升级。
		// 不接受任何游客连接。
		var authed *user
		if ck, err := r.Cookie(sessionCookie); err == nil && ck.Value != "" {
			if u, err := st.userByToken(ck.Value); err == nil && u != nil {
				authed = u
			}
		}
		if authed == nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Printf("ws upgrade failed: %v", err)
			return
		}
		c := &client{
			hub:       h,
			conn:      conn,
			send:      make(chan []byte, 256),
			ip:        clientIP(r),
			dataDir:   dataDir,
			userID:    authed.ID,
			uid:       authed.UID,
			nick:      html.EscapeString(authed.DisplayName),
			avatar:    authed.Avatar,
			signature: html.EscapeString(authed.Signature),
		}
		go c.writePump()
		c.readPump(st, rl)
	}
}

func (c *client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()
	for {
		select {
		case msg, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			w, err := c.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(msg)
			// 把积压的同批消息一起发出去
			n := len(c.send)
			for i := 0; i < n; i++ {
				w.Write([]byte{'\n'})
				w.Write(<-c.send)
			}
			if err := w.Close(); err != nil {
				return
			}
		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (c *client) sendJSON(v interface{}) {
	b, err := json.Marshal(v)
	if err != nil {
		return
	}
	select {
	case c.send <- b:
	default:
	}
}

func (c *client) readPump(st *store, rl *windowLimiter) {
	defer func() {
		if c.nick != "" {
			c.hub.remove(c)
			c.hub.broadcastUsers()
			// v19：不在这里发“离开了聊天室”——WebSocket 断开（掉线、切后台、锁屏、重连）
			// 不等于退群；以前每次断线都会在群里留一条系统消息。
			// 真正被踢走“已被…移出群聊”（kickMember 处发），不受影响。
			log.Printf("leave: %s (%s)", c.nick, c.ip)
		}
		close(c.send)
		c.conn.Close()
	}()
	c.conn.SetReadLimit(maxMessageSize)
	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	joined := false
	for {
		_, raw, err := c.conn.ReadMessage()
		if err != nil {
			return
		}
		var in wsIn
		if err := json.Unmarshal(raw, &in); err != nil {
			continue
		}
		// 加入/切换房间：校验我是该房成员；切换时先离开旧房。
		if in.Type == "join" {
			roomID := in.RoomID
			if roomID <= 0 {
				roomID = st.defaultRoomID
			}
			ok, err := st.isRoomMember(roomID, c.userID)
			if err != nil || !ok {
				c.sendJSON(map[string]interface{}{"type": "error", "content": "你不在这个房间"})
				continue
			}
			// 注意：私聊房即使已删好友也允许加入（看历史、看“已不是好友”提示），
			// 只是发消息时会被拦；加入不校验好友关系。
			oldRoom := c.roomID
			c.roomID = roomID
			// 进房间即标为已读（已读水位推到该房最新消息）
			st.markRead(roomID, c.userID)
			// v28：私聊已读回执——进房标已读后，通知对方
			if st.isDMRoom(roomID) {
				c.hub.broadcastRead(roomID, c.userID, st.readWatermark(roomID, c.userID))
			}
			// 首次加入或切换：向房内广播加入通知
			if !joined {
				c.hub.add(c)
				joined = true
			}
			c.sendJSON(map[string]interface{}{
				"type": "joined", "nick": c.nick, "avatar": c.avatar, "user_id": c.userID, "room_id": roomID,
			})
			hist, err := st.recent(roomID, historyLimit)
			if err != nil {
				log.Printf("history failed: %v", err)
				hist = []message{}
			}
			// v28：私聊已读回执——历史里自己发的消息带上对方已读标记
			st.enrichReadReceipts(roomID, c.userID, hist)
			c.sendJSON(map[string]interface{}{"type": "history", "messages": hist, "room_id": roomID})
			c.hub.broadcastUsers()
			if oldRoom != roomID {
				c.hub.broadcastSystem(roomID, c.nick+" 加入了聊天室")
			}
			log.Printf("join: %s room=%d (%s)", c.nick, roomID, c.ip)
			continue
		}
		if !joined || c.roomID <= 0 {
			continue
		}
		if in.Type != "chat" {
			continue
		}
		// v18：被站长禁用的账号不能发消息（登录时已拦；这里拦已登录会话）。
		if dis, _ := st.isUserDisabled(c.userID); dis {
			c.sendJSON(map[string]interface{}{"type": "error", "content": "账号已被禁用"})
			continue
		}
		// 按 kind 分流：文字走原有校验；图片/语音的 content 必须是本站上传接口签发的 URL。
		kind := in.Kind
		if kind == "" {
			kind = "text"
		}
		var safeContent, meta string
		switch kind {
		case "text":
			content := strings.TrimSpace(in.Content)
			if content == "" {
				continue
			}
			if len([]rune(content)) > maxContentLen {
				c.sendJSON(map[string]interface{}{"type": "error", "content": "消息太长了，最多 2000 字"})
				continue
			}
			safeContent = html.EscapeString(content)
			meta = ""
		case "image":
			url := strings.TrimSpace(in.Content)
			if !validMediaURL(url, "/images/", avatarTypes) {
				c.sendJSON(map[string]interface{}{"type": "error", "content": "图片地址无效，请重新上传"})
				continue
			}
			safeContent = url
			meta = normalizeMeta(in.Meta)
		case "voice":
			url := strings.TrimSpace(in.Content)
			if !validMediaURL(url, "/voice/", voiceTypes) {
				c.sendJSON(map[string]interface{}{"type": "error", "content": "语音地址无效，请重新上传"})
				continue
			}
			dur, ok := parseVoiceMeta(in.Meta)
			if !ok || dur > maxVoiceSeconds {
				c.sendJSON(map[string]interface{}{"type": "error", "content": "语音不能超过 60 秒"})
				continue
			}
			safeContent = url
			meta = `{"duration":` + strconv.FormatFloat(float64(int(dur*10))/10, 'f', 1, 64) + `}`
		case "video":
			// v15：聊天视频——URL 须是本站 /videos/ 下的文件且确实存在（防外链与伪造 URL）；
			// meta 可选，带 size 就透传（前端显示大小用），非法则丢弃。
			url := strings.TrimSpace(in.Content)
			if !validMediaURL(url, "/videos/", videoTypes) || !c.mediaFileExists("videos", url, "/videos/") {
				c.sendJSON(map[string]interface{}{"type": "error", "content": "视频地址无效，请重新上传"})
				continue
			}
			safeContent = url
			meta = normalizeMeta(in.Meta)
		case "file":
			// v15：聊天文件——URL 须是本站 /files/ 下的文件且确实存在；
			// meta 必须带清洗后的原始文件名与字节数（服务端解析并重序列化，防脏数据入库）。
			url := strings.TrimSpace(in.Content)
			if !validFileURL(url) || !c.mediaFileExists("files", url, "/files/") {
				c.sendJSON(map[string]interface{}{"type": "error", "content": "文件地址无效，请重新上传"})
				continue
			}
			fm, ok := parseFileMeta(in.Meta)
			if !ok {
				c.sendJSON(map[string]interface{}{"type": "error", "content": "文件信息无效，请重新上传"})
				continue
			}
			safeContent = url
			meta = fm
		default:
			continue // 未知 kind，直接忽略
		}
		// 图片/语音与文字共用同一条消息限流。
		if !rl.allow(c.ip) {
			c.sendJSON(map[string]interface{}{"type": "error", "content": "发言太快了，稍等一下再发"})
			continue
		}
		// 发消息前再校验一次：仍是该房成员；私聊房还须双方仍是好友。
		ri, _ := st.roomByID(c.roomID)
		if ri == nil {
			c.sendJSON(map[string]interface{}{"type": "error", "content": "房间不存在"})
			continue
		}
		if ok, _ := st.isRoomMember(c.roomID, c.userID); !ok {
			c.sendJSON(map[string]interface{}{"type": "error", "content": "你不在这个房间"})
			continue
		}
		if ri.Type == "private" {
			var peerID int64
			_ = st.db.QueryRow(`SELECT user_id FROM room_members WHERE room_id = ? AND user_id != ? LIMIT 1`,
				c.roomID, c.userID).Scan(&peerID)
			if peerID > 0 {
				if f, _ := st.isFriend(c.userID, peerID); !f {
					c.sendJSON(map[string]interface{}{"type": "error", "content": "已不是好友，无法发送"})
					continue
				}
				// v13：对方拉黑了我，我不能再给对方发私聊
				if blk, _ := st.isBlocked(peerID, c.userID); blk {
					c.sendJSON(map[string]interface{}{"type": "error", "content": "对方已将你拉黑，无法发送"})
					continue
				}
			}
		}
		// v13 引用校验：引用的消息必须存在且在同一房间（不存在/跨房 → 报错）
		var replyToID int64
		var replySummary *replySummary
		if in.ReplyToID > 0 {
			orig, err := st.messageByID(in.ReplyToID)
			if err != nil || orig == nil {
				c.sendJSON(map[string]interface{}{"type": "error", "content": "引用的消息不存在"})
				continue
			}
			if orig.RoomID != c.roomID {
				c.sendJSON(map[string]interface{}{"type": "error", "content": "只能引用本房间的消息"})
				continue
			}
			replyToID = in.ReplyToID
			replySummary = orig.toSummary()
		}
		// v13 @ 校验：只在群聊（group/default）里有效；被 @ 的人必须都是该房成员。
		// 私聊里 mentions 直接忽略。
		var mentionsStr string
		var mentionRefs []mentionRef
		if ri.Type == "group" || ri.Type == "default" {
			if len(in.Mentions) > 0 {
				clean, refs, ok := st.validateMentions(c.roomID, in.Mentions)
				if !ok {
					c.sendJSON(map[string]interface{}{"type": "error", "content": "被 @ 的人不在这个群里"})
					continue
				}
				mentionsStr = mentionsToDB(clean)
				mentionRefs = refs
			}
		}
		// 群内昵称：该用户在这个群里设了群内昵称就用它（只在群里生效），没设用全局显示名。
		// nick 入库前已转义；历史消息保留发送时的昵称。
		safeNick := c.nick // 已在加入时转义
		if gn, err := st.getGroupNick(c.roomID, c.userID); err == nil && gn != "" {
			safeNick = html.EscapeString(gn)
		}
		ts := time.Now().Unix()
		id, err := st.insert(c.roomID, safeNick, safeContent, kind, meta, ts, c.userID, replyToID, mentionsStr)
		if err != nil {
			log.Printf("insert failed: %v", err)
			c.sendJSON(map[string]interface{}{"type": "error", "content": "发送失败，请重试"})
			continue
		}
		// v18：新消息带发消息人身份（群主/管理员徽章用）
		role := ""
		if roles := st.senderRoles(c.roomID, []int64{c.userID}); roles != nil {
			role = roles[c.userID]
		}
		// v22：新消息带发消息人的用户认证徽章（私聊里只认它）。
		badge := ""
		if badges := st.userBadges([]int64{c.userID}); badges != nil {
			badge = badges[c.userID]
		}
		// v20：新消息的预览文案（列表预览用）；顺手拼好 last_msg 供未读事件带上。
		preview := messagePreview(kind, safeContent, meta, 0)
		lm := &lastMsg{ID: id, UserID: c.userID, Sender: safeNick, Kind: kind, CreatedAt: ts, Preview: preview}
		if kind == "text" {
			lm.Content = truncateRunes(safeContent, 30)
		} else if kind == "file" {
			lm.Content = fileNameFromMeta(meta)
		}
		b, _ := json.Marshal(map[string]interface{}{
			"type":        "message",
			"id":          id,
			"nick":        safeNick,
			"content":     safeContent,
			"created_at":  ts,
			"avatar":      c.avatar,
			"user_id":     c.userID,
			"room_id":     c.roomID,
			"kind":        kind,
			"meta":        meta,
			"role":        role,
			"badge":       badge,
			"preview":     preview,
			"reply_to_id": replyToID,
			"reply_to":    replySummary,
			"mentions":    mentionRefs,
		})
		c.hub.broadcastToRoom(c.roomID, b)
		// 未读（v11）：在该房间里的人，新消息直接算已读（推进已读水位）；
		// 不在该房间的在线成员，推未读数（服务端算好的权威计数）。
		inRoom := c.hub.usersInRoom(c.roomID)
		st.markReadMany(c.roomID, inRoom)
		// v28：私聊已读回执——在房里的人读了这条新消息，通知发消息的人
		if st.isDMRoom(c.roomID) {
			for _, uid := range inRoom {
				if uid == c.userID {
					continue
				}
				c.hub.broadcastRead(c.roomID, uid, st.readWatermark(c.roomID, uid))
			}
		}
		if memberIDs, err := st.roomMemberIDs(c.roomID); err == nil {
			for _, uid := range c.hub.unreadTargets(c.roomID, memberIDs, c.userID) {
				if n, err := st.unreadCount(c.roomID, uid); err == nil {
					mentioned := mentionsStr != "" && strings.Contains(mentionsStr, ","+strconv.FormatInt(uid, 10)+",")
					c.hub.sendUnread(uid, c.roomID, n, mentioned, lm)
				}
			}
		}
	}
}

// ---------- 用户 API ----------

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]interface{}{"ok": false, "error": msg})
}

// authUser：从会话 cookie 取当前登录用户；未登录返回 nil。
func authUser(st *store, r *http.Request) *user {
	ck, err := r.Cookie(sessionCookie)
	if err != nil || ck.Value == "" {
		return nil
	}
	u, err := st.userByToken(ck.Value)
	if err != nil || u == nil {
		return nil
	}
	return u
}

func validUsername(s string) bool {
	n := len([]rune(s))
	return n >= minUsernameLen && n <= maxUsernameLen && usernameRe.MatchString(s)
}

func validPassword(s string) bool {
	n := len([]rune(s))
	return n >= minPasswordLen && n <= maxPasswordLen
}

func issueSession(w http.ResponseWriter, st *store, u *user) {
	token, err := st.createSession(u.ID, time.Now())
	if err != nil {
		log.Printf("create session failed: %v", err)
		return
	}
	setSessionCookie(w, token)
}

func handleRegister(st *store, rl *windowLimiter, turnstileSecret string, cs *captchaStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		var req struct {
			Username    string `json:"username"`
			Password    string `json:"password"`
			Token       string `json:"turnstile_token"`
			CaptchaID   string `json:"captcha_id"`
			CaptchaCode string `json:"captcha_code"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "bad json")
			return
		}
		req.Username = strings.TrimSpace(req.Username)
		// 1. 先校验格式
		if !validUsername(req.Username) {
			writeErr(w, http.StatusBadRequest, "用户名需 2-20 位汉字、字母、数字或下划线")
			return
		}
		if !validPassword(req.Password) {
			writeErr(w, http.StatusBadRequest, "密码需 6-64 位")
			return
		}
		// 2. 注册限流：同 IP 每小时最多 5 次（格式通过才计数）
		ip := clientIP(r)
		if !rl.allow(ip) {
			writeErr(w, http.StatusTooManyRequests, "注册太频繁，稍后再试")
			return
		}
		// 3. 人机验证：带了验证码字段就核对 4 位图片验证码（通过即放行）；
		//    没带验证码才走 Turnstile；两者都没有/都失败时 fail-closed，绝不放行。
		if req.CaptchaID != "" || req.CaptchaCode != "" {
			if !cs.verify(req.CaptchaID, req.CaptchaCode) {
				writeErr(w, http.StatusForbidden, "验证码不对或已过期，请重新输入")
				return
			}
		} else {
			if turnstileSecret == "" {
				writeErr(w, http.StatusForbidden, "turnstile not configured")
				return
			}
			if !verifyTurnstile(turnstileSecret, req.Token, ip) {
				writeErr(w, http.StatusForbidden, "人机验证未通过")
				return
			}
		}
		// 4. 建用户
		hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		id, err := st.createUser(req.Username, string(hash), time.Now().Unix())
		if err != nil {
			if strings.Contains(err.Error(), "UNIQUE") {
				writeErr(w, http.StatusConflict, "用户名已被注册")
				return
			}
			log.Printf("create user failed: %v", err)
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		u, err := st.userByID(id)
		if err != nil || u == nil {
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		issueSession(w, st, u)
		log.Printf("register: %s (%s)", u.Username, ip)
		writeJSON(w, http.StatusCreated, map[string]interface{}{"ok": true, "user": u.public()})
	}
}

func handleLogin(st *store, guard *loginGuard) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		var req struct {
			Username string `json:"username"`
			Password string `json:"password"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "bad json")
			return
		}
		ip := clientIP(r)
		if guard.isLocked(ip) {
			writeErr(w, http.StatusTooManyRequests, "失败次数过多，请 10 分钟后再试")
			return
		}
		u, err := st.userByUsername(strings.TrimSpace(req.Username))
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		if u == nil || bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(req.Password)) != nil {
			guard.recordFail(ip)
			writeErr(w, http.StatusUnauthorized, "用户名或密码不对")
			return
		}
		// v18：被站长禁用的账号不能登录（密码对了才提示禁用，避免泄露账号是否存在）。
		if u.Disabled != 0 {
			writeErr(w, http.StatusForbidden, "账号已被禁用")
			return
		}
		guard.recordSuccess(ip)
		issueSession(w, st, u)
		log.Printf("login: %s (%s)", u.Username, ip)
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "user": u.public()})
	}
}

func handleLogout(st *store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		if ck, err := r.Cookie(sessionCookie); err == nil && ck.Value != "" {
			st.deleteSession(ck.Value)
		}
		clearSessionCookie(w)
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true})
	}
}

// handleBoot：v31 启动一次拿齐——我的信息 + 房间列表 + 好友 + 好友申请（原来前端并行发 4 个请求）。
// 旧接口 /api/me、/api/rooms、/api/friends、/api/friends/requests 全部保留（旧前端与兜底仍用它们）。
func handleBoot(st *store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u := authUser(st, r)
		if u == nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		rooms, err := st.myRooms(u.ID)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		friends, err := st.friendsList(u.ID)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		incoming, err := st.incomingRequests(u.ID)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		outgoing, err := st.outgoingRequests(u.ID)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"ok": true, "user": u.public(), "rooms": rooms, "friends": friends,
			"incoming": incoming, "outgoing": outgoing,
		})
	}
}

func handleMe(st *store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u := authUser(st, r)
		if u == nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "user": u.public()})
	}
}

func handleProfile(st *store, h *hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		u := authUser(st, r)
		if u == nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		var req struct {
			DisplayName *string `json:"display_name"`
			Signature   *string `json:"signature"`
			Region      *string `json:"region"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "bad json")
			return
		}
		var dn, sg, rg *string
		if req.DisplayName != nil {
			v := strings.TrimSpace(*req.DisplayName)
			if n := len([]rune(v)); n < 1 || n > maxDisplayLen {
				writeErr(w, http.StatusBadRequest, "显示名需 1-20 个字")
				return
			}
			dn = &v
		}
		if req.Signature != nil {
			v := *req.Signature
			if len([]rune(v)) > maxSignature {
				writeErr(w, http.StatusBadRequest, "签名最多 100 个字")
				return
			}
			sg = &v
		}
		if req.Region != nil {
			v := strings.TrimSpace(*req.Region)
			if len([]rune(v)) > maxRegionLen {
				writeErr(w, http.StatusBadRequest, "地区最多 50 个字")
				return
			}
			rg = &v
		}
		if dn == nil && sg == nil && rg == nil {
			writeErr(w, http.StatusBadRequest, "nothing to update")
			return
		}
		if err := st.updateProfile(u.ID, dn, sg, rg); err != nil {
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		nu, err := st.userByID(u.ID)
		if err != nil || nu == nil {
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		// 刷新该用户所有在线连接的身份，并广播用户列表
		h.updateUser(nu.ID, html.EscapeString(nu.DisplayName), nu.Avatar, html.EscapeString(nu.Signature))
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "user": nu.public()})
	}
}

// ---------- 社交 API ----------

// handleSearch：搜用户（用户名模糊或 5 位 UID 精确），带我与对方的关系状态。
func handleSearch(st *store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u := authUser(st, r)
		if u == nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		q := strings.TrimSpace(r.URL.Query().Get("q"))
		if q == "" {
			// 关键词为空返回空列表，不要返回全部
			writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "users": []interface{}{}, "messages": []interface{}{}, "moments": []interface{}{}})
			return
		}
		results, err := st.searchUsers(q, 20)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		out := []map[string]interface{}{}
		for _, m := range results {
			id := m["user_id"].(int64)
			isSelf := id == u.ID
			isFriend := false
			hasPending := false
			if !isSelf {
				isFriend, _ = st.isFriend(u.ID, id)
				if !isFriend {
					if pr, _ := st.pendingRequestBetween(u.ID, id); pr != nil {
						hasPending = true
					}
				}
			}
			m["is_self"] = isSelf
			m["is_friend"] = isFriend
			m["has_pending"] = hasPending
			out = append(out, m)
		}
		// v13：消息 + 朋友圈两组搜索结果（只搜我能看的内容）
		msgs, err := st.searchMessages(u.ID, q, 20)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		moms, err := st.searchMoments(u.ID, q, 20)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "users": out, "messages": msgs, "moments": moms})
	}
}

// searchMessages：搜我所在房间的消息（每组最多 20 条）。
// 文字消息按内容 LIKE；图片/语音/视频按发送者昵称匹配，摘要为 [图片]/[语音]/[视频]；
// 文件消息按 meta 里的原始文件名或发送者昵称匹配，摘要为 [文件] 文件名。
// 已撤回/已删除的消息不返回；撤回消息的内容本来就不下发。
func (s *store) searchMessages(userID int64, q string, limit int) ([]map[string]interface{}, error) {
	pat := "%" + escapeLike(q) + "%"
	rows, err := s.db.Query(`SELECT m.id, m.room_id, r.name, m.nick, COALESCE(m.user_id, 0),
		COALESCE(m.kind, 'text'), m.content, COALESCE(m.meta, ''), m.created_at
		FROM messages m JOIN rooms r ON m.room_id = r.id
		JOIN room_members rm ON rm.room_id = m.room_id AND rm.user_id = ?
		WHERE m.deleted = 0 AND COALESCE(m.recalled, 0) = 0
		AND ((COALESCE(m.kind, 'text') = 'text' AND m.content LIKE ? ESCAPE '\')
			OR (COALESCE(m.kind, 'text') = 'file' AND COALESCE(m.meta, '') LIKE ? ESCAPE '\')
			OR (COALESCE(m.kind, 'text') != 'text' AND m.nick LIKE ? ESCAPE '\'))
		ORDER BY m.id DESC LIMIT ?`, userID, pat, pat, pat, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []map[string]interface{}{}
	for rows.Next() {
		var id, roomID, senderID, createdAt int64
		var roomName, nick, kind, content, meta string
		if err := rows.Scan(&id, &roomID, &roomName, &nick, &senderID, &kind, &content, &meta, &createdAt); err != nil {
			return nil, err
		}
		summary := content
		switch kind {
		case "image":
			summary = "[图片]"
		case "voice":
			summary = "[语音]"
		case "video":
			summary = "[视频]"
		case "file":
			summary = "[文件]"
			if fn := fileNameFromMeta(meta); fn != "" {
				summary = "[文件] " + fn
			}
		}
		out = append(out, map[string]interface{}{
			"message_id": id, "room_id": roomID, "room_name": roomName,
			"sender_id": senderID, "sender_nick": nick,
			"summary": summary, "kind": kind, "created_at": createdAt,
		})
	}
	return out, nil
}

// searchMoments：搜我能看的朋友圈（我 + 好友，排除“不看他”与拉黑）。
func (s *store) searchMoments(userID int64, q string, limit int) ([]map[string]interface{}, error) {
	visible, err := s.visibleMomentAuthors(userID)
	if err != nil {
		return nil, err
	}
	if len(visible) == 0 {
		return []map[string]interface{}{}, nil
	}
	ph := make([]string, len(visible))
	args := make([]interface{}, 0, len(visible)+2)
	for i, id := range visible {
		ph[i] = "?"
		args = append(args, id)
	}
	pat := "%" + escapeLike(q) + "%"
	args = append(args, pat, limit)
	rows, err := s.db.Query(`SELECT m.id, m.user_id, u.display_name, COALESCE(u.avatar, ''), m.content, m.created_at
		FROM moments m JOIN users u ON m.user_id = u.id
		WHERE m.user_id IN (`+strings.Join(ph, ",")+`) AND m.content LIKE ? ESCAPE '\'
		ORDER BY m.id DESC LIMIT ?`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []map[string]interface{}{}
	for rows.Next() {
		var id, authorID, createdAt int64
		var nick, avatar, content string
		if err := rows.Scan(&id, &authorID, &nick, &avatar, &content, &createdAt); err != nil {
			return nil, err
		}
		out = append(out, map[string]interface{}{
			"moment_id": id, "user_id": authorID, "nick": nick, "avatar": avatar,
			"summary": content, "created_at": createdAt,
		})
	}
	return out, nil
}

// handleFriendRequest：发好友申请（附一条打招呼，非好友间唯一可发的一条消息）。
func handleFriendRequest(st *store, h *hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		u := authUser(st, r)
		if u == nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		var req struct {
			To      string `json:"to"`
			Message string `json:"message"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "bad json")
			return
		}
		to := strings.TrimSpace(req.To)
		msg := strings.TrimSpace(req.Message)
		if to == "" {
			writeErr(w, http.StatusBadRequest, "请填写用户名或 ID")
			return
		}
		if n := len([]rune(msg)); n < 1 || n > maxFriendReqMsg {
			writeErr(w, http.StatusBadRequest, "打招呼需 1-200 个字")
			return
		}
		// 解析对方：5 位数字按 UID 精确查，否则按用户名查
		var target *user
		var err error
		if len(to) == 5 && isAllDigits(to) {
			target, err = st.userByUID(to)
		} else {
			target, err = st.userByUsername(to)
		}
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		if target == nil {
			writeErr(w, http.StatusNotFound, "找不到这个用户")
			return
		}
		if target.ID == u.ID {
			writeErr(w, http.StatusBadRequest, "不能添加自己为好友")
			return
		}
		if f, _ := st.isFriend(u.ID, target.ID); f {
			writeErr(w, http.StatusBadRequest, "你们已经是好友了")
			return
		}
		// v13：对方拉黑了我，我不能再给对方发好友申请
		if blk, _ := st.isBlocked(target.ID, u.ID); blk {
			writeErr(w, http.StatusForbidden, "对方已将你拉黑")
			return
		}
		if pr, _ := st.pendingRequestBetween(u.ID, target.ID); pr != nil {
			if pr.FromUserID == u.ID {
				writeErr(w, http.StatusBadRequest, "已发送过申请，等对方通过")
				return
			}
			writeErr(w, http.StatusBadRequest, "对方已向你发送申请，请在申请列表中处理")
			return
		}
		id, err := st.createFriendRequest(u.ID, target.ID, msg, time.Now().Unix())
		if err != nil {
			log.Printf("create friend request failed: %v", err)
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		// 实时推给对方（在线时立即看到申请）
		b, _ := json.Marshal(map[string]interface{}{"type": "friend_request", "request_id": id})
		h.sendToUser(target.ID, b)
		log.Printf("friend request: %s -> %s", u.Username, target.Username)
		writeJSON(w, http.StatusCreated, map[string]interface{}{"ok": true, "request_id": id})
	}
}

// handleFriendRequests：我收到的 + 我发出的待处理好友申请。
func handleFriendRequests(st *store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u := authUser(st, r)
		if u == nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		incoming, err := st.incomingRequests(u.ID)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		outgoing, err := st.outgoingRequests(u.ID)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "incoming": incoming, "outgoing": outgoing})
	}
}

// handleFriendAccept：同意好友申请（仅收件人），建双向好友 + 私聊房。
func handleFriendAccept(st *store, h *hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		u := authUser(st, r)
		if u == nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		var req struct {
			RequestID int64 `json:"request_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "bad json")
			return
		}
		fr, err := st.requestByID(req.RequestID)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		if fr == nil {
			writeErr(w, http.StatusNotFound, "申请不存在")
			return
		}
		roomID, err := st.acceptRequest(req.RequestID, u.ID, time.Now().Unix())
		if err != nil {
			if err == sql.ErrNoRows {
				writeErr(w, http.StatusNotFound, "申请不存在")
			} else if err.Error() == "not the recipient" {
				writeErr(w, http.StatusForbidden, "只有收件人才能处理这条申请")
			} else if err.Error() == "already handled" {
				writeErr(w, http.StatusBadRequest, "这条申请已经处理过了")
			} else {
				log.Printf("accept request failed: %v", err)
				writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			}
			return
		}
		// 通知双方刷新房间列表；私聊房建好即可聊
		b, _ := json.Marshal(map[string]interface{}{"type": "rooms_changed"})
		h.sendToUser(u.ID, b)
		h.sendToUser(fr.FromUserID, b)
		b2, _ := json.Marshal(map[string]interface{}{"type": "friend_accepted", "room_id": roomID, "friend_id": fr.FromUserID})
		h.sendToUser(fr.FromUserID, b2)
		log.Printf("friend accepted: req=%d room=%d", req.RequestID, roomID)
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "room_id": roomID})
	}
}

// handleFriendDecline：拒绝好友申请（仅收件人）；拒绝后对方可重新申请。
func handleFriendDecline(st *store, h *hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		u := authUser(st, r)
		if u == nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		var req struct {
			RequestID int64 `json:"request_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "bad json")
			return
		}
		fr, err := st.requestByID(req.RequestID)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		if fr == nil {
			writeErr(w, http.StatusNotFound, "申请不存在")
			return
		}
		if err := st.declineRequest(req.RequestID, u.ID); err != nil {
			if err == sql.ErrNoRows {
				writeErr(w, http.StatusNotFound, "申请不存在")
			} else if err.Error() == "not the recipient" {
				writeErr(w, http.StatusForbidden, "只有收件人才能处理这条申请")
			} else if err.Error() == "already handled" {
				writeErr(w, http.StatusBadRequest, "这条申请已经处理过了")
			} else {
				writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			}
			return
		}
		b, _ := json.Marshal(map[string]interface{}{"type": "requests_changed"})
		h.sendToUser(fr.FromUserID, b)
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true})
	}
}

// handleFriends：我的通讯录。
func handleFriends(st *store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u := authUser(st, r)
		if u == nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		list, err := st.friendsList(u.ID)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "friends": list})
	}
}

// handleFriendRemove：删好友（双向行都删；私聊房保留但不可再发，历史保留）。
func handleFriendRemove(st *store, h *hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		u := authUser(st, r)
		if u == nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		var req struct {
			FriendID int64 `json:"friend_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "bad json")
			return
		}
		if req.FriendID == u.ID {
			writeErr(w, http.StatusBadRequest, "不能删除自己")
			return
		}
		if f, _ := st.isFriend(u.ID, req.FriendID); !f {
			writeErr(w, http.StatusNotFound, "你们还不是好友")
			return
		}
		if err := st.removeFriend(u.ID, req.FriendID); err != nil {
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		b, _ := json.Marshal(map[string]interface{}{"type": "rooms_changed"})
		h.sendToUser(u.ID, b)
		h.sendToUser(req.FriendID, b)
		b2, _ := json.Marshal(map[string]interface{}{"type": "friend_removed", "friend_id": u.ID})
		h.sendToUser(req.FriendID, b2)
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true})
	}
}

// handleFriendRemark：给好友设备注 {friend_id, remark}（0-20 字，空串 = 清除；仅好友）。
// 备注是单向的（只改我这一侧），显示在通讯录、私聊房名、私聊消息发送者名里；群聊里不生效。
func handleFriendRemark(st *store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		u := authUser(st, r)
		if u == nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		var req struct {
			FriendID int64  `json:"friend_id"`
			Remark   string `json:"remark"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "bad json")
			return
		}
		if req.FriendID <= 0 {
			writeErr(w, http.StatusBadRequest, "bad friend_id")
			return
		}
		if req.FriendID == u.ID {
			writeErr(w, http.StatusBadRequest, "不能给自己设备注")
			return
		}
		if f, _ := st.isFriend(u.ID, req.FriendID); !f {
			writeErr(w, http.StatusNotFound, "你们还不是好友")
			return
		}
		remark := strings.TrimSpace(req.Remark)
		if len([]rune(remark)) > maxRemarkLen {
			writeErr(w, http.StatusBadRequest, "备注最多 20 个字")
			return
		}
		if _, err := st.db.Exec(`UPDATE friends SET remark = ? WHERE user_id = ? AND friend_id = ?`, remark, u.ID, req.FriendID); err != nil {
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "remark": remark})
	}
}

// handleFriendHideMoments：设“不看他的朋友圈” {friend_id, hide}（hide 0/1；仅好友）。
// 单向：只影响我看他的朋友圈（发现页列表 + 介绍页），不影响他看我的。
func handleFriendHideMoments(st *store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		u := authUser(st, r)
		if u == nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		var req struct {
			FriendID int64 `json:"friend_id"`
			Hide     int   `json:"hide"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "bad json")
			return
		}
		if req.FriendID <= 0 {
			writeErr(w, http.StatusBadRequest, "bad friend_id")
			return
		}
		if req.FriendID == u.ID {
			writeErr(w, http.StatusBadRequest, "不能对自己设置")
			return
		}
		if req.Hide != 0 && req.Hide != 1 {
			writeErr(w, http.StatusBadRequest, "hide must be 0 or 1")
			return
		}
		if f, _ := st.isFriend(u.ID, req.FriendID); !f {
			writeErr(w, http.StatusNotFound, "你们还不是好友")
			return
		}
		if _, err := st.db.Exec(`UPDATE friends SET hide_moments = ? WHERE user_id = ? AND friend_id = ?`, req.Hide, u.ID, req.FriendID); err != nil {
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "hide_moments": req.Hide})
	}
}

// handleCreateRoom：创建群聊（拉的好友必须全是我的好友）。
func handleCreateRoom(st *store, h *hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		u := authUser(st, r)
		if u == nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		var req struct {
			Name      string  `json:"name"`
			MemberIDs []int64 `json:"member_ids"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "bad json")
			return
		}
		name := strings.TrimSpace(req.Name)
		if n := len([]rune(name)); n < 1 || n > maxRoomName {
			writeErr(w, http.StatusBadRequest, "群名需 1-20 个字")
			return
		}
		for _, mid := range req.MemberIDs {
			if mid == u.ID {
				continue
			}
			if f, _ := st.isFriend(u.ID, mid); !f {
				writeErr(w, http.StatusBadRequest, "只能拉好友进群")
				return
			}
		}
		roomID, err := st.createGroupRoom(name, u.ID, req.MemberIDs, time.Now().Unix())
		if err != nil {
			log.Printf("create room failed: %v", err)
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		b, _ := json.Marshal(map[string]interface{}{"type": "rooms_changed"})
		h.sendToUser(u.ID, b)
		for _, mid := range req.MemberIDs {
			if mid != u.ID {
				h.sendToUser(mid, b)
			}
		}
		log.Printf("room created: %d %q by %s", roomID, name, u.Username)
		writeJSON(w, http.StatusCreated, map[string]interface{}{"ok": true, "room_id": roomID})
	}
}

// handleMyRooms：我加入的房间列表。
// handleRoomsRead：标为已读（登录态，须是成员）。进房间时前端调一次
// （WS join 也会标已读；HTTP 端口是兜底——WS 未连上时也能标）。
// v28：私聊已读回执——标已读后通知对方（进房时 WS join 也会发一次，这里是补一道）。
func handleRoomsRead(st *store, h *hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		u := authUser(st, r)
		if u == nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		var req struct {
			RoomID int64 `json:"room_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "bad json")
			return
		}
		if req.RoomID <= 0 {
			writeErr(w, http.StatusBadRequest, "bad request")
			return
		}
		if ok, _ := st.isRoomMember(req.RoomID, u.ID); !ok {
			writeErr(w, http.StatusForbidden, "你不在这个房间")
			return
		}
		st.markRead(req.RoomID, u.ID)
		// v28：私聊已读回执——标已读后通知对方
		if st.isDMRoom(req.RoomID) {
			h.broadcastRead(req.RoomID, u.ID, st.readWatermark(req.RoomID, u.ID))
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true})
	}
}

func handleMyRooms(st *store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u := authUser(st, r)
		if u == nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		rooms, err := st.myRooms(u.ID)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "rooms": rooms})
	}
}

// handleRoomMembers：房间成员（须是该房成员才能看）。
func handleRoomMembers(st *store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u := authUser(st, r)
		if u == nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		roomID, _ := strconv.ParseInt(r.URL.Query().Get("room_id"), 10, 64)
		if roomID <= 0 {
			writeErr(w, http.StatusBadRequest, "bad room_id")
			return
		}
		if ok, _ := st.isRoomMember(roomID, u.ID); !ok {
			writeErr(w, http.StatusForbidden, "你不在这个房间")
			return
		}
		members, err := st.roomMembers(roomID)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "members": members})
	}
}

// ---------- 群聊管理（v8） ----------

// requireRoomManager：校验房间是群聊或默认群、且调用者是群主或管理员；失败时已写错误响应，返回 nil。
// 私聊/匹配房一律不认（groupInfoByID 返回 nil → 404）；非管理者 403。
func requireRoomManager(st *store, w http.ResponseWriter, u *user, roomID int64) (*groupInfo, bool) {
	gi, err := st.groupInfoByID(roomID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
		return nil, false
	}
	if gi == nil {
		writeErr(w, http.StatusNotFound, "群聊不存在")
		return nil, false
	}
	if gi.CreatorID == u.ID {
		return gi, true
	}
	ok, err := st.isRoomAdmin(roomID, u.ID)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
		return nil, false
	}
	if !ok {
		writeErr(w, http.StatusForbidden, "只有群主或管理员才能这样做")
		return nil, false
	}
	return gi, true
}

// notifyRoomMembers：向房间全部成员推送 rooms_changed（改名/换头像/踢人后刷新列表）。
func notifyRoomMembers(h *hub, st *store, roomID int64) {
	ids, err := st.roomMemberIDs(roomID)
	if err != nil {
		return
	}
	b, _ := json.Marshal(map[string]interface{}{"type": "rooms_changed"})
	for _, id := range ids {
		h.sendToUser(id, b)
	}
}

// handleRoomInfo：群聊资料（群聊与默认群）：群名/头像/邀请码/是否创建者/是否管理员/我的群内昵称。
func handleRoomInfo(st *store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u := authUser(st, r)
		if u == nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		roomID, _ := strconv.ParseInt(r.URL.Query().Get("room_id"), 10, 64)
		if roomID <= 0 {
			writeErr(w, http.StatusBadRequest, "bad room_id")
			return
		}
		if ok, _ := st.isRoomMember(roomID, u.ID); !ok {
			writeErr(w, http.StatusForbidden, "你不在这个群聊")
			return
		}
		gi, err := st.groupInfoByID(roomID)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		if gi == nil {
			writeErr(w, http.StatusNotFound, "群聊不存在")
			return
		}
		myNick, _ := st.getGroupNick(roomID, u.ID)
		isAdmin, _ := st.isRoomAdmin(roomID, u.ID)
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"ok": true, "room": gi, "is_creator": gi.CreatorID == u.ID, "is_admin": isAdmin, "my_nick": myNick,
		})
	}
}

// handleRoomKick：踢人（群主或管理员；不能踢自己；管理员不能踢群主、不能踢其他管理员；被踢者失去读写权限、群从其列表消失）。
func handleRoomKick(st *store, h *hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		u := authUser(st, r)
		if u == nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		var req struct {
			RoomID int64 `json:"room_id"`
			UserID int64 `json:"user_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "bad json")
			return
		}
		if req.RoomID <= 0 || req.UserID <= 0 {
			writeErr(w, http.StatusBadRequest, "bad request")
			return
		}
		gi, ok := requireRoomManager(st, w, u, req.RoomID)
		if !ok {
			return
		}
		if req.UserID == u.ID {
			writeErr(w, http.StatusBadRequest, "不能把自己踢出群")
			return
		}
		// v16：群主踢不得（群主只能是自己踢自己，上面已拦）；管理员不能踢其他管理员。
		if req.UserID == gi.CreatorID {
			writeErr(w, http.StatusForbidden, "不能踢群主")
			return
		}
		if gi.CreatorID != u.ID {
			if admin, _ := st.isRoomAdmin(req.RoomID, req.UserID); admin {
				writeErr(w, http.StatusForbidden, "管理员不能踢其他管理员")
				return
			}
		}
		if ok, _ := st.isRoomMember(req.RoomID, req.UserID); !ok {
			writeErr(w, http.StatusNotFound, "对方不在这个群里")
			return
		}
		target, _ := st.userByID(req.UserID)
		targetName := ""
		if target != nil {
			targetName = target.DisplayName
		}
		if err := st.kickMember(req.RoomID, req.UserID); err != nil {
			if err == sql.ErrNoRows {
				writeErr(w, http.StatusNotFound, "对方不在这个群里")
				return
			}
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		// 在线连接立即踢出该房；被踢者与剩余成员都刷新房间列表；房内留一条系统通知。
		h.kickFromRoom(req.UserID, req.RoomID)
		b, _ := json.Marshal(map[string]interface{}{"type": "rooms_changed"})
		h.sendToUser(req.UserID, b)
		notifyRoomMembers(h, st, req.RoomID)
		if targetName != "" {
			by := "群主"
			if gi.CreatorID != u.ID {
				by = "管理员"
			}
			h.broadcastSystem(req.RoomID, targetName+" 已被"+by+"移出群聊")
		}
		log.Printf("room kick: room=%d user=%d by %s", req.RoomID, req.UserID, u.Username)
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true})
	}
}

// handleRoomKickedList：已移出成员列表（群主或管理员可见；普通成员 403）。
func handleRoomKickedList(st *store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u := authUser(st, r)
		if u == nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		roomID, _ := strconv.ParseInt(r.URL.Query().Get("room_id"), 10, 64)
		if roomID <= 0 {
			writeErr(w, http.StatusBadRequest, "bad room_id")
			return
		}
		if _, ok := requireRoomManager(st, w, u, roomID); !ok {
			return
		}
		kicked, err := st.kickedMembers(roomID)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "kicked": kicked})
	}
}

// handleRoomUnkick：把被移出的人重新加回群聊（群主或管理员；只对在移出名单里的人；
// 加回后对方直接恢复成员身份，房内留一条系统通知）。
func handleRoomUnkick(st *store, h *hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		u := authUser(st, r)
		if u == nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		var req struct {
			RoomID int64 `json:"room_id"`
			UserID int64 `json:"user_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "bad json")
			return
		}
		if req.RoomID <= 0 || req.UserID <= 0 {
			writeErr(w, http.StatusBadRequest, "bad request")
			return
		}
		gi, ok := requireRoomManager(st, w, u, req.RoomID)
		if !ok {
			return
		}
		target, _ := st.userByID(req.UserID)
		targetName := ""
		if target != nil {
			targetName = target.DisplayName
		}
		if err := st.unkickMember(req.RoomID, req.UserID); err != nil {
			if err == sql.ErrNoRows {
				writeErr(w, http.StatusNotFound, "对方不在移出名单里")
				return
			}
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		// 对方恢复成员身份：刷新其房间列表与全体成员列表；房内留一条系统通知。
		b, _ := json.Marshal(map[string]interface{}{"type": "rooms_changed"})
		h.sendToUser(req.UserID, b)
		notifyRoomMembers(h, st, req.RoomID)
		if targetName != "" {
			by := "群主"
			if gi.CreatorID != u.ID {
				by = "管理员"
			}
			h.broadcastSystem(req.RoomID, targetName+" 已被"+by+"重新加回群聊")
		}
		log.Printf("room unkick: room=%d user=%d by %s", req.RoomID, req.UserID, u.Username)
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true})
	}
}

// handleRoomRename：改群名（群主或管理员，1-20 个字）。
func handleRoomRename(st *store, h *hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		u := authUser(st, r)
		if u == nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		var req struct {
			RoomID int64  `json:"room_id"`
			Name   string `json:"name"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "bad json")
			return
		}
		name := strings.TrimSpace(req.Name)
		if n := len([]rune(name)); n < 1 || n > maxRoomName {
			writeErr(w, http.StatusBadRequest, "群名需 1-20 个字")
			return
		}
		if _, ok := requireRoomManager(st, w, u, req.RoomID); !ok {
			return
		}
		if err := st.renameGroupRoom(req.RoomID, name); err != nil {
			if err == sql.ErrNoRows {
				writeErr(w, http.StatusNotFound, "群聊不存在")
				return
			}
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		notifyRoomMembers(h, st, req.RoomID)
		log.Printf("room rename: room=%d -> %q by %s", req.RoomID, name, u.Username)
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "name": name})
	}
}

// handleRoomAvatar：换群头像（群主或管理员，multipart 图片 ≤2MB；存为 group-<群id>.<ext>）。
func handleRoomAvatar(st *store, h *hub, dataDir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		u := authUser(st, r)
		if u == nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		roomID, _ := strconv.ParseInt(r.FormValue("room_id"), 10, 64)
		if roomID <= 0 {
			writeErr(w, http.StatusBadRequest, "bad room_id")
			return
		}
		if _, ok := requireRoomManager(st, w, u, roomID); !ok {
			return
		}
		if err := r.ParseMultipartForm(maxAvatarSize + 1024*1024); err != nil {
			writeErr(w, http.StatusBadRequest, "bad multipart")
			return
		}
		f, fh, err := r.FormFile("file")
		if err != nil {
			writeErr(w, http.StatusBadRequest, "missing file")
			return
		}
		defer f.Close()
		if ct := fh.Header.Get("Content-Type"); ct != "" && !strings.HasPrefix(ct, "image/") {
			writeErr(w, http.StatusBadRequest, "只支持图片")
			return
		}
		data, err := io.ReadAll(io.LimitReader(f, maxAvatarSize+1))
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "read error")
			return
		}
		if len(data) > maxAvatarSize {
			writeErr(w, http.StatusRequestEntityTooLarge, "图片不能超过 2MB")
			return
		}
		ext := detectImageType(data)
		if ext == "" {
			writeErr(w, http.StatusBadRequest, "不是支持的图片格式（jpg/png/gif/webp）")
			return
		}
		avatarsDir := filepath.Join(dataDir, "avatars")
		// 删掉该群旧头像（换扩展名时不留孤儿文件）
		if old, _ := filepath.Glob(filepath.Join(avatarsDir, "group-"+strconv.FormatInt(roomID, 10)+".*")); old != nil {
			for _, p := range old {
				os.Remove(p)
			}
		}
		name := "group-" + strconv.FormatInt(roomID, 10) + "." + ext
		if err := os.WriteFile(filepath.Join(avatarsDir, name), data, 0o644); err != nil {
			writeErr(w, http.StatusInternalServerError, "save error")
			return
		}
		avatarURL := "/avatars/" + name
		if err := st.setRoomAvatar(roomID, avatarURL); err != nil {
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		notifyRoomMembers(h, st, roomID)
		log.Printf("room avatar: room %d -> %s (%d bytes)", roomID, avatarURL, len(data))
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "avatar": avatarURL})
	}
}

// handleRoomAdmin：任命 / 撤销管理员。POST /api/room/admin {room_id, user_id, is_admin}。
// 只有群主能操作；仅群聊与默认群；目标须是群成员；不能任命自己（群主本来就是管理者）；
// 撤销不存在的管理员关系视为成功（幂等）。任命/撤销后全房成员刷新房间列表，群里留一条系统消息。
func handleRoomAdmin(st *store, h *hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		u := authUser(st, r)
		if u == nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		var req struct {
			RoomID  int64 `json:"room_id"`
			UserID  int64 `json:"user_id"`
			IsAdmin int   `json:"is_admin"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "bad json")
			return
		}
		if req.RoomID <= 0 || req.UserID <= 0 {
			writeErr(w, http.StatusBadRequest, "bad request")
			return
		}
		if req.IsAdmin != 0 && req.IsAdmin != 1 {
			writeErr(w, http.StatusBadRequest, "is_admin 只能是 0 或 1")
			return
		}
		ri, _ := st.roomByID(req.RoomID)
		if ri == nil {
			writeErr(w, http.StatusNotFound, "房间不存在")
			return
		}
		if ri.Type != "group" && ri.Type != "default" {
			writeErr(w, http.StatusBadRequest, "只有群聊能设管理员")
			return
		}
		if ri.CreatorID != u.ID {
			writeErr(w, http.StatusForbidden, "只有群主能任命管理员")
			return
		}
		if req.UserID == u.ID {
			writeErr(w, http.StatusBadRequest, "群主本来就是管理者，不用任命")
			return
		}
		if ok, _ := st.isRoomMember(req.RoomID, req.UserID); !ok {
			writeErr(w, http.StatusBadRequest, "对方还不是群成员")
			return
		}
		if err := st.setRoomAdmin(req.RoomID, req.UserID, u.ID, req.IsAdmin == 1); err != nil {
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		target, _ := st.userByID(req.UserID)
		targetName := ""
		if target != nil {
			targetName = target.DisplayName
		}
		notifyRoomMembers(h, st, req.RoomID)
		if targetName != "" {
			if req.IsAdmin == 1 {
				h.broadcastSystem(req.RoomID, targetName+" 已被群主设为管理员")
			} else {
				h.broadcastSystem(req.RoomID, targetName+" 的管理员身份已被群主撤销")
			}
		}
		log.Printf("room admin: room=%d user=%d is_admin=%d by %s", req.RoomID, req.UserID, req.IsAdmin, u.Username)
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "is_admin": req.IsAdmin == 1})
	}
}

// handleRoomNick：设我在本群的昵称（群成员；1-20 字，空串 = 清除，用全局昵称）。
func handleRoomNick(st *store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		u := authUser(st, r)
		if u == nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		var req struct {
			RoomID int64  `json:"room_id"`
			Nick   string `json:"nick"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "bad json")
			return
		}
		if req.RoomID <= 0 {
			writeErr(w, http.StatusBadRequest, "bad room_id")
			return
		}
		nick := strings.TrimSpace(req.Nick)
		if len([]rune(nick)) > maxGroupNickLen {
			writeErr(w, http.StatusBadRequest, "群内昵称最多 20 个字")
			return
		}
		if ok, _ := st.isRoomMember(req.RoomID, u.ID); !ok {
			writeErr(w, http.StatusForbidden, "你不在这个群聊")
			return
		}
		if err := st.setGroupNick(req.RoomID, u.ID, nick); err != nil {
			if err == sql.ErrNoRows {
				writeErr(w, http.StatusForbidden, "你不在这个群聊")
				return
			}
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "nick": nick})
	}
}

// handleRoomInvite：邀请链接的群信息（登录态）。码无效 → 404。
func handleRoomInvite(st *store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u := authUser(st, r)
		if u == nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		code := strings.TrimSpace(r.URL.Query().Get("code"))
		if code == "" {
			writeErr(w, http.StatusBadRequest, "bad code")
			return
		}
		gi, err := st.groupInfoByInviteCode(code)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		if gi == nil {
			writeErr(w, http.StatusNotFound, "邀请链接无效")
			return
		}
		already, _ := st.isRoomMember(gi.ID, u.ID)
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"ok": true,
			"room": map[string]interface{}{
				"id": gi.ID, "name": gi.Name, "type": gi.Type,
				"avatar": gi.Avatar, "member_count": gi.MemberCount,
			},
			"already_member": already,
		})
	}
}

// handleRoomJoin：用邀请码进群（登录态；已在群里直接返回 room_id，不重复加成员）。
func handleRoomJoin(st *store, h *hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		u := authUser(st, r)
		if u == nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		var req struct {
			Code string `json:"code"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "bad json")
			return
		}
		code := strings.TrimSpace(req.Code)
		if code == "" {
			writeErr(w, http.StatusBadRequest, "bad code")
			return
		}
		gi, err := st.groupInfoByInviteCode(code)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		if gi == nil {
			writeErr(w, http.StatusNotFound, "邀请链接无效")
			return
		}
		already, err := st.joinGroupByInvite(gi.ID, u.ID, time.Now().Unix())
		if err != nil {
			if err == errKicked {
				writeErr(w, http.StatusForbidden, "你已被移出该群聊，无法通过邀请链接重新加入")
				return
			}
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		if !already {
			h.broadcastSystem(gi.ID, html.EscapeString(u.DisplayName)+" 通过邀请链接加入了群聊")
			b, _ := json.Marshal(map[string]interface{}{"type": "rooms_changed"})
			h.sendToUser(u.ID, b)
			log.Printf("room join via invite: room=%d user=%s", gi.ID, u.Username)
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"ok": true, "room_id": gi.ID, "already_member": already,
		})
	}
}

// ---------- v13：撤回 / 转发 / 置顶 / 免打扰 / 群公告 / 拉黑 ----------

// handleMessageRecall：撤回一条消息。POST /api/message/recall {message_id}。
func handleMessageRecall(st *store, h *hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		u := authUser(st, r)
		if u == nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		var req struct {
			MessageID int64 `json:"message_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "bad json")
			return
		}
		roomID, nick, err := st.recallMessage(req.MessageID, u.ID)
		if err == sql.ErrNoRows {
			writeErr(w, http.StatusNotFound, "消息不存在")
			return
		}
		if err == errNotMine {
			writeErr(w, http.StatusForbidden, "只能撤回自己发的消息")
			return
		}
		if err == errAlreadyRecalled {
			writeErr(w, http.StatusBadRequest, "这条消息已经撤回了")
			return
		}
		if err == errTooLate {
			writeErr(w, http.StatusBadRequest, "超过 2 分钟，不能撤回了")
			return
		}
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		// 实时推给房内所有人：前端把那条消息换成占位
		b, _ := json.Marshal(map[string]interface{}{"type": "recall", "message_id": req.MessageID, "room_id": roomID, "nick": nick})
		h.broadcastToRoom(roomID, b)
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true})
	}
}

// handleMessageDelete：群主/管理员删除群里一条消息。POST /api/message/delete {message_id}。
// 与撤回不同：软删除，消息彻底从聊天里消失，不留占位、不发系统消息；WS deleted 事件让房内所有人实时移除该条。
func handleMessageDelete(st *store, h *hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		u := authUser(st, r)
		if u == nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		var req struct {
			MessageID int64 `json:"message_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "bad json")
			return
		}
		roomID, err := st.deleteMessageByAdmin(req.MessageID, u.ID)
		if err == sql.ErrNoRows {
			writeErr(w, http.StatusNotFound, "消息不存在")
			return
		}
		if err == errNotGroup {
			writeErr(w, http.StatusBadRequest, "私聊请用撤回")
			return
		}
		if err == errNotManager {
			writeErr(w, http.StatusForbidden, "只有群主或管理员可以删除消息")
			return
		}
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		// 实时推给房内所有人：前端把那条消息直接从列表里移除（不留痕迹）
		b, _ := json.Marshal(map[string]interface{}{"type": "deleted", "id": req.MessageID, "room_id": roomID})
		h.broadcastToRoom(roomID, b)
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true})
	}
}

// handleMessageForward：转发一条消息到多个房间。POST /api/message/forward {message_id, room_ids}。
func handleMessageForward(st *store, h *hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		u := authUser(st, r)
		if u == nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		var req struct {
			MessageID int64   `json:"message_id"`
			RoomIDs   []int64 `json:"room_ids"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "bad json")
			return
		}
		if len(req.RoomIDs) == 0 {
			writeErr(w, http.StatusBadRequest, "请选择要转发的房间")
			return
		}
		orig, err := st.messageByID(req.MessageID)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		if orig == nil {
			writeErr(w, http.StatusNotFound, "消息不存在")
			return
		}
		if orig.Recalled != 0 {
			writeErr(w, http.StatusBadRequest, "已撤回的消息不能转发")
			return
		}
		// 我必须是原房间的成员
		if ok, _ := st.isRoomMember(orig.RoomID, u.ID); !ok {
			writeErr(w, http.StatusForbidden, "你不在原消息所在的房间")
			return
		}
		// 去重目标房间；我必须是每个目标房间的成员
		seen := map[int64]bool{}
		var targets []int64
		for _, rid := range req.RoomIDs {
			if rid <= 0 || seen[rid] {
				continue
			}
			seen[rid] = true
			if ok, _ := st.isRoomMember(rid, u.ID); !ok {
				writeErr(w, http.StatusForbidden, "你不在某个目标房间")
				return
			}
			targets = append(targets, rid)
		}
		if len(targets) == 0 {
			writeErr(w, http.StatusBadRequest, "请选择要转发的房间")
			return
		}
		// 转发者昵称：用全局显示名（目标房间各有各的群内昵称逻辑；转发用全局名，避免串群）
		safeNick := html.EscapeString(u.DisplayName)
		ts := time.Now().Unix()
		forwarded := []int64{}
		for _, rid := range targets {
			// 转发是新消息：新 id、当前时间；内容/类型/媒体与原消息相同（图片/语音复用原 URL）；
			// 引用与 @ 不带过去。
			id, err := st.insert(rid, safeNick, orig.Content, orig.Kind, orig.Meta, ts, u.ID, 0, "")
			if err != nil {
				log.Printf("forward insert failed: %v", err)
				continue
			}
			forwarded = append(forwarded, id)
			// v20：转发消息的预览文案（列表预览用）。
			fwdPreview := messagePreview(orig.Kind, orig.Content, orig.Meta, 0)
			fwdLM := &lastMsg{ID: id, UserID: u.ID, Sender: safeNick, Kind: orig.Kind, CreatedAt: ts, Preview: fwdPreview}
			if orig.Kind == "text" {
				fwdLM.Content = truncateRunes(orig.Content, 30)
			} else if orig.Kind == "file" {
				fwdLM.Content = fileNameFromMeta(orig.Meta)
			}
			b, _ := json.Marshal(map[string]interface{}{
				"type": "message", "id": id, "nick": safeNick, "content": orig.Content,
				"created_at": ts, "avatar": u.Avatar, "user_id": u.ID, "room_id": rid,
				"kind": orig.Kind, "meta": orig.Meta, "preview": fwdPreview,
			})
			h.broadcastToRoom(rid, b)
			// 未读：目标房里在线的人直接算已读；其余成员推未读数
			inRoom := h.usersInRoom(rid)
			st.markReadMany(rid, inRoom)
			// v28：私聊已读回执——目标房里的人读了这条转发，通知转发的人
			if st.isDMRoom(rid) {
				for _, uid := range inRoom {
					if uid == u.ID {
						continue
					}
					h.broadcastRead(rid, uid, st.readWatermark(rid, uid))
				}
			}
			if memberIDs, err := st.roomMemberIDs(rid); err == nil {
				for _, uid := range h.unreadTargets(rid, memberIDs, u.ID) {
					if n, err := st.unreadCount(rid, uid); err == nil {
						h.sendUnread(uid, rid, n, false, fwdLM)
					}
				}
			}
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "forwarded": forwarded})
	}
}

// handleRoomPin：置顶 / 取消置顶一个房间。POST /api/room/pin {room_id, pinned}。
func handleRoomPin(st *store, h *hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		u := authUser(st, r)
		if u == nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		var req struct {
			RoomID int64 `json:"room_id"`
			Pinned int   `json:"pinned"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "bad json")
			return
		}
		if req.Pinned != 0 && req.Pinned != 1 {
			writeErr(w, http.StatusBadRequest, "pinned 只能是 0 或 1")
			return
		}
		if ok, _ := st.isRoomMember(req.RoomID, u.ID); !ok {
			writeErr(w, http.StatusForbidden, "你不在这个房间")
			return
		}
		if req.Pinned == 1 {
			if _, err := st.db.Exec(`INSERT OR IGNORE INTO room_pins (user_id, room_id) VALUES (?, ?)`, u.ID, req.RoomID); err != nil {
				writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
				return
			}
		} else {
			if _, err := st.db.Exec(`DELETE FROM room_pins WHERE user_id = ? AND room_id = ?`, u.ID, req.RoomID); err != nil {
				writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
				return
			}
		}
		b, _ := json.Marshal(map[string]interface{}{"type": "rooms_changed"})
		h.sendToUser(u.ID, b)
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true})
	}
}

// handleRoomMute：消息免打扰 / 取消。POST /api/room/mute {room_id, muted}。
func handleRoomMute(st *store, h *hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		u := authUser(st, r)
		if u == nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		var req struct {
			RoomID int64 `json:"room_id"`
			Muted  int   `json:"muted"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "bad json")
			return
		}
		if req.Muted != 0 && req.Muted != 1 {
			writeErr(w, http.StatusBadRequest, "muted 只能是 0 或 1")
			return
		}
		if ok, _ := st.isRoomMember(req.RoomID, u.ID); !ok {
			writeErr(w, http.StatusForbidden, "你不在这个房间")
			return
		}
		if _, err := st.db.Exec(`UPDATE room_members SET muted = ? WHERE room_id = ? AND user_id = ?`, req.Muted, req.RoomID, u.ID); err != nil {
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		b, _ := json.Marshal(map[string]interface{}{"type": "rooms_changed"})
		h.sendToUser(u.ID, b)
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true})
	}
}

// handleRoomAnnouncement：设置 / 清除群公告。POST /api/room/announcement {room_id, content}。
func handleRoomAnnouncement(st *store, h *hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		u := authUser(st, r)
		if u == nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		var req struct {
			RoomID  int64  `json:"room_id"`
			Content string `json:"content"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "bad json")
			return
		}
		// 只认群聊与默认群
		ri, _ := st.roomByID(req.RoomID)
		if ri == nil {
			writeErr(w, http.StatusNotFound, "房间不存在")
			return
		}
		if ri.Type != "group" && ri.Type != "default" {
			writeErr(w, http.StatusBadRequest, "只有群聊能设置群公告")
			return
		}
		if _, ok := requireRoomManager(st, w, u, req.RoomID); !ok {
			return
		}
		content := strings.TrimSpace(req.Content)
		if len([]rune(content)) > maxAnnouncementLen {
			writeErr(w, http.StatusBadRequest, "群公告最多 500 字")
			return
		}
		now := time.Now().Unix()
		if _, err := st.db.Exec(`UPDATE rooms SET announcement = ?, announcement_at = ? WHERE id = ?`, content, now, req.RoomID); err != nil {
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		// 设/改/清除都往群里发一条系统消息（广播-only，不入库，与 join/leave 一致）
		if content == "" {
			h.broadcastSystem(req.RoomID, html.EscapeString(u.DisplayName)+" 清除了群公告")
		} else {
			h.broadcastSystem(req.RoomID, html.EscapeString(u.DisplayName)+" 设置了群公告")
		}
		b, _ := json.Marshal(map[string]interface{}{"type": "rooms_changed"})
		h.sendToUser(u.ID, b)
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true})
	}
}

// handleFriendBlock：拉黑 / 取消拉黑。POST /api/friends/block {friend_id, blocked}。
func handleFriendBlock(st *store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		u := authUser(st, r)
		if u == nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		var req struct {
			FriendID int64 `json:"friend_id"`
			Blocked  int   `json:"blocked"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "bad json")
			return
		}
		if req.Blocked != 0 && req.Blocked != 1 {
			writeErr(w, http.StatusBadRequest, "blocked 只能是 0 或 1")
			return
		}
		if req.FriendID == u.ID {
			writeErr(w, http.StatusBadRequest, "不能拉黑自己")
			return
		}
		// v13：拉黑要求是好友（不是好友 404）；取消拉黑不要求是好友——
		// 拉黑后删好友的情况也要能取消拉黑，否则黑名单里的那个人永远解不开。
		if req.Blocked == 1 {
			if f, _ := st.isFriend(u.ID, req.FriendID); !f {
				writeErr(w, http.StatusNotFound, "对方不是你的好友")
				return
			}
		}
		if req.Blocked == 1 {
			if _, err := st.db.Exec(`INSERT OR IGNORE INTO blocked (user_id, blocked_user_id) VALUES (?, ?)`, u.ID, req.FriendID); err != nil {
				writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
				return
			}
		} else {
			if _, err := st.db.Exec(`DELETE FROM blocked WHERE user_id = ? AND blocked_user_id = ?`, u.ID, req.FriendID); err != nil {
				writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
				return
			}
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true})
	}
}

// handleBlockedList：我的黑名单。GET /api/friends/blocked。
func handleBlockedList(st *store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u := authUser(st, r)
		if u == nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		rows, err := st.db.Query(`SELECT u.id, u.username, COALESCE(u.uid, ''), u.display_name, COALESCE(u.avatar, ''), COALESCE(u.signature, '')
			FROM blocked b JOIN users u ON b.blocked_user_id = u.id WHERE b.user_id = ? ORDER BY u.display_name`, u.ID)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		defer rows.Close()
		out := []map[string]interface{}{}
		for rows.Next() {
			var id int64
			var username, uid, displayName, avatar, signature string
			if err := rows.Scan(&id, &username, &uid, &displayName, &avatar, &signature); err != nil {
				continue
			}
			out = append(out, map[string]interface{}{
				"user_id": id, "username": username, "uid": uid,
				"display_name": displayName, "avatar": avatar, "signature": signature,
			})
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "blocked": out})
	}
}

// ---------- 朋友圈 ----------

// handleCreateMoment：发朋友圈。POST /api/moments。
func handleCreateMoment(st *store, rl *windowLimiter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		u := authUser(st, r)
		if u == nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		if !rl.allow(clientIP(r)) {
			writeErr(w, http.StatusTooManyRequests, "发得太频繁了，稍等一下再试")
			return
		}
		var req struct {
			Content string   `json:"content"`
			Images  []string `json:"images"`
			Video   string   `json:"video"` // v13：视频 URL（与图片二选一，不能混）
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "bad json")
			return
		}
		content := strings.TrimSpace(req.Content)
		if len([]rune(content)) > maxMomentContent {
			writeErr(w, http.StatusBadRequest, "朋友圈文字最多 1000 字")
			return
		}
		if len(req.Images) > maxMomentImages {
			writeErr(w, http.StatusBadRequest, "朋友圈图片最多 9 张")
			return
		}
		// v13：图片与视频二选一，不能混
		if req.Video != "" && len(req.Images) > 0 {
			writeErr(w, http.StatusBadRequest, "图片和视频不能同时发，选一种")
			return
		}
		media := []momentMedia{}
		for _, img := range req.Images {
			// 朋友圈图片必须是本站 /images/ 下的文件（防外链与路径穿越）。
			if !validMediaURL(img, "/images/", avatarTypes) {
				writeErr(w, http.StatusBadRequest, "图片链接无效")
				return
			}
			media = append(media, momentMedia{URL: img, Kind: "image"})
		}
		if req.Video != "" {
			// 朋友圈视频必须是本站 /videos/ 下的文件（防外链与路径穿越）。
			if !validMediaURL(req.Video, "/videos/", videoTypes) {
				writeErr(w, http.StatusBadRequest, "视频链接无效")
				return
			}
			media = append(media, momentMedia{URL: req.Video, Kind: "video"})
		}
		if content == "" && len(media) == 0 {
			writeErr(w, http.StatusBadRequest, "文字和图片至少得有一样")
			return
		}
		id, err := st.createMoment(u.ID, content, media, time.Now().Unix())
		if err != nil {
			log.Printf("create moment failed: %v", err)
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		mv, err := st.momentViewByID(id, u.ID)
		if err != nil || mv == nil {
			writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "id": id})
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "moment": mv})
	}
}

// handleListMoments：朋友圈列表。GET /api/moments?before=<id>&limit=20。
func handleListMoments(st *store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u := authUser(st, r)
		if u == nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		before, _ := strconv.ParseInt(r.URL.Query().Get("before"), 10, 64)
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		if limit <= 0 || limit > 50 {
			limit = momentListLimit
		}
		list, hasMore, err := st.listMoments(u.ID, before, limit)
		if err != nil {
			log.Printf("list moments failed: %v", err)
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		if list == nil {
			list = []momentView{}
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "moments": list, "has_more": hasMore})
	}
}

// handleUserMoments：某一个人的朋友圈。GET /api/moments/user?user_id=<id>&before=<id>&limit=20。
// 可见性沿用 v9 规则：只能看好友和自己的朋友圈——用户不存在 404，不是好友 403；看自己的永远可以。
func handleUserMoments(st *store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u := authUser(st, r)
		if u == nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		targetID, err := strconv.ParseInt(r.URL.Query().Get("user_id"), 10, 64)
		if err != nil || targetID <= 0 {
			writeErr(w, http.StatusBadRequest, "bad user_id")
			return
		}
		target, err := st.userByID(targetID)
		if err != nil {
			log.Printf("user moments: userByID failed: %v", err)
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		if target == nil {
			writeErr(w, http.StatusNotFound, "user not found")
			return
		}
		if targetID != u.ID {
			ok, err := st.isFriend(u.ID, targetID)
			if err != nil {
				log.Printf("user moments: isFriend failed: %v", err)
				writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
				return
			}
			if !ok {
				writeErr(w, http.StatusForbidden, "not a friend")
				return
			}
			// v13：任一方拉黑了另一方——朋友圈互相不可见（返回空列表 + blocked 标记，
			// 前端据此显示拉黑提示；好友关系本身不断）。
			blocked, err := st.blockedEitherWay(u.ID, targetID)
			if err != nil {
				log.Printf("user moments: blocked check failed: %v", err)
				writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
				return
			}
			if blocked {
				writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "moments": []momentView{}, "has_more": false, "blocked": true})
				return
			}
			// v12：我设了“不看他”——朋友圈不显示，返回空列表 + hidden_by_setting 标记，
			// 前端据此显示“你设置了不看他的朋友圈”。这是单向的，不影响他看我的朋友圈。
			_, hidden, _, err := st.friendSetting(u.ID, targetID)
			if err != nil {
				log.Printf("user moments: friendSetting failed: %v", err)
				writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
				return
			}
			if hidden {
				writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "moments": []momentView{}, "has_more": false, "hidden_by_setting": true})
				return
			}
		}
		before, _ := strconv.ParseInt(r.URL.Query().Get("before"), 10, 64)
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		if limit <= 0 || limit > 50 {
			limit = momentListLimit
		}
		list, hasMore, err := st.listUserMoments(u.ID, targetID, before, limit)
		if err != nil {
			log.Printf("user moments failed: %v", err)
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		if list == nil {
			list = []momentView{}
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "moments": list, "has_more": hasMore})
	}
}

// handleUserProfile：某个人的资料。GET /api/user/profile?user_id=<id>。
// 基本资料（头像/昵称/UID/签名）对登录用户都可见（与搜索接口一致）；朋友圈本身另由 /api/moments/user 按好友关系把关。
func handleUserProfile(st *store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u := authUser(st, r)
		if u == nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		targetID, err := strconv.ParseInt(r.URL.Query().Get("user_id"), 10, 64)
		if err != nil || targetID <= 0 {
			writeErr(w, http.StatusBadRequest, "bad user_id")
			return
		}
		target, err := st.userByID(targetID)
		if err != nil {
			log.Printf("user profile: userByID failed: %v", err)
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		if target == nil {
			writeErr(w, http.StatusNotFound, "user not found")
			return
		}
		isFriend := false
		if targetID != u.ID {
			isFriend, err = st.isFriend(u.ID, targetID)
			if err != nil {
				log.Printf("user profile: isFriend failed: %v", err)
				writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
				return
			}
		}
		// v12：我给他的备注 / 我是否设了“不看他”（非好友时为空 / false）。
		remark, hidden, _, err := st.friendSetting(u.ID, targetID)
		if err != nil {
			log.Printf("user profile: friendSetting failed: %v", err)
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		// v13：我是否拉黑了他（介绍页 … 菜单里的“拉黑/取消拉黑”用）。
		blocked, _ := st.isBlocked(u.ID, targetID)
		// v22：目标用户的认证徽章 + 我有没有授认证资格（介绍页大名后的徽章与“设置认证”入口用）。
		canGrant, _ := st.canGrantBadge(u.ID)
		// v32：我有没有官方群管理权（介绍页“修改 ID”“封禁用户”入口用）；目标是否被封禁只告诉管理员。
		canMod, _ := st.canModerate(u.ID)
		prof := map[string]interface{}{
			"user_id": target.ID, "username": target.Username, "uid": target.UID,
			"display_name": target.DisplayName, "avatar": target.Avatar, "signature": target.Signature,
			"region": target.Region, "badge": target.Badge,
		}
		if canMod {
			prof["disabled"] = target.Disabled != 0
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "user": prof, "is_self": targetID == u.ID, "is_friend": isFriend, "remark": remark, "hide_moments": hidden, "blocked": blocked, "can_grant_badge": canGrant, "can_moderate": canMod})
	}
}

// handleUserBadge：给用户设置/清除认证徽章。POST /api/user/badge {user_id, badge}（v22）。
// 调用者须是任意一个群的群主或管理员（普通用户 403）；badge 最多 10 字，空串 = 清除；目标不存在 404。
func handleUserBadge(st *store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		u := authUser(st, r)
		if u == nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		var req struct {
			UserID int64  `json:"user_id"`
			Badge  string `json:"badge"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "bad json")
			return
		}
		badge := strings.TrimSpace(req.Badge)
		if len([]rune(badge)) > 10 {
			writeErr(w, http.StatusBadRequest, "认证最多 10 个字")
			return
		}
		can, err := st.canGrantBadge(u.ID)
		if err != nil {
			log.Printf("user badge: canGrantBadge failed: %v", err)
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		if !can {
			writeErr(w, http.StatusForbidden, "只有群主或管理员可以设置认证")
			return
		}
		target, err := st.userByID(req.UserID)
		if err != nil {
			log.Printf("user badge: userByID failed: %v", err)
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		if target == nil {
			writeErr(w, http.StatusNotFound, "用户不存在")
			return
		}
		if _, err := st.db.Exec(`UPDATE users SET badge = ? WHERE id = ?`, badge, req.UserID); err != nil {
			log.Printf("user badge: update failed: %v", err)
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "user": map[string]interface{}{
			"user_id": target.ID, "display_name": target.DisplayName, "badge": badge,
		}})
	}
}

// validUID：公开 ID 格式——4-10 位纯数字（注册时随机 5 位；管理员改 ID 沿用同一格式）。
func validUID(uid string) bool {
	if len(uid) < 4 || len(uid) > 10 {
		return false
	}
	for _, r := range uid {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// handleUserUID：官方群管理员改用户的公开 ID。POST /api/user/uid {user_id, uid}（v32）。
// 自己的 ID 也能改；登录名不动，改那个会影响登录。
func handleUserUID(st *store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		u := authUser(st, r)
		if u == nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		var req struct {
			UserID int64  `json:"user_id"`
			UID    string `json:"uid"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "bad json")
			return
		}
		can, err := st.canModerate(u.ID)
		if err != nil {
			log.Printf("user uid: canModerate failed: %v", err)
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		if !can {
			writeErr(w, http.StatusForbidden, "只有官方群管理员可以修改 ID")
			return
		}
		uid := strings.TrimSpace(req.UID)
		if !validUID(uid) {
			writeErr(w, http.StatusBadRequest, "ID 须为 4-10 位数字")
			return
		}
		target, err := st.userByID(req.UserID)
		if err != nil {
			log.Printf("user uid: userByID failed: %v", err)
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		if target == nil {
			writeErr(w, http.StatusNotFound, "用户不存在")
			return
		}
		if uid == target.UID {
			writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "uid": uid})
			return
		}
		if err := st.setUID(req.UserID, uid); err != nil {
			if strings.Contains(err.Error(), "UNIQUE") {
				writeErr(w, http.StatusBadRequest, "该 ID 已被占用")
				return
			}
			log.Printf("user uid: setUID failed: %v", err)
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "uid": uid})
	}
}

// handleUserBan：官方群管理员封禁/解封用户。POST /api/user/ban {user_id, banned}（v32）。
// 封禁 = users.disabled 置 1（与站长后台共用标志）：登录拦、发消息拦；同时删会话、断开在线连接，被封者回到登录页。
// 不能封自己；不能封官方群群主。
func handleUserBan(st *store, h *hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		u := authUser(st, r)
		if u == nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		var req struct {
			UserID int64 `json:"user_id"`
			Banned bool  `json:"banned"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "bad json")
			return
		}
		can, err := st.canModerate(u.ID)
		if err != nil {
			log.Printf("user ban: canModerate failed: %v", err)
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		if !can {
			writeErr(w, http.StatusForbidden, "只有官方群管理员可以封禁用户")
			return
		}
		if req.UserID == u.ID {
			writeErr(w, http.StatusBadRequest, "不能封禁自己")
			return
		}
		target, err := st.userByID(req.UserID)
		if err != nil {
			log.Printf("user ban: userByID failed: %v", err)
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		if target == nil {
			writeErr(w, http.StatusNotFound, "用户不存在")
			return
		}
		var n int
		if err := st.db.QueryRow(`SELECT COUNT(*) FROM rooms WHERE creator_id = ? AND type = 'default'`, req.UserID).Scan(&n); err != nil {
			log.Printf("user ban: creator check failed: %v", err)
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		if n > 0 {
			writeErr(w, http.StatusBadRequest, "不能封禁官方群群主")
			return
		}
		disabled := 0
		if req.Banned {
			disabled = 1
		}
		if err := st.setDisabled(req.UserID, disabled); err != nil {
			log.Printf("user ban: setDisabled failed: %v", err)
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		if req.Banned {
			st.deleteSessionsForUser(req.UserID)
			h.disconnectUser(req.UserID)
			log.Printf("user ban: user %d banned by %d", req.UserID, u.ID)
		} else {
			log.Printf("user ban: user %d unbanned by %d", req.UserID, u.ID)
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "banned": req.Banned})
	}
}

// handleMomentAction：/api/moments/ 下的子路由：点赞 / 评论 / 删朋友圈。
func handleMomentAction(st *store, rl *windowLimiter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rest := strings.TrimPrefix(r.URL.Path, "/api/moments/")
		parts := strings.Split(strings.Trim(rest, "/"), "/")
		if len(parts) == 0 || parts[0] == "" {
			writeErr(w, http.StatusNotFound, "not found")
			return
		}
		id, err := strconv.ParseInt(parts[0], 10, 64)
		if err != nil || id <= 0 {
			writeErr(w, http.StatusNotFound, "not found")
			return
		}
		u := authUser(st, r)
		if u == nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		// 点赞 / 评论 / 删朋友圈都要先确认朋友圈存在且对当前用户可见（非好友看不到）。
		visible, err := st.momentVisibleTo(id, u.ID)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		if !visible {
			author, _ := st.momentAuthor(id)
			if author == 0 {
				writeErr(w, http.StatusNotFound, "朋友圈不存在")
			} else {
				writeErr(w, http.StatusForbidden, "不是好友，看不到这条朋友圈")
			}
			return
		}
		if len(parts) == 2 && parts[1] == "like" && r.Method == http.MethodPost {
			liked, err := st.toggleMomentLike(id, u.ID, time.Now().Unix())
			if err != nil {
				writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
				return
			}
			likes, err := st.momentLikes(id)
			if err != nil {
				writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
				return
			}
			writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "liked": liked, "likes": likes})
			return
		}
		if len(parts) == 2 && parts[1] == "comment" && r.Method == http.MethodPost {
			if !rl.allow(clientIP(r)) {
				writeErr(w, http.StatusTooManyRequests, "评论太频繁了，稍等一下再试")
				return
			}
			var req struct {
				Content       string `json:"content"`
				ReplyToUserID int64  `json:"reply_to_user_id"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				writeErr(w, http.StatusBadRequest, "bad json")
				return
			}
			content := strings.TrimSpace(req.Content)
			if content == "" || len([]rune(content)) > maxMomentComment {
				writeErr(w, http.StatusBadRequest, "评论需 1-500 字")
				return
			}
			if req.ReplyToUserID != 0 {
				// 被回复的人须存在（前端只对朋友圈作者与已评论的人提供回复入口）。
				ru, _ := st.userByID(req.ReplyToUserID)
				if ru == nil {
					writeErr(w, http.StatusBadRequest, "被回复的人不存在")
					return
				}
			}
			cid, err := st.addMomentComment(id, u.ID, content, req.ReplyToUserID, time.Now().Unix())
			if err != nil {
				writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
				return
			}
			cv, _, err := st.momentCommentByID(cid)
			if err != nil || cv == nil {
				writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "id": cid})
				return
			}
			writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "comment": cv})
			return
		}
		if len(parts) == 1 && r.Method == http.MethodDelete {
			// 删朋友圈：只能删自己的。
			author, _ := st.momentAuthor(id)
			if author != u.ID {
				writeErr(w, http.StatusForbidden, "只能删自己发的朋友圈")
				return
			}
			if err := st.deleteMoment(id, u.ID); err != nil {
				if err == sql.ErrNoRows {
					writeErr(w, http.StatusNotFound, "朋友圈不存在")
					return
				}
				writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
				return
			}
			writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true})
			return
		}
		writeErr(w, http.StatusNotFound, "not found")
	}
}

// handleMomentCommentDelete：删自己的评论。POST /api/moments/comment/delete。
func handleMomentCommentDelete(st *store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		u := authUser(st, r)
		if u == nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		var req struct {
			CommentID int64 `json:"comment_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "bad json")
			return
		}
		if req.CommentID <= 0 {
			writeErr(w, http.StatusBadRequest, "bad comment_id")
			return
		}
		if err := st.deleteMomentComment(req.CommentID, u.ID); err != nil {
			if err == sql.ErrNoRows {
				writeErr(w, http.StatusNotFound, "评论不存在或不是你的")
				return
			}
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true})
	}
}

// handleMatch：灵魂匹配——从在线且不是我、且未与我有匹配房的用户里随机挑一位。
func handleMatch(st *store, h *hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		u := authUser(st, r)
		if u == nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		partners, err := st.matchPartnerIDs(u.ID)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		online := h.users()
		var candidates []onlineUser
		for _, ou := range online {
			if ou.UserID == u.ID || ou.UserID <= 0 {
				continue
			}
			if partners[ou.UserID] {
				continue
			}
			candidates = append(candidates, ou)
		}
		if len(candidates) == 0 {
			writeErr(w, http.StatusNotFound, "暂时没有可匹配的在线用户")
			return
		}
		// 随机挑一位
		var pickIdx int
		var rb [4]byte
		if _, err := rand.Read(rb[:]); err == nil {
			n := int(rb[0])<<24 | int(rb[1])<<16 | int(rb[2])<<8 | int(rb[3])
			if n < 0 {
				n = -n
			}
			pickIdx = n % len(candidates)
		}
		picked := candidates[pickIdx]
		roomID, err := st.getOrCreateMatchRoom(u.ID, picked.UserID, time.Now().Unix())
		if err != nil {
			log.Printf("match room failed: %v", err)
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		pu, _ := st.userByID(picked.UserID)
		// 通知对方刷新房间列表
		b, _ := json.Marshal(map[string]interface{}{"type": "rooms_changed"})
		h.sendToUser(picked.UserID, b)
		log.Printf("match: %s <-> %s room=%d", u.Username, picked.Nick, roomID)
		partner := map[string]interface{}{}
		if pu != nil {
			partner = pu.public()
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "room_id": roomID, "partner": partner})
	}
}

// ---------- 头像 ----------

var avatarTypes = map[string]string{
	"jpg":  "image/jpeg",
	"jpeg": "image/jpeg",
	"png":  "image/png",
	"gif":  "image/gif",
	"webp": "image/webp",
}

// detectImageType：按文件头判断图片类型，返回扩展名（"" = 不是支持的图片）。
func detectImageType(b []byte) string {
	if len(b) >= 3 && b[0] == 0xFF && b[1] == 0xD8 && b[2] == 0xFF {
		return "jpg"
	}
	if len(b) >= 8 && bytes.Equal(b[:8], []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}) {
		return "png"
	}
	if len(b) >= 6 && bytes.Equal(b[:4], []byte("GIF8")) && (b[4] == '7' || b[4] == '9') && b[5] == 'a' {
		return "gif"
	}
	if len(b) >= 12 && bytes.Equal(b[:4], []byte("RIFF")) && bytes.Equal(b[8:12], []byte("WEBP")) {
		return "webp"
	}
	return ""
}

var videoTypes = map[string]string{
	"mp4":  "video/mp4",
	"webm": "video/webm",
	"mov":  "video/quicktime",
}

// detectVideoType：按文件头判断视频类型，返回扩展名（"" = 不是支持的视频）。
// 接受 mp4（ftyp/isom…）、mov（ftyp/qt）、webm（EBML 头 + webm 标识）。
func detectVideoType(b []byte) string {
	if len(b) < 12 {
		return ""
	}
	// MP4 / MOV：前 4 字节为 box 长度，第 4..8 字节为 "ftyp"，
	// 第 8..12 字节为品牌（isom/mp41/mp42/M4V /qt 等）。
	if bytes.Equal(b[4:8], []byte("ftyp")) {
		if strings.HasPrefix(string(b[8:12]), "qt") {
			return "mov"
		}
		return "mp4"
	}
	// WebM：EBML 头 1A 45 DF A3，随后出现 webm 标识。
	if len(b) >= 28 && b[0] == 0x1A && b[1] == 0x45 && b[2] == 0xDF && b[3] == 0xA3 && bytes.Equal(b[24:28], []byte("webm")) {
		return "webm"
	}
	return ""
}

var voiceTypes = map[string]string{
	"webm": "audio/webm",
	"mp4":  "audio/mp4",
	"ogg":  "audio/ogg",
	"wav":  "audio/wav",
}

// detectAudioType：按文件头判断音频类型，返回扩展名（"" = 不是支持的音频）。
// 接受 webm（MediaRecorder 默认）、mp4/aac（Safari）、ogg、wav。
func detectAudioType(b []byte) string {
	if len(b) >= 4 && b[0] == 0x1A && b[1] == 0x45 && b[2] == 0xDF && b[3] == 0xA3 {
		return "webm" // EBML 头（WebM / Matroska）
	}
	if len(b) >= 8 && bytes.Equal(b[4:8], []byte("ftyp")) {
		return "mp4" // MP4/M4A：....ftyp....
	}
	if len(b) >= 4 && bytes.Equal(b[:4], []byte("OggS")) {
		return "ogg"
	}
	if len(b) >= 12 && bytes.Equal(b[:4], []byte("RIFF")) && bytes.Equal(b[8:12], []byte("WAVE")) {
		return "wav"
	}
	return ""
}

// randomFileName：服务端生成唯一文件名（16 字节随机 hex + 白名单扩展名），绝不信任客户端文件名。
func randomFileName(ext string) string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return strconv.FormatInt(time.Now().UnixNano(), 10) + "." + ext
	}
	return hex.EncodeToString(b[:]) + "." + ext
}

// validMediaURL：校验一条媒体消息的 content 是否为本站上传接口签发的 URL。
// 只接受 <prefix><裸文件名>，扩展名须在白名单内，杜绝任意外链与路径穿越。
func validMediaURL(url, prefix string, types map[string]string) bool {
	if !strings.HasPrefix(url, prefix) {
		return false
	}
	name := strings.TrimPrefix(url, prefix)
	if name == "" || strings.Contains(name, "/") || strings.Contains(name, "..") {
		return false
	}
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(name), "."))
	_, ok := types[ext]
	return ok
}

// parseVoiceMeta：解析语音消息的 meta（{"duration": 秒数}），返回时长与是否合法。
func parseVoiceMeta(meta string) (float64, bool) {
	var m struct {
		Duration float64 `json:"duration"`
	}
	if err := json.Unmarshal([]byte(meta), &m); err != nil {
		return 0, false
	}
	if m.Duration <= 0 {
		return 0, false
	}
	return m.Duration, true
}

// normalizeMeta：图片 meta 只接受合法 JSON 对象，否则丢弃为空（防脏数据入库）。
func normalizeMeta(meta string) string {
	meta = strings.TrimSpace(meta)
	if meta == "" {
		return ""
	}
	var v map[string]interface{}
	if err := json.Unmarshal([]byte(meta), &v); err != nil {
		return ""
	}
	return meta
}

// ---------- 聊天文件（v15） ----------

// blockedFileExts：聊天文件上传禁用的扩展名（明显可执行的危险类型）。
// 注意：这只是第一道防线——文件一律以附件形式下发（见 handleFileDownload），
// 不按扩展名设可渲染的 Content-Type，就算漏网也不会在本站域名下执行。
var blockedFileExts = map[string]bool{
	"exe": true, "sh": true, "bat": true, "cmd": true, "ps1": true,
	"vbs": true, "js": true, "msi": true, "scr": true, "com": true,
}

// cleanFileName：清洗客户端传来的原始文件名（供显示与 meta 用）。
// 去 Windows/Unix 路径、去控制字符、去首尾空白、限长 100 字符；空名给默认值。
// 注意：只清洗显示名，文件本身一律按服务端随机名存放，绝不信任客户端文件名。
func cleanFileName(name string) string {
	name = strings.ReplaceAll(name, "\\", "/")
	name = filepath.Base(name)
	var b strings.Builder
	for _, r := range name {
		if r < 0x20 || r == 0x7f {
			continue
		}
		b.WriteRune(r)
	}
	name = strings.TrimSpace(b.String())
	if name == "" || name == "." || name == ".." {
		return "未命名文件"
	}
	if rs := []rune(name); len(rs) > 100 {
		name = string(rs[:100])
	}
	return name
}

// validFileURL：校验一条文件消息的 content 是否为本站文件上传接口签发的 URL。
// 只接受 /files/<裸文件名>（扩展名不限，危险类型在上传时已挡；存在性另查）。
func validFileURL(url string) bool {
	if !strings.HasPrefix(url, "/files/") {
		return false
	}
	name := strings.TrimPrefix(url, "/files/")
	return name != "" && !strings.Contains(name, "/") && !strings.Contains(name, "..")
}

// mediaFileExists：校验媒体 URL 指向的文件确实存在于数据目录下（防伪造 URL 发不存在的文件）。
func (c *client) mediaFileExists(subdir, url, prefix string) bool {
	name := strings.TrimPrefix(url, prefix)
	if name == "" || strings.Contains(name, "/") || strings.Contains(name, "..") {
		return false
	}
	fi, err := os.Stat(filepath.Join(c.dataDir, subdir, name))
	return err == nil && !fi.IsDir()
}

// parseFileMeta：解析文件消息的 meta（{"filename": 原始文件名, "size": 字节数}），
// 清洗后重序列化返回；JSON 非法或大小越界（<0 或 >50MB）视为非法。
func parseFileMeta(meta string) (string, bool) {
	var m struct {
		Filename string `json:"filename"`
		Size     int64  `json:"size"`
	}
	if err := json.Unmarshal([]byte(meta), &m); err != nil {
		return "", false
	}
	if m.Size < 0 || m.Size > maxFileSize {
		return "", false
	}
	b, _ := json.Marshal(map[string]interface{}{"filename": cleanFileName(m.Filename), "size": m.Size})
	return string(b), true
}

// fileNameFromMeta：从文件消息的 meta 里取原始文件名（搜不到/解析失败返回 ""）。
func fileNameFromMeta(meta string) string {
	var m struct {
		Filename string `json:"filename"`
	}
	if err := json.Unmarshal([]byte(meta), &m); err != nil {
		return ""
	}
	return m.Filename
}

func handleAvatar(st *store, h *hub, dataDir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		u := authUser(st, r)
		if u == nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		if err := r.ParseMultipartForm(maxAvatarSize + 1024*1024); err != nil {
			writeErr(w, http.StatusBadRequest, "bad multipart")
			return
		}
		f, fh, err := r.FormFile("file")
		if err != nil {
			writeErr(w, http.StatusBadRequest, "missing file")
			return
		}
		defer f.Close()
		if ct := fh.Header.Get("Content-Type"); ct != "" && !strings.HasPrefix(ct, "image/") {
			writeErr(w, http.StatusBadRequest, "只支持图片")
			return
		}
		// 读入并限长（超 2MB → 413）
		data, err := io.ReadAll(io.LimitReader(f, maxAvatarSize+1))
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "read error")
			return
		}
		if len(data) > maxAvatarSize {
			writeErr(w, http.StatusRequestEntityTooLarge, "图片不能超过 2MB")
			return
		}
		ext := detectImageType(data)
		if ext == "" {
			writeErr(w, http.StatusBadRequest, "不是支持的图片格式（jpg/png/gif/webp）")
			return
		}
		// 删掉该用户旧头像（换扩展名时不留孤儿文件）
		avatarsDir := filepath.Join(dataDir, "avatars")
		if old, _ := filepath.Glob(filepath.Join(avatarsDir, strconv.FormatInt(u.ID, 10)+".*")); old != nil {
			for _, p := range old {
				os.Remove(p)
			}
		}
		name := strconv.FormatInt(u.ID, 10) + "." + ext
		if err := os.WriteFile(filepath.Join(avatarsDir, name), data, 0o644); err != nil {
			writeErr(w, http.StatusInternalServerError, "save error")
			return
		}
		avatarURL := "/avatars/" + name
		if err := st.setAvatar(u.ID, avatarURL); err != nil {
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		// 刷新在线身份（头像换新，别人侧边栏也实时更新）
		nu, _ := st.userByID(u.ID)
		if nu != nil {
			h.updateUser(nu.ID, html.EscapeString(nu.DisplayName), nu.Avatar, html.EscapeString(nu.Signature))
		}
		log.Printf("avatar: user %d -> %s (%d bytes)", u.ID, avatarURL, len(data))
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "avatar": avatarURL})
	}
}

func handleAvatarFile(dataDir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/avatars/")
		// 防路径穿越：只允许裸文件名 + 白名单扩展名
		if name == "" || strings.Contains(name, "/") || strings.Contains(name, "..") {
			http.NotFound(w, r)
			return
		}
		ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(name), "."))
		ct, ok := avatarTypes[ext]
		if !ok {
			http.NotFound(w, r)
			return
		}
		data, err := os.ReadFile(filepath.Join(dataDir, "avatars", name))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", ct)
		w.Header().Set("Cache-Control", "public, max-age=86400")
		w.Write(data)
	}
}

// ---------- 图片 / 语音消息上传 ----------

// handleUploadImage：上传图片消息。登录态，multipart，image/*，≤10MB，按文件头校验格式。
func handleUploadImage(st *store, dataDir string, uploadRL *windowLimiter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		u := authUser(st, r)
		if u == nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		if !uploadRL.allow(clientIP(r)) {
			writeErr(w, http.StatusTooManyRequests, "上传太频繁了，稍等一下再试")
			return
		}
		if err := r.ParseMultipartForm(maxImageSize + 1024*1024); err != nil {
			writeErr(w, http.StatusBadRequest, "bad multipart")
			return
		}
		f, fh, err := r.FormFile("file")
		if err != nil {
			writeErr(w, http.StatusBadRequest, "missing file")
			return
		}
		defer f.Close()
		if ct := fh.Header.Get("Content-Type"); ct != "" && !strings.HasPrefix(ct, "image/") {
			writeErr(w, http.StatusBadRequest, "只支持图片")
			return
		}
		data, err := io.ReadAll(io.LimitReader(f, maxImageSize+1))
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "read error")
			return
		}
		if len(data) > maxImageSize {
			writeErr(w, http.StatusRequestEntityTooLarge, "图片不能超过 10MB")
			return
		}
		ext := detectImageType(data)
		if ext == "" {
			writeErr(w, http.StatusBadRequest, "不是支持的图片格式（jpg/png/gif/webp）")
			return
		}
		name := randomFileName(ext)
		if err := os.WriteFile(filepath.Join(dataDir, "images", name), data, 0o644); err != nil {
			writeErr(w, http.StatusInternalServerError, "save error")
			return
		}
		log.Printf("upload image: user %d -> /images/%s (%d bytes)", u.ID, name, len(data))
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "url": "/images/" + name})
	}
}

// handleUploadVoice：上传语音条。登录态，multipart，audio/*，≤2MB，duration 须 ≤ 60 秒（硬上限）。
// duration 由前端随文件上报（MediaRecorder 实测时长）；服务端只认数字、>60 直接拒。
func handleUploadVoice(st *store, dataDir string, uploadRL *windowLimiter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		u := authUser(st, r)
		if u == nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		if !uploadRL.allow(clientIP(r)) {
			writeErr(w, http.StatusTooManyRequests, "上传太频繁了，稍等一下再试")
			return
		}
		if err := r.ParseMultipartForm(maxVoiceSize + 1024*1024); err != nil {
			writeErr(w, http.StatusBadRequest, "bad multipart")
			return
		}
		f, fh, err := r.FormFile("file")
		if err != nil {
			writeErr(w, http.StatusBadRequest, "missing file")
			return
		}
		defer f.Close()
		if ct := fh.Header.Get("Content-Type"); ct != "" && !strings.HasPrefix(ct, "audio/") && !strings.HasPrefix(ct, "video/webm") {
			writeErr(w, http.StatusBadRequest, "只支持音频")
			return
		}
		data, err := io.ReadAll(io.LimitReader(f, maxVoiceSize+1))
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "read error")
			return
		}
		if len(data) > maxVoiceSize {
			writeErr(w, http.StatusRequestEntityTooLarge, "语音不能超过 2MB")
			return
		}
		ext := detectAudioType(data)
		if ext == "" {
			writeErr(w, http.StatusBadRequest, "不是支持的音频格式（webm/mp4/ogg/wav）")
			return
		}
		// 时长是硬上限：缺失、非法、≤0 或 >60 一律拒。
		durStr := strings.TrimSpace(r.FormValue("duration"))
		dur, err := strconv.ParseFloat(durStr, 64)
		if err != nil || dur <= 0 || dur > maxVoiceSeconds {
			writeErr(w, http.StatusBadRequest, "语音不能超过 60 秒")
			return
		}
		dur = float64(int(dur*10)) / 10 // 保留 1 位小数
		name := randomFileName(ext)
		if err := os.WriteFile(filepath.Join(dataDir, "voice", name), data, 0o644); err != nil {
			writeErr(w, http.StatusInternalServerError, "save error")
			return
		}
		log.Printf("upload voice: user %d -> /voice/%s (%d bytes, %.1fs)", u.ID, name, len(data), dur)
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "url": "/voice/" + name, "duration": dur})
	}
}

// handleUploadVideo：上传视频。登录态，multipart，video/*，≤50MB，文件头校验 mp4/webm/mov。
// v13 只用于朋友圈；v15 起聊天消息共用同一接口（存同一 data/videos/ 目录）。
func handleUploadVideo(st *store, dataDir string, uploadRL *windowLimiter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		u := authUser(st, r)
		if u == nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		if !uploadRL.allow(clientIP(r)) {
			writeErr(w, http.StatusTooManyRequests, "上传太频繁了，稍等一下再试")
			return
		}
		if err := r.ParseMultipartForm(maxVideoSize + 1024*1024); err != nil {
			writeErr(w, http.StatusBadRequest, "bad multipart")
			return
		}
		f, fh, err := r.FormFile("file")
		if err != nil {
			writeErr(w, http.StatusBadRequest, "missing file")
			return
		}
		defer f.Close()
		if ct := fh.Header.Get("Content-Type"); ct != "" && !strings.HasPrefix(ct, "video/") {
			writeErr(w, http.StatusBadRequest, "只支持视频")
			return
		}
		data, err := io.ReadAll(io.LimitReader(f, maxVideoSize+1))
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "read error")
			return
		}
		if len(data) > maxVideoSize {
			writeErr(w, http.StatusRequestEntityTooLarge, "视频不能超过 50MB")
			return
		}
		ext := detectVideoType(data)
		if ext == "" {
			writeErr(w, http.StatusBadRequest, "不是支持的视频格式（mp4/webm/mov）")
			return
		}
		name := randomFileName(ext)
		if err := os.WriteFile(filepath.Join(dataDir, "videos", name), data, 0o644); err != nil {
			writeErr(w, http.StatusInternalServerError, "save error")
			return
		}
		log.Printf("upload video: user %d -> /videos/%s (%d bytes)", u.ID, name, len(data))
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "url": "/videos/" + name, "size": len(data)})
	}
}

// handleUploadFile：上传聊天文件。登录态，multipart，≤50MB。
// 挡住可执行扩展名（exe/sh/bat/cmd/ps1/vbs/js/msi/scr/com），其余类型放行；
// 原始文件名清洗后返回（供消息 meta 用），文件本身按随机名存 data/files/。
func handleUploadFile(st *store, dataDir string, uploadRL *windowLimiter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		u := authUser(st, r)
		if u == nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		if !uploadRL.allow(clientIP(r)) {
			writeErr(w, http.StatusTooManyRequests, "上传太频繁了，稍等一下再试")
			return
		}
		if err := r.ParseMultipartForm(maxFileSize + 1024*1024); err != nil {
			writeErr(w, http.StatusBadRequest, "bad multipart")
			return
		}
		f, fh, err := r.FormFile("file")
		if err != nil {
			writeErr(w, http.StatusBadRequest, "missing file")
			return
		}
		defer f.Close()
		origName := cleanFileName(fh.Filename)
		ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(fh.Filename), "."))
		if blockedFileExts[ext] {
			writeErr(w, http.StatusBadRequest, "这类文件不能发送")
			return
		}
		data, err := io.ReadAll(io.LimitReader(f, maxFileSize+1))
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "read error")
			return
		}
		if len(data) > maxFileSize {
			writeErr(w, http.StatusRequestEntityTooLarge, "文件不能超过 50MB")
			return
		}
		// 存盘：有扩展名保留扩展名（小写），无扩展名不带后缀。
		var name string
		if ext != "" {
			name = randomFileName(ext)
		} else {
			var b [16]byte
			if _, err := rand.Read(b[:]); err != nil {
				name = strconv.FormatInt(time.Now().UnixNano(), 10)
			} else {
				name = hex.EncodeToString(b[:])
			}
		}
		if err := os.WriteFile(filepath.Join(dataDir, "files", name), data, 0o644); err != nil {
			writeErr(w, http.StatusInternalServerError, "save error")
			return
		}
		log.Printf("upload file: user %d -> /files/%s (%d bytes, orig %q)", u.ID, name, len(data), origName)
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "url": "/files/" + name, "filename": origName, "size": len(data)})
	}
}

// handleFileDownload：聊天文件下载（/files/<文件>）。
// 防路径穿越：只允许裸文件名；一律以附件形式下发（Content-Disposition: attachment，不带文件名，
// 让前端 <a download="原始文件名"> 决定下载名），Content-Type 固定 octet-stream，
// 不按扩展名设可渲染的类型——上传的 HTML/脚本就算漏网也不会在本站域名下执行。
func handleFileDownload(dataDir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/files/")
		if name == "" || strings.Contains(name, "/") || strings.Contains(name, "..") {
			http.NotFound(w, r)
			return
		}
		f, err := os.Open(filepath.Join(dataDir, "files", name))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer f.Close()
		fi, err := f.Stat()
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Disposition", "attachment")
		w.Header().Set("Cache-Control", "public, max-age=86400")
		http.ServeContent(w, r, name, fi.ModTime(), f)
	}
}

// handleVideoFile：朋友圈视频文件服务（/videos/<文件>）。
// 防路径穿越：只允许裸文件名 + 白名单扩展名。
// 用 http.ServeContent（支持 Range 请求，浏览器 <video> 才能拖进度、边下边播）。
func handleVideoFile(dataDir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/videos/")
		if name == "" || strings.Contains(name, "/") || strings.Contains(name, "..") {
			http.NotFound(w, r)
			return
		}
		ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(name), "."))
		ct, ok := videoTypes[ext]
		if !ok {
			http.NotFound(w, r)
			return
		}
		f, err := os.Open(filepath.Join(dataDir, "videos", name))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer f.Close()
		fi, err := f.Stat()
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", ct)
		w.Header().Set("Cache-Control", "public, max-age=86400")
		http.ServeContent(w, r, name, fi.ModTime(), f)
	}
}

// handleMediaFile：图片 / 语音文件服务（/images/<文件>、/voice/<文件>）。
// 防路径穿越：只允许裸文件名 + 白名单扩展名；按扩展名设 Content-Type。
func handleMediaFile(dataDir, subdir, prefix string, types map[string]string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, prefix)
		if name == "" || strings.Contains(name, "/") || strings.Contains(name, "..") {
			http.NotFound(w, r)
			return
		}
		ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(name), "."))
		ct, ok := types[ext]
		if !ok {
			http.NotFound(w, r)
			return
		}
		data, err := os.ReadFile(filepath.Join(dataDir, subdir, name))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", ct)
		w.Header().Set("Cache-Control", "public, max-age=86400")
		w.Write(data)
	}
}

// ---------- 管理接口 ----------

func handleAdminDelete(st *store, h *hub, adminPassword string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, `{"ok":false,"error":"method not allowed"}`, http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			ID       int64  `json:"id"`
			Password string `json:"password"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, `{"ok":false,"error":"bad json"}`, http.StatusBadRequest)
			return
		}
		if subtle.ConstantTimeCompare([]byte(req.Password), []byte(adminPassword)) != 1 {
			http.Error(w, `{"ok":false,"error":"wrong password"}`, http.StatusForbidden)
			return
		}
		roomID, ok, err := st.softDelete(req.ID)
		if err != nil {
			http.Error(w, `{"ok":false,"error":"服务器开小差了，请稍后再试"}`, http.StatusInternalServerError)
			return
		}
		if !ok {
			http.Error(w, `{"ok":false,"error":"not found"}`, http.StatusNotFound)
			return
		}
		b, _ := json.Marshal(map[string]interface{}{"type": "deleted", "id": req.ID, "room_id": roomID})
		h.broadcastToRoom(roomID, b)
		h.broadcastSystem(roomID, "一条消息已被管理员删除")
		log.Printf("admin deleted message id=%d room=%d", req.ID, roomID)
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"ok":true}`))
	}
}

// ---------- 站长管理后台（v18） ----------
// 后台会话只存在服务端内存里（token → 过期时间）；重启后失效，需重新登录。
// 与聊天用户的 sessions 表分开；密码只用于登录那一刻的比对，不存 cookie、不进日志。
type adminSessionStore struct {
	mu     sync.Mutex
	tokens map[string]int64
}

func newAdminSessionStore() *adminSessionStore {
	return &adminSessionStore{tokens: map[string]int64{}}
}

func (a *adminSessionStore) create() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return ""
	}
	tok := hex.EncodeToString(b)
	a.mu.Lock()
	a.tokens[tok] = time.Now().Add(adminSessionTTL).Unix()
	a.mu.Unlock()
	return tok
}

func (a *adminSessionStore) valid(tok string) bool {
	if tok == "" {
		return false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	exp, ok := a.tokens[tok]
	if !ok {
		return false
	}
	if exp <= time.Now().Unix() {
		delete(a.tokens, tok)
		return false
	}
	return true
}

func (a *adminSessionStore) revoke(tok string) {
	if tok == "" {
		return
	}
	a.mu.Lock()
	delete(a.tokens, tok)
	a.mu.Unlock()
}

func setAdminCookie(w http.ResponseWriter, tok string) {
	http.SetCookie(w, &http.Cookie{
		Name:     adminSessionCookie,
		Value:    tok,
		Path:     "/",
		MaxAge:   int(adminSessionTTL / time.Second),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}

func clearAdminCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     adminSessionCookie,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}

// authAdmin：后台接口鉴权（只认 cookie 里的 token；未登录 401）。
func authAdmin(a *adminSessionStore, r *http.Request) bool {
	ck, err := r.Cookie(adminSessionCookie)
	if err != nil || ck.Value == "" {
		return false
	}
	return a.valid(ck.Value)
}

// handleAdminLogin：站长后台登录。POST /api/admin/login {password}。
// 密码错误返回 401 且不说明原因；同一 IP 1 分钟最多 5 次，超了 429。
func handleAdminLogin(a *adminSessionStore, rl *windowLimiter, adminPassword string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		ip := clientIP(r)
		if !rl.allow(ip) {
			writeErr(w, http.StatusTooManyRequests, "尝试次数过多，请 1 分钟后再试")
			return
		}
		var req struct {
			Password string `json:"password"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "bad json")
			return
		}
		if subtle.ConstantTimeCompare([]byte(req.Password), []byte(adminPassword)) != 1 {
			writeErr(w, http.StatusUnauthorized, "登录失败")
			return
		}
		tok := a.create()
		if tok == "" {
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		setAdminCookie(w, tok)
		log.Printf("admin login ok (%s)", ip)
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true})
	}
}

// handleAdminLogout：站长后台退出登录。POST /api/admin/logout。
func handleAdminLogout(a *adminSessionStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		if ck, err := r.Cookie(adminSessionCookie); err == nil {
			a.revoke(ck.Value)
		}
		clearAdminCookie(w)
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true})
	}
}

// handleAdminStats：后台统计。GET /api/admin/stats。
func handleAdminStats(st *store, a *adminSessionStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !authAdmin(a, r) {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		now := time.Now()
		dayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local).Unix()
		var users, rooms, messages, todayUsers, todayMessages, moments int
		_ = st.db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&users)
		_ = st.db.QueryRow(`SELECT COUNT(*) FROM rooms WHERE type IN ('group', 'default')`).Scan(&rooms)
		_ = st.db.QueryRow(`SELECT COUNT(*) FROM messages WHERE deleted = 0`).Scan(&messages)
		_ = st.db.QueryRow(`SELECT COUNT(*) FROM users WHERE created_at >= ?`, dayStart).Scan(&todayUsers)
		_ = st.db.QueryRow(`SELECT COUNT(*) FROM messages WHERE created_at >= ? AND deleted = 0`, dayStart).Scan(&todayMessages)
		_ = st.db.QueryRow(`SELECT COUNT(*) FROM moments`).Scan(&moments)
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"ok": true, "users": users, "rooms": rooms, "messages": messages,
			"today_users": todayUsers, "today_messages": todayMessages, "moments": moments,
		})
	}
}

// handleAdminUsers：后台用户列表。GET /api/admin/users?limit=50&offset=0&q=关键词。
func handleAdminUsers(st *store, a *adminSessionStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !authAdmin(a, r) {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		if limit <= 0 || limit > 100 {
			limit = 50
		}
		offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
		if offset < 0 {
			offset = 0
		}
		q := strings.TrimSpace(r.URL.Query().Get("q"))
		like := "%" + q + "%"
		var total int
		err := st.db.QueryRow(`SELECT COUNT(*) FROM users WHERE ? = '' OR username LIKE ? OR display_name LIKE ?`, q, like, like).Scan(&total)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		rows, err := st.db.Query(`SELECT u.id, u.username, u.display_name, COALESCE(u.uid, ''), u.avatar, u.created_at,
			COALESCE(u.disabled, 0), (SELECT COUNT(*) FROM room_members WHERE user_id = u.id) AS rooms
			FROM users u WHERE ? = '' OR u.username LIKE ? OR u.display_name LIKE ?
			ORDER BY u.id DESC LIMIT ? OFFSET ?`, q, like, like, limit, offset)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		defer rows.Close()
		users := []map[string]interface{}{}
		for rows.Next() {
			var id, createdAt, disabled, roomCount int64
			var username, displayName, uid, avatar string
			if err := rows.Scan(&id, &username, &displayName, &uid, &avatar, &createdAt, &disabled, &roomCount); err != nil {
				continue
			}
			users = append(users, map[string]interface{}{
				"id": id, "username": username, "display_name": displayName, "uid": uid,
				"avatar": avatar, "created_at": createdAt, "disabled": disabled != 0, "rooms": roomCount,
			})
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "users": users, "total": total})
	}
}

// handleAdminMessages：后台聊天记录。GET /api/admin/messages?room_id=<id>&limit=50&before=<id>&q=关键词。
func handleAdminMessages(st *store, a *adminSessionStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !authAdmin(a, r) {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		roomID, _ := strconv.ParseInt(r.URL.Query().Get("room_id"), 10, 64)
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		if limit <= 0 || limit > 100 {
			limit = 50
		}
		before, _ := strconv.ParseInt(r.URL.Query().Get("before"), 10, 64)
		q := strings.TrimSpace(r.URL.Query().Get("q"))
		like := "%" + q + "%"
		rows, err := st.db.Query(`SELECT m.id, m.nick, m.content, m.created_at, COALESCE(m.user_id, 0),
			COALESCE(m.kind, 'text'), COALESCE(m.recalled, 0), m.room_id, r.name
			FROM messages m JOIN rooms r ON r.id = m.room_id
			WHERE m.deleted = 0 AND (? = 0 OR m.room_id = ?) AND (? = 0 OR m.id < ?)
			AND (? = '' OR m.content LIKE ?)
			ORDER BY m.id DESC LIMIT ?`, roomID, roomID, before, before, q, like, limit)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		defer rows.Close()
		msgs := []map[string]interface{}{}
		for rows.Next() {
			var id, createdAt, userID, recalled, rid int64
			var nick, content, kind, roomName string
			if err := rows.Scan(&id, &nick, &content, &createdAt, &userID, &kind, &recalled, &rid, &roomName); err != nil {
				continue
			}
			msgs = append(msgs, map[string]interface{}{
				"id": id, "nick": nick, "content": content, "created_at": createdAt,
				"user_id": userID, "kind": kind, "recalled": recalled != 0,
				"room_id": rid, "room_name": roomName,
			})
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "messages": msgs, "has_more": len(msgs) == limit})
	}
}

// handleAdminRooms：后台群聊列表。GET /api/admin/rooms。
func handleAdminRooms(st *store, a *adminSessionStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !authAdmin(a, r) {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		rows, err := st.db.Query(`SELECT r.id, r.name, r.type, r.creator_id, r.created_at,
			(SELECT COUNT(*) FROM room_members WHERE room_id = r.id) AS members,
			(SELECT COUNT(*) FROM messages WHERE room_id = r.id AND deleted = 0) AS messages
			FROM rooms r ORDER BY r.id ASC`)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		defer rows.Close()
		rooms := []map[string]interface{}{}
		for rows.Next() {
			var id, creatorID, createdAt, members, messages int64
			var name, typ string
			if err := rows.Scan(&id, &name, &typ, &creatorID, &createdAt, &members, &messages); err != nil {
				continue
			}
			rooms = append(rooms, map[string]interface{}{
				"id": id, "name": name, "type": typ, "creator_id": creatorID,
				"created_at": createdAt, "members": members, "messages": messages,
			})
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "rooms": rooms})
	}
}

// handleAdminMessageDelete：后台删一条消息（cookie 鉴权；复用软删除逻辑）。
// POST /api/admin/message/delete {id}。与旧的 /api/admin/delete（密码在 body 里）并存，那个接口不动。
func handleAdminMessageDelete(st *store, h *hub, a *adminSessionStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		if !authAdmin(a, r) {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		var req struct {
			ID int64 `json:"id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "bad json")
			return
		}
		roomID, ok, err := st.softDelete(req.ID)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		if !ok {
			writeErr(w, http.StatusNotFound, "消息不存在")
			return
		}
		b, _ := json.Marshal(map[string]interface{}{"type": "deleted", "id": req.ID, "room_id": roomID})
		h.broadcastToRoom(roomID, b)
		h.broadcastSystem(roomID, "一条消息已被管理员删除")
		log.Printf("admin (panel) deleted message id=%d room=%d", req.ID, roomID)
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true})
	}
}

// handleAdminUserDisable：后台禁用/解禁用户。POST /api/admin/user/disable {user_id, disabled}。
// 只禁登录与发消息，不删数据、不踢出群。
func handleAdminUserDisable(st *store, a *adminSessionStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		if !authAdmin(a, r) {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		var req struct {
			UserID   int64 `json:"user_id"`
			Disabled int   `json:"disabled"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "bad json")
			return
		}
		if req.UserID <= 0 || (req.Disabled != 0 && req.Disabled != 1) {
			writeErr(w, http.StatusBadRequest, "bad request")
			return
		}
		st.mu.Lock()
		res, err := st.db.Exec(`UPDATE users SET disabled = ? WHERE id = ?`, req.Disabled, req.UserID)
		st.mu.Unlock()
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "服务器开小差了，请稍后再试")
			return
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			writeErr(w, http.StatusNotFound, "用户不存在")
			return
		}
		log.Printf("admin (panel) set user %d disabled=%d", req.UserID, req.Disabled)
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "disabled": req.Disabled != 0})
	}
}

// ---------- main ----------

func randomPassword() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

func main() {
	dataDir := os.Getenv("CHATROOM_DATA")
	if dataDir == "" {
		dataDir = "./data"
	}
	addr := os.Getenv("CHATROOM_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8090"
	}
	adminPassword := os.Getenv("CHATROOM_ADMIN_PASSWORD")
	if adminPassword == "" {
		adminPassword = randomPassword()
		log.Printf("CHATROOM_ADMIN_PASSWORD not set, generated admin password: %s", adminPassword)
	}
	turnstileSecret := os.Getenv("CHATROOM_TURNSTILE_SECRET")
	if turnstileSecret == "" {
		log.Printf("CHATROOM_TURNSTILE_SECRET not set; image captcha registration is enabled")
	}

	st, err := openStore(dataDir)
	if err != nil {
		log.Fatalf("open store: %v", err)
	}
	defer st.db.Close()

	h := newHub()
	rl := newWindowLimiter(rateWindow, rateMax)            // 聊天限流：每 IP 每 10 秒 5 条
	regRL := newWindowLimiter(registerWindow, registerMax) // 注册限流：每 IP 每小时 5 次
	captchaStore := newCaptchaStore()                      // 注册 4 位图片验证码（内存）
	captchaCodeRL := newWindowLimiter(time.Minute, 20)     // 取验证码图限流：每 IP 每分钟 20 次
	uploadRL := newWindowLimiter(uploadWindow, uploadMax)  // 上传限流：每 IP 每分钟 10 次
	guard := newLoginGuard()                               // 登录失败锁定
	adminSessions := newAdminSessionStore()                // v18：站长后台会话（内存）
	adminLoginRL := newWindowLimiter(time.Minute, 5)       // v18：后台登录限流：每 IP 每分钟 5 次

	mux := http.NewServeMux()
	staticRoot, err := fs.Sub(staticFS, "static")
	if err != nil {
		log.Fatalf("static assets: %v", err)
	}
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticRoot))))
	mux.HandleFunc("/admin", func(w http.ResponseWriter, r *http.Request) {
		// v18：站长管理后台页面（独立于聊天应用；登录状态由前端 JS 调 /api/admin/stats 探测，未登录显示登录框）。
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(adminHTML)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// / 显示简洁版首页；/app 与邀请链接 /join/<邀请码> 返回聊天室页面。
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		switch {
		case r.URL.Path == "/":
			w.Write(homeHTML)
		case r.URL.Path == "/app" || strings.HasPrefix(r.URL.Path, "/join/"):
			w.Write(indexHTML)
		default:
			http.NotFound(w, r)
		}
	})
	mux.HandleFunc("/ws", serveWS(h, st, rl, dataDir))
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"ok":true}`))
	})
	mux.HandleFunc("/api/register/code", handleRegisterCode(captchaStore, captchaCodeRL)) // 注册取 4 位图片验证码
	mux.HandleFunc("/api/register", handleRegister(st, regRL, turnstileSecret, captchaStore))
	mux.HandleFunc("/api/login", handleLogin(st, guard))
	mux.HandleFunc("/api/logout", handleLogout(st))
	mux.HandleFunc("/api/me", handleMe(st))
	mux.HandleFunc("/api/boot", handleBoot(st)) // v31：启动一次拿齐（user/rooms/friends/incoming/outgoing）
	mux.HandleFunc("/api/profile", handleProfile(st, h))
	mux.HandleFunc("/api/avatar", handleAvatar(st, h, dataDir))
	mux.HandleFunc("/avatars/", handleAvatarFile(dataDir))
	mux.HandleFunc("/api/upload/image", handleUploadImage(st, dataDir, uploadRL))
	mux.HandleFunc("/images/", handleMediaFile(dataDir, "images", "/images/", avatarTypes))
	mux.HandleFunc("/api/upload/voice", handleUploadVoice(st, dataDir, uploadRL))
	mux.HandleFunc("/voice/", handleMediaFile(dataDir, "voice", "/voice/", voiceTypes))
	mux.HandleFunc("/api/upload/video", handleUploadVideo(st, dataDir, uploadRL))
	mux.HandleFunc("/videos/", handleVideoFile(dataDir))
	mux.HandleFunc("/api/upload/file", handleUploadFile(st, dataDir, uploadRL))
	mux.HandleFunc("/files/", handleFileDownload(dataDir))
	mux.HandleFunc("/api/message/recall", handleMessageRecall(st, h))
	mux.HandleFunc("/api/message/delete", handleMessageDelete(st, h))
	mux.HandleFunc("/api/message/forward", handleMessageForward(st, h))
	mux.HandleFunc("/api/room/pin", handleRoomPin(st, h))
	mux.HandleFunc("/api/room/mute", handleRoomMute(st, h))
	mux.HandleFunc("/api/room/announcement", handleRoomAnnouncement(st, h))
	mux.HandleFunc("/api/friends/block", handleFriendBlock(st))
	mux.HandleFunc("/api/friends/blocked", handleBlockedList(st))
	mux.HandleFunc("/api/search", handleSearch(st))
	mux.HandleFunc("/api/friends/request", handleFriendRequest(st, h))
	mux.HandleFunc("/api/friends/requests", handleFriendRequests(st))
	mux.HandleFunc("/api/friends/accept", handleFriendAccept(st, h))
	mux.HandleFunc("/api/friends/decline", handleFriendDecline(st, h))
	mux.HandleFunc("/api/friends", handleFriends(st))
	mux.HandleFunc("/api/friends/remove", handleFriendRemove(st, h))
	mux.HandleFunc("/api/friends/remark", handleFriendRemark(st))
	mux.HandleFunc("/api/friends/hide_moments", handleFriendHideMoments(st))
	mux.HandleFunc("/api/rooms", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			handleCreateRoom(st, h)(w, r)
			return
		}
		handleMyRooms(st)(w, r)
	})
	mux.HandleFunc("/api/rooms/read", handleRoomsRead(st, h))
	mux.HandleFunc("/api/room/members", handleRoomMembers(st))
	mux.HandleFunc("/api/room/info", handleRoomInfo(st))
	mux.HandleFunc("/api/room/kick", handleRoomKick(st, h))
	mux.HandleFunc("/api/room/kicked", handleRoomKickedList(st))
	mux.HandleFunc("/api/room/unkick", handleRoomUnkick(st, h))
	mux.HandleFunc("/api/room/rename", handleRoomRename(st, h))
	mux.HandleFunc("/api/room/avatar", handleRoomAvatar(st, h, dataDir))
	mux.HandleFunc("/api/room/admin", handleRoomAdmin(st, h))
	mux.HandleFunc("/api/room/nick", handleRoomNick(st))
	mux.HandleFunc("/api/room/invite", handleRoomInvite(st))
	mux.HandleFunc("/api/room/join", handleRoomJoin(st, h))
	mux.HandleFunc("/api/match", handleMatch(st, h))
	mux.HandleFunc("/api/moments", func(w http.ResponseWriter, r *http.Request) {
		// POST 发朋友圈；GET 列表。/api/moments/:id/... 由 /api/moments/ 子路由处理。
		if r.Method == http.MethodPost {
			handleCreateMoment(st, rl)(w, r)
			return
		}
		if r.Method == http.MethodGet {
			handleListMoments(st)(w, r)
			return
		}
		writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
	})
	mux.HandleFunc("/api/moments/", handleMomentAction(st, rl))
	mux.HandleFunc("/api/moments/user", handleUserMoments(st))
	mux.HandleFunc("/api/moments/comment/delete", handleMomentCommentDelete(st))
	mux.HandleFunc("/api/user/profile", handleUserProfile(st))
	mux.HandleFunc("/api/user/badge", handleUserBadge(st))
	mux.HandleFunc("/api/user/uid", handleUserUID(st))    // v32：官方群管理员改用户公开 ID
	mux.HandleFunc("/api/user/ban", handleUserBan(st, h)) // v32：官方群管理员封禁/解封用户
	mux.HandleFunc("/api/admin/delete", handleAdminDelete(st, h, adminPassword))
	// v18：站长管理后台接口（cookie 鉴权；/api/admin/login 除外）。
	mux.HandleFunc("/api/admin/login", handleAdminLogin(adminSessions, adminLoginRL, adminPassword))
	mux.HandleFunc("/api/admin/logout", handleAdminLogout(adminSessions))
	mux.HandleFunc("/api/admin/stats", handleAdminStats(st, adminSessions))
	mux.HandleFunc("/api/admin/users", handleAdminUsers(st, adminSessions))
	mux.HandleFunc("/api/admin/messages", handleAdminMessages(st, adminSessions))
	mux.HandleFunc("/api/admin/rooms", handleAdminRooms(st, adminSessions))
	mux.HandleFunc("/api/admin/message/delete", handleAdminMessageDelete(st, h, adminSessions))
	mux.HandleFunc("/api/admin/user/disable", handleAdminUserDisable(st, adminSessions))

	log.Printf("listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("listen: %v", err)
	}
}
