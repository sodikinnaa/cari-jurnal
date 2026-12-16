package jurnal

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

// ErrDisallowed dikembalikan bila robots.txt situs melarang halaman diambil.
var ErrDisallowed = errors.New("dilarang oleh robots.txt situs")

// Client adalah klien HTTP yang sopan: membatasi laju per host,
// mengirim User-Agent yang jelas, dan menghormati robots.txt untuk halaman web.
type Client struct {
	HTTP      *http.Client
	UserAgent string
	// PerHost adalah jeda minimum antar-permintaan ke host yang sama.
	PerHost time.Duration
	// MaxBody adalah batas ukuran respons (byte).
	MaxBody int64

	mu       sync.Mutex
	limiters map[string]*rate.Limiter
	robots   map[string]*robotsRules
}

// NewClient membuat klien dengan nilai bawaan yang aman.
func NewClient(userAgent string) *Client {
	if userAgent == "" {
		userAgent = "CariJurnal/0.1 (+https://github.com/sodikinnaa/cari-jurnal)"
	}
	return &Client{
		HTTP:      &http.Client{Timeout: 30 * time.Second},
		UserAgent: userAgent,
		PerHost:   time.Second,
		MaxBody:   10 << 20,
		limiters:  map[string]*rate.Limiter{},
		robots:    map[string]*robotsRules{},
	}
}

func (c *Client) limiter(host string) *rate.Limiter {
	c.mu.Lock()
	defer c.mu.Unlock()
	l, ok := c.limiters[host]
	if !ok {
		every := c.PerHost
		if every <= 0 {
			every = time.Second
		}
		l = rate.NewLimiter(rate.Every(every), 1)
		c.limiters[host] = l
	}
	return l
}

// Get mengambil URL API (tanpa cek robots.txt; API memang disediakan untuk mesin).
func (c *Client) Get(ctx context.Context, rawURL string, header map[string]string) ([]byte, error) {
	return c.do(ctx, rawURL, header, c.MaxBody)
}

// GetPage mengambil halaman web biasa setelah memastikan robots.txt mengizinkannya.
func (c *Client) GetPage(ctx context.Context, rawURL string) ([]byte, error) {
	ok, err := c.Allowed(ctx, rawURL)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrDisallowed
	}
	return c.do(ctx, rawURL, nil, c.MaxBody)
}

// Stream mengambil URL dan mengembalikan body untuk dibaca bertahap (dipakai pengunduh PDF).
func (c *Client) Stream(ctx context.Context, rawURL string) (*http.Response, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}
	if err := c.limiter(u.Host).Wait(ctx); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", c.UserAgent)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, &StatusError{Host: u.Host, Code: resp.StatusCode}
	}
	return resp, nil
}

func (c *Client) do(ctx context.Context, rawURL string, header map[string]string, max int64) ([]byte, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}
	for attempt := 0; attempt < 3; attempt++ {
		if err := c.limiter(u.Host).Wait(ctx); err != nil {
			return nil, err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", c.UserAgent)
		req.Header.Set("Accept", "application/json, text/html;q=0.9, */*;q=0.5")
		for k, v := range header {
			req.Header.Set(k, v)
		}
		resp, err := c.HTTP.Do(req)
		if err != nil {
			return nil, err
		}
		body, err := io.ReadAll(io.LimitReader(resp.Body, max))
		resp.Body.Close()
		if err != nil {
			return nil, err
		}
		switch {
		case resp.StatusCode == http.StatusOK:
			return body, nil
		case resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500:
			// Mundur sebentar lalu coba lagi dengan laju lebih pelan.
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(time.Duration(attempt+1) * 3 * time.Second):
			}
			continue
		default:
			return nil, &StatusError{Host: u.Host, Code: resp.StatusCode}
		}
	}
	return nil, fmt.Errorf("%s: terlalu banyak permintaan, coba lagi nanti", u.Host)
}

