package main

import (
	"bufio"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
)

// 订阅站：自签 EC 证书 + siteHandler 对外，客户端忽略证书能拿到订阅路由
func TestLanSubOverSelfSignedTLS(t *testing.T) {
	st := &State{IP4: "127.0.0.1", Token: "tok123", TLS: &TLSHost{Host: defaultSNI, Self: true},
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
	cl := &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true, ServerName: defaultSNI}}}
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

func TestValidHostAndCertCN(t *testing.T) {
	for _, h := range []string{"updates.cdn-apple.com", "www.microsoft.com", "a-b.c1.io"} {
		if !validHost(h) {
			t.Fatalf("%s 应当合法", h)
		}
	}
	for _, h := range []string{"", "localhost", "1.2.3.4", "-a.com", "a..com", "a_b.com", "中文.com"} {
		if validHost(h) {
			t.Fatalf("%q 应当不合法", h)
		}
	}
	st := &State{IP4: "10.0.0.5", TLS: &TLSHost{Host: "updates.cdn-apple.com", Self: true}}
	c, _, err := genSelfCert(st)
	if err != nil {
		t.Fatal(err)
	}
	blk, _ := pem.Decode(c)
	x, _ := x509.ParseCertificate(blk.Bytes)
	if x.Subject.CommonName != "updates.cdn-apple.com" || len(x.DNSNames) != 1 || x.DNSNames[0] != "updates.cdn-apple.com" {
		t.Fatalf("证书 CN/SAN 应当是用户的 SNI，得到 %s %v", x.Subject.CommonName, x.DNSNames)
	}
	if !(&State{TLS: &TLSHost{Host: "dun.local"}}).selfTLS() {
		t.Fatal("v1.2.0 装的（无解析记录）应当识别成自签模式")
	}
	if (&State{TLS: &TLSHost{Host: "n.x.com", RecordID: "r1", CertName: "*.x.com"}}).selfTLS() {
		t.Fatal("CF 模式不应当识别成自签")
	}
}

func TestAskSNIDefaultAndCustom(t *testing.T) {
	old := in
	defer func() { in = old }()
	in = bufio.NewReader(strings.NewReader("\n"))
	if h := askSNI(""); h != "updates.cdn-apple.com" {
		t.Fatalf("直接回车应当用默认 updates.cdn-apple.com，得到 %s", h)
	}
	in = bufio.NewReader(strings.NewReader("bad_host\nWWW.Microsoft.com.\n"))
	if h := askSNI(""); h != "www.microsoft.com" {
		t.Fatalf("非法输入应当重问，合法输入应当规范成小写，得到 %s", h)
	}
}
