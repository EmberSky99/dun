package main

import (
	"errors"
	"net"
	"os"
	"strings"
	"testing"
)

func TestNSHint(t *testing.T) {
	cf := []string{"ada.ns.cloudflare.com", "bob.ns.cloudflare.com"}
	notFound := func(string) ([]string, error) { return nil, &net.DNSError{Err: "no such host", IsNotFound: true} }
	cases := []struct {
		name   string
		lookup func(string) ([]string, error)
		want   string
	}{
		{"已委托给 CF", func(string) ([]string, error) { return []string{"ADA.ns.cloudflare.com", "bob.ns.cloudflare.com"}, nil }, ""},
		{"NS 在别家", func(string) ([]string, error) { return []string{"ns1.ipv64.net", "ns2.ipv64.net"}, nil }, "公网查到 a.ipv64.net 的 NS 是 ns1.ipv64.net"},
		{"上一级没委托", notFound, "公网查不到 a.ipv64.net 的 NS 记录"},
		{"查询超时不乱下结论", func(string) ([]string, error) { return nil, errors.New("i/o timeout") }, ""},
	}
	for _, c := range cases {
		got := nsHint("a.ipv64.net", cf, c.lookup)
		if c.want == "" && got != "" || c.want != "" && !strings.Contains(got, c.want) {
			t.Errorf("%s: 得到 %q", c.name, got)
		}
	}
	if nsHint("a.ipv64.net", nil, notFound) != "" {
		t.Error("不知道 CF 的 NS 时不该提示")
	}
}

// 真查一次公网，确认没委托的子域名会被当成查不到；离线环境用 DUN_NET_TEST 打开
func TestPublicNSLive(t *testing.T) {
	if os.Getenv("DUN_NET_TEST") == "" {
		t.Skip("DUN_NET_TEST 没开")
	}
	_, err := publicNS("dun-probe-none.ipv64.net")
	var de *net.DNSError
	if !errors.As(err, &de) || !de.IsNotFound {
		t.Fatalf("没委托的子域名应当查不到，得到 %v", err)
	}
	ns, err := publicNS("joeyblog.tech")
	if err != nil || len(ns) == 0 || !strings.HasSuffix(ns[0], ".ns.cloudflare.com") {
		t.Fatalf("joeyblog.tech 应当是 CF 的 NS，得到 %v %v", ns, err)
	}
}

func TestSubMoved(t *testing.T) {
	// 内网直连：订阅挂在服务器 IP + 独立订阅端口（Fallback），改 VLESS 端口不影响订阅
	st := &State{IP4: "10.0.0.5", Token: "tok", TLS: &TLSHost{Host: defaultSNI, Self: true}, Reality: &Reality{Port: 443, PubPort: 443, Fallback: 20443}}
	old := subBase(st)
	if old != "https://10.0.0.5:20443/tok" {
		t.Fatalf("订阅地址应当是 IP+订阅端口，得到 %s", old)
	}
	if subMoved(st, old) {
		t.Fatal("没变不该提示")
	}
	st.Reality.Port, st.Reality.PubPort = 8443, 8443
	if subMoved(st, old) {
		t.Fatal("改 VLESS 端口不该改订阅地址")
	}
	st.Reality.Fallback = 21443
	if !subMoved(st, old) || subBase(st) != "https://10.0.0.5:21443/tok" {
		t.Fatalf("订阅端口变了应当提示，得到 %s", subBase(st))
	}
	st.WS = &WS{Host: "w.example.com"}
	old = subBase(st)
	st.Reality.Fallback = 22443
	if subMoved(st, old) {
		t.Fatal("装了 CF WS 时订阅走 CF 域名，改订阅端口不该提示")
	}
}
