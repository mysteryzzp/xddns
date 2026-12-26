package dns

import (
	"errors"
	"strings"
)

const RECORD_TYPE_A = "A"
const RECORD_TYPE_AAAA = "AAAA"
const RECORD_TYPE_CNAME = "CNAME"
const RECORD_TYPE_TXT = "TXT"

// ErrUnsupportedField 表示当前服务商不支持修改某个记录字段。
var ErrUnsupportedField = errors.New("unsupported record field")

// ErrInvalidField 表示传入的记录字段值不合法。
var ErrInvalidField = errors.New("invalid record field")

// NormalizeDomain 将域名规范化为小写并去除末尾的点。
func NormalizeDomain(domain string) string {
	domain = strings.TrimSpace(domain)
	domain = strings.TrimSuffix(domain, ".")
	return strings.ToLower(domain)
}

type DomainResolved struct {
	// ali: 主域名(veikr.com)，   cloudflare: zoneid
	DomainName string
	RR         string
}

type Record struct {
	Id       string
	Domain   string
	Type     string
	Value    string
	Enabled  bool
	Proxied  bool
	TTL      int
	Priority int
	Weight   int
}

type QueryRecordParams struct {
	Domain string
	Type   string
}

type AddRecordParams struct {
	Domain string
	Type   string
	Value  string
	TTL    *int
	// Enabled 仅用于读取记录状态，当前不支持在新增/修改时设置，传入将返回 ErrUnsupportedField。
	Enabled  *bool
	Proxied  *bool
	Priority *int
}

type DelRecordParams struct {
	Domain string
	Type   string
}

type EditRecordParams struct {
	Domain string
	Type   string
	Value  string
	TTL    *int
	// Enabled 仅用于读取记录状态，当前不支持在新增/修改时设置，传入将返回 ErrUnsupportedField。
	Enabled  *bool
	Proxied  *bool
	Priority *int
}

type Domain struct {
	Name string
	Id   string
}

type IDns interface {
	ListMainDomains() ([]Domain, error)
	ListAllRecords(domain string) ([]Record, error)
	QueryRecords(params QueryRecordParams) ([]Record, error)
	AddRecord(params AddRecordParams) error
	EditRecord(params EditRecordParams) error
	DelRecord(params DelRecordParams) error
}
