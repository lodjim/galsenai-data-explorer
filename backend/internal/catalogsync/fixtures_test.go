package catalogsync

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/galsenai/galsenai-data-explorer/backend/internal/hf"
)

const fixturesPath = "../hf/testdata"

type fixtureSet struct {
	order    []string
	details  map[string]hf.Dataset
	readmes  map[string]string
	splits   map[string]hf.SplitsResponse
	sizes    map[string]hf.SizeResponse
	listsRaw []hf.Dataset
}

func loadFixtureSet(t *testing.T) fixtureSet {
	t.Helper()
	orgData, err := os.ReadFile(filepath.Join(fixturesPath, "org_datasets.json"))
	if err != nil {
		t.Fatalf("read org fixtures: %v", err)
	}
	var listed []hf.Dataset
	if err := json.Unmarshal(orgData, &listed); err != nil {
		t.Fatalf("decode org fixtures: %v", err)
	}
	set := fixtureSet{
		details:  make(map[string]hf.Dataset, len(listed)),
		readmes:  make(map[string]string, len(listed)),
		splits:   make(map[string]hf.SplitsResponse, len(listed)),
		sizes:    make(map[string]hf.SizeResponse, len(listed)),
		listsRaw: listed,
	}
	for _, item := range listed {
		repo := item.ID
		set.order = append(set.order, repo)
		slug := repo[len("galsenai/"):]
		dir := filepath.Join(fixturesPath, "datasets", slug)
		var detail hf.Dataset
		readJSONFixture(t, filepath.Join(dir, "detail.json"), &detail)
		set.details[repo] = detail
		readme, err := os.ReadFile(filepath.Join(dir, "readme.md")) //nolint:gosec // test fixture path built from repo name
		if err != nil {
			t.Fatalf("read readme fixture %s: %v", repo, err)
		}
		set.readmes[repo] = string(readme)
		var splits hf.SplitsResponse
		readJSONFixture(t, filepath.Join(dir, "splits.json"), &splits)
		set.splits[repo] = splits
		var size hf.SizeResponse
		readJSONFixture(t, filepath.Join(dir, "size.json"), &size)
		set.sizes[repo] = size
	}
	if len(set.order) != 9 {
		t.Fatalf("fixture dataset count = %d, want 9", len(set.order))
	}
	return set
}

func readJSONFixture(t *testing.T, path string, out any) {
	t.Helper()
	data, err := os.ReadFile(path) //nolint:gosec // test fixture paths are fixed relative to testdata
	if err != nil {
		t.Fatalf("read fixture %s: %v", path, err)
	}
	if err := json.Unmarshal(data, out); err != nil {
		t.Fatalf("decode fixture %s: %v", path, err)
	}
}

type fixtureClient struct {
	hf.Client

	mu           sync.Mutex
	fixtures     fixtureSet
	order        []string
	details      map[string]hf.Dataset
	readmes      map[string]string
	splits       map[string]hf.SplitsResponse
	sizes        map[string]hf.SizeResponse
	listErr      error
	getErrors    map[string]error
	readmeErrors map[string]error
	splitsErrors map[string]error
	sizeErrors   map[string]error
	getCalls     map[string]int
	blockRepo    string
	entered      chan struct{}
	release      chan struct{}
}

func newFixtureClient(t *testing.T) *fixtureClient {
	t.Helper()
	set := loadFixtureSet(t)
	details := make(map[string]hf.Dataset, len(set.details))
	for repo, detail := range set.details {
		details[repo] = detail
	}
	readmes := make(map[string]string, len(set.readmes))
	for repo, readme := range set.readmes {
		readmes[repo] = readme
	}
	splits := make(map[string]hf.SplitsResponse, len(set.splits))
	for repo, split := range set.splits {
		splits[repo] = split
	}
	sizes := make(map[string]hf.SizeResponse, len(set.sizes))
	for repo, size := range set.sizes {
		sizes[repo] = size
	}
	return &fixtureClient{
		fixtures:     set,
		order:        append([]string{}, set.order...),
		details:      details,
		readmes:      readmes,
		splits:       splits,
		sizes:        sizes,
		getErrors:    map[string]error{},
		readmeErrors: map[string]error{},
		splitsErrors: map[string]error{},
		sizeErrors:   map[string]error{},
		getCalls:     map[string]int{},
	}
}

