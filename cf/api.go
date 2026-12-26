package cf

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/mysteryzzp/xddns/logger"
)

var httpClient = &http.Client{Timeout: 15 * time.Second}

type apiErrorItem struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type apiResult struct {
	Success bool           `json:"success"`
	Errors  []apiErrorItem `json:"errors"`
}

func (r apiResult) err(action string) error {
	if r.Success {
		return nil
	}
	if len(r.Errors) == 0 {
		return fmt.Errorf("cloudflare %s failed: no error detail returned", action)
	}
	msgs := make([]string, 0, len(r.Errors))
	for _, item := range r.Errors {
		if item.Message == "" {
			msgs = append(msgs, fmt.Sprintf("code=%d", item.Code))
			continue
		}
		msgs = append(msgs, fmt.Sprintf("%s (code=%d)", item.Message, item.Code))
	}
	return fmt.Errorf("cloudflare %s failed: %s", action, strings.Join(msgs, "; "))
}

var _CF_API = "https://api.cloudflare.com/client/v4"

type _API struct {
	Token string
}

var api = _API{}

type ApiListParams struct {
	Zone    string
	Name    string
	Page    int
	PerPage int
	Type    string
}

type ApiListRes struct {
	Result     []Record
	ResultInfo ResultInfo `json:"result_info"`
}

type ResultInfo struct {
	Count      int
	Page       int
	PerPage    int `json:"per_page"`
	TotalCount int `json:"total_count"`
}

type Record struct {
	Content string
	Name    string
	Type    string
	ID      string
	TTL     int
	Proxied bool
}

type CreateParams struct {
	Zone    string `json:"-"`
	Content string `json:"content"`
	Name    string `json:"name"`
	Type    string `json:"type"`
	Proxied bool   `json:"proxied"`
	TTL     *int   `json:"ttl,omitempty"`
}

type UpdateParams struct {
	Zone     string `json:"-"`
	RecordID string `json:"-"`
	Content  string `json:"content,omitempty"`
	Name     string `json:"name,omitempty"`
	Proxied  *bool  `json:"proxied,omitempty"`
	Type     string `json:"type,omitempty"`
	TTL      *int   `json:"ttl,omitempty"`
}

type Zone struct {
	Id   string
	Name string
}

type ZonesRes struct {
	Success    bool
	ResultInfo ResultInfo `json:"result_info"`
	Result     []Zone
}

func (api *_API) get(p string, params map[string]string, result any) error {
	var requestUrl = fmt.Sprintf("%s%s", _CF_API, p)
	if len(params) > 0 {
		requestUrl = requestUrl + "?"
		for k, v := range params {
			requestUrl = requestUrl + url.QueryEscape(k) + "=" + url.QueryEscape(v) + "&"
		}
	}
	req, err := http.NewRequest(http.MethodGet, requestUrl, nil)
	if err != nil {
		return fmt.Errorf("create cloudflare GET request %s: %w", p, err)
	}
	req.Method = http.MethodGet
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+api.Token)
	logger.Debugf("cloudflare request method=GET url=%s", requestUrl)
	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("send cloudflare GET request %s: %w", p, err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read cloudflare GET %s response: %w", p, err)
	}

	logger.Debugf("cloudflare response method=GET url=%s status=%s body=%s", p, resp.Status, string(data))
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("cloudflare GET %s failed: HTTP %d: %s", p, resp.StatusCode, strings.TrimSpace(string(data)))
	}
	if err := json.Unmarshal(data, result); err != nil {
		return fmt.Errorf("decode cloudflare GET %s response: %w", p, err)
	}
	return nil
}

func (api *_API) post(p string, method string, body any, result any) error {
	var requestUrl = fmt.Sprintf("%s%s", _CF_API, p)
	var data []byte
	var err error
	if body != nil {
		data, err = json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshal cloudflare %s %s request: %w", method, p, err)
		}
	}
	var ioBody io.Reader
	if data != nil {
		ioBody = bytes.NewReader(data)
	}
	req, err := http.NewRequest(method, requestUrl, ioBody)
	if err != nil {
		return fmt.Errorf("create cloudflare %s %s request: %w", method, p, err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+api.Token)
	logger.Debugf("cloudflare request method=%s url=%s", method, requestUrl)
	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("send cloudflare %s %s request: %w", method, p, err)
	}
	defer resp.Body.Close()
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read cloudflare %s %s response: %w", method, p, err)
	}

	logger.Debugf("cloudflare response method=%s url=%s status=%s body=%s", method, p, resp.Status, string(bodyBytes))
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("cloudflare %s %s failed: HTTP %d: %s", method, p, resp.StatusCode, strings.TrimSpace(string(bodyBytes)))
	}
	if err := json.Unmarshal(bodyBytes, result); err != nil {
		return fmt.Errorf("decode cloudflare %s %s response: %w", method, p, err)
	}
	return nil
}

func (api *_API) ListZones(page int) (*ZonesRes, error) {
	rtn := &ZonesRes{}
	params := map[string]string{
		"per_page": "50",
	}
	if page > 0 {
		params["page"] = strconv.Itoa(page)
	}
	var e = api.get("/zones", params, rtn)
	return rtn, e
}

func (api *_API) List(params ApiListParams) (*ApiListRes, error) {
	rtn := &ApiListRes{}
	m := make(map[string]string)
	if params.Name != "" {
		m["name"] = params.Name
	}
	if params.Page != 0 {
		m["page"] = strconv.Itoa(params.Page)
	}
	if params.PerPage != 0 {
		m["per_page"] = strconv.Itoa(params.PerPage)
	}
	if params.Type != "" {
		m["type"] = params.Type
	}
	e := api.get(fmt.Sprintf("/zones/%s/dns_records", params.Zone), m, rtn)
	if e != nil {
		return nil, e
	}
	return rtn, nil
}

func (api *_API) Create(params CreateParams) error {
	var u = fmt.Sprintf("/zones/%s/dns_records", params.Zone)
	var result apiResult
	if err := api.post(u, http.MethodPost, params, &result); err != nil {
		return fmt.Errorf("cloudflare create record %s: %w", params.Name, err)
	}
	return result.err("create record " + params.Name)
}

func (api *_API) Update(params UpdateParams) error {
	logger.Debugf("cf.Update zone=%s recordId=%s name=%s type=%s", params.Zone, params.RecordID, params.Name, params.Type)
	var u = fmt.Sprintf("/zones/%s/dns_records/%s", params.Zone, params.RecordID)
	var result apiResult
	if err := api.post(u, http.MethodPatch, params, &result); err != nil {
		return fmt.Errorf("cloudflare update record %s: %w", params.RecordID, err)
	}
	return result.err("update record " + params.RecordID)
}

func (api *_API) Delete(zone string, recordID string) error {
	var u = fmt.Sprintf("/zones/%s/dns_records/%s", zone, recordID)
	var result apiResult
	if err := api.post(u, http.MethodDelete, nil, &result); err != nil {
		return fmt.Errorf("cloudflare delete record %s: %w", recordID, err)
	}
	return result.err("delete record " + recordID)
}
