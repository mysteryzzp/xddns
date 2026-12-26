package cf

import (
	"context"
	"fmt"
	"strings"

	"github.com/mysteryzzp/xddns/config"
	"github.com/mysteryzzp/xddns/dns"
	"github.com/mysteryzzp/xddns/logger"
)

type DnsCloudFlare struct {
	ctx     context.Context
	cfg     config.ConfigCloudFlare
	domains []dns.Domain
}

func New() *DnsCloudFlare {
	api.Token = config.Config.CloudFlare.Token
	return &DnsCloudFlare{
		cfg: config.Config.CloudFlare,
		ctx: context.Background(),
	}
}

func (cf *DnsCloudFlare) resolve(domain string) (*dns.DomainResolved, error) {
	all, e := cf.ListMainDomains()
	if e != nil {
		return nil, e
	}
	normalized := dns.NormalizeDomain(domain)
	for _, v := range all {
		name := dns.NormalizeDomain(v.Name)
		if normalized == name || strings.HasSuffix(normalized, "."+name) {
			rr := strings.TrimSuffix(normalized, name)
			if strings.HasSuffix(rr, ".") {
				rr = rr[0 : len(rr)-1]
			} else if rr == "" {
				rr = "@"
			}
			info := &dns.DomainResolved{
				DomainName: v.Id,
				RR:         rr,
			}
			return info, nil

		}
	}
	return nil, fmt.Errorf("cloudflare domain %q not found", domain)
}

// pageDone reports whether pagination should stop.
// It prefers total_count, and falls back to comparing the current page size
// against the requested per-page size when total_count is unavailable.
func pageDone(pageLen int, info ResultInfo, total int, perPage int) bool {
	if pageLen == 0 {
		return true
	}
	if info.TotalCount > 0 {
		return total >= info.TotalCount
	}
	if info.PerPage > 0 {
		perPage = info.PerPage
	}
	return pageLen < perPage
}

func (cf *DnsCloudFlare) ListMainDomains() ([]dns.Domain, error) {
	if cf.domains != nil {
		return cf.domains, nil
	}
	rtn := make([]dns.Domain, 0)
	page := 1
	for {
		res, e := api.ListZones(page)
		if e != nil {
			return nil, fmt.Errorf("cloudflare list zones (page %d): %w", page, e)
		}
		for _, v := range res.Result {
			rtn = append(rtn, dns.Domain{
				Name: v.Name,
				Id:   v.Id,
			})
		}
		if pageDone(len(res.Result), res.ResultInfo, len(rtn), 50) {
			break
		}
		page++
	}
	cf.domains = rtn
	return rtn, nil
}

func (cf *DnsCloudFlare) ListAllRecords(domain string) ([]dns.Record, error) {
	logger.Debugf("cf.ListAllRecords domain=%s", domain)
	info, e := cf.resolve(domain)
	if e != nil {
		return nil, fmt.Errorf("cloudflare list all records for %s: %w", domain, e)
	}
	rtn := make([]dns.Record, 0)
	page := 1
	for {
		res, e := api.List(ApiListParams{
			Zone:    info.DomainName,
			Page:    page,
			PerPage: 100,
		})
		if e != nil {
			return nil, fmt.Errorf("cloudflare list records for %s (page %d): %w", domain, page, e)
		}
		for _, v := range res.Result {
			rtn = append(rtn, dns.Record{
				Id:      v.ID,
				Domain:  v.Name,
				Type:    string(v.Type),
				Value:   v.Content,
				Enabled: true,
				Proxied: v.Proxied,
				TTL:     v.TTL,
			})
		}
		if pageDone(len(res.Result), res.ResultInfo, len(rtn), 100) {
			break
		}
		page++
	}
	return rtn, nil
}

func (cf *DnsCloudFlare) QueryRecords(params dns.QueryRecordParams) ([]dns.Record, error) {
	logger.Debugf("cf.QueryRecords domain=%s type=%s", params.Domain, params.Type)
	domain := dns.NormalizeDomain(params.Domain)
	info, e := cf.resolve(domain)
	if e != nil {
		return nil, fmt.Errorf("cloudflare query records for %s: %w", domain, e)
	}
	rtn := make([]dns.Record, 0)
	page := 1
	for {
		res, e := api.List(ApiListParams{
			Zone:    info.DomainName,
			Type:    params.Type,
			Name:    domain,
			Page:    page,
			PerPage: 100,
		})
		if e != nil {
			return nil, fmt.Errorf("cloudflare query records for %s (page %d): %w", domain, page, e)
		}
		for _, v := range res.Result {
			rtn = append(rtn, dns.Record{
				Id:      v.ID,
				Domain:  v.Name,
				Type:    string(v.Type),
				Value:   v.Content,
				Enabled: true,
				Proxied: v.Proxied,
				TTL:     v.TTL,
			})
		}
		if pageDone(len(res.Result), res.ResultInfo, len(rtn), 100) {
			break
		}
		page++
	}
	return rtn, nil
}

