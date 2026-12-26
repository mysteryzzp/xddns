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
	},
}

func cmdUpdateAction(ctx *cli.Context) error {
	register := flagRegister.Get(ctx)
	var domain = flagDomain.Get(ctx)
	var ipType = flagIpType.Get(ctx)
	if ipType != "ipv4" && ipType != "ipv6" {
		return fmt.Errorf("无效的 ip 类型: %s (可选: ipv4/ipv6)", ipType)
	}
	if err := initConfig(ctx); err != nil {
		return err
	}
	ip, err := getLocalIP(ipType)
	if err != nil {
		return err
	}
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

func getLocalIP(ipType string) (string, error) {
	const maxRetries = 3
	var lastErr error
	for retryTimes := 0; retryTimes < maxRetries; retryTimes++ {
		var (
			ip  string
			err error
		)
		if ipType == "ipv4" {
			ip, err = tools.GetExternalIpv4()
		} else {
			ip, err = tools.GetExternalIpv6()
		}
		if err == nil && ip != "" {
			return ip, nil
		}
		if err == nil {
			err = fmt.Errorf("%s 返回了空的 ip", ipType)
		}
		lastErr = err
	}
	return "", fmt.Errorf("获取 %s 失败: %w", ipType, lastErr)
}
