package vnet

import (
	"bytes"
	"io"
	"net"
	"testing"
)

type stubConn struct {
	name string
	buf  bytes.Buffer
}

func (c *stubConn) Read(p []byte) (int, error)  { return 0, io.EOF }
func (c *stubConn) Write(p []byte) (int, error) { return c.buf.Write(p) }
func (c *stubConn) Close() error                { return nil }

func TestClientRouterLongestPrefixMatchAndMultiRouteCleanup(t *testing.T) {
	t.Run("longest_prefix_match", func(t *testing.T) {
		router := newClientRouter()
		broadRoutes, err := ParseRoutes([]string{"10.0.0.0/8"})
		if err != nil {
			t.Fatal(err)
		}
		specificRoutes, err := ParseRoutes([]string{"10.1.2.0/24"})
		if err != nil {
			t.Fatal(err)
		}

		broadConn := &stubConn{name: "broad"}
		specificConn := &stubConn{name: "specific"}
		router.addRoute("broad", broadRoutes, broadConn)
		router.addRoute("specific", specificRoutes, specificConn)

		dst := net.ParseIP("10.1.2.5")
		// Run multiple lookups so Go's randomized map iteration cannot mask
		// missing longest-prefix-match selection.
		for i := 0; i < 64; i++ {
			got, err := router.findConn(dst)
			if err != nil {
				t.Fatalf("iter %d: findConn(%s) error: %v", i, dst, err)
			}
			if got != specificConn {
				t.Fatalf("iter %d: findConn(%s) returned %q, want longest-prefix-match %q",
					i, dst, got.(*stubConn).name, specificConn.name)
			}
		}
	})

	t.Run("remove_conn_route_deletes_all_entries_for_conn", func(t *testing.T) {
		router := newClientRouter()
		r1, _ := ParseRoutes([]string{"10.10.0.0/16"})
		r2, _ := ParseRoutes([]string{"10.20.0.0/16"})
		conn := &stubConn{name: "shared"}
		router.addRoute("route-a", r1, conn)
		router.addRoute("route-b", r2, conn)

		router.removeConnRoute(conn)

		if _, err := router.findConn(net.ParseIP("10.10.1.1")); err == nil {
			t.Fatal("route-a was leaked after removeConnRoute(conn)")
		}
		if _, err := router.findConn(net.ParseIP("10.20.1.1")); err == nil {
			t.Fatal("route-b was leaked after removeConnRoute(conn)")
		}
	})
}
