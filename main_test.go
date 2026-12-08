// v28 tests: private-chat read receipts (对方已读).
// Store-level: watermarks + history enrichment. WS-level: live read events
// and history read flags, plus group rooms must NOT emit read events.
package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"golang.org/x/crypto/bcrypt"
)

func setupReadStore(t *testing.T) (*store, int64, int64, int64, int64) {
	t.Helper()
	dir := t.TempDir()
	st, err := openStore(dir)
	if err != nil {
		t.Fatalf("openStore: %v", err)
	}
	t.Cleanup(func() { st.db.Close() })
	now := time.Now().Unix()
	aID, err := st.createUser("reader_a", "hash", now)
	if err != nil {
		t.Fatalf("createUser A: %v", err)
	}
	bID, err := st.createUser("reader_b", "hash", now)
	if err != nil {
		t.Fatalf("createUser B: %v", err)
	}
	mkRoom := func(roomType string) int64 {
		res, err := st.db.Exec(`INSERT INTO rooms (name, type, creator_id, created_at) VALUES (?, ?, ?, ?)`,
			"", roomType, aID, now)
		if err != nil {
			t.Fatalf("insert room %s: %v", roomType, err)
		}
		rid, _ := res.LastInsertId()
		if _, err := st.db.Exec(`INSERT INTO room_members (room_id, user_id, joined_at) VALUES (?, ?, ?), (?, ?, ?)`,
			rid, aID, now, rid, bID, now); err != nil {
			t.Fatalf("insert members: %v", err)
		}
		if _, err := st.db.Exec(`INSERT OR IGNORE INTO room_reads (room_id, user_id, last_read_msg_id) VALUES (?, ?, 0), (?, ?, 0)`,
			rid, aID, rid, bID); err != nil {
			t.Fatalf("insert read rows: %v", err)
		}
		return rid
	}
	// 私聊发消息须是好友：A、B 互加好友
	if _, err := st.db.Exec(`INSERT OR IGNORE INTO friends (user_id, friend_id, created_at) VALUES (?, ?, ?), (?, ?, ?)`,
		aID, bID, now, bID, aID, now); err != nil {
		t.Fatalf("insert friends: %v", err)
	}
	return st, aID, bID, mkRoom("private"), mkRoom("group")
}

func TestReadReceiptsStore(t *testing.T) {
	st, aID, bID, dm, grp := setupReadStore(t)
	now := time.Now().Unix()
	// A 发 3 条，B 发 1 条
	m1, _ := st.insert(dm, "A", "a1", "text", "", now, aID, 0, "")
	m2, _ := st.insert(dm, "A", "a2", "text", "", now, aID, 0, "")
	m3, _ := st.insert(dm, "A", "a3", "text", "", now, aID, 0, "")
	mb, _ := st.insert(dm, "B", "b1", "text", "", now, bID, 0, "")
	if m1 == 0 || m2 == 0 || m3 == 0 || mb == 0 {
		t.Fatalf("insert returned zero id")
	}
	if got := st.roomType(dm); got != "private" {
		t.Fatalf("roomType dm = %q", got)
	}
	if !st.isDMRoom(dm) || st.isDMRoom(grp) {
		t.Fatalf("isDMRoom dm=%v grp=%v", st.isDMRoom(dm), st.isDMRoom(grp))
	}
	// B 还没读：对方水位 0，历史不带已读
	if w := st.peerWatermark(dm, aID); w != 0 {
		t.Fatalf("peerWatermark before read = %d, want 0", w)
	}
	hist, err := st.recent(dm, 100)
	if err != nil {
		t.Fatalf("recent: %v", err)
	}
	st.enrichReadReceipts(dm, aID, hist)
	for _, m := range hist {
		if m.Read != 0 {
			t.Fatalf("message %d unexpectedly read before peer reads", m.ID)
		}
	}
	// B 进房标已读：水位推到最新；A 的 3 条都标已读，B 自己的那条不标
	st.markRead(dm, bID)
	if w := st.peerWatermark(dm, aID); w != m3 && w != mb {
		t.Fatalf("peerWatermark after read = %d, want %d or %d", w, m3, mb)
	}
	hist, _ = st.recent(dm, 100)
	st.enrichReadReceipts(dm, aID, hist)
	for _, m := range hist {
		want := 0
		if m.UserID == aID {
			want = 1
		}
		if m.Read != want {
			t.Fatalf("message %d (user %d) Read=%d, want %d", m.ID, m.UserID, m.Read, want)
		}
	}
	// 群聊不补已读标记
	gm, _ := st.insert(grp, "A", "g1", "text", "", now, aID, 0, "")
	st.markRead(grp, bID)
	ghist, _ := st.recent(grp, 100)
	st.enrichReadReceipts(grp, aID, ghist)
	for _, m := range ghist {
		if m.ID == gm && m.Read != 0 {
			t.Fatalf("group message %d unexpectedly read", m.ID)
		}
	}
	// 三人房没有“对方”：peerWatermark 返回 0
	cID, _ := st.createUser("reader_c", "hash", now)
	st.db.Exec(`INSERT INTO room_members (room_id, user_id, joined_at) VALUES (?, ?, ?)`, dm, cID, now)
	if w := st.peerWatermark(dm, aID); w != 0 {
		t.Fatalf("peerWatermark 3-member room = %d, want 0", w)
	}
}

