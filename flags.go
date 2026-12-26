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

var flagDebug = &cli.BoolFlag{
	Name:  "debug",
	Usage: "输出调试日志（包含 API 请求信息，不包含密钥和签名）",
}

var flagAll = &cli.BoolFlag{
	Name:  "all",
	Usage: "删除该域名下所有类型的记录（危险，与 --type 互斥）",
}

var flagProxied = &cli.BoolFlag{
	Name:  "proxied",
	Usage: "是否开启 Cloudflare 代理（仅 Cloudflare 支持）",
}

var flagAllowRemote = &cli.BoolFlag{
	Name:    "allow-remote",
	Aliases: []string{"allow-remote-ipv6"},
	Usage:   "ipv6 更新时允许使用远端探测到的地址（默认优先 eui64，其次本机公网地址，拒绝 remote）",
}

var flagPriority = &cli.IntFlag{
	Name:  "priority",
	Usage: "记录优先级（仅阿里云 MX 等记录支持）",
}

func optionalIntFlag(ctx *cli.Context, name string) *int {
	if !ctx.IsSet(name) {
		return nil
	}
	v := ctx.Int(name)
	return &v
}

func optionalBoolFlag(ctx *cli.Context, name string) *bool {
	if !ctx.IsSet(name) {
		return nil
	}
	v := ctx.Bool(name)
	return &v
}

var flagRegister = &cli.StringFlag{
	Name:     "register",
	Usage:    "域名注册商 ali/cf。同时配置多个服务商时需传此参数，或在配置文件中为各服务商配置 domains 后按域名自动选择；域名重复时必须传此参数",
	Required: false,
}
