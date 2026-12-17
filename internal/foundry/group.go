package foundry

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	maxConcurrentAccountRefreshes = 4
	maxGroupAccounts              = 256
)

// cachedGroup is the last successfully listed set of chat-capable accounts.
type cachedGroup struct {
	IDs       []string  `json:"ids"`
	UpdatedAt time.Time `json:"updated_at"`
}

// groupOf returns the lowercase "/subscriptions/<id>/resourcegroups/<name>"
// prefix of a canonical account resource ID.
func groupOf(resource string) string {
	return strings.Join(strings.Split(resource, "/")[:5], "/")
}

func (c *Client) groups() []string {
	var groups []string
	for _, resource := range c.resources() {
		if group := groupOf(resource); !slices.Contains(groups, group) {
			groups = append(groups, group)
		}
	}
	return groups
}

// refreshGroups lists the accounts of each configured resource group and
// refreshes those not configured explicitly. A failed listing (typically no
// Reader on the group) keeps the previously listed accounts and records a
// warning instead of failing the refresh.
func (c *Client) refreshGroups(ctx context.Context) []error {
	var failures []error
	explicit := c.resources()
	var targets []string
	for _, group := range c.groups() {
		listCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
		ids, err := c.listGroupAccounts(listCtx, group)
		cancel()
		if saveErr := c.persistGroup(ctx, group, ids, err); saveErr != nil {
			failures = append(failures, saveErr)
		}
		if err != nil {
			settings, getErr := c.cache.GetSettings(ctx)
			if getErr != nil {
				continue
			}
			ids = c.cachedAccountsOf(settings, group)
		}
		for _, id := range ids {
			if !slices.Contains(explicit, id) && !slices.Contains(targets, id) {
				targets = append(targets, id)
			}
		}
	}
	sort.Strings(targets)
	var mu sync.Mutex
	jobs := make(chan string, len(targets))
	for _, id := range targets {
		jobs <- id
	}
	close(jobs)
	var workers sync.WaitGroup
	for range min(maxConcurrentAccountRefreshes, len(targets)) {
		workers.Go(func() {
			for resource := range jobs {
				accountCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
				catalog, err := c.discover(accountCtx, resource)
				cancel()
				if saveErr := c.persist(ctx, resource, catalog, err); saveErr != nil {
					mu.Lock()
					failures = append(failures, saveErr)
					mu.Unlock()
				}
			}
		})
	}
	workers.Wait()
	return failures
}

// listGroupAccounts returns canonical IDs of OpenAI and AIServices accounts in
// the group. Other kinds (for example Document Intelligence) are ignored.
func (c *Client) listGroupAccounts(ctx context.Context, group string) ([]string, error) {
	path := group + "/providers/microsoft.cognitiveservices/accounts"
	next := armOrigin + path + "?api-version=" + armVersion
	budget := maxDiscoveryBytes
	seen := make(map[string]bool)
	all := make(map[string]bool)
	var ids []string
	for page := 0; next != ""; page++ {
		if page >= maxPages {
			return nil, errors.New(errDiscoveryLimit)
		}
		canonical, err := paginationPathURL(next, path)
		if err != nil || seen[canonical] {
			return nil, errors.New(errDiscoveryPage)
		}
		seen[canonical] = true
		body, err := c.armGET(ctx, canonical, &budget)
		if err != nil {
			return nil, err
		}
		var response struct {
			Value *[]struct {
				ID   string `json:"id"`
				Kind string `json:"kind"`
			} `json:"value"`
			NextLink string `json:"nextLink"`
		}
		if json.Unmarshal(body, &response) != nil || response.Value == nil {
			return nil, errors.New(errDiscoveryMetadata)
		}
		if len(all)+len(*response.Value) > maxGroupAccounts {
			return nil, errors.New(errDiscoveryLimit)
		}
		for _, account := range *response.Value {
			id, err := canonicalResourceID(account.ID)
			if err != nil || groupOf(id) != group || all[id] {
				return nil, errors.New(errDiscoveryMetadata)
			}
			all[id] = true
			if strings.EqualFold(account.Kind, "OpenAI") || strings.EqualFold(account.Kind, "AIServices") {
				ids = append(ids, id)
			}
		}
		next = response.NextLink
	}
	sort.Strings(ids)
	return ids, nil
}

func (c *Client) persistGroup(ctx context.Context, group string, ids []string, listErr error) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	status := refreshStatus{At: time.Now().UTC(), Failed: listErr != nil}
	failed := false
	if listErr != nil {
		status.Error = safeCachedError(listErr.Error())
	} else {
		raw, err := json.Marshal(cachedGroup{IDs: ids, UpdatedAt: status.At})
		if err != nil || c.cache.PutSetting(ctx, cacheKey(group, "accounts"), string(raw)) != nil {
			failed, status.Failed, status.Error = true, true, errCacheWrite
		}
	}
	raw, err := json.Marshal(status)
	if err != nil || c.cache.PutSetting(ctx, cacheKey(group, "status"), string(raw)) != nil {
		failed = true
	}
	if failed {
		return errors.New(errCacheWrite)
	}
	return nil
}

// cachedAccountsOf returns the persisted account list of one group, discarding
// anything outside that group so tampered cache entries are never followed.
func (c *Client) cachedAccountsOf(settings map[string]string, group string) []string {
	raw := settings[cacheKey(group, "accounts")]
	var cached cachedGroup
	if raw == "" || len(raw) > maxDiscoveryBytes || json.Unmarshal([]byte(raw), &cached) != nil ||
		len(cached.IDs) > maxGroupAccounts {
		return nil
	}
	var ids []string
	for _, id := range cached.IDs {
		if canonical, err := canonicalResourceID(id); err == nil && canonical == id && groupOf(id) == group {
			ids = append(ids, id)
		}
	}
	return ids
}

// cachedGroupAccounts lists known non-configured accounts, sorted by resource ID.
func (c *Client) cachedGroupAccounts(settings map[string]string) []string {
	explicit := c.resources()
	var ids []string
	for _, group := range c.groups() {
		for _, id := range c.cachedAccountsOf(settings, group) {
			if !slices.Contains(explicit, id) && !slices.Contains(ids, id) {
				ids = append(ids, id)
			}
		}
	}
	sort.Strings(ids)
	return ids
}

// groupIssue reports the most severe cached resource-group listing failure.
func (c *Client) groupIssue(settings map[string]string) string {
	issue := ""
	for _, group := range c.groups() {
		var status refreshStatus
		raw := settings[cacheKey(group, "status")]
		if raw == "" || len(raw) > 4096 || json.Unmarshal([]byte(raw), &status) != nil || !status.Failed {
			continue
		}
		if status.Error == errDiscoveryAuth {
			return "denied"
		}
		issue = "failed"
	}
	return issue
}