// --- WS integration ---

type wsTestClient struct {
	t    *testing.T
	conn *websocket.Conn
	recv chan map[string]interface{}
}

func dialWS(t *testing.T, srv *httptest.Server, token string) *wsTestClient {
	t.Helper()
	d := websocket.DefaultDialer
	h := http.Header{}
	h.Set("Cookie", sessionCookie+"="+token)
	c, _, err := d.Dial("ws"+strings.TrimPrefix(srv.URL, "http")+"/ws", h)
	if err != nil {
		t.Fatalf("dial WS: %v", err)
	}
	wc := &wsTestClient{t: t, conn: c, recv: make(chan map[string]interface{}, 256)}
	go func() {
		for {
			_, raw, err := c.ReadMessage()
			if err != nil {
				return
			}
			for _, part := range strings.Split(string(raw), "\n") {
				if part == "" {
					continue
				}
				var ev map[string]interface{}
				if err := json.Unmarshal([]byte(part), &ev); err == nil {
					wc.recv <- ev
				}
			}
		}
	}()
	return wc
}

func (w *wsTestClient) send(v map[string]interface{}) {
	w.t.Helper()
	if err := w.conn.WriteJSON(v); err != nil {
		w.t.Fatalf("ws write: %v", err)
	}
}

// waitFor collects events until pred matches or timeout; returns all seen.
func (w *wsTestClient) waitFor(d time.Duration, pred func(map[string]interface{}) bool) []map[string]interface{} {
	w.t.Helper()
	var seen []map[string]interface{}
	deadline := time.After(d)
	for {
		select {
		case ev := <-w.recv:
			seen = append(seen, ev)
			if pred != nil && pred(ev) {
				return seen
			}
		case <-deadline:
			return seen
		}
	}
}

func (w *wsTestClient) drain(d time.Duration) []map[string]interface{} {
	return w.waitFor(d, nil)
}

func hasType(ev map[string]interface{}, typ string) bool {
	return ev["type"] == typ
}