func (c *fixtureClient) ListOrgDatasets(ctx context.Context, _ string) ([]hf.Dataset, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.listErr != nil {
		return nil, c.listErr
	}
	items := make([]hf.Dataset, 0, len(c.order))
	for _, repo := range c.order {
		items = append(items, c.details[repo])
	}
	return items, nil
}

func (c *fixtureClient) GetDataset(ctx context.Context, repo string) (hf.Dataset, error) {
	if err := ctx.Err(); err != nil {
		return hf.Dataset{}, err
	}
	c.mu.Lock()
	c.getCalls[repo]++
	block := c.blockRepo == repo
	entered := c.entered
	release := c.release
	c.mu.Unlock()
	if block {
		select {
		case entered <- struct{}{}:
		default:
		}
		select {
		case <-release:
		case <-ctx.Done():
			return hf.Dataset{}, ctx.Err()
		}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.getErrors[repo]; err != nil {
		return hf.Dataset{}, err
	}
	detail, ok := c.details[repo]
	if !ok {
		return hf.Dataset{}, &hf.Error{Kind: hf.KindNotFound, StatusCode: 404, Message: "dataset not found"}
	}
	return detail, nil
}

func (c *fixtureClient) GetReadme(ctx context.Context, repo string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.readmeErrors[repo]; err != nil {
		return "", err
	}
	readme, ok := c.readmes[repo]
	if !ok {
		return "", &hf.Error{Kind: hf.KindNotFound, StatusCode: 404, Message: "README not found"}
	}
	return readme, nil
}

func (c *fixtureClient) GetSplits(ctx context.Context, repo string) (hf.SplitsResponse, error) {
	if err := ctx.Err(); err != nil {
		return hf.SplitsResponse{}, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.splitsErrors[repo]; err != nil {
		return hf.SplitsResponse{}, err
	}
	return c.splits[repo], nil
}

func (c *fixtureClient) GetSize(ctx context.Context, repo string) (hf.SizeResponse, error) {
	if err := ctx.Err(); err != nil {
		return hf.SizeResponse{}, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.sizeErrors[repo]; err != nil {
		return hf.SizeResponse{}, err
	}
	return c.sizes[repo], nil
}

func upstreamNotFound() error {
	return &hf.Error{Kind: hf.KindNotFound, StatusCode: 404, Message: "not found"}
}

func upstreamServerError() error {
	return &hf.Error{Kind: hf.KindServer, Op: "get_dataset", StatusCode: 500, Message: "upstream failed"}
}

func (c *fixtureClient) setOrder(order []string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.order = append([]string{}, order...)
}

func (c *fixtureClient) setListError(err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.listErr = err
}

func (c *fixtureClient) setGetError(repo string, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.getErrors[repo] = err
}

func (c *fixtureClient) setReadmeError(repo string, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.readmeErrors[repo] = err
}

func (c *fixtureClient) setSplitsError(repo string, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.splitsErrors[repo] = err
}

func (c *fixtureClient) mutateDetail(repo string, mutate func(*hf.Dataset)) {
	c.mu.Lock()
	defer c.mu.Unlock()
	detail := c.details[repo]
	mutate(&detail)
	c.details[repo] = detail
}

func (c *fixtureClient) setReadme(repo, content string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.readmes[repo] = content
}

func (c *fixtureClient) callCount(repo string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.getCalls[repo]
}

func (c *fixtureClient) blockOn(repo string) (entered <-chan struct{}, release func()) {
	c.mu.Lock()
	defer c.mu.Unlock()
	enteredCh := make(chan struct{}, 1)
	releaseCh := make(chan struct{})
	c.blockRepo = repo
	c.entered = enteredCh
	c.release = releaseCh
	released := false
	return enteredCh, func() {
		c.mu.Lock()
		defer c.mu.Unlock()
		if !released {
			released = true
			close(releaseCh)
		}
	}
}

func (c *fixtureClient) mutateSize(repo string, mutate func(*hf.SizeResponse)) {
	c.mu.Lock()
	defer c.mu.Unlock()
	size := c.sizes[repo]
	mutate(&size)
	c.sizes[repo] = size
}
