package foundry

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
)

const (
	groupPath     = "/subscriptions/11111111-1111-1111-1111-111111111111/resourcegroups/main"
	groupAccounts = groupPath + "/providers/microsoft.cognitiveservices/accounts"
)

func accountID(name string) string {
	return groupPath + "/providers/microsoft.cognitiveservices/accounts/" + name
}

type fakeAccount struct {
	kind        string
	host        string
	deployments map[string]string // name -> model
	status      int               // non-zero fails every request for the account
}

// fakeARM serves the group listing, accounts and their deployments.
type fakeARM struct {
	mu       sync.Mutex
	accounts map[string]*fakeAccount
	listing  func(req *http.Request) (*http.Response, error)
	hosts    []string
	listed   int
}

func newFakeARM() *fakeARM {
	return &fakeARM{accounts: map[string]*fakeAccount{
		"main": {kind: "AIServices", host: "main.openai.azure.com", deployments: map[string]string{"embeddings": "text-embedding-3-large"}},
		"foundry-pl": {kind: "AIServices", host: "foundry-pl.openai.azure.com",
			deployments: map[string]string{"gpt-6.3-astra": "gpt-6.3-astra", "shared": "gpt-4o"}},
		"images-pl": {kind: "OpenAI", host: "images-pl.openai.azure.com", deployments: map[string]string{"gpt-image": "gpt-image-1"}},
		"documents": {kind: "FormRecognizer", host: "documents.cognitiveservices.azure.com"},
		"empty":     {kind: "AIServices", host: "empty.openai.azure.com"},
	}}
}

func (f *fakeARM) RoundTrip(req *http.Request) (*http.Response, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.hosts = append(f.hosts, req.URL.Host)
	if req.URL.Host != "management.azure.com" || req.Header.Get("Authorization") != "Bearer test-token" {
		return nil, fmt.Errorf("unexpected host or credentials: %s", req.URL.Host)
	}
	if req.URL.Path == groupAccounts {
		f.listed++
		if f.listing != nil {
			return f.listing(req)
		}
		var items []map[string]string
		for name, account := range f.accounts {
			// ARM returns the original casing of the resource group.
			id := strings.Replace(accountID(name), "/resourcegroups/", "/resourceGroups/", 1)
			items = append(items, map[string]string{"id": id, "kind": account.kind})
		}
		body, _ := json.Marshal(map[string]any{"value": items})
		return response(200, string(body)), nil
	}
	for name, account := range f.accounts {
		id := accountID(name)
		if req.URL.Path != id && req.URL.Path != id+"/deployments" {
			continue
		}
		if account.status != 0 {
			return response(account.status, "private"), nil
		}
		if req.URL.Path == id {
			return response(200, accountJSON(id, "https://"+account.host+"/")), nil
		}
		items := []any{}
		for deployment, model := range account.deployments {
			items = append(items, deploymentJSON(id, deployment, model))
		}
		body, _ := json.Marshal(map[string]any{"value": items})
		return response(200, string(body)), nil
	}
	return response(404, "unknown"), nil
}

func groupClient(t *testing.T) (*Client, *fakeARM, *memoryCache, *fakeCredential) {
	t.Helper()
	cfg := testConfig()
	cfg.ResourceID = accountID("main")
	c, cache, cred := testClient(t, cfg)
	arm := newFakeARM()
	c.discovery.Transport = arm
	return c, arm, cache, cred
}

func snapshotByName(t *testing.T, snapshots []Snapshot, name string) Snapshot {
	t.Helper()
	for _, s := range snapshots {
		if s.AccountName() == name {
			return s
		}
	}
	t.Fatalf("no snapshot for account %q", name)
	return Snapshot{}
}

