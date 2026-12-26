package main

import (
	"errors"
	"fmt"

	"github.com/mysteryzzp/xddns/dns"

	"github.com/urfave/cli/v2"
)

func cmdSetAction(ctx *cli.Context) error {
	domain := flagDomain.Get(ctx)
	t := flagRecordType.Get(ctx)
	value := flagValue.Get(ctx)
	tlt := flagTTL.Get(ctx)
	register := flagRegister.Get(ctx)
	if t == "" {
		return errors.New("need param --type")
	}
	if err := initConfig(ctx); err != nil {
		return err
	}
	fmt.Println("actionSet", domain, t, value)
	client, e := obtainClient(register, domain)
	if e != nil {
		return e
	}
	return client.EditRecord(dns.EditRecordParams{
		Domain: domain,
		Type:   t,
		Value:  value,
		TTL:    tlt,
	})
}

var cmdSet = &cli.Command{
	Name:  "set",
	Usage: "set dns record",
	Flags: []cli.Flag{
		flagDomain,
		flagRecordType,
		flagValue,
		flagTTL,
		flagRegister,
	},
	Action: cmdSetAction,
}
