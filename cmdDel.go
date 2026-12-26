package main

import (
	"errors"
	"fmt"

	"github.com/mysteryzzp/xddns/dns"

	"github.com/urfave/cli/v2"
)

func cmdDelAction(ctx *cli.Context) error {
	register := flagRegister.Get(ctx)
	domain := flagDomain.Get(ctx)
	t := flagRecordType.Get(ctx)
	all := flagAll.Get(ctx)
	if t == "" && !all {
		return errors.New("need param --type (or use --all to delete all record types)")
	}
	if t != "" && all {
		return errors.New("--type and --all cannot be used together")
	}
	if err := initConfig(ctx); err != nil {
		return err
	}
	fmt.Println("delAction", domain, t)
	client, e := obtainClient(register, domain)
	if e != nil {
		return e
	}
	return client.DelRecord(dns.DelRecordParams{
		Domain: domain,
		Type:   t,
	})
}

var cmdDel = &cli.Command{
	Name:  "del",
	Usage: "del dns records",
	Flags: []cli.Flag{
		flagDomain,
		flagRecordType,
		flagAll,
		flagRegister,
	},
	Action: cmdDelAction,
}
