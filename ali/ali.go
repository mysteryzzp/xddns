package ali

import (
	"fmt"
	"strings"

	"github.com/mysteryzzp/xddns/config"
	"github.com/mysteryzzp/xddns/dns"
)

type DnsAli struct {
	cfg     config.ConfigAli
	domains []dns.Domain
}

func New() *DnsAli {
	rtn := &DnsAli{
		cfg: config.Config.Ali,
	}
	api.AccessSecretId = rtn.cfg.KeyId
	api.AccessSecretKey = rtn.cfg.KeySecret
	api.Region = rtn.cfg.Region
	return rtn
}

func (da *DnsAli) resolve(domain string) (*dns.DomainResolved, error) {
	all, e := da.ListMainDomains()
	if e != nil {
		return nil, e
	}
	for _, d := range all {
		if domain == d.Name || strings.HasSuffix(domain, "."+d.Name) {
			rr := strings.TrimSuffix(domain, d.Name)
			if strings.HasSuffix(rr, ".") {
				rr = rr[0 : len(rr)-1]
			} else if rr == "" {
				rr = "@"
			}
			return &dns.DomainResolved{
				DomainName: d.Name,
				RR:         rr,
			}, nil
		}
	}
	return nil, fmt.Errorf("ali domain %q not found", domain)
}

func (da *DnsAli) ListMainDomains() ([]dns.Domain, error) {
	if da.domains != nil {
		return da.domains, nil
	}
	rtn := make([]dns.Domain, 0)
	page := 1
	for {
		res, e := api.ListMainDomains(page)
		if e != nil {
			return nil, fmt.Errorf("ali list domains (page %d): %w", page, e)
		}
		for _, v := range res.Domains.Domain {
			rtn = append(rtn, dns.Domain{
				Name: v.DomainName,
				Id:   v.DomainId,
			})
		}
		if len(res.Domains.Domain) == 0 || len(rtn) >= int(res.TotalCount) {
			break
		}
		page++
	}
	da.domains = rtn
	return rtn, nil
}

func (da *DnsAli) ListAllRecords(mainDomain string) ([]dns.Record, error) {
	info, e := da.resolve(mainDomain)
	if e != nil {
		return nil, e
	}
	mainDomain = info.DomainName
	var page = 1
	doReq := func(page int) (int64, []dns.Record, error) {
		res, e := api.List(DescribeDomainRecordsReq{
			DomainName: info.DomainName,
			PageNumber: page,
			PageSize:   50,
		})
		if e != nil {
			return 0, nil, fmt.Errorf("ali list records for %s (page %d): %w", info.DomainName, page, e)
		}
		rtn := make([]dns.Record, 0)
		for _, v := range res.DomainRecords.Record {
			fullDomain := ""
			if v.RR == "" || v.RR == "@" {
				fullDomain = mainDomain
			} else {
				fullDomain = v.RR + "." + mainDomain
			}
			rtn = append(rtn, dns.Record{
				Id:      v.RecordId,
				Type:    v.Type,
				Enabled: v.Status == "ENABLE",
				Value:   v.Value,
				Domain:  fullDomain,
				TLT:     v.TTL,
			})
		}
		return res.TotalCount, rtn, nil

	}
	rtn := make([]dns.Record, 0)
	for {
		total, list, e := doReq(page)
		if e != nil {
			return nil, e
		}
		rtn = append(rtn, list...)
		if len(list) == 0 || total <= int64(len(rtn)) {
			return rtn, nil
		}
		page++
	}
}

func (da *DnsAli) QueryRecords(params dns.QueryRecordParams) ([]dns.Record, error) {
	info, e := da.resolve(params.Domain)
	if e != nil {
		return nil, e
	}
	var page = 1
	doReq := func(page int) (int64, []dns.Record, error) {
		res, e := api.ListSub(DescribeSubDomainRecordsReq{
			SubDomain:  params.Domain,
			PageNumber: page,
			PageSize:   50,
			Type:       params.Type,
		})
		if e != nil {
			return 0, nil, fmt.Errorf("ali query records for %s (page %d): %w", params.Domain, page, e)
		}
		rtn := make([]dns.Record, 0)
		for _, v := range res.DomainRecords.Record {
			fullDomain := ""
			if v.RR == "" || v.RR == "@" {
				fullDomain = info.DomainName
			} else {
				fullDomain = v.RR + "." + info.DomainName
			}
			rtn = append(rtn, dns.Record{
				Id:      v.RecordId,
				Type:    v.Type,
				Enabled: v.Status == "ENABLE",
				Value:   v.Value,
				Domain:  fullDomain,
			})
		}
		return res.TotalCount, rtn, nil
	}
	rtn := make([]dns.Record, 0)
	for {
		total, list, e := doReq(page)
		if e != nil {
			return nil, e
		}
		rtn = append(rtn, list...)
		if len(list) == 0 || total <= int64(len(rtn)) {
			return rtn, nil
		}
		page++
	}
}

func (da *DnsAli) AddRecord(params dns.AddRecordParams) error {
	info, e := da.resolve(params.Domain)
	if e != nil {
		return e
	}
	_, e = api.Add(AddDomainRecordReq{
		DomainName: info.DomainName,
		Type:       params.Type,
		RR:         info.RR,
		Value:      params.Value,
		TTL:        params.TTL,
	})
	if e != nil {
		return fmt.Errorf("ali add record %s (type %s): %w", params.Domain, params.Type, e)
	}
	return nil
}

func (da *DnsAli) EditRecord(params dns.EditRecordParams) error {
	info, e := da.resolve(params.Domain)
	if e != nil {
		return e
	}
	exists, e := da.QueryRecords(dns.QueryRecordParams{
		Domain: params.Domain,
		Type:   params.Type,
	})
	if e != nil {
		return e
	}

	if len(exists) == 0 {
		return da.AddRecord(dns.AddRecordParams{
			Domain: params.Domain,
			Type:   params.Type,
			Value:  params.Value,
			TTL:    params.TTL,
		})
	}

	// 保留原记录 Id，直接更新第一条记录，删除多余的重复记录
	_, e = api.Update(UpdateDomainRecordReq{
		RecordId: exists[0].Id,
		RR:       info.RR,
		Type:     params.Type,
		Value:    params.Value,
		TTL:      params.TTL,
	})
	if e != nil {
		return fmt.Errorf("ali update record %s (id %s): %w", params.Domain, exists[0].Id, e)
	}
	for _, record := range exists[1:] {
		_, e := api.Del(DeleteDomainRecordReq{RecordId: record.Id})
		if e != nil {
			return fmt.Errorf("ali delete duplicate record %s (id %s): %w", params.Domain, record.Id, e)
		}
	}
	return nil
}

func (da *DnsAli) DelRecord(params dns.DelRecordParams) error {
	exists, e := da.QueryRecords(dns.QueryRecordParams{
		Domain: params.Domain,
		Type:   params.Type,
	})
	if e != nil {
		return e
	}
	if len(exists) == 0 {
		return nil
	}
	for _, record := range exists {
		_, e := api.Del(DeleteDomainRecordReq{RecordId: record.Id})
		if e != nil {
			return fmt.Errorf("ali delete record %s (id %s): %w", params.Domain, record.Id, e)
		}
	}
	return nil
}
