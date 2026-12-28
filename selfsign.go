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
	"time"
)

// 所有自签节点统一用这个 SNI，客户端 sni 填它、再勾过证书验证就能连。
const selfSNI = "dun.local"

// 生成（或在缺失/过期时重建）自签证书，写到 certFile / keyFile。
func ensureSelfCert(st *State) {
	if _, has := certExpiry(); has {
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
		Subject:               pkix.Name{CommonName: selfSNI},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().AddDate(10, 0, 0),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		DNSNames:              []string{selfSNI},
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
