package main

import (
	"crypto/tls"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
)

// 订阅站：自签 EC 证书 + siteHandler 对外，客户端忽略证书能拿到订阅路由
func TestLanSubOverSelfSignedTLS(t *testing.T) {
	st := &State{IP4: "127.0.0.1", Token: "tok123", TLS: &TLSHost{Host: selfSNI},
		Reality: &Reality{Port: 21001, PubPort: 21001, Fallback: 0, UUID: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"}}
	c, k, err := genSelfCert(st)
	if err != nil {
		t.Fatal(err)
	}
	pair, err := tls.X509KeyPair(c, k)
	if err != nil {
		t.Fatalf("自签证书加载失败（serve 用的就是 tls.LoadX509KeyPair）：%v", err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	// 订阅路由命中后 serveSub 会 loadState() 读 /etc/dun；这里只验证 TLS + 路由能通（拿到伪装页或订阅都算 TLS 握手成功）
	srv := &http.Server{Handler: siteHandler(st, false),
		TLSConfig: &tls.Config{Certificates: []tls.Certificate{pair}, MinVersion: tls.VersionTLS12}}
	go srv.ServeTLS(ln, "", "")
	defer srv.Close()
	cl := &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true, ServerName: selfSNI}}}
	resp, err := cl.Get("https://" + ln.Addr().String() + "/")
	if err != nil {
		t.Fatalf("自签 HTTPS 订阅站连不上：%v", err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || len(b) == 0 {
		t.Fatalf("首页应当返回伪装页，得到 %d %d 字节", resp.StatusCode, len(b))
	}
	// 不跳过验证时应当失败（证明确实是自签）
	cl2 := &http.Client{Timeout: 5 * time.Second}
	if _, err := cl2.Get("https://" + ln.Addr().String() + "/"); err == nil || !strings.Contains(err.Error(), "certificate") {
		t.Fatalf("不跳过验证应当报证书错误，得到 %v", err)
	}
}
