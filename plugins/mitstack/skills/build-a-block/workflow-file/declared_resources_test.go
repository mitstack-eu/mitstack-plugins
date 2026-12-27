package main

import (
	"context"
	"fmt"
	"testing"

	"github.com/mitstack-eu/block-kit/capabilities/github/ghapi"
	"github.com/mitstack-eu/block-kit/capabilities/github/landing/landingtest"
	"github.com/mitstack-eu/block-kit/contract"
	"github.com/mitstack-eu/block-kit/handler"
	"github.com/mitstack-eu/block-kit/observe"
	"github.com/mitstack-eu/block-kit/verify/kittest"
)

const repo = "acme/widget"

// fakeRepository is the app's repository on a fake GitHub.
type fakeRepository struct{ *landingtest.Fake }

func newFakeRepository(t *testing.T, files map[string]string) fakeRepository {
	t.Helper()
	fake := landingtest.New(t, repo)
	fake.Seed(files)
	github.NewClient = func(_, token string) *ghapi.Client { return ghapi.NewClient(fake.URL, token, nil) }
	t.Cleanup(func() { github.NewClient = nil })
	return fakeRepository{fake}
}

func (f fakeRepository) Repository() *landingtest.Fake { return f.Fake }

func (f fakeRepository) ListTagged(context.Context, string) ([]observe.Tagged, error) {
	return []observe.Tagged{{Type: resourceName, ID: repo}}, nil
}

func (f fakeRepository) Lose(context.Context, contract.CreatedResource) error {
	f.Remove(folder + "/" + file)
	return nil
}

var subscribed = contract.Desired{
	Identity: contract.Identity{SubscriptionID: "sub_declared", BlockID: "block-declared", OrgID: "org-declared", AppID: "app-declared"},
	Secrets:  map[string]map[string]string{"github": {"token": "fake-installation-token"}},
	Bindings: map[string]map[string]string{"github.repository": {"repo": repo}},
}

func TestDeclaredResources(t *testing.T) {
	fake := newFakeRepository(t, map[string]string{"README.md": "# Widget\n"})

	kittest.AssertBlock(t, kittest.Block{
		Config:       handlerConfig("", nil),
		Provider:     fake,
		Desired:      subscribed,
		Requirements: map[string]map[string]map[string]string{"github.repository": {"github.repository": subscribed.Bindings["github.repository"]}},
	})
}

func TestEnsureRefusesAFileSomeoneElseWrote(t *testing.T) {
	fake := newFakeRepository(t, map[string]string{folder + "/" + file: "theirs\n"})

	err := blockResource{}.Ensure(context.Background(), subscribed)

	if handler.RefusedClass(fmt.Sprint(err)) != "file-blocked" || len(fake.Writes()) > 0 {
		t.Errorf("Ensure answered %v after %d writes, want a refusal and no write", err, len(fake.Writes()))
	}
}