func validateCFTTL(ttl int, proxied bool) error {
	if ttl <= 0 {
		return fmt.Errorf("%w: ttl must be positive, got %d", dns.ErrInvalidField, ttl)
	}
	if proxied && ttl != 1 {
		return fmt.Errorf("%w: proxied records require ttl=1, got %d", dns.ErrInvalidField, ttl)
	}
	if !proxied && ttl != 1 && (ttl < 60 || ttl > 86400) {
		return fmt.Errorf("%w: ttl must be 1 (auto) or between 60 and 86400, got %d", dns.ErrInvalidField, ttl)
	}
	return nil
}

func (cf *DnsCloudFlare) AddRecord(params dns.AddRecordParams) error {
	logger.Debugf("cf.AddRecord domain=%s type=%s", params.Domain, params.Type)
	if params.Enabled != nil {
		return fmt.Errorf("cloudflare add record %s: %w: enabled", params.Domain, dns.ErrUnsupportedField)
	}
	if params.Priority != nil {
		return fmt.Errorf("cloudflare add record %s: %w: priority", params.Domain, dns.ErrUnsupportedField)
	}
	domain := dns.NormalizeDomain(params.Domain)
	info, e := cf.resolve(domain)
	if e != nil {
		return fmt.Errorf("cloudflare add record %s: %w", domain, e)
	}
	proxied := false
	if params.Proxied != nil {
		proxied = *params.Proxied
	}
	if params.TTL != nil {
		if err := validateCFTTL(*params.TTL, proxied); err != nil {
			return fmt.Errorf("cloudflare add record %s: %w", domain, err)
		}
	}
	args := CreateParams{
		Zone:    info.DomainName,
		Content: params.Value,
		Name:    domain,
		Type:    params.Type,
		Proxied: proxied,
		TTL:     params.TTL,
	}
	if e := api.Create(args); e != nil {
		return e
	}
	return nil
}

func (cf *DnsCloudFlare) EditRecord(params dns.EditRecordParams) error {
	logger.Debugf("cf.EditRecord domain=%s type=%s", params.Domain, params.Type)
	if params.Enabled != nil {
		return fmt.Errorf("cloudflare edit record %s: %w: enabled", params.Domain, dns.ErrUnsupportedField)
	}
	if params.Priority != nil {
		return fmt.Errorf("cloudflare edit record %s: %w: priority", params.Domain, dns.ErrUnsupportedField)
	}
	domain := dns.NormalizeDomain(params.Domain)
	info, e := cf.resolve(domain)
	if e != nil {
		return fmt.Errorf("cloudflare edit record %s: %w", domain, e)
	}
	exist, e := cf.QueryRecords(dns.QueryRecordParams{
		Domain: domain,
		Type:   params.Type,
	})
	if e != nil {
		return fmt.Errorf("cloudflare edit record %s: %w", domain, e)
	}
	if len(exist) == 0 {
		return cf.AddRecord(dns.AddRecordParams{
			Domain:   domain,
			Type:     params.Type,
			Value:    params.Value,
			TTL:      params.TTL,
			Proxied:  params.Proxied,
			Priority: params.Priority,
		})
	}
	first := exist[0]
	proxied := first.Proxied
	if params.Proxied != nil {
		proxied = *params.Proxied
	}
	ttl := first.TTL
	if params.TTL != nil {
		ttl = *params.TTL
	}
	if err := validateCFTTL(ttl, proxied); err != nil {
		return fmt.Errorf("cloudflare edit record %s: %w", domain, err)
	}
	if first.Value == params.Value && first.Proxied == proxied && first.TTL == ttl {
		return nil
	}
	args := UpdateParams{
		Zone:     info.DomainName,
		RecordID: first.Id,
		Name:     domain,
		Type:     params.Type,
		Content:  params.Value,
		Proxied:  &proxied,
		TTL:      &ttl,
	}
	if e := api.Update(args); e != nil {
		return e
	}
	return nil
}

func (cf *DnsCloudFlare) DelRecord(params dns.DelRecordParams) error {
	logger.Debugf("cf.DelRecord domain=%s type=%s", params.Domain, params.Type)
	exist, e := cf.QueryRecords(dns.QueryRecordParams{
		Domain: params.Domain,
		Type:   params.Type,
	})
	if e != nil {
		return fmt.Errorf("cloudflare delete records for %s: %w", params.Domain, e)
	}
	if len(exist) == 0 {
		return nil
	}
	for _, v := range exist {
		info, e := cf.resolve(v.Domain)
		if e != nil {
			return fmt.Errorf("cloudflare delete record %s (id %s): %w", v.Domain, v.Id, e)
		}
		if e := api.Delete(info.DomainName, v.Id); e != nil {
			return fmt.Errorf("cloudflare delete record %s (id %s): %w", v.Domain, v.Id, e)
		}
	}
	return nil
}
