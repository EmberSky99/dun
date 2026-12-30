package main

// 内网直连模式：自签证书，不需要域名，也不需要 Cloudflare。
// VLESS / AnyTLS / Hysteria2 都用这张证书，客户端跳过证书验证即可。
import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net"
	"os"
	"strings"
	"time"
)

// 用户没输入时的默认伪装 SNI。客户端 sni 填这个、再勾过证书验证就能连。
const defaultSNI = "www.microsoft.com"

// 生成（或在缺失/过期、或 SNI 变了时重建）自签证书，写到 certFile / keyFile。
func ensureSelfCert(st *State) {
	if certMatches(st.TLS.Host) {
		return
	}
	os.MkdirAll(certDir, 0755)
	certPEM, keyPEM, err := genSelfCert(st)
	if err != nil {
		die("生成自签证书失败：%v", err)
	}
	if err := writeFileAtomic(keyFile, keyPEM, 0600); err != nil {
		die("写私钥失败：%v", err)
	}
	if err := writeFileAtomic(certFile, certPEM, 0644); err != nil {
		die("写证书失败：%v", err)
	}
}

func genSelfCert(st *State) (certPEM, keyPEM []byte, err error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, nil, err
	}
	serial, _ := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	tmpl := &x509.Certificate{
		SerialNumber:          serial,
		Subject:               pkix.Name{CommonName: st.TLS.Host},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().AddDate(10, 0, 0),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		DNSNames:              []string{st.TLS.Host},
	}
	if st.IP4 != "" {
		if ip := net.ParseIP(st.IP4); ip != nil {
			tmpl.IPAddresses = append(tmpl.IPAddresses, ip)
		}
	}
	if st.IP6 != "" {
		if ip := net.ParseIP(st.IP6); ip != nil {
			tmpl.IPAddresses = append(tmpl.IPAddresses, ip)
		}
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		return nil, nil, err
	}
	kb, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		return nil, nil, err
	}
	certPEM = pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyPEM = pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: kb})
	return certPEM, keyPEM, nil
}

// 证书存在、没过期、且 CN 就是当前 SNI 才算匹配
func certMatches(host string) bool {
	b, err := os.ReadFile(certFile)
	if err != nil {
		return false
	}
	blk, _ := pem.Decode(b)
	if blk == nil {
		return false
	}
	c, err := x509.ParseCertificate(blk.Bytes)
	if err != nil {
		return false
	}
	now := time.Now()
	return c.Subject.CommonName == host && now.After(c.NotBefore) && now.Before(c.NotAfter)
}

// 自签模式：Self 标记，或者 v1.2.0 装的（没有解析记录、没有通配符证书名）
func (s *State) selfTLS() bool {
	return s.TLS != nil && (s.TLS.Self || (s.TLS.RecordID == "" && s.TLS.CertName == ""))
}

// 让用户输入自签证书用的 SNI，回车用默认值
func askSNI(cur string) string {
	if cur == "" {
		cur = defaultSNI
	}
	for {
		h := strings.ToLower(strings.TrimSpace(ask("SNI 域名（Reality 借它握手，AnyTLS/Hy2 自签证书也用它；要选支持 TLS 1.3 的大站，回车用默认）", cur)))
		h = strings.TrimSuffix(h, ".")
		if validHost(h) {
			return h
		}
		warn("%q 不是合法域名，比如 www.microsoft.com、swdist.apple.com", h)
	}
}

func validHost(h string) bool {
	if len(h) == 0 || len(h) > 253 || !strings.Contains(h, ".") || net.ParseIP(h) != nil {
		return false
	}
	for _, l := range strings.Split(h, ".") {
		if len(l) == 0 || len(l) > 63 || l[0] == '-' || l[len(l)-1] == '-' {
			return false
		}
		for _, c := range l {
			if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-') {
				return false
			}
		}
	}
	return true
}

// 菜单「更换节点域名」在自签模式下：换 SNI、重签证书、重写配置
func changeSelfSNI(st *State) {
	old := st.TLS.Host
	h := askSNI(old)
	if h == old && certMatches(h) {
		ok("SNI 没变：%s", h)
		return
	}
	st.TLS.Host, st.TLS.Self = h, true
	os.Remove(certFile)
	ensureSelfCert(st)
	applyAll(st)
	ok("SNI 已换成 %s（Reality 握手目标同步更换），订阅会自动更新，单独导入的链接要重新导入", h)
}
