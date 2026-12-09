package device

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// Option "space" limits a Confluence device to one or more spaces (keys separated by commas): every read and every change is
// checked against them, so a login that can see more than the device is meant to see reads and writes only inside them.

// cfScopeKeys reads option space.
func cfScopeKeys(opt string) ([]string, error) {
	var keys []string
	for _, k := range strings.FieldsFunc(opt, func(r rune) bool { return r == ',' || r == ' ' || r == ';' }) {
		if !cfKeyRE.MatchString(k) {
			return nil, fmt.Errorf("option space is the key of a space, or several separated by commas (show spaces lists them): %q is not a key", k)
		}
		keys = append(keys, k)
	}
	return keys, nil
}

func (c *confluence) scoped() bool { return len(c.keys) > 0 }

func (c *confluence) keyOK(k string) bool {
	for _, a := range c.keys {
		if strings.EqualFold(a, k) {
			return true
		}
	}
	return false
}

// scopeIDs are the IDs (API v2) of the spaces of the device.
func (c *confluence) scopeIDs(ctx context.Context) ([]string, error) {
	c.mu.Lock()
	ids := c.ids
	c.mu.Unlock()
	if ids != nil {
		return ids, nil
	}
	for _, k := range c.keys {
		id, err := c.spaceID(ctx, k)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	c.mu.Lock()
	c.ids = ids
	c.mu.Unlock()
	return ids, nil
}

func (c *confluence) idOK(ctx context.Context, id string) bool {
	ids, err := c.scopeIDs(ctx)
	if err != nil || id == "" {
		return false
	}
	for _, i := range ids {
		if i == id {
			return true
		}
	}
	return false
}

func (c *confluence) outside() error {
	return fmt.Errorf("outside the space of this device: it is limited to %s (option space)", strings.Join(c.keys, ", "))
}

// itemOK says whether one item of a list is in the spaces of the device (an item that tells no space is kept: what it hangs on
// was checked first).
func (c *confluence) itemOK(ctx context.Context, it map[string]any) bool {
	if s, ok := it["space"].(map[string]any); ok {
		return c.keyOK(str(s["key"]))
	}
	if id := str(it["spaceId"]); id != "" {
		return c.idOK(ctx, id)
	}
	if k := str(it["key"]); k != "" {
		return c.keyOK(k)
	}
	return true
}

// scopeFilter drops the items of an answer that are in other spaces.
func (c *confluence) scopeFilter(ctx context.Context, v any) any {
	m, ok := v.(map[string]any)
	if !ok {
		return v
	}
	rs, ok := m["results"].([]any)
	if !ok {
		return v
	}
	out := []any{}
	for _, r := range rs {
		if im, ok := r.(map[string]any); ok && !c.itemOK(ctx, im) {
			continue
		}
		out = append(out, r)
	}
	m["results"] = out
	if len(out) != len(rs) {
		m["scope_note"] = fmt.Sprintf("%d items of other spaces left out: this device is limited to %s", len(rs)-len(out), strings.Join(c.keys, ", "))
	}
	return m
}

// scopeItem checks that one page, blog post or comment is in the spaces of the device.  kind is "content" (API v1: any
// item), "pages" or "blogposts" (API v2).  Anything that cannot be told is refused.
func (c *confluence) scopeItem(ctx context.Context, kind, id string) error {
	if kind == "pages" || kind == "blogposts" {
		v, err := c.getAt(ctx, cfV2, "/"+kind+"/"+url.PathEscape(id))
		if err != nil {
			return err
		}
		if !c.idOK(ctx, str(v["spaceId"])) {
			return c.outside()
		}
		return nil
	}
	v, err := c.get(ctx, "/content/"+url.PathEscape(id)+"?expand=space")
	if err != nil {
		if c.cloud && cfGone(err) {
			for _, k := range []string{"pages", "blogposts"} {
				if c.scopeItem(ctx, k, id) == nil {
					return nil
				}
			}
			return c.outside()
		}
		return err
	}
	s, _ := v["space"].(map[string]any)
	if !c.keyOK(str(s["key"])) {
		return c.outside()
	}
	return nil
}

// scopeRead limits a read by path: the query is turned to name the spaces of the device (what a list cannot be told is
// filtered afterwards), an item is checked first, and what cannot be limited is refused.
func (c *confluence) scopeRead(ctx context.Context, api string, seg []string, q url.Values) (url.Values, error) {
	if api == "v2" {
		switch seg[0] {
		case "footer-comments", "inline-comments":
			return nil, errors.New("path: comments are read below their page (/pages/ID/footer-comments) on a device limited to a space")
		case "pages", "blogposts":
			if len(seg) >= 2 {
				return q, c.scopeItem(ctx, seg[0], seg[1])
			}
			ids, err := c.scopeIDs(ctx)
			if err != nil {
				return nil, err
			}
			if s := q.Get("space-id"); s != "" {
				for _, i := range strings.Split(s, ",") {
					if !c.idOK(ctx, i) {
						return nil, c.outside()
					}
				}
			} else {
				q.Set("space-id", strings.Join(ids, ","))
			}
		case "spaces":
			if len(seg) >= 2 {
				if !c.idOK(ctx, seg[1]) {
					return nil, c.outside()
				}
				return q, nil
			}
			if s := q.Get("keys"); s != "" {
				for _, k := range strings.Split(s, ",") {
					if !c.keyOK(k) {
						return nil, c.outside()
					}
				}
			} else {
				q.Set("keys", strings.Join(c.keys, ","))
			}
		}
		return q, nil
	}
	switch seg[0] {
	case "search":
		return nil, errors.New("path: a CQL search could reach other spaces; on a device limited to a space use show pages search=TEXT")
	case "content":
		if len(seg) >= 2 && seg[1] == "search" {
			return nil, errors.New("path: a CQL search could reach other spaces; on a device limited to a space use show pages search=TEXT")
		}
		if len(seg) >= 2 {
			return q, c.scopeItem(ctx, "content", seg[1])
		}
		switch s := q.Get("spaceKey"); {
		case s != "":
			if !c.keyOK(s) {
				return nil, c.outside()
			}
		case len(c.keys) == 1:
			q.Set("spaceKey", c.keys[0])
		default:
			return nil, errors.New("path: this device is limited to several spaces: name one with spaceKey=KEY")
		}
	case "space":
		if len(seg) >= 2 {
			if !c.keyOK(seg[1]) {
				return nil, c.outside()
			}
		} else {
			q["spaceKey"] = append([]string(nil), c.keys...)
		}
	}
	return q, nil
}

// scopeWrite limits a change: a page or a blog post is created in a space of the device, and the page that is written, labelled
// or commented is in one.
func (c *confluence) scopeWrite(ctx context.Context, r Raw, v2 bool) error {
	seg := strings.Split(strings.Trim(strings.SplitN(r.Path, "?", 2)[0], "/"), "/")
	var b map[string]any
	if r.Body != "" {
		_ = json.Unmarshal([]byte(r.Body), &b)
	}
	post, put := r.Method == http.MethodPost, r.Method == http.MethodPut
	switch {
	case v2 && post && len(seg) == 1 && (seg[0] == "pages" || seg[0] == "blogposts"):
		if !c.idOK(ctx, str(b["spaceId"])) {
			return fmt.Errorf("body: spaceId %w", c.outside())
		}
	case v2 && post && len(seg) == 1 && seg[0] == "footer-comments":
		switch {
		case str(b["pageId"]) != "":
			return c.scopeItem(ctx, "pages", str(b["pageId"]))
		case str(b["blogPostId"]) != "":
			return c.scopeItem(ctx, "blogposts", str(b["blogPostId"]))
		}
		return errors.New("body: a comment on a device limited to a space names its pageId or blogPostId")
	case v2 && put && len(seg) == 2:
		return c.scopeItem(ctx, seg[0], seg[1])
	case !v2 && post && len(seg) == 1 && seg[0] == "content":
		if cfKind(b) == "comment" {
			ct, _ := b["container"].(map[string]any)
			if str(ct["id"]) == "" {
				return errors.New("body: a comment on a device limited to a space names its container id")
			}
			return c.scopeItem(ctx, "content", str(ct["id"]))
		}
		s, _ := b["space"].(map[string]any)
		if !c.keyOK(str(s["key"])) {
			return fmt.Errorf("body: space.key %w", c.outside())
		}
	case !v2 && put && len(seg) == 2 && seg[0] == "content":
		if s, ok := b["space"].(map[string]any); ok && !c.keyOK(str(s["key"])) {
			return fmt.Errorf("body: space.key %w", c.outside())
		}
		return c.scopeItem(ctx, "content", seg[1])
	case !v2 && post && len(seg) == 3 && seg[0] == "content" && seg[2] == "label":
		return c.scopeItem(ctx, "content", seg[1])
	}
	return nil
}
