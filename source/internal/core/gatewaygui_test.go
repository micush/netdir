package core

import "testing"

// web.gateway_gui is shared: off on the primary is off on every node; the default (on) is not written to the shared document.
func TestGatewayGUIIsShared(t *testing.T) {
	w := DefaultWeb()
	if !w.GatewayGUIOn() || sharedWebAuth(w) != nil {
		t.Fatal("the default is not on, or it is written")
	}
	off := false
	w.GatewayGUI = &off
	a := sharedWebAuth(w)
	if a == nil || a.GatewayGUI == nil || *a.GatewayGUI {
		t.Fatalf("off is not shared: %+v", a)
	}
	other := DefaultWeb()
	a.ApplyTo(&other)
	if other.GatewayGUIOn() {
		t.Fatal("off did not reach the other node")
	}
	var none *SharedWebAuth
	none.ApplyTo(&other)
	if !other.GatewayGUIOn() {
		t.Fatal("back to the defaults did not turn it on again")
	}
}
