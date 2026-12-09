package device

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"testing"
)

// cfTwoSpaces is a Cloud site with two spaces, IT (111) with page 1 and KB (222) with page 2; the stub does not filter by
// space itself, so only the device can keep the other space out.
type cfTwoSpaces struct {
	mu    sync.Mutex
	calls []string
}

func (s *cfTwoSpaces) seen(sub string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, c := range s.calls {
		if strings.Contains(c, sub) {
			return true
		}
	}
	return false
}

func cfScopeStub(t *testing.T, st *cfTwoSpaces, space string) Driver {
	t.Helper()
	d := tlsDevice(t, "wiki", "confluence", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		st.mu.Lock()
		st.calls = append(st.calls, r.Method+" "+r.URL.RequestURI())
		st.mu.Unlock()
		pg := func(id, sid string) map[string]any {
			return map[string]any{"id": id, "status": "current", "title": "P" + id, "spaceId": sid, "version": map[string]any{"number": 1}}
		}
		v1 := func(id, key string) map[string]any {
			return map[string]any{"id": id, "type": "page", "title": "P" + id, "space": map[string]any{"key": key}, "version": map[string]any{"number": 1}}
		}
		switch r.URL.Path {
		case "/wiki/api/v2/spaces":
			jout(w, 200, map[string]any{"results": []any{
				map[string]any{"id": "111", "key": "IT", "name": "IT"}, map[string]any{"id": "222", "key": "KB", "name": "Knowledge"}}})
		case "/wiki/api/v2/pages":
			jout(w, 200, map[string]any{"results": []any{pg("1", "111"), pg("2", "222")}})
		case "/wiki/api/v2/pages/1":
			jout(w, 200, pg("1", "111"))
		case "/wiki/api/v2/pages/2":
			jout(w, 200, pg("2", "222"))
		case "/wiki/api/v2/pages/1/labels", "/wiki/api/v2/pages/2/labels":
			jout(w, 200, map[string]any{"results": []any{map[string]any{"name": "x"}}})
		case "/wiki/rest/api/space":
			jout(w, 200, map[string]any{"results": []any{map[string]any{"key": "IT"}, map[string]any{"key": "KB"}}})
		case "/wiki/rest/api/content/search":
			jout(w, 200, map[string]any{"results": []any{v1("1", "IT")}})
		case "/wiki/rest/api/content/1":
			jout(w, 200, v1("1", "IT"))
		case "/wiki/rest/api/content/2":
			jout(w, 200, v1("2", "KB"))
		case "/wiki/rest/api/content":
			jout(w, 200, map[string]any{"results": []any{v1("1", "IT"), v1("2", "KB")}})
		default:
			jout(w, 404, map[string]any{})
		}
	}))
	d.Options = map[string]string{"flavor": "cloud", "space": space}
	drv, err := Open(d, Credential{Username: "joe@contoso.com", Password: "TOKEN"})
	if err != nil {
		t.Fatal(err)
	}
	return drv
}

func TestConfluenceSpaceOptionLimitsReads(t *testing.T) {
	ctx := context.Background()
	st := &cfTwoSpaces{}
	drv := cfScopeStub(t, st, "IT")

	out, err := drv.Show(ctx, "show spaces")
	if err != nil || !strings.Contains(out, `"IT"`) || strings.Contains(out, `"KB"`) {
		t.Fatalf("show spaces lists the space of the device only: %s %v", out, err)
	}
	if !st.seen("keys=IT") {
		t.Errorf("the list asks for the space: %v", st.calls)
	}
	out, err = drv.Show(ctx, "show pages")
	if err != nil || !strings.Contains(out, `"P1"`) || strings.Contains(out, `"P2"`) || !st.seen("space-id=111") {
		t.Fatalf("show pages asks for the space: %s %v %v", out, err, st.calls)
	}
	if _, err := drv.Show(ctx, "show pages space=KB"); err == nil || !strings.Contains(err.Error(), "outside the space") {
		t.Errorf("another space is refused: %v", err)
	}
	if out, err := drv.Show(ctx, "show pages space=IT"); err != nil || !strings.Contains(out, `"P1"`) {
		t.Errorf("the space of the device may be named: %s %v", out, err)
	}
	st.calls = nil
	if _, err := drv.Show(ctx, "show pages search=vpn"); err != nil || !st.seen("space+in+%28%22IT%22%29") {
		t.Errorf("a search is limited to the space in its CQL: %v %v", err, st.calls)
	}
	if out, err := drv.Show(ctx, "show page 1"); err != nil || !strings.Contains(out, `"P1"`) {
		t.Errorf("a page of the space: %s %v", out, err)
	}
	if out, err := drv.Show(ctx, "show page 2"); err == nil || strings.Contains(out, "P2") || !strings.Contains(err.Error(), "outside the space") {
		t.Errorf("a page of another space is refused: %s %v", out, err)
	}
	if out, err := drv.Show(ctx, "show platform"); err != nil || !strings.Contains(out, "limited_to_spaces") {
		t.Errorf("show platform names the limit: %s %v", out, err)
	}

	api := drv.(APIer)
	get := func(p string) (string, error) {
		v, _, err := api.APIGet(ctx, p)
		return obsText(v), err
	}
	if out, err := get("/pages"); err != nil || strings.Contains(out, `"P2"`) || !strings.Contains(out, `"P1"`) || !st.seen("/pages?limit=25&space-id=111") {
		t.Errorf("a list is asked for the space and loses what is outside it: %s %v %v", out, err, st.calls)
	}
	if _, err := get("/pages/1"); err != nil {
		t.Errorf("a page of the space: %v", err)
	}
	if _, err := get("/pages/1/labels"); err != nil {
		t.Errorf("below a page of the space: %v", err)
	}
	for _, p := range []string{"/pages/2", "/pages/2/labels", "/pages?space-id=222", "/spaces/222", "/spaces?keys=KB", "/footer-comments",
		"/content/2", "/content/2/label", "/content?spaceKey=KB", "/space/KB", "/content/search?cql=type=page", "/search?cql=text~vpn"} {
		if _, err := get(p); err == nil {
			t.Errorf("GET %s reaches another space", p)
		}
	}
	if out, err := get("/content"); err != nil || strings.Contains(out, `"KB"`) || !st.seen("spaceKey=IT") {
		t.Errorf("a v1 list is asked for the space: %s %v", out, err)
	}
	if out, err := get("/space"); err != nil || strings.Contains(out, `"KB"`) {
		t.Errorf("a v1 space list: %s %v", out, err)
	}
	if _, err := get("/content/1"); err != nil {
		t.Errorf("a v1 page of the space: %v", err)
	}
}