func TestReadReceiptsWS(t *testing.T) {
	st, aID, bID, dm, grp := setupReadStore(t)
	dir := t.TempDir()
	h := newHub()
	rl := newWindowLimiter(time.Minute, 1000)
	srv := httptest.NewServer(serveWS(h, st, rl, dir))
	defer srv.Close()

	tokA, err := st.createSession(aID, time.Now())
	if err != nil {
		t.Fatalf("session A: %v", err)
	}
	tokB, err := st.createSession(bID, time.Now())
	if err != nil {
		t.Fatalf("session B: %v", err)
	}
	ca := dialWS(t, srv, tokA)
	cb := dialWS(t, srv, tokB)
	defer ca.conn.Close()
	defer cb.conn.Close()

	ca.send(map[string]interface{}{"type": "join", "room_id": dm})
	cb.send(map[string]interface{}{"type": "join", "room_id": dm})
	ca.waitFor(3*time.Second, func(ev map[string]interface{}) bool { return hasType(ev, "history") })
	cb.waitFor(3*time.Second, func(ev map[string]interface{}) bool { return hasType(ev, "history") })

	// A 发消息，B 在房里：A 应收到 B 的 read 事件（水位 >= 该消息 id）
	ca.send(map[string]interface{}{"type": "chat", "kind": "text", "content": "hello1"})
	seen := ca.waitFor(3*time.Second, func(ev map[string]interface{}) bool {
		return hasType(ev, "read") && ev["user_id"] == float64(bID)
	})
	var msgID float64
	for _, ev := range seen {
		if hasType(ev, "message") {
			msgID, _ = ev["id"].(float64)
		}
	}
	if msgID == 0 {
		t.Fatalf("A never got its own message event: %v", seen)
	}
	var readEv map[string]interface{}
	for _, ev := range seen {
		if hasType(ev, "read") {
			readEv = ev
		}
	}
	if readEv == nil {
		t.Fatalf("A got no read event while B is in the room")
	}
	if w, _ := readEv["last_read_msg_id"].(float64); w < msgID {
		t.Fatalf("read watermark %v < message id %v", w, msgID)
	}

	// B 断开；A 再发一条：不应有 read 事件
	cb.conn.Close()
	time.Sleep(200 * time.Millisecond)
	ca.send(map[string]interface{}{"type": "chat", "kind": "text", "content": "hello2"})
	seen2 := ca.drain(800 * time.Millisecond)
	var msg2 float64
	for _, ev := range seen2 {
		if hasType(ev, "message") {
			msg2, _ = ev["id"].(float64)
		}
		if hasType(ev, "read") {
			t.Fatalf("unexpected read event while B is offline: %v", ev)
		}
	}
	if msg2 == 0 {
		t.Fatalf("A never got hello2 message event")
	}

	// B 重连进房：A 应收到 read 事件，水位 >= hello2
	cb2 := dialWS(t, srv, tokB)
	defer cb2.conn.Close()
	cb2.send(map[string]interface{}{"type": "join", "room_id": dm})
	cb2.waitFor(3*time.Second, func(ev map[string]interface{}) bool { return hasType(ev, "history") })
	seen3 := ca.waitFor(3*time.Second, func(ev map[string]interface{}) bool {
		return hasType(ev, "read") && ev["user_id"] == float64(bID)
	})
	var w3 float64
	for _, ev := range seen3 {
		if hasType(ev, "read") {
			w3, _ = ev["last_read_msg_id"].(float64)
		}
	}
	if w3 < msg2 {
		t.Fatalf("read watermark after B rejoins %v < hello2 id %v", w3, msg2)
	}

	// A 重连进房：历史里自己的两条消息都应带 read=1
	ca.conn.Close()
	time.Sleep(200 * time.Millisecond)
	ca2 := dialWS(t, srv, tokA)
	defer ca2.conn.Close()
	ca2.send(map[string]interface{}{"type": "join", "room_id": dm})
	seen4 := ca2.waitFor(3*time.Second, func(ev map[string]interface{}) bool { return hasType(ev, "history") })
	var hist map[string]interface{}
	for _, ev := range seen4 {
		if hasType(ev, "history") {
			hist = ev
		}
	}
	if hist == nil {
		t.Fatalf("no history on rejoin")
	}
	msgs, _ := hist["messages"].([]interface{})
	readCount := 0
	for _, raw := range msgs {
		m, _ := raw.(map[string]interface{})
		if m["user_id"] == float64(aID) {
			if r, _ := m["read"].(float64); r == 1 {
				readCount++
			} else {
				t.Fatalf("A message %v has no read flag in history", m["id"])
			}
		}
	}
	if readCount != 2 {
		t.Fatalf("expected 2 read-flagged A messages in history, got %d", readCount)
	}

	// 群聊：A 发消息，B 在群里，也不应有 read 事件
	ca2.send(map[string]interface{}{"type": "join", "room_id": grp})
	cb2.send(map[string]interface{}{"type": "join", "room_id": grp})
	ca2.waitFor(3*time.Second, func(ev map[string]interface{}) bool { return hasType(ev, "history") })
	cb2.waitFor(3*time.Second, func(ev map[string]interface{}) bool { return hasType(ev, "history") })
	ca2.send(map[string]interface{}{"type": "chat", "kind": "text", "content": "g1"})
	seen5 := ca2.drain(800 * time.Millisecond)
	for _, ev := range seen5 {
		if hasType(ev, "read") {
			t.Fatalf("unexpected read event in group room: %v", ev)
		}
	}
}

