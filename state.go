package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

const (
	baseDir     = "/etc/dun"
	statePath   = baseDir + "/state.json"
	cfPath      = baseDir + "/cf.json"
	sbBin       = baseDir + "/bin/sing-box"
	sbConf      = baseDir + "/sing-box.json"
	certDir     = baseDir + "/cert"
	certFile    = certDir + "/fullchain.pem"
	keyFile     = certDir + "/key.pem"
	acmeKeyPath = baseDir + "/acme-account.key"
	linksPath   = baseDir + "/links.txt"
	customPath  = baseDir + "/cfip.txt"
	wetestPath  = baseDir + "/cfip-wetest.json"
	rulesDir    = baseDir + "/rules"
	selfPath    = "/usr/local/bin/dun"
	svcBox      = "dun-sb"
	svcWeb      = "dun"
	rulePrefix  = "dun ws "
	repo        = "EmberSky99/dun"
)

type DNSRecord struct {
	Type    string `json:"type"`
	Name    string `json:"name"`
	Content string `json:"content"`
	Proxied bool   `json:"proxied"`
	TTL     int    `json:"ttl,omitempty"`
	Comment string `json:"comment,omitempty"`
}

type Zone struct {
	ID   string   `json:"id"`
	Name string   `json:"name"`
	NS   []string `json:"ns,omitempty"`
}

type TLSHost struct {
	Host     string      `json:"host"`
	Self     bool        `json:"self,omitempty"`      // true = 内网直连自签模式，Host 是用户选的伪装 SNI
	CertName string      `json:"cert_name,omitempty"` // *.<随机>.<域名>，空 = 老版本的单域名证书
	RecordID string      `json:"record_id"`
	Backup   []DNSRecord `json:"backup,omitempty"`
}

type Reality struct {
	Port       int    `json:"port"`
	PubPort    int    `json:"pub_port"`
	Fallback   int    `json:"fallback"`
	UUID       string `json:"uuid"`
	PrivateKey string `json:"private_key"`
	PublicKey  string `json:"public_key"`
	ShortID    string `json:"short_id"`
}

type AnyTLS struct {
	Port     int      `json:"port"`
	PubPort  int      `json:"pub_port"`
	Password string   `json:"password"`
	Padding  []string `json:"padding,omitempty"` // 每台机器随机生成的填充方案
}

// salamander 混淆，端口段、跳跃间隔每台机器随机
type Hy2 struct {
	Port     int    `json:"port"` // UDP
	PubPort  int    `json:"pub_port"`
	Password string `json:"password"`
	Obfs     string `json:"obfs"` // salamander 密码
	HopStart int    `json:"hop_start,omitempty"`
	HopEnd   int    `json:"hop_end,omitempty"`
	HopSec   int    `json:"hop_sec"`
	Hop      bool   `json:"hop,omitempty"` // 用户选了端口跳跃；默认不开
}

type TUIC struct {
	Port     int    `json:"port"` // UDP
	PubPort  int    `json:"pub_port"`
	UUID     string `json:"uuid"`
	Password string `json:"password"`
}

type WS struct {
	Host     string      `json:"host"`
	RecordID string      `json:"record_id"`
	Port     int         `json:"port"`
	PubPort  int         `json:"pub_port"`
	Inner    int         `json:"inner"`
	UUID     string      `json:"uuid"`
	Path     string      `json:"path"`
	Backup   []DNSRecord `json:"backup,omitempty"`
}

// Mode 为空是假登录页，proxy 是反代 URL
type Disguise struct {
	Mode string `json:"mode,omitempty"`
	URL  string `json:"url,omitempty"`
	Seed uint64 `json:"seed,omitempty"` // 伪装登录页的随机种子
}

// 零值就是默认：开 wetest、开内置域名、不要 IPv6
type CFIPOpt struct {
	NoWetest  bool `json:"no_wetest,omitempty"`
	NoDomains bool `json:"no_domains,omitempty"`
	V6        bool `json:"v6,omitempty"`
}

