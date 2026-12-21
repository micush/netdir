package mcp

import "testing"

// With the GUI on a gateway address, /mcp and the MCP sign-in routes stay with the MCP handlers; the console's sign-in
// callback and everything else go to the GUI.
func TestMCPOnlyPaths(t *testing.T) {
	for path, want := range map[string]bool{
		"/mcp": true, "/oauth/register": true, "/oauth/authorize": true, "/oauth/consent": true, "/oauth/token": true,
		"/.well-known/oauth-protected-resource": true, "/.well-known/oauth-protected-resource/mcp": true,
		"/.well-known/oauth-authorization-server": true,
		"/": false, "/api/session": false, "/api/sso/callback": false, "/metrics": false, "/mcpx": false,
	} {
		if mcpOnly(path) != want {
			t.Errorf("mcpOnly(%q) = %v, want %v", path, !want, want)
		}
	}
}
