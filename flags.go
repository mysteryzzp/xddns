package main

import "github.com/urfave/cli/v2"

var flagDomain = &cli.StringFlag{
	Name:     "domain",
	Required: true,
	Usage:    "完整域名，如: mydomain.com, music.mydomain.com",
}

var flagRecordType = &cli.StringFlag{
	Name:     "type",
	Required: false,
	Usage:    "A, AAAA, CNAME, TXT",
}

var flagValue = &cli.StringFlag{
	Name:     "value",
	Required: true,
}

var flagIpType = &cli.StringFlag{
	Name:     "type",
	Usage:    "ip类型:  ipv4/ipv6",
	Required: true,
}

var flagConfig = &cli.StringFlag{
	Name:     "config",
	Usage:    "xddns-config.yaml文件",
	Required: false,
}

var flagTTL = &cli.IntFlag{
	Name:     "ttl",
	Usage:    "域名缓存时长(秒)",
	Required: false,
}

var flagRegister = &cli.StringFlag{
	Name:     "register",
	Usage:    "域名注册商 ali/cf。同时配置多个服务商时需传此参数，或在配置文件中为各服务商配置 domains 后按域名自动选择；域名重复时必须传此参数",
	Required: false,
}
