package main

import (
	"errors"
	"fmt"

	"github.com/mysteryzzp/xddns/dns"

	"github.com/urfave/cli/v2"
)

var cmdAdd = &cli.Command{
	Name:  "add",
	Usage: "添加一条新的记录",
	Flags: []cli.Flag{
		flagDomain,
		flagRecordType,
		flagValue,
		flagTTL,
		flagEnabled,
		flagProxied,
		flagPriority,
		flagRegister,
	},
	Action: actionAdd,
}

func actionAdd(ctx *cli.Context) error {
	domain := flagDomain.Get(ctx)
	t := flagRecordType.Get(ctx)
	value := flagValue.Get(ctx)
	ttl := optionalIntFlag(ctx, "ttl")
	enabled := optionalBoolFlag(ctx, "enabled")
	proxied := optionalBoolFlag(ctx, "proxied")
	priority := optionalIntFlag(ctx, "priority")
	register := flagRegister.Get(ctx)
	if t == "" {
		return errors.New("need param --type")
	}
	if err := initConfig(ctx); err != nil {
		return err
	}
	fmt.Println("actionAdd", domain, t, value)
	client, e := obtainClient(register, domain)
	if e != nil {
		return e
	}
	return client.AddRecord(dns.AddRecordParams{
		Domain:   domain,
		Type:     t,
		Value:    value,
		TTL:      ttl,
		Enabled:  enabled,
		Proxied:  proxied,
		Priority: priority,
	})
}