// v31 tests: /api/boot merges the four startup calls; faster heartbeat constants.
func TestBootEndpoint(t *testing.T) {
	st, aID, _, dm, grp := setupReadStore(t)
	now := time.Now().Unix()
	// C 与 A 互不为好友：C 发给 A 一条待处理申请（A 的 incoming），A 发给 C 一条（A 的 outgoing）
	cID, err := st.createUser("boot_c", "hash", now)
	if err != nil {
		t.Fatalf("createUser C: %v", err)
	}
	if _, err := st.createFriendRequest(cID, aID, "hi A", now); err != nil {
		t.Fatalf("request C->A: %v", err)
	}
	if _, err := st.createFriendRequest(aID, cID, "hi C", now); err != nil {
		t.Fatalf("request A->C: %v", err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/boot", handleBoot(st))
	mux.HandleFunc("/api/me", handleMe(st))
	mux.HandleFunc("/api/rooms", func(w http.ResponseWriter, r *http.Request) { handleMyRooms(st)(w, r) })
	mux.HandleFunc("/api/friends", handleFriends(st))
	mux.HandleFunc("/api/friends/requests", handleFriendRequests(st))
	srv := httptest.NewServer(mux)
	defer srv.Close()

	tok, err := st.createSession(aID, time.Now())
	if err != nil {
		t.Fatalf("session A: %v", err)
	}
	authed := func(path string) (int, map[string]interface{}) {
		req, _ := http.NewRequest("GET", srv.URL+path, nil)
		req.AddCookie(&http.Cookie{Name: sessionCookie, Value: tok})
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		defer resp.Body.Close()
		var body map[string]interface{}
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			t.Fatalf("GET %s decode: %v", path, err)
		}
		return resp.StatusCode, body
	}

	// 未登录 → 401
	req, _ := http.NewRequest("GET", srv.URL+"/api/boot", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("GET /api/boot unauth: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("/api/boot unauth = %d, want 401", resp.StatusCode)
	}

	// 一次拿齐：user/rooms/friends/incoming/outgoing 全在
	code, body := authed("/api/boot")
	if code != http.StatusOK || body["ok"] != true {
		t.Fatalf("/api/boot = %d %v", code, body)
	}
	user, _ := body["user"].(map[string]interface{})
	if user == nil || user["user_id"] != float64(aID) {
		t.Fatalf("/api/boot user = %v, want user_id %d", user, aID)
	}
	rooms, _ := body["rooms"].([]interface{})
	// A 的房间：默认群（建库回填自动加入）+ 私聊 dm + 群聊 grp
	seen := map[float64]bool{}
	for _, r := range rooms {
		if m, ok := r.(map[string]interface{}); ok {
			if id, ok := m["id"].(float64); ok {
				seen[id] = true
			}
		}
	}
	if !seen[float64(dm)] || !seen[float64(grp)] {
		t.Fatalf("/api/boot rooms missing dm %d / group %d: %v", dm, grp, rooms)
	}
	friends, _ := body["friends"].([]interface{})
	if len(friends) != 1 {
		t.Fatalf("/api/boot friends = %d, want 1 (B)", len(friends))
	}
	incoming, _ := body["incoming"].([]interface{})
	if len(incoming) != 1 {
		t.Fatalf("/api/boot incoming = %d, want 1 (C->A)", len(incoming))
	}
	outgoing, _ := body["outgoing"].([]interface{})
	if len(outgoing) != 1 {
		t.Fatalf("/api/boot outgoing = %d, want 1 (A->C)", len(outgoing))
	}

	// 旧接口全部保留、仍可用
	for _, p := range []string{"/api/me", "/api/rooms", "/api/friends", "/api/friends/requests"} {
		code, b := authed(p)
		if code != http.StatusOK || b["ok"] != true {
			t.Fatalf("%s = %d %v, want 200 ok", p, code, b)
		}
	}

	// 心跳：ping 20s、pong 等 30s，且 ping 周期小于等待（否则心跳自己先超时）
	if pingPeriod != 20*time.Second {
		t.Fatalf("pingPeriod = %v, want 20s", pingPeriod)
	}
	if pongWait != 30*time.Second {
		t.Fatalf("pongWait = %v, want 30s", pongWait)
	}
	if pingPeriod >= pongWait {
		t.Fatalf("pingPeriod %v must be < pongWait %v", pingPeriod, pongWait)
	}
}

// Official-group managers can change any user's public ID and ban/unban users.
func TestModeration(t *testing.T) {
	st, aID, bID, _, _ := setupReadStore(t)
	now := time.Now().Unix()
	// A 当官方群群主（测试里直接改 creator_id）
	if _, err := st.db.Exec(`UPDATE rooms SET creator_id = ? WHERE type = 'default'`, aID); err != nil {
		t.Fatalf("set default creator: %v", err)
	}
	// C 为目标用户（bcrypt 密码，供登录拦截验证）
	hash, err := bcrypt.GenerateFromPassword([]byte("pw123456"), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("bcrypt: %v", err)
	}
	cID, err := st.createUser("mod_target", string(hash), now)
	if err != nil {
		t.Fatalf("createUser C: %v", err)
	}
	h := newHub()
	mux := http.NewServeMux()
	mux.HandleFunc("/api/user/uid", handleUserUID(st))
	mux.HandleFunc("/api/user/ban", handleUserBan(st, h))
	mux.HandleFunc("/api/user/profile", handleUserProfile(st))
	mux.HandleFunc("/api/login", handleLogin(st, newLoginGuard()))
	srv := httptest.NewServer(mux)
	defer srv.Close()

	tokA, _ := st.createSession(aID, time.Now())
	tokB, _ := st.createSession(bID, time.Now())
	post := func(tok, path string, body string) (int, map[string]interface{}) {
		req, _ := http.NewRequest("POST", srv.URL+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if tok != "" {
			req.AddCookie(&http.Cookie{Name: sessionCookie, Value: tok})
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("POST %s: %v", path, err)
		}
		defer resp.Body.Close()
		var out map[string]interface{}
		_ = json.NewDecoder(resp.Body).Decode(&out)
		return resp.StatusCode, out
	}
	get := func(tok, path string) (int, map[string]interface{}) {
		req, _ := http.NewRequest("GET", srv.URL+path, nil)
		if tok != "" {
			req.AddCookie(&http.Cookie{Name: sessionCookie, Value: tok})
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		defer resp.Body.Close()
		var out map[string]interface{}
		_ = json.NewDecoder(resp.Body).Decode(&out)
		return resp.StatusCode, out
	}

	// 管理权：A 有，B 没有
	if can, _ := st.canModerate(aID); !can {
		t.Fatalf("canModerate(A) = false, want true (default-room creator)")
	}
	if can, _ := st.canModerate(bID); can {
		t.Fatalf("canModerate(B) = true, want false (ordinary user)")
	}
	if can, _ := st.canModerate(cID); can {
		t.Fatalf("canModerate(C) = true, want false")
	}

	// 未登录 → 401
	if code, _ := post("", "/api/user/uid", `{"user_id":1,"uid":"88888"}`); code != http.StatusUnauthorized {
		t.Fatalf("uid unauth = %d, want 401", code)
	}
	if code, _ := post("", "/api/user/ban", `{"user_id":1,"banned":true}`); code != http.StatusUnauthorized {
		t.Fatalf("ban unauth = %d, want 401", code)
	}

	// B 改 C 的 ID → 403；A 改 → 200
	if code, _ := post(tokB, "/api/user/uid", `{"user_id":`+itoa(cID)+`,"uid":"88888"}`); code != http.StatusForbidden {
		t.Fatalf("uid by B = %d, want 403", code)
	}
	code, body := post(tokA, "/api/user/uid", `{"user_id":`+itoa(cID)+`,"uid":"88888"}`)
	if code != http.StatusOK || body["uid"] != "88888" {
		t.Fatalf("uid by A = %d %v, want 200 uid 88888", code, body)
	}
	if u, _ := st.userByID(cID); u == nil || u.UID != "88888" {
		t.Fatalf("C uid after change = %v, want 88888", u)
	}
	// 改成相同值 → 200（无操作）
	if code, _ := post(tokA, "/api/user/uid", `{"user_id":`+itoa(cID)+`,"uid":"88888"}`); code != http.StatusOK {
		t.Fatalf("uid same value = %d, want 200", code)
	}
	// 格式错 → 400
	for _, bad := range []string{"abc", "123", "12345678901", "88 888", ""} {
		if code, _ := post(tokA, "/api/user/uid", `{"user_id":`+itoa(cID)+`,"uid":"`+bad+`"}`); code != http.StatusBadRequest {
			t.Fatalf("uid %q = %d, want 400", bad, code)
		}
	}
	// 撞号（B 的 uid）→ 400
	bUser, _ := st.userByID(bID)
	if code, _ := post(tokA, "/api/user/uid", `{"user_id":`+itoa(cID)+`,"uid":"`+bUser.UID+`"}`); code != http.StatusBadRequest {
		t.Fatalf("uid duplicate = %d, want 400", code)
	}
	// 目标不存在 → 404
	if code, _ := post(tokA, "/api/user/uid", `{"user_id":999999,"uid":"88888"}`); code != http.StatusNotFound {
		t.Fatalf("uid missing user = %d, want 404", code)
	}

	// 封禁：B → 403；A 封自己 → 400
	if code, _ := post(tokB, "/api/user/ban", `{"user_id":`+itoa(cID)+`,"banned":true}`); code != http.StatusForbidden {
		t.Fatalf("ban by B = %d, want 403", code)
	}
	if code, _ := post(tokA, "/api/user/ban", `{"user_id":`+itoa(aID)+`,"banned":true}`); code != http.StatusBadRequest {
		t.Fatalf("ban self = %d, want 400", code)
	}
	// A 封 C：会话被删、登录被拦
	tokC, _ := st.createSession(cID, time.Now())
	_ = tokC
	code, body = post(tokA, "/api/user/ban", `{"user_id":`+itoa(cID)+`,"banned":true}`)
	if code != http.StatusOK || body["banned"] != true {
		t.Fatalf("ban C = %d %v, want 200 banned=true", code, body)
	}
	if dis, _ := st.isUserDisabled(cID); !dis {
		t.Fatalf("C disabled = false after ban")
	}
	var sessN int
	_ = st.db.QueryRow(`SELECT COUNT(*) FROM sessions WHERE user_id = ?`, cID).Scan(&sessN)
	if sessN != 0 {
		t.Fatalf("C sessions after ban = %d, want 0", sessN)
	}
	if code, _ := post("", "/api/login", `{"username":"mod_target","password":"pw123456"}`); code != http.StatusForbidden {
		t.Fatalf("login banned C = %d, want 403", code)
	}
	// 资料页：A 看 C → can_moderate true 且带 disabled；B 看 C → can_moderate false 且不带 disabled
	if code, body := get(tokA, "/api/user/profile?user_id="+itoa(cID)); code != http.StatusOK || body["can_moderate"] != true {
		t.Fatalf("profile by A = %d %v, want can_moderate=true", code, body)
	} else if user, _ := body["user"].(map[string]interface{}); user["disabled"] == nil {
		t.Fatalf("profile by A missing disabled field: %v", body)
	}
	if code, body := get(tokB, "/api/user/profile?user_id="+itoa(cID)); code != http.StatusOK || body["can_moderate"] != false {
		t.Fatalf("profile by B = %d %v, want can_moderate=false", code, body)
	} else if user, _ := body["user"].(map[string]interface{}); user["disabled"] != nil {
		t.Fatalf("profile by B leaks disabled field: %v", body)
	}

	// 官方群管理员也不能封群主：把 B 设为官方群管理员，B 封 A → 400
	if _, err := st.db.Exec(`INSERT INTO room_admins (room_id, user_id, granted_by) SELECT id, ?, ? FROM rooms WHERE type = 'default'`, bID, aID); err != nil {
		t.Fatalf("grant B admin: %v", err)
	}
	if can, _ := st.canModerate(bID); !can {
		t.Fatalf("canModerate(B) = false after granting default-room admin, want true")
	}
	if code, _ := post(tokB, "/api/user/ban", `{"user_id":`+itoa(aID)+`,"banned":true}`); code != http.StatusBadRequest {
		t.Fatalf("ban creator by admin = %d, want 400", code)
	}
	// 解封：登录恢复
	if code, body := post(tokA, "/api/user/ban", `{"user_id":`+itoa(cID)+`,"banned":false}`); code != http.StatusOK || body["banned"] != false {
		t.Fatalf("unban C = %d %v, want 200 banned=false", code, body)
	}
	if dis, _ := st.isUserDisabled(cID); dis {
		t.Fatalf("C disabled = true after unban")
	}
	if code, _ := post("", "/api/login", `{"username":"mod_target","password":"pw123456"}`); code != http.StatusOK {
		t.Fatalf("login unbanned C = %d, want 200", code)
	}

	// validUID 边界
	for _, tc := range []struct {
		s    string
		want bool
	}{
		{"8888", true}, {"88888", true}, {"1234567890", true},
		{"888", false}, {"12345678901", false}, {"88a88", false}, {"", false}, {" 88888 ", false},
	} {
		if got := validUID(tc.s); got != tc.want {
			t.Fatalf("validUID(%q) = %v, want %v", tc.s, got, tc.want)
		}
	}
}

func itoa(n int64) string {
	return strconv.FormatInt(n, 10)
}

// TestRegisterCaptcha：v34 App 注册 4 位图片验证码。
func TestRegisterCaptcha(t *testing.T) {
	// 图片本身：PNG 魔数、能解码、尺寸 132x48。
	raw, err := renderCaptchaPNG("1234")
	if err != nil {
		t.Fatalf("renderCaptchaPNG: %v", err)
	}
	if len(raw) < 8 || string(raw[:8]) != "\x89PNG\r\n\x1a\n" {
		t.Fatalf("not a PNG")
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("png decode config: %v", err)
	}
	if cfg.Width != captchaWidth || cfg.Height != captchaHeight {
		t.Fatalf("size = %dx%d, want %dx%d", cfg.Width, cfg.Height, captchaWidth, captchaHeight)
	}

	cs := newCaptchaStore()
	// 错码失败，且一次核对即作废（再拿同一 id 的真码也失败）。
	id1, _, err := cs.issue()
	if err != nil {
		t.Fatalf("issue: %v", err)
	}
	cs.mu.Lock()
	real1 := cs.entries[id1].code
	cs.mu.Unlock()
	if cs.verify(id1, "0000") {
		t.Fatalf("wrong code accepted")
	}
	if cs.verify(id1, real1) {
		t.Fatalf("consumed captcha accepted again")
	}
	// 真码一次通过，第二次作废。
	id2, _, err := cs.issue()
	if err != nil {
		t.Fatalf("issue: %v", err)
	}
	cs.mu.Lock()
	real2 := cs.entries[id2].code
	cs.mu.Unlock()
	if len(real2) != captchaLen {
		t.Fatalf("code len = %d, want %d", len(real2), captchaLen)
	}
	if !cs.verify(id2, real2) {
		t.Fatalf("correct code rejected")
	}
	if cs.verify(id2, real2) {
		t.Fatalf("used captcha accepted again")
	}
	// 过期作废。
	id3, _, err := cs.issue()
	if err != nil {
		t.Fatalf("issue: %v", err)
	}
	cs.mu.Lock()
	e3 := cs.entries[id3]
	e3.expiresAt = time.Now().Add(-time.Minute)
	cs.entries[id3] = e3
	real3 := e3.code
	cs.mu.Unlock()
	if cs.verify(id3, real3) {
		t.Fatalf("expired captcha accepted")
	}
	if cs.verify("no-such-id", "1234") {
		t.Fatalf("unknown id accepted")
	}

	// 端到端：取图接口 + 注册接口（turnstile secret 为空，证明无验证码时仍 fail-closed）。
	st, _, _, _, _ := setupReadStore(t)
	mux := http.NewServeMux()
	mux.HandleFunc("/api/register/code", handleRegisterCode(cs, newWindowLimiter(time.Minute, 20)))
	mux.HandleFunc("/api/register", handleRegister(st, newWindowLimiter(time.Hour, 5), "", cs))
	srv := httptest.NewServer(mux)
	defer srv.Close()

	getCode := func() (int, map[string]interface{}) {
		resp, err := http.Get(srv.URL + "/api/register/code")
		if err != nil {
			t.Fatalf("GET code: %v", err)
		}
		defer resp.Body.Close()
		var out map[string]interface{}
		_ = json.NewDecoder(resp.Body).Decode(&out)
		return resp.StatusCode, out
	}
	postReg := func(body string) (int, map[string]interface{}) {
		req, _ := http.NewRequest("POST", srv.URL+"/api/register", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("POST register: %v", err)
		}
		defer resp.Body.Close()
		var out map[string]interface{}
		_ = json.NewDecoder(resp.Body).Decode(&out)
		return resp.StatusCode, out
	}

	code, out := getCode()
	if code != http.StatusOK {
		t.Fatalf("GET code status = %d", code)
	}
	cid, _ := out["id"].(string)
	imgStr, _ := out["image"].(string)
	if cid == "" || !strings.HasPrefix(imgStr, "data:image/png;base64,") {
		t.Fatalf("bad code response: id=%q image-prefix=%q", cid, imgStr[:min(30, len(imgStr))])
	}
	pngBytes, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(imgStr, "data:image/png;base64,"))
	if err != nil || len(pngBytes) < 8 || string(pngBytes[:8]) != "\x89PNG\r\n\x1a\n" {
		t.Fatalf("code image is not a PNG: %v", err)
	}

	// 无验证码、无 Turnstile → 403（fail-closed）。
	if sc, _ := postReg(`{"username":"cap_nope","password":"pw123456"}`); sc != http.StatusForbidden {
		t.Fatalf("no-captcha register status = %d, want 403", sc)
	}
	// 错验证码 → 403。
	if sc, _ := postReg(`{"username":"cap_wrong","password":"pw123456","captcha_id":"` + cid + `","captcha_code":"0000"}`); sc != http.StatusForbidden {
		t.Fatalf("wrong-captcha register status = %d, want 403", sc)
	}
	// 重新取图、拿真码注册 → 201。
	_, out = getCode()
	cid2, _ := out["id"].(string)
	cs.mu.Lock()
	real := cs.entries[cid2].code
	cs.mu.Unlock()
	sc, out := postReg(`{"username":"cap_ok","password":"pw123456","captcha_id":"` + cid2 + `","captcha_code":"` + real + `"}`)
	if sc != http.StatusCreated {
		t.Fatalf("correct-captcha register status = %d, body=%v", sc, out)
	}
	// 同一验证码再用一次 → 403。
	if sc, _ := postReg(`{"username":"cap_reuse","password":"pw123456","captcha_id":"` + cid2 + `","captcha_code":"` + real + `"}`); sc != http.StatusForbidden {
		t.Fatalf("reused-captcha register status = %d, want 403", sc)
	}
	if u, err := st.userByUsername("cap_ok"); err != nil || u == nil {
		t.Fatalf("registered user not found: %v", err)
	}
}
