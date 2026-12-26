package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/mysteryzzp/xddns/ali"
	"github.com/mysteryzzp/xddns/cf"
	"github.com/mysteryzzp/xddns/config"
	"github.com/mysteryzzp/xddns/dns"
	"github.com/mysteryzzp/xddns/logger"

	"github.com/urfave/cli/v2"
)

func testCloudFlare(ctx *cli.Context) error {
	c := cf.New()
	fmt.Println(c.ListMainDomains())
	fmt.Println(c.QueryRecords(dns.QueryRecordParams{Domain: "izzp.me"}))
	fmt.Println(c.QueryRecords(dns.QueryRecordParams{Domain: "www.izzp.me"}))
	fmt.Println(c.ListAllRecords("izzp.me"))

	fmt.Println("增加")
	fmt.Println(c.AddRecord(dns.AddRecordParams{
		Domain: "test.izzp.me",
		Type:   "A",
		Value:  "1.1.1.4",
	}))

	// fmt.Println("edit")
	// fmt.Println(c.EditRecord(dns.EditRecordParams{
	// 	Domain: "test.izzp.me",
	// 	Type:   "A",
	// 	Value:  "1.2.3.4",
	// }))

	fmt.Println("delete")
	fmt.Println(c.DelRecord(dns.DelRecordParams{
		Domain: "test.izzp.me",
		Type:   "A",
	}))
	return nil
}

func testAli(ctx *cli.Context) error {

	c := ali.New()
	{
		fmt.Println("mainDomains")
		list, e := c.ListMainDomains()
		fmt.Println(e)
		for _, v := range list {
			fmt.Println(v)
		}
	}

	{
		fmt.Println("listAll")
		list, e := c.ListAllRecords("veikr.com")
		fmt.Println(e)
		for _, v := range list {
			fmt.Println(v)
		}
	}

	{
		fmt.Println("find")
		list, e := c.QueryRecords(dns.QueryRecordParams{Domain: "veikr.com"})
		fmt.Println(e)
		for _, v := range list {
			fmt.Println(v)
		}
	}

	{
		fmt.Println("edit")
		e := c.EditRecord(dns.EditRecordParams{Domain: "test.veikr.com", Type: "CNAME", Value: "www.veikr.com"})
		fmt.Println(e)
	}

	{
		fmt.Println("add")
		e := c.AddRecord(dns.AddRecordParams{Domain: "test.veikr.com", Type: "CNAME", Value: "veikr.com"})
		fmt.Println(e)
	}

	{
		fmt.Println("del")
		e := c.DelRecord(dns.DelRecordParams{Domain: "test.veikr.com"})
		fmt.Println(e)
	}

	return nil
}

var _aliClient dns.IDns
var _cloudflareClient dns.IDns

func matchDomain(fullDomain, mainDomain string) bool {
	fullDomain = dns.NormalizeDomain(fullDomain)
	mainDomain = dns.NormalizeDomain(mainDomain)
	if fullDomain == "" || mainDomain == "" {
		return false
	}
	return fullDomain == mainDomain || strings.HasSuffix(fullDomain, "."+mainDomain)
}

func initConfig(ctx *cli.Context) error {
	configFile := ctx.String("config")
	logger.Debugf("config file=%s", configFile)
	return config.Init(configFile)
}

func obtainClient(register string, fullDomain string) (dns.IDns, error) {
	if config.Config == nil {
		return nil, errors.New("配置未初始化")
	}
	if _aliClient == nil && config.Config.Ali.KeyId != "" {
		_aliClient = ali.New()
	}
	if _cloudflareClient == nil && config.Config.CloudFlare.Token != "" {
		_cloudflareClient = cf.New()
	}
	switch register {
	case "ali":
		if _aliClient == nil {
			return nil, errors.New("未配置 ali 密钥")
		}
		return _aliClient, nil
	case "cf", "cloudflare":
		if _cloudflareClient == nil {
			return nil, errors.New("未配置 cloudflare token")
		}
		return _cloudflareClient, nil
	case "":
		// select below
	default:
		return nil, fmt.Errorf("不支持的域名注册商: %s (可选: ali/cf)", register)
	}
	type provider struct {
		name    string
		client  dns.IDns
		domains []string
	}
	var providers []provider
	if _cloudflareClient != nil {
		providers = append(providers, provider{
			name:    "cloudflare",
			client:  _cloudflareClient,
			domains: config.Config.CloudFlare.Domains,
		})
	}
	if _aliClient != nil {
		providers = append(providers, provider{
			name:    "ali",
			client:  _aliClient,
			domains: config.Config.Ali.Domains,
		})
	}
	if len(providers) == 0 {
		return nil, errors.New("未配置 ali 或 cloudflare")
	}
	if len(providers) == 1 {
		return providers[0].client, nil
	}

	var matched []provider
	for _, p := range providers {
		for _, d := range p.domains {
			if matchDomain(fullDomain, d) {
				matched = append(matched, p)
				break
			}
		}
	}
	switch len(matched) {
	case 1:
		return matched[0].client, nil
	case 0:
		return nil, fmt.Errorf("域名 %s 未匹配到服务商，请在配置文件中配置 domains 或通过 --register 指定服务商 (ali/cf)", fullDomain)
	default:
		names := make([]string, 0, len(matched))
		for _, p := range matched {
			names = append(names, p.name)
		}
		return nil, fmt.Errorf("域名 %s 同时匹配多个服务商 (%s)，请通过 --register 指定服务商", fullDomain, strings.Join(names, "/"))
	}
}

func main() {
	if logFile, err := os.OpenFile("xddns.log", os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0644); err == nil {
		log.SetOutput(logFile)
	}
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)
	app := &cli.App{
		Usage: "操作阿里dns解析记录",
		Flags: []cli.Flag{flagConfig, flagDebug},
		Before: func(ctx *cli.Context) error {
			logger.SetDebug(ctx.Bool("debug"))
			return nil
		},
		Commands: []*cli.Command{
			cmdAdd,
			cmdSet,
			cmdUpdate,
			cmdDel,
			cmdDump,
			cmdIP,
		},
	}
	if err := app.Run(os.Args); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	fmt.Println("execute success")
}
