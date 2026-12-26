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

// 获取本机的公网ipv6地址。优先获取eui64格式地址。
// 如果本机没有公网地址，则会返回实际访问外网使用的ipv6地址(一般是上级路由公网地址),同时返回一个error
func GetExternalIpv6() (string, error) {
	remoteIP, err := get("ipv6")
	logger.Debugf("jsonip remoteIP=%s", remoteIP)
	if err != nil {
		return "", fmt.Errorf("get ipv6 from jsonip: %w", err)
	}
	interfaces, err := net.Interfaces()
	if err != nil {
		return "", fmt.Errorf("list network interfaces: %w", err)
	}
	var ips = make([]*net.IPNet, 0)
	for _, inter := range interfaces {
		addrs, err := inter.Addrs()
		if err != nil {
			log.Printf("get addresses for interface %s: %v", inter.Name, err)
			continue
		}
		for _, addr := range addrs {
			switch v := addr.(type) {
			case *net.IPNet:
				{
					if v.IP.To4() == nil && v.IP.IsGlobalUnicast() && !v.IP.IsPrivate() {
						ips = append(ips, v)
					}
					break
				}
			}
		}
	}
	logger.Debugf("global unicast ipv6 count=%d", len(ips))
	for _, v := range ips {
		logger.Debugf("interface ipv6=%s", v)
	}
	var found string
	if len(ips) > 0 {
		for _, ip := range ips {
			if isEUI64(ip.IP) {
				logger.Debugf("found eui64 ipv6=%s", ip.IP.String())
				found = ip.IP.String()
				break
			}
		}
		if found == "" {
			found = ips[0].IP.String()
		}
	}
	logger.Debugf("found ipv6=%s", found)
	if found != "" {
		return found, nil
	} else {
		return remoteIP, errors.New("no global unicast ipv6 found")
	}
}
