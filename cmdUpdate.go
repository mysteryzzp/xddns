package main

import (
	"fmt"

	"github.com/mysteryzzp/xddns/dns"
	"github.com/mysteryzzp/xddns/tools"

	"github.com/urfave/cli/v2"
)

var cmdUpdate = &cli.Command{
	Name:   "update",
	Usage:  "设置为本机ip",
	Action: cmdUpdateAction,
	Flags: []cli.Flag{
		flagIpType,
		flagDomain,
		flagRegister,
		flagAllowRemote,
	},
}

func cmdUpdateAction(ctx *cli.Context) error {
	register := flagRegister.Get(ctx)
	var domain = flagDomain.Get(ctx)
	var ipType = flagIpType.Get(ctx)
	allowRemote := flagAllowRemote.Get(ctx)
	if ipType != "ipv4" && ipType != "ipv6" {
		return fmt.Errorf("无效的 ip 类型: %s (可选: ipv4/ipv6)", ipType)
	}
	if err := initConfig(ctx); err != nil {
		return err
	}
	ip, err := getLocalIP(ipType, allowRemote)
	if err != nil {
		return err
	}
	domain = dns.NormalizeDomain(domain)
	fmt.Println("updateAction", domain, ipType, ip)
	var recordType = ""
	if ipType == "ipv4" {
		recordType = dns.RECORD_TYPE_A
	} else {
		recordType = dns.RECORD_TYPE_AAAA
	}
	client, e := obtainClient(register, domain)
	if e != nil {
		return e
	}
	return client.EditRecord(dns.EditRecordParams{
		Domain: domain,
		Type:   recordType,
		Value:  ip,
	})
}

func validateUpdateIPv6Source(ip string, source tools.IPv6Source, allowRemote bool) error {
	switch source {
	case tools.IPv6SourceLocal, tools.IPv6SourceEUI64:
		return nil
	case tools.IPv6SourceRemote:
		if allowRemote {
			return nil
		}
		return fmt.Errorf("ipv6 地址 %s 来源为 remote（本机未找到可用公网 IPv6），如确认使用请添加 --allow-remote", ip)
	default:
		return fmt.Errorf("未知的 ipv6 地址来源: %q", source)
	}
}

func getLocalIP(ipType string, allowRemote bool) (string, error) {
	const maxRetries = 3
	var lastErr error
	for retryTimes := 0; retryTimes < maxRetries; retryTimes++ {
		if ipType == "ipv4" {
			ip, err := tools.GetExternalIpv4()
			if err == nil && ip != "" {
				return ip, nil
			}
			if err == nil {
				err = fmt.Errorf("ipv4 返回了空的 ip")
			}
			lastErr = err
			continue
		}
		ip, source, err := tools.GetExternalIpv6()
		if err != nil {
			lastErr = err
			continue
		}
		if ip == "" {
			lastErr = fmt.Errorf("ipv6 返回了空的 ip")
			continue
		}
		if err := validateUpdateIPv6Source(ip, source, allowRemote); err != nil {
			return "", err
		}
		return ip, nil
	}
	return "", fmt.Errorf("获取 %s 失败: %w", ipType, lastErr)
}
