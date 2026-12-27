package main

import (
	"context"

	"github.com/mitstack-eu/block-kit/capabilities/github/ghapi"
	"github.com/mitstack-eu/block-kit/capabilities/github/landing"
	"github.com/mitstack-eu/block-kit/contract"
	"github.com/mitstack-eu/block-kit/handler"
)

const (
	resourceName = "github.workflow-file"
	folder       = ".github/workflows"
	file         = "greeting.yml"
	title        = "Add the greeting workflow"
	content      = `name: Greeting
on:
  workflow_dispatch:
permissions: {}
jobs:
  greet:
    runs-on: ubuntu-latest
    steps:
      - run: echo "Hello from mitstack"
`
)

// github makes the client for each request's GitHub connection, and the test points it at a fake.
var github ghapi.Connector

type blockResource struct{}

func (blockResource) EnsureResources(ctx context.Context, d contract.Desired) ([]contract.CreatedResource, error) {
	gh, before, held, err := landed(ctx, d)
	if err != nil {
		return nil, err
	}
	if held && len(before.Files) == 0 {
		return nil, handler.Refuse("file-blocked", "%s of %s was not written by this block; move it", folder+"/"+file, before.Repository)
	}
	err = landing.Propose(ctx, gh, landing.Proposal{
		Subscription: d.SubscriptionID,
		Repository:   before.Repository,
		Name:         "workflow",
		Title:        title,
		Files:        map[string]string{folder + "/" + file: content},
	})
	if err != nil {
		return nil, err
	}
	_, record, _, err := landed(ctx, d)
	if err != nil {
		return nil, err
	}
	identity, err := record.Identity()
	return []contract.CreatedResource{{Name: resourceName, Type: resourceName, Identity: identity}}, err
}

func (blockResource) ObserveResource(ctx context.Context, r contract.ResourceRef) (contract.Observation, error) {
	if boundRepository(r.Desired) == "" {
		return contract.Observation{State: contract.Absent}, nil
	}
	if len(r.Identity) == 0 {
		// A subscribe that failed after the merge recorded no identity, so main tells what it wrote.
		_, record, _, err := landed(ctx, r.Desired)
		if err != nil {
			return contract.Observation{}, err
		}
		if r.Identity, err = record.Identity(); err != nil {
			return contract.Observation{}, err
		}
	}
	seen, err := landing.Observer{Client: github.Client}.ObserveResource(ctx, r)
	if seen.State == contract.Present {
		seen.Outputs = map[string]string{"workflowPath": folder + "/" + file}
	}
	return seen, err
}

// DeleteKeeping removes the file through a pull request, unless the app changed it, and then reports it kept.
func (blockResource) DeleteKeeping(ctx context.Context, d contract.Desired) (map[string]string, map[string][]contract.Kept, error) {
	if boundRepository(d) == "" {
		return nil, nil, nil
	}
	gh, record, _, err := landed(ctx, d)
	if err != nil {
		return nil, nil, err
	}
	removed, err := landing.Remove(ctx, gh, landing.Removal{Subscription: d.SubscriptionID, Records: []landing.Record{record}})
	return nil, map[string][]contract.Kept{resourceName: removed.Kept}, err
}

// Ensure, Observe and Delete complete handler.Resource, and the handler calls the three methods above in their place.
func (b blockResource) Ensure(ctx context.Context, d contract.Desired) error {
	_, err := b.EnsureResources(ctx, d)
	return err
}

func (b blockResource) Observe(ctx context.Context, d contract.Desired) (contract.Observation, error) {
	return b.ObserveResource(ctx, contract.ResourceRef{Name: resourceName, Type: resourceName, Identity: d.RecordedResources[resourceName].Identity, Desired: d})
}

func (b blockResource) Delete(ctx context.Context, d contract.Desired) (map[string]string, error) {
	outputs, _, err := b.DeleteKeeping(ctx, d)
	return outputs, err
}

// boundRepository is the repository that meets the github.repository requirement of manifest.yaml.
func boundRepository(d contract.Desired) string { return d.Bindings["github.repository"]["repo"] }

// landed reads whether main holds the file, and records it only when this subscription created it.
func landed(ctx context.Context, d contract.Desired) (gh *ghapi.Client, record landing.Record, held bool, err error) {
	record.Repository = boundRepository(d)
	if gh, err = github.Client(ctx, d); err != nil {
		return nil, record, false, err
	}
	main, err := gh.ReadFolder(ctx, record.Repository, folder)
	if err != nil {
		return nil, record, false, ghapi.WaitOn(err, "%s cannot be read", record.Repository)
	}
	if !main.Holds(file) {
		return gh, record, false, nil
	}
	record, err = landing.ReadBack(ctx, gh, landing.Landing{Repository: record.Repository, Subscription: d.SubscriptionID, Resource: resourceName}, "main", folder+"/"+file)
	return gh, record, true, err
}
