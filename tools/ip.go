package tools

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"time"

	"github.com/mysteryzzp/xddns/logger"
)

func get(t string) (string, error) {
	client := http.Client{
		Timeout: time.Second * 5,
	}
	url := fmt.Sprintf("https://%s.jsonip.com", t)
	resp, err := client.Get(url)
	if err != nil {
		return "", fmt.Errorf("request %s: %w", url, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("request %s: unexpected status %s", url, resp.Status)
	}
	bs, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read %s response: %w", url, err)
	}
	var m map[string]any
	if err := json.Unmarshal(bs, &m); err != nil {
		return "", fmt.Errorf("decode %s response: %w", url, err)
	}
	ip, ok := m["ip"]
	if !ok {
		return "", fmt.Errorf("decode %s response: missing ip field", url)
	}
	s, ok := ip.(string)
	if !ok {
		return "", fmt.Errorf("decode %s response: unexpected ip type %T", url, ip)
	}
	return s, nil
}

func isEUI64(ip net.IP) bool {
	if ip.To4() != nil || len(ip) < 16 {
		return false
	}
	return ip[11] == 0xff && ip[12] == 0xfe
}

func GetExternalIpv4() (string, error) {
	return get("ipv4")
}

type IPv6Source string

const (
	IPv6SourceEUI64  IPv6Source = "eui64"
	IPv6SourceLocal  IPv6Source = "local"
	IPv6SourceRemote IPv6Source = "remote"
)

func pickLocalIPv6(ips []net.IP) (string, IPv6Source) {
	for _, ip := range ips {
		if isEUI64(ip) {
			return ip.String(), IPv6SourceEUI64
		}
	}
	if len(ips) > 0 {
		return ips[0].String(), IPv6SourceLocal
	}
	return "", ""
}

// 获取本机的公网ipv6地址。优先获取eui64格式地址。
// 返回地址来源：eui64（本地 EUI64 地址）、local（本地普通公网地址）、
// remote（本机无公网地址时 jsonip 探测到的远端地址）。
func GetExternalIpv6() (string, IPv6Source, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return "", "", fmt.Errorf("list network interfaces: %w", err)
	}
	var ips = make([]net.IP, 0)
	for _, inter := range interfaces {
		addrs, err := inter.Addrs()
		if err != nil {
			log.Printf("get addresses for interface %s: %v", inter.Name, err)
			continue
		}
		for _, addr := range addrs {
			switch v := addr.(type) {
			case *net.IPNet:
				if v.IP.To4() == nil && v.IP.IsGlobalUnicast() && !v.IP.IsPrivate() {
					ips = append(ips, v.IP)
				}
			}
		}
	}
	logger.Debugf("global unicast ipv6 count=%d", len(ips))
	for _, v := range ips {
		logger.Debugf("interface ipv6=%s", v)
	}
	if ip, source := pickLocalIPv6(ips); ip != "" {
		logger.Debugf("found %s ipv6=%s", source, ip)
		return ip, source, nil
	}
	remoteIP, err := get("ipv6")
	logger.Debugf("jsonip remoteIP=%s", remoteIP)
	if err != nil {
		return "", "", fmt.Errorf("get ipv6 from jsonip: %w", err)
	}
	if remoteIP == "" {
		return "", "", errors.New("no ipv6 address found")
	}
	logger.Debugf("found remote ipv6=%s", remoteIP)
	return remoteIP, IPv6SourceRemote, nil
}