func TestConfluenceSpaceOptionLimitsChanges(t *testing.T) {
	ctx := context.Background()
	st := &cfTwoSpaces{}
	drv := cfScopeStub(t, st, "IT")
	rw := drv.(RawChanger)
	try := func(method, path, body string) error {
		_, err := rw.RawChange(ctx, Raw{Method: method, Path: path, Body: body}, true)
		return err
	}
	bad := map[string][3]string{
		"create in another space (v2)":    {"POST", "/pages", `{"spaceId":"222","title":"x","body":{"representation":"storage","value":"x"}}`},
		"create without a space (v2)":     {"POST", "/pages", `{"title":"x"}`},
		"write a page of another space":   {"PUT", "/pages/2", `{"id":"2","title":"x","body":{"representation":"storage","value":"x"},"version":{"number":2}}`},
		"create in another space (v1)":    {"POST", "/content", `{"type":"page","title":"x","space":{"key":"KB"},"body":{"storage":{"value":"x","representation":"storage"}}}`},
		"write a page of another (v1)":    {"PUT", "/content/2", `{"type":"page","title":"x","version":{"number":2},"body":{"storage":{"value":"x","representation":"storage"}}}`},
		"label a page of another (v1)":    {"POST", "/content/2/label", `[{"prefix":"global","name":"x"}]`},
		"comment on a page of another":    {"POST", "/footer-comments", `{"pageId":"2","body":{"representation":"storage","value":"x"}}`},
		"comment on nothing":              {"POST", "/footer-comments", `{"body":{"representation":"storage","value":"x"}}`},
		"comment in another (v1)":         {"POST", "/content", `{"type":"comment","container":{"id":"2","type":"page"},"body":{"storage":{"value":"x","representation":"storage"}}}`},
		"move a page to another (v1 put)": {"PUT", "/content/1", `{"type":"page","title":"x","space":{"key":"KB"},"version":{"number":2},"body":{"storage":{"value":"x","representation":"storage"}}}`},
	}
	for name, a := range bad {
		if err := try(a[0], a[1], a[2]); err == nil || !strings.Contains(err.Error(), "outside the space") && !strings.Contains(err.Error(), "names its") {
			t.Errorf("%s: %v", name, err)
		}
	}
	good := map[string][3]string{
		"create in the space (v2)": {"POST", "/pages", `{"spaceId":"111","title":"x","body":{"representation":"storage","value":"x"}}`},
		"write a page (v2)":        {"PUT", "/pages/1", `{"id":"1","title":"x","body":{"representation":"storage","value":"x"},"version":{"number":2}}`},
		"create in the space (v1)": {"POST", "/content", `{"type":"page","title":"x","space":{"key":"IT"},"body":{"storage":{"value":"x","representation":"storage"}}}`},
		"comment on a page":        {"POST", "/footer-comments", `{"pageId":"1","body":{"representation":"storage","value":"x"}}`},
	}
	for name, a := range good {
		if err := try(a[0], a[1], a[2]); err != nil && (strings.Contains(err.Error(), "outside the space") || strings.Contains(err.Error(), "names its")) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestConfluenceSpaceOptionSeveralAndInvalid(t *testing.T) {
	ctx := context.Background()
	st := &cfTwoSpaces{}
	drv := cfScopeStub(t, st, "IT, KB")
	out, err := drv.Show(ctx, "show spaces")
	if err != nil || !strings.Contains(out, `"IT"`) || !strings.Contains(out, `"KB"`) {
		t.Fatalf("both spaces: %s %v", out, err)
	}
	if _, err := drv.Show(ctx, "show page 2"); err != nil {
		t.Errorf("the second space: %v", err)
	}
	if _, _, err := drv.(APIer).APIGet(ctx, "/content"); err == nil || !strings.Contains(err.Error(), "spaceKey=KEY") {
		t.Errorf("a v1 list on two spaces needs one named: %v", err)
	}
	d := tlsDevice(t, "wiki", "confluence", http.NotFoundHandler())
	d.Options = map[string]string{"flavor": "cloud", "space": "IT;bad key!"}
	if _, err := Open(d, Credential{Username: "a@b.c", Password: "t"}); err == nil || !strings.Contains(err.Error(), "option space") {
		t.Errorf("a bad key is refused when the device is opened: %v", err)
	}
}