// 出站：WARP 或者导入的链接。Config 是 sing-box 的出站配置，WireGuard 放在 endpoints，都不带 tag
type Outbound struct {
	Name     string         `json:"name"`
	Kind     string         `json:"kind"`
	Server   string         `json:"server,omitempty"`
	Endpoint bool           `json:"endpoint,omitempty"`
	Config   map[string]any `json:"config"`
	Warp     *WarpAcct      `json:"warp,omitempty"`
}

type WarpAcct struct {
	ID      string `json:"id"`
	Token   string `json:"token"`
	Type    string `json:"type,omitempty"` // free / limited（WARP+）/ unlimited
	License string `json:"license,omitempty"`
	Peer4   string `json:"peer4,omitempty"` // 注册时分到的入口
	Peer6   string `json:"peer6,omitempty"`
}

// 分流规则：Items 是规范化后的条目，比如 geosite:openai、claude.ai、tiktok
type Rule struct {
	Out   string   `json:"out"` // 出站名；direct 直连，block 拦截
	Items []string `json:"items"`
	Label string   `json:"label,omitempty"` // 预设的名字，自己填的为空
}

type State struct {
	IP4      string   `json:"ip4,omitempty"`
	IP6      string   `json:"ip6,omitempty"`
	PortMode string   `json:"port_mode,omitempty"` // direct 或 mapped，旧版 nat 只反映地址是否一致
	Zone     *Zone    `json:"zone,omitempty"`
	TLS      *TLSHost `json:"tls,omitempty"`
	Reality  *Reality `json:"reality,omitempty"`
	AnyTLS   *AnyTLS  `json:"anytls,omitempty"`
	WS       *WS      `json:"ws,omitempty"`
	Hy2      *Hy2     `json:"hy2,omitempty"`
	TUIC     *TUIC    `json:"tuic,omitempty"`
	TCPKnock bool     `json:"tcp_knock,omitempty"` // 在 UDP 协议端口上挂一个空 TCP 监听，只为让端口 TCP 可探测
	// 定时重启：0 = 默认（每 1 小时），-1 = 关闭，其它 = 每 N 小时。老安装没有这个字段，升级后也默认开
	RestartHours int         `json:"restart_hours,omitempty"`
	Disguise     Disguise    `json:"disguise"`
	Token        string      `json:"token,omitempty"`
	CFIP         CFIPOpt     `json:"cfip"`
	Outbounds    []*Outbound `json:"outbounds,omitempty"`
	Rules        []*Rule     `json:"rules,omitempty"`
	Final        string      `json:"final,omitempty"`     // 没匹配到规则的流量走哪，空 = 直连
	TestPort     int         `json:"test_port,omitempty"` // 本机测试出站用的入口
	TestPass     string      `json:"test_pass,omitempty"`
}

func loadState() *State {
	st := &State{}
	if b, err := os.ReadFile(statePath); err == nil {
		if err := json.Unmarshal(b, st); err != nil {
			die("状态文件 %s 损坏: %v", statePath, err)
		}
	}
	return st
}

func (s *State) save() {
	b, _ := json.MarshalIndent(s, "", "  ")
	if err := writeFileAtomic(statePath, b, 0600); err != nil {
		die("保存状态失败: %v", err)
	}
}

// 定时重启间隔，0 表示关闭
func (s *State) restartEvery() time.Duration {
	switch {
	case s.RestartHours < 0:
		return 0
	case s.RestartHours == 0:
		return time.Hour
	}
	return time.Duration(s.RestartHours) * time.Hour
}

// UDP 协议（Hy2 / TUIC）的监听端口，TCP 保活就挂在这些端口上
func (s *State) udpPorts() []int {
	var ps []int
	if s.Hy2 != nil {
		ps = append(ps, s.Hy2.Port)
	}
	if s.TUIC != nil {
		ps = append(ps, s.TUIC.Port)
	}
	return ps
}

func (s *State) installed() bool {
	return s.Reality != nil || s.AnyTLS != nil || s.WS != nil || s.Hy2 != nil || s.TUIC != nil
}

// 节点域名和证书被谁用着
func (s *State) needTLS() bool {
	return s.Reality != nil || s.AnyTLS != nil || s.Hy2 != nil || s.TUIC != nil
}

func writeFileAtomic(path string, data []byte, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, mode); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
