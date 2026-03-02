package robots

import (
	"bufio"
	"context"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
)

type rule struct {
	allow   bool
	pattern string
	regex   *regexp.Regexp
}

type parsedRobots struct {
	byAgent map[string][]rule
}

type Checker struct {
	userAgent  string
	httpClient *http.Client

	mu    sync.Mutex
	cache map[string]*parsedRobots
}

func NewChecker(userAgent string, timeout time.Duration) *Checker {
	userAgent = strings.TrimSpace(userAgent)
	if userAgent == "" {
		userAgent = "url2doc-bot"
	}
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	return &Checker{
		userAgent: userAgent,
		httpClient: &http.Client{
			Timeout: timeout,
		},
		cache: make(map[string]*parsedRobots),
	}
}

func (c *Checker) Allowed(ctx context.Context, u *url.URL) (bool, error) {
	if u == nil {
		return false, nil
	}
	key := strings.ToLower(u.Scheme + "://" + u.Host)
	parsed, err := c.load(ctx, key, u)
	if err != nil {
		// Fail-open on robots fetch/parse errors.
		return true, err
	}
	return parsed.allowed(c.userAgent, requestPath(u)), nil
}

func (c *Checker) load(ctx context.Context, key string, u *url.URL) (*parsedRobots, error) {
	c.mu.Lock()
	if v, ok := c.cache[key]; ok {
		c.mu.Unlock()
		return v, nil
	}
	c.mu.Unlock()

	robotsURL := &url.URL{
		Scheme: u.Scheme,
		Host:   u.Host,
		Path:   "/robots.txt",
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, robotsURL.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", c.userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var parsed *parsedRobots
	switch resp.StatusCode {
	case http.StatusNotFound:
		parsed = allowAll()
	case http.StatusUnauthorized, http.StatusForbidden:
		parsed = denyAll()
	default:
		if resp.StatusCode >= 400 {
			parsed = allowAll()
		} else {
			parsed = parse(resp.Body)
		}
	}

	c.mu.Lock()
	c.cache[key] = parsed
	c.mu.Unlock()
	return parsed, nil
}

func allowAll() *parsedRobots {
	return &parsedRobots{
		byAgent: map[string][]rule{},
	}
}

func denyAll() *parsedRobots {
	return &parsedRobots{
		byAgent: map[string][]rule{
			"*": {
				{
					allow:   false,
					pattern: "/",
					regex:   compilePattern("/"),
				},
			},
		},
	}
}

func parse(bodyReader interface {
	Read([]byte) (int, error)
}) *parsedRobots {
	byAgent := make(map[string][]rule)

	scanner := bufio.NewScanner(bodyReader)
	currentAgents := []string{}
	sawRuleInGroup := false

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			currentAgents = nil
			sawRuleInGroup = false
			continue
		}
		if idx := strings.Index(line, "#"); idx >= 0 {
			line = strings.TrimSpace(line[:idx])
			if line == "" {
				continue
			}
		}

		key, value, ok := splitDirective(line)
		if !ok {
			continue
		}
		switch key {
		case "user-agent":
			agent := strings.ToLower(strings.TrimSpace(value))
			if agent == "" {
				continue
			}
			if sawRuleInGroup || len(currentAgents) == 0 {
				currentAgents = []string{agent}
				sawRuleInGroup = false
			} else {
				currentAgents = append(currentAgents, agent)
			}
		case "allow", "disallow":
			if len(currentAgents) == 0 {
				continue
			}
			pattern := strings.TrimSpace(value)
			if key == "disallow" && pattern == "" {
				continue
			}
			r := rule{
				allow:   key == "allow",
				pattern: pattern,
				regex:   compilePattern(pattern),
			}
			for _, agent := range currentAgents {
				byAgent[agent] = append(byAgent[agent], r)
			}
			sawRuleInGroup = true
		}
	}

	return &parsedRobots{
		byAgent: byAgent,
	}
}

func splitDirective(line string) (string, string, bool) {
	idx := strings.Index(line, ":")
	if idx <= 0 {
		return "", "", false
	}
	key := strings.ToLower(strings.TrimSpace(line[:idx]))
	value := strings.TrimSpace(line[idx+1:])
	if key == "" {
		return "", "", false
	}
	return key, value, true
}

func (p *parsedRobots) allowed(userAgent string, path string) bool {
	ua := strings.ToLower(userAgent)
	if path == "" {
		path = "/"
	}

	rules := p.pickRules(ua)
	if len(rules) == 0 {
		return true
	}

	bestLen := -1
	bestAllow := true
	for _, r := range rules {
		if !r.matches(path) {
			continue
		}
		l := len(r.pattern)
		if l > bestLen {
			bestLen = l
			bestAllow = r.allow
			continue
		}
		if l == bestLen && r.allow {
			bestAllow = true
		}
	}
	if bestLen == -1 {
		return true
	}
	return bestAllow
}

func (p *parsedRobots) pickRules(userAgent string) []rule {
	specific := make([]rule, 0, 8)
	for agent, rules := range p.byAgent {
		if agent == "*" {
			continue
		}
		if strings.Contains(userAgent, agent) {
			specific = append(specific, rules...)
		}
	}
	if len(specific) > 0 {
		return specific
	}
	return p.byAgent["*"]
}

func requestPath(u *url.URL) string {
	path := u.EscapedPath()
	if path == "" {
		path = "/"
	}
	if u.RawQuery != "" {
		path += "?" + u.RawQuery
	}
	return path
}

func compilePattern(pattern string) *regexp.Regexp {
	if pattern == "" {
		return regexp.MustCompile("^$")
	}
	var b strings.Builder
	b.WriteString("^")
	for _, r := range pattern {
		switch r {
		case '*':
			b.WriteString(".*")
		case '$':
			b.WriteString("$")
		default:
			b.WriteString(regexp.QuoteMeta(string(r)))
		}
	}
	if !strings.Contains(pattern, "$") {
		b.WriteString(".*")
	}
	return regexp.MustCompile(b.String())
}

func (r rule) matches(path string) bool {
	if r.regex == nil {
		return false
	}
	return r.regex.MatchString(path)
}