func TestGroupDiscoveryFindsChatDeploymentInNeighbourAccount(t *testing.T) {
	c, arm, _, cred := groupClient(t)
	if err := c.Refresh(context.Background()); err != nil {
		t.Fatal(err)
	}
	snapshots, err := c.Snapshots(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(snapshots) != 4 || snapshots[0].Role != "main" || snapshots[0].GroupIssue != "" {
		t.Fatalf("expected main plus three OpenAI/AIServices accounts, got %+v", snapshots)
	}
	for _, s := range snapshots[1:] {
		if s.Role != "group" || s.AccountName() == "documents" || s.UpdatedAt.IsZero() {
			t.Fatalf("unexpected group snapshot: %+v", s)
		}
	}
	for _, s := range snapshots[0].Deployments {
		if s.ChatSupported {
			t.Fatal("embedding deployment became chat-capable")
		}
	}
	selection := accountID("foundry-pl") + "/deployments/gpt-6.3-astra"
	target, err := c.ResolveChat(context.Background(), selection)
	if err != nil || target.Endpoint != "https://foundry-pl.openai.azure.com/openai/v1" || target.ResourceID != accountID("foundry-pl") {
		t.Fatalf("neighbour deployment not resolved: %+v %v", target, err)
	}
	legacy, err := c.ResolveChat(context.Background(), "gpt-6.3-astra")
	if err != nil || legacy != target || legacy.Selection() != selection {
		t.Fatalf("legacy bare name not resolved uniquely: %+v %v", legacy, err)
	}
	var inferenceHost string
	c.inference.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		inferenceHost = req.URL.Host + req.URL.Path
		return response(200, `{"choices":[{"message":{"content":"ok"}}]}`), nil
	})
	payload := []byte(`{"model":"gpt-6.3-astra","messages":[{"role":"user","content":"Hi"}]}`)
	if _, err := c.DoChat(context.Background(), target, payload); err != nil {
		t.Fatal(err)
	}
	if inferenceHost != "foundry-pl.openai.azure.com/openai/v1/chat/completions" {
		t.Fatalf("inference did not go to the deployment's account: %s", inferenceHost)
	}
	if cred.scopes[len(cred.scopes)-1] != inferenceScope {
		t.Fatal("inference used the wrong token scope")
	}
	for _, host := range arm.hosts {
		if host != "management.azure.com" {
			t.Fatalf("ARM request to %s", host)
		}
	}
	foreign := target
	foreign.Endpoint = "https://main.openai.azure.com/openai/v1"
	before := len(cred.scopes)
	if _, err := c.DoChat(context.Background(), foreign, payload); err == nil || len(cred.scopes) != before {
		t.Fatal("target with another account's endpoint was signed")
	}
}

