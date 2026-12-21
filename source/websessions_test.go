package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"netdir/internal/mcp"
	"netdir/internal/web"
)

// link joins two nodes' web servers as the cluster channel does: what one pushes, the other is handed; what one asks, the
// other answers.  push off: the sign-in is not sent (that node was away), and only asking on a miss can find it.
type link struct {
	to      *web.WebServer
	noPush  bool
	fetches atomic.Int32
}

func (l *link) PushSession(m web.SessionMsg) {
	if l.noPush {
		return
	}
	b, _ := json.Marshal(m)
	l.to.PeerSession(b)
}

func (l *link) FetchSession(key string) *web.SessionRec {
	l.fetches.Add(1)
	b, _ := json.Marshal(web.SessionMsg{Op: "get", Key: key})
	out, err := l.to.PeerSession(b)
	if err != nil {
		return nil
	}
	r, _ := out.(map[string]any)["rec"].(*web.SessionRec)
	return r
}

func reqWith(cookieHdr string) *http.Request {
	r := httptest.NewRequest("GET", "/api/session", nil)
	r.Header.Set("Cookie", cookieHdr)
	return r
}

func waitSess(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for i := 0; i < 200; i++ {
		if ok() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal(what)
}

// Signed in on one node, the same cookie works on the other (the address moved there); signed out on one, it is out on both.
func TestSessionHoldsOnEveryNode(t *testing.T) {
	a, b := newWebEnv(t), newWebEnv(t)
	ab, ba := &link{to: b.ws}, &link{to: a.ws}
	a.ws.SetSessionShare(ab)
	b.ws.SetSessionShare(ba)
	if r := a.login("alice", "pw"); r.code != 200 {
		t.Fatalf("login %d", r.code)
	}
	c := cookie
	// the table itself is looked at: Lookup would ask the first node for a push that is still on its way
	key := web.SessKey(strings.TrimPrefix(c, web.SessionCookie+"="))
	waitSess(t, "the other node never had the session", func() bool {
		b.ws.Mu.Lock()
		defer b.ws.Mu.Unlock()
		return b.ws.Sessions[key] != nil
	})
	if n := ba.fetches.Load(); n != 0 {
		t.Fatalf("the pushed session was asked for %d times", n)
	}
	// the CSRF token is the same there: a change made on the other node passes
	b.csrf = a.csrf
	if r := b.do("POST", "/api/logout", nil, withAuth(b, true)); r.code != 200 {
		t.Fatalf("logout on the other node: %d %s", r.code, r.raw)
	}
	waitSess(t, "signed out on one node, still in on the other", func() bool { return a.ws.Lookup(reqWith(c)) == nil })
}

// A node that missed the sign-in (it was away) asks the others when the cookie comes, once; a cookie nobody knows is not
// asked about again right away.
func TestSessionIsAskedForOnAMiss(t *testing.T) {
	a, b := newWebEnv(t), newWebEnv(t)
	a.ws.SetSessionShare(&link{to: b.ws, noPush: true})
	ba := &link{to: a.ws}
	b.ws.SetSessionShare(ba)
	if r := a.login("alice", "pw"); r.code != 200 {
		t.Fatalf("login %d", r.code)
	}
	c := cookie
	if b.ws.Lookup(reqWith(c)) == nil {
		t.Fatal("the session was not taken over")
	}
	if b.ws.Lookup(reqWith(c)) == nil || ba.fetches.Load() != 1 {
		t.Fatalf("asked %d times", ba.fetches.Load())
	}
	bogus := web.SessionCookie + "=nobody-has-this"
	for i := 0; i < 3; i++ {
		if b.ws.Lookup(reqWith(bogus)) != nil {
			t.Fatal("an unknown cookie was let in")
		}
	}
	if n := ba.fetches.Load(); n != 2 {
		t.Fatalf("an unknown cookie was asked about %d times", n-1)
	}
}

// A gateway address (VIP, anycast) serves the console as well as /mcp, unless web.gateway_gui is false.
func TestGatewayAddressServesTheGUI(t *testing.T) {
	e := newWebEnv(t)
	h := mcp.NewMCPListeners(e.ws).GatewayHandler()
	get := func(path string) int {
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest("GET", path, nil))
		return rr.Code
	}
	if c := get("/"); c != 200 {
		t.Fatalf("the console on a gateway address: %d", c)
	}
	if c := get("/api/session"); c != http.StatusUnauthorized {
		t.Fatalf("the API there without a sign-in: %d", c)
	}
	p := *e.ws.Policy.Load()
	off := false
	p.GatewayGUI = &off
	e.ws.Policy.Store(&p)
	if c := get("/"); c != http.StatusNotFound {
		t.Fatalf("gateway_gui off still serves the console: %d", c)
	}
	if c := get("/mcp"); c == http.StatusNotFound {
		t.Fatal("gateway_gui off stopped /mcp")
	}
}
