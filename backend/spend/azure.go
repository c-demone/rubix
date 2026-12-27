package spend

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// charge is one resource's cost on one day.
type charge struct {
	date     time.Time
	resource string
	amount   float64
}

const (
	apiVersion = "2025-03-01"
	maxPages   = 40
)

var client = &http.Client{Timeout: 60 * time.Second}

// azureError is an answer other than 200.
type azureError struct {
	status  int
	message string
	retry   string // seconds Azure asks to wait
}

func (e *azureError) Error() string { return e.message }

func denied(err error) bool {
	var a *azureError
	return errors.As(err, &a) && (a.status == http.StatusForbidden || a.status == http.StatusUnauthorized)
}

// explain turns Azure's refusal into something a person can act on.
func explain(err error) string {
	var a *azureError
	if !errors.As(err, &a) {
		return "Couldn't reach Azure for costs: " + err.Error()
	}
	switch {
	case denied(err):
		return "This sign-in isn't allowed to read costs. Ask for the Cost Management Reader role on the subscription, or on the diagram's resource groups."
	case a.status == http.StatusTooManyRequests:
		if a.retry != "" {
			return "Azure limits how often costs can be read. Try again in " + a.retry + " seconds."
		}
		return "Azure limits how often costs can be read. Try again in a minute."
	}
	return "Azure couldn't give the costs: " + a.message
}

var idPattern = regexp.MustCompile(`^[A-Za-z0-9-]{1,64}$`)

// safeID: a subscription ID that can go in a URL as it is.
func safeID(s string) bool { return idPattern.MatchString(s) }

// ask reads the daily cost of every resource in the groups. It asks at the
// subscription first, which also knows groups that have since been deleted,
// and falls back to each group for people who may only see those.
func (s *Service) ask(ctx context.Context, token, sub string, groups []string, from, to time.Time) (answer, error) {
	scope := "/subscriptions/" + sub
	out, currency, err := s.query(ctx, token, scope, groups, from, to)
	if !denied(err) {
		return answer{charges: out, currency: currency}, err
	}
	refused, answered := err, false
	var a answer
	for _, g := range groups {
		c, cur, err := s.query(ctx, token, scope+"/resourceGroups/"+url.PathEscape(g), nil, from, to)
		var e *azureError
		switch {
		case denied(err), errors.As(err, &e) && e.status == http.StatusNotFound:
			a.unread = append(a.unread, g) // not theirs to see, or deleted
			continue
		case err != nil:
			return answer{}, err
		case a.currency != "" && cur != "" && cur != a.currency:
			return answer{}, fmt.Errorf("charges come in both %s and %s", a.currency, cur)
		}
		answered = true
		a.charges = append(a.charges, c...)
		if cur != "" {
			a.currency = cur
		}
	}
	if !answered {
		return answer{}, refused
	}
	return a, nil
}

type column struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

func (s *Service) query(ctx context.Context, token, scope string, groups []string, from, to time.Time) ([]charge, string, error) {
	dataset := map[string]any{
		"granularity": "Daily",
		"aggregation": map[string]any{"totalCost": map[string]string{"name": "PreTaxCost", "function": "Sum"}},
		"grouping":    []map[string]string{{"type": "Dimension", "name": "ResourceId"}},
	}
	if len(groups) > 0 {
		dataset["filter"] = map[string]any{"dimensions": map[string]any{"name": "ResourceGroupName", "operator": "In", "values": groups}}
	}
	body, err := json.Marshal(map[string]any{
		"type": "ActualCost", "timeframe": "Custom",
		"timePeriod": map[string]string{"from": from.Format(time.RFC3339), "to": to.Format(time.RFC3339)},
		"dataset":    dataset,
	})
	if err != nil {
		return nil, "", err
	}
	base := s.BaseURL
	if base == "" {
		base = "https://management.azure.com"
	}
	next := base + scope + "/providers/Microsoft.CostManagement/query?api-version=" + apiVersion
	var out []charge
	currency := ""
	for i := 0; next != ""; i++ {
		if i == maxPages {
			return nil, "", errors.New("the answer is too long; a total would be wrong")
		}
		if !strings.HasPrefix(next, base+"/") {
			return nil, "", fmt.Errorf("unexpected next page %q", next) // never send the token anywhere else
		}
		var page struct {
			Properties struct {
				NextLink string              `json:"nextLink"`
				Columns  []column            `json:"columns"`
				Rows     [][]json.RawMessage `json:"rows"`
			} `json:"properties"`
		}
		if err := post(ctx, next, token, body, &page); err != nil {
			return nil, "", err
		}
		charges, cur, err := readRows(page.Properties.Columns, page.Properties.Rows)
		if err != nil {
			return nil, "", err
		}
		if cur != "" {
			if currency != "" && cur != currency {
				return nil, "", fmt.Errorf("charges come in both %s and %s", currency, cur)
			}
			currency = cur
		}
		out = append(out, charges...)
		next = page.Properties.NextLink
	}
	return out, currency, nil
}

func post(ctx context.Context, u, token string, body []byte, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return err
	}
	switch resp.StatusCode {
	case http.StatusOK:
		return json.Unmarshal(b, out)
	case http.StatusNoContent:
		return nil // nothing billed
	}
	var e struct {
		Error struct{ Code, Message string } `json:"error"`
	}
	_ = json.Unmarshal(b, &e)
	if e.Error.Message == "" {
		e.Error.Message = "it answered " + resp.Status
	}
	retry := ""
	for k, v := range resp.Header { // the wait has a different name per limit
		if strings.HasSuffix(strings.ToLower(k), "retry-after") && len(v) > 0 {
			if n, err := strconv.Atoi(v[0]); err == nil && n > 0 {
				retry = v[0]
			}
		}
	}
	return &azureError{status: resp.StatusCode, message: e.Error.Message, retry: retry}
}

// readRows reads a page by its column names; their order isn't promised.
func readRows(cols []column, rows [][]json.RawMessage) ([]charge, string, error) {
	at := map[string]int{}
	for i, c := range cols {
		at[strings.ToLower(c.Name)] = i
	}
	cost, okCost := at["pretaxcost"]
	if !okCost {
		cost, okCost = at["totalcost"]
	}
	date, okDate := at["usagedate"]
	res, okRes := at["resourceid"]
	if len(rows) == 0 {
		return nil, "", nil
	}
	if !okCost || !okDate || !okRes {
		return nil, "", errors.New("Azure's answer has no cost, date or resource column")
	}
	cur, hasCur := at["currency"]
	currency := ""
	out := make([]charge, 0, len(rows))
	for _, r := range rows {
		if len(r) != len(cols) {
			return nil, "", errors.New("a row in Azure's answer has missing columns")
		}
		var c charge
		if err := json.Unmarshal(r[cost], &c.amount); err != nil {
			return nil, "", fmt.Errorf("reading a cost: %w", err)
		}
		d, err := time.Parse("20060102", strings.Trim(string(r[date]), `"`))
		if err != nil {
			return nil, "", fmt.Errorf("reading a date: %w", err)
		}
		c.date = d
		_ = json.Unmarshal(r[res], &c.resource)
		if hasCur {
			v := ""
			_ = json.Unmarshal(r[cur], &v)
			if currency != "" && v != "" && v != currency {
				return nil, "", fmt.Errorf("charges come in both %s and %s", currency, v)
			}
			if v != "" {
				currency = v
			}
		}
		out = append(out, c)
	}
	return out, currency, nil
}