func TestSameDeploymentNameInTwoAccounts(t *testing.T) {
	c, arm, _, _ := groupClient(t)
	arm.accounts["main"].deployments["shared"] = "gpt-4.1"
	if err := c.Refresh(context.Background()); err != nil {
		t.Fatal(err)
	}
	other, err := c.ResolveChat(context.Background(), accountID("foundry-pl")+"/deployments/shared")
	if err != nil || other.Model != "gpt-4o" || other.ResourceID != accountID("foundry-pl") {
		t.Fatalf("qualified selection resolved the wrong account: %+v %v", other, err)
	}
	// A bare name keeps resolving to the main account when it carries the name.
	legacy, err := c.ResolveChat(context.Background(), "shared")
	if err != nil || legacy.ResourceID != accountID("main") || legacy.Model != "gpt-4.1" {
		t.Fatalf("legacy selection must prefer the main account: %+v %v", legacy, err)
	}
	// Without the main account carrying the name it is ambiguous and never guessed.
	arm.accounts["images-pl"].deployments["shared"] = "gpt-4o"
	delete(arm.accounts["main"].deployments, "shared")
	if err := c.Refresh(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := c.ResolveChat(context.Background(), "shared"); err == nil || !strings.Contains(err.Error(), "several accounts") {
		t.Fatalf("ambiguous legacy name was guessed: %v", err)
	}
	if _, err := c.ResolveChat(context.Background(), accountID("images-pl")+"/deployments/shared"); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{
		accountID("missing") + "/deployments/shared",
		accountID("foundry-pl") + "/deployments/../shared",
		"/subscriptions/x/deployments/shared",
		accountID("foundry-pl") + "/deployments/",
	} {
		if _, err := c.ResolveChat(context.Background(), bad); err == nil {
			t.Fatalf("selection %q accepted", bad)
		}
	}
}

func TestGroupListingDeniedKeepsConfiguredAccount(t *testing.T) {
	c, arm, _, _ := groupClient(t)
	arm.accounts["main"].deployments["chat"] = "gpt-4o"
	arm.listing = func(*http.Request) (*http.Response, error) { return response(403, "private details"), nil }
	if err := c.Refresh(context.Background()); err != nil {
		t.Fatalf("denied group listing must not fail the refresh: %v", err)
	}
	snapshots, err := c.Snapshots(context.Background())
	if err != nil || len(snapshots) != 1 || snapshots[0].GroupIssue != "denied" || snapshots[0].Error != "" {
		t.Fatalf("configured account must stay usable with a warning: %+v %v", snapshots, err)
	}
	if _, err := c.ResolveChat(context.Background(), "chat"); err != nil {
		t.Fatal(err)
	}
}

func TestGroupListingFailureKeepsLastGoodAccounts(t *testing.T) {
	c, arm, _, _ := groupClient(t)
	if err := c.Refresh(context.Background()); err != nil {
		t.Fatal(err)
	}
	arm.listing = func(*http.Request) (*http.Response, error) { return response(403, "denied"), nil }
	if err := c.Refresh(context.Background()); err != nil {
		t.Fatal(err)
	}
	snapshots, _ := c.Snapshots(context.Background())
	if len(snapshots) != 4 || snapshots[0].GroupIssue != "denied" {
		t.Fatalf("last good accounts lost: %+v", snapshots)
	}
	arm.listing = func(*http.Request) (*http.Response, error) { return response(500, "x"), nil }
	_ = c.Refresh(context.Background())
	snapshots, _ = c.Snapshots(context.Background())
	if len(snapshots) != 4 || snapshots[0].GroupIssue != "failed" {
		t.Fatalf("transient failure handling wrong: %+v", snapshots)
	}
	arm.listing = nil
	delete(arm.accounts, "images-pl")
	_ = c.Refresh(context.Background())
	snapshots, _ = c.Snapshots(context.Background())
	if len(snapshots) != 3 || snapshots[0].GroupIssue != "" {
		t.Fatalf("recovered listing must replace the account set and clear the warning: %+v", snapshots)
	}
}

func TestOneAccountFailingKeepsOthers(t *testing.T) {
	c, arm, _, _ := groupClient(t)
	if err := c.Refresh(context.Background()); err != nil {
		t.Fatal(err)
	}
	arm.accounts["foundry-pl"].status = http.StatusForbidden
	arm.accounts["images-pl"].deployments["gpt-image-2"] = "gpt-image-1"
	if err := c.Refresh(context.Background()); err != nil {
		t.Fatalf("a failing neighbour must not fail the refresh: %v", err)
	}
	snapshots, _ := c.Snapshots(context.Background())
	failed := snapshotByName(t, snapshots, "foundry-pl")
	if failed.Error != errDiscoveryAuth || !failed.Stale || len(failed.Deployments) != 2 {
		t.Fatalf("failed account must show its error and cached catalog: %+v", failed)
	}
	if healthy := snapshotByName(t, snapshots, "images-pl"); healthy.Error != "" || len(healthy.Deployments) != 2 {
		t.Fatalf("healthy account was affected: %+v", healthy)
	}
	if _, err := c.ResolveChat(context.Background(), accountID("foundry-pl")+"/deployments/gpt-6.3-astra"); err != nil {
		t.Fatalf("cached chat deployment of failed account unusable: %v", err)
	}
}

func TestGroupListingPaginationSafety(t *testing.T) {
	good := `{"id":"` + accountID("foundry-pl") + `","kind":"AIServices"}`
	for name, body := range map[string]string{
		"foreign host":  `{"value":[` + good + `],"nextLink":"https://attacker.example` + groupAccounts + `?api-version=` + armVersion + `"}`,
		"other path":    `{"value":[` + good + `],"nextLink":"` + armOrigin + groupPath + `/providers/microsoft.cognitiveservices/accounts/main/listKeys?api-version=` + armVersion + `"}`,
		"repeat":        `{"value":[` + good + `],"nextLink":"` + armOrigin + groupAccounts + `?api-version=` + armVersion + `"}`,
		"foreign group": `{"value":[{"id":"` + imageResource + `","kind":"AIServices"}]}`,
		"duplicate":     `{"value":[` + good + `,` + good + `]}`,
		"missing value": `{}`,
	} {
		t.Run(name, func(t *testing.T) {
			c, arm, _, _ := groupClient(t)
			arm.listing = func(*http.Request) (*http.Response, error) { return response(200, body), nil }
			if err := c.Refresh(context.Background()); err != nil {
				t.Fatal(err)
			}
			snapshots, _ := c.Snapshots(context.Background())
			if len(snapshots) != 1 || snapshots[0].GroupIssue != "failed" {
				t.Fatalf("unsafe listing accepted: %+v", snapshots)
			}
			for _, host := range arm.hosts {
				if host != "management.azure.com" {
					t.Fatalf("token sent to %s", host)
				}
			}
		})
	}
}

func TestGroupListingFollowsSamePathPagination(t *testing.T) {
	c, arm, _, _ := groupClient(t)
	arm.listing = func(req *http.Request) (*http.Response, error) {
		if req.URL.Query().Get("$skiptoken") == "" {
			return response(200, `{"value":[{"id":"`+accountID("foundry-pl")+`","kind":"AIServices"}],"nextLink":"`+
				armOrigin+groupAccounts+`?api-version=`+armVersion+`&$skiptoken=2"}`), nil
		}
		return response(200, `{"value":[{"id":"`+accountID("images-pl")+`","kind":"OpenAI"}]}`), nil
	}
	if err := c.Refresh(context.Background()); err != nil {
		t.Fatal(err)
	}
	snapshots, _ := c.Snapshots(context.Background())
	if len(snapshots) != 3 || snapshots[0].GroupIssue != "" {
		t.Fatalf("paginated listing not followed: %+v", snapshots)
	}
}

func TestImageAccountGroupIsSearchedToo(t *testing.T) {
	cfg := testConfig()
	cfg.ResourceID = accountID("main")
	cfg.ImageResourceID = imageResource
	c, _, _ := testClient(t, cfg)
	arm := newFakeARM()
	chatImages := strings.TrimSuffix(imageResource, "/images") + "/chat-images"
	imageGroupAccounts := "/subscriptions/22222222-2222-2222-2222-222222222222/resourcegroups/images/providers/microsoft.cognitiveservices/accounts"
	c.discovery.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		switch {
		case req.URL.Path == imageGroupAccounts:
			return response(200, `{"value":[{"id":"`+imageResource+`","kind":"AIServices"},{"id":"`+
				chatImages+`","kind":"AIServices"}]}`), nil
		case strings.HasPrefix(req.URL.Path, imageResource):
			resource := imageResource
			if req.URL.Path == resource {
				return response(200, accountJSON(resource, imageEndpoint)), nil
			}
			return response(200, deploymentsJSON(resource, "img", "gpt-image-1", "")), nil
		case strings.Contains(req.URL.Path, "/accounts/chat-images"):
			resource := chatImages
			if req.URL.Path == resource {
				return response(200, accountJSON(resource, "https://chat-images.openai.azure.com/")), nil
			}
			return response(200, deploymentsJSON(resource, "chat", "gpt-4o", "")), nil
		}
		return arm.RoundTrip(req)
	})
	if err := c.Refresh(context.Background()); err != nil {
		t.Fatal(err)
	}
	target, err := c.ResolveChat(context.Background(),
		chatImages+"/deployments/chat")
	if err != nil || target.Endpoint != "https://chat-images.openai.azure.com/openai/v1" {
		t.Fatalf("image group account not discovered: %+v %v", target, err)
	}
	snapshots, _ := c.Snapshots(context.Background())
	if snapshots[1].Role != "image" || snapshots[2].Role != "group" || snapshots[0].Role != "main" {
		t.Fatalf("unexpected roles: %+v", snapshots)
	}
}

func TestTamperedGroupCacheIsIgnored(t *testing.T) {
	c, _, cache, _ := groupClient(t)
	if err := c.Refresh(context.Background()); err != nil {
		t.Fatal(err)
	}
	key := cacheKey(groupPath, "accounts")
	cache.values[key] = `{"ids":["` + imageResource + `","` + accountID("foundry-pl") + `/../x","` + accountID("images-pl") + `"]}`
	snapshots, err := c.Snapshots(context.Background())
	if err != nil || len(snapshots) != 2 || snapshots[1].AccountName() != "images-pl" {
		t.Fatalf("out-of-group cached accounts were followed: %+v %v", snapshots, err)
	}
}