// StatusError: server menjawab dengan kode selain 200.
type StatusError struct {
	Host string
	Code int
}

func (e *StatusError) Error() string { return fmt.Sprintf("%s: status %d", e.Host, e.Code) }

// Blocked bernilai true bila galat menunjukkan situs menolak akses
// otomatis (403) atau sedang membatasi (429). Mesin lalu berhenti memakai
// situs itu, bukan mencoba menembusnya.
func Blocked(err error) bool {
	var se *StatusError
	if errors.As(err, &se) {
		return se.Code == http.StatusForbidden || se.Code == http.StatusTooManyRequests
	}
	return false
}

// Allowed memeriksa robots.txt untuk URL tersebut (aturan User-agent: *).
// Bila robots.txt tidak bisa diambil, halaman dianggap boleh (sesuai konvensi umum).
func (c *Client) Allowed(ctx context.Context, rawURL string) (bool, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return false, err
	}
	key := u.Scheme + "://" + u.Host
	c.mu.Lock()
	rules, ok := c.robots[key]
	c.mu.Unlock()
	if !ok {
		body, err := c.do(ctx, key+"/robots.txt", nil, 512<<10)
		if err != nil {
			rules = &robotsRules{}
		} else {
			rules = parseRobots(string(body), c.UserAgent)
		}
		c.mu.Lock()
		c.robots[key] = rules
		c.mu.Unlock()
	}
	path := u.EscapedPath()
	if u.RawQuery != "" {
		path += "?" + u.RawQuery
	}
	return rules.allowed(path), nil
}

type robotsRules struct {
	allow    []string
	disallow []string
}

// parseRobots membaca aturan untuk agen kita (nama produk) atau "*".
func parseRobots(body, userAgent string) *robotsRules {
	product := strings.ToLower(strings.SplitN(userAgent, "/", 2)[0])
	groups := map[string]*robotsRules{}
	var current []string
	lastWasAgent := false
	sc := bufio.NewScanner(strings.NewReader(body))
	for sc.Scan() {
		line := sc.Text()
		if i := strings.Index(line, "#"); i >= 0 {
			line = line[:i]
		}
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		k = strings.ToLower(strings.TrimSpace(k))
		v = strings.TrimSpace(v)
		switch k {
		case "user-agent":
			if !lastWasAgent {
				current = nil
			}
			agent := strings.ToLower(v)
			current = append(current, agent)
			if groups[agent] == nil {
				groups[agent] = &robotsRules{}
			}
			lastWasAgent = true
		case "allow", "disallow":
			lastWasAgent = false
			for _, a := range current {
				if k == "allow" {
					groups[a].allow = append(groups[a].allow, v)
				} else if v != "" {
					groups[a].disallow = append(groups[a].disallow, v)
				}
			}
		default:
			lastWasAgent = false
		}
	}
	if g, ok := groups[product]; ok {
		return g
	}
	if g, ok := groups["*"]; ok {
		return g
	}
	return &robotsRules{}
}

// allowed memakai aturan "awalan terpanjang menang", Allow menang saat seri.
func (r *robotsRules) allowed(path string) bool {
	best, allow := -1, true
	match := func(rule string) bool {
		rule = strings.TrimSuffix(rule, "$")
		if strings.Contains(rule, "*") {
			parts := strings.Split(rule, "*")
			pos := 0
			for i, p := range parts {
				idx := strings.Index(path[pos:], p)
				if idx < 0 || (i == 0 && idx != 0) {
					return false
				}
				pos += idx + len(p)
			}
			return true
		}
		return strings.HasPrefix(path, rule)
	}
	for _, d := range r.disallow {
		if match(d) && len(d) > best {
			best, allow = len(d), false
		}
	}
	for _, a := range r.allow {
		if a != "" && match(a) && len(a) >= best {
			best, allow = len(a), true
		}
	}
	return allow
}
