package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// 生成内网直连模式的服务端配置、证书、链接，供外部 e2e 脚本使用（DUN_E2E_DIR 指定输出目录）
func TestLanE2EDump(t *testing.T) {
	dir := os.Getenv("DUN_E2E_DIR")
	if dir == "" {
		t.Skip("DUN_E2E_DIR 没设")
	}
	st := &State{IP4: "127.0.0.1", Token: "tok123", TLS: &TLSHost{Host: "www.microsoft.com", Self: true},
		Reality: &Reality{Port: 21001, PubPort: 21001, Fallback: 21004, UUID: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", ShortID: "0123abcd0123abcd"},
		AnyTLS:  &AnyTLS{Port: 21002, PubPort: 21002, Password: "server-anytls-pw", Padding: randPadding()},
		Hy2:     newHy2(21003, 21003),
		TUIC:    &TUIC{Port: 21005, PubPort: 21005, UUID: "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb", Password: "server-tuic-pw"},
	}
	st.Reality.PrivateKey, st.Reality.PublicKey = realityKeys()
	os.WriteFile(dir+"/reality.json", []byte(`{"pbk":"`+st.Reality.PublicKey+`","sid":"`+st.Reality.ShortID+`"}`), 0644)
	c, k, err := genSelfCert(st)
	if err != nil {
		t.Fatal(err)
	}
	os.WriteFile(dir+"/cert.pem", c, 0644)
	os.WriteFile(dir+"/key.pem", k, 0600)
	cfg, n := sbConfig(st)
	if n != 4 {
		t.Fatalf("应当 4 个入站，得到 %d", n)
	}
	b, _ := json.MarshalIndent(cfg, "", "  ")
	s := strings.ReplaceAll(string(b), certFile, dir+"/cert.pem")
	s = strings.ReplaceAll(s, keyFile, dir+"/key.pem")
	os.WriteFile(dir+"/server.json", []byte(s), 0600)
	var links []string
	for _, nd := range buildNodes(st) {
		links = append(links, nd.link)
	}
	os.WriteFile(dir+"/links.txt", []byte(strings.Join(links, "\n")+"\n"), 0644)
	os.WriteFile(dir+"/clash.yaml", []byte(subClash(st)), 0644)
	hb, _ := json.Marshal(st.Hy2)
	os.WriteFile(dir+"/hy2.json", hb, 0644)
	os.WriteFile(dir+"/subbase.txt", []byte(subBase(st)), 0644)
}
