---
name: build-a-block
description: Building a mitstack block from the builder's description of what it creates, from creating it to a passing blockverify run, with each failure explained in plain words. Use when the builder wants to build, write, test or fix a block, or asks why blockverify fails.
---

# Build a block

A block is a small web service, its operator, plus a manifest that declares
what it creates for each app that subscribes. block-kit, the Go library every
block builds on, does the work that is the same in each block. The builder
writes only the calls to the provider, such as GitHub or Hetzner.
`blockverify`, the conformance suite the catalog runs before it trusts a
block, proves those calls against a fake provider, so nothing real is created.

One call starts the whole operator. It serves mitstack's requests, the logs
and the health checks, so never write a web server of your own:

```go
func main() {
	operator.Main(func(jwksURL string, logs *webhook.LogBuffer) (handler.Config, error) {
		return handlerConfig(jwksURL, logs), nil
	})
}
```

## Choose the shortest way

Ask the builder what the block creates for each app, in their own words, and
take the first row that fits. Work through that row's section, then "Prove the
block".

| The block creates | Start from | The builder writes |
|---|---|---|
| A GitHub repository | The repository `create_block` generates | `resources.go`, from `example-resources.go` beside this file |
| A file in an app's GitHub repository, such as a workflow | The repository `create_block` generates | A few constants in `resource.go`, from the `workflow-file` folder beside this file |
| Anything at another provider, such as a Hetzner network | A copy of block-kit's `examples/hetzner-firewall` | The provider's calls, and the fake the tests run against |

Another `github.` type, such as a webhook, also starts from `create_block`.
Its fake GitHub, `fakegithub_test.go`, holds only repositories, so the builder
also extends that fake. Tell them so before you write code.

## Before you start

`go version` must name Go 1.22 or later, and must not contain `gccgo`, which
cannot build the kit.

The two GitHub ways also need these. A block at another provider needs neither
until it is published:

- `gh auth status` shows the builder signed in, because the block's repository
  is private and `gh` clones it with their GitHub login.
- The builder has an owner or admin role in their mitstack org, and connected
  the mitstack GitHub App at https://api.mitstack.dev/connections. When
  mitstack asks for sign-in, ask the builder to run `/mcp`, choose
  `plugin:mitstack:mitstack` and approve in the browser.

## Create a GitHub block

`create_block`, a tool of mitstack's MCP server, writes the operator and its
manifest into a new GitHub repository.

1. Agree a name of 2 to 40 characters and a description of 10 to 240
   characters. Call `create_block` with `name`, `description` and `resources`,
   such as `{"name": "Docs Repository", "description": "Creates a private
   GitHub repository for the documentation of each app that subscribes.",
   "resources": ["github.repository"]}`. For a workflow file, `resources` is
   `["github.workflow-file"]`, and `"requires": ["github.repository"]` asks
   mitstack for the app's repository.
2. Clone the `repo` it returns with `gh repo clone <repo>`, and work inside
   the clone on a branch.
3. Add these lines under `spec.lifecycle` in `manifest.yaml`, level with
   `contract`. mitstack sends the GitHub token with a check or an unsubscribe
   only when the manifest asks for it, and without it the block cannot remove
   what it made:

   ```yaml
       verbConnections:
         validate: [github]
         unsubscribe: [github]
   ```

4. Write the code, as the section on `resources.go` or on a file describes.
   Edit nothing else, since the suites check the rest.

## Put a file in a repository

The app's team merges a pull request before the file reaches their main
branch. The kit's `landing` package does that work, and `landing.Propose`
opens the pull request.

1. Copy both files of the `workflow-file` folder over the generated files of
   the same name.
2. Remove the generated code that creates repositories:
   `git rm resources.go githubconn.go githubbase.go fakegithub_test.go github_wire_test.go`.
3. In `resource.go`, change the constants to the builder's file: `folder`,
   `file`, `title` and `content`. The title names the pull request. Leave the
   methods below them as they are.

Tell the builder how the block then behaves:

- mitstack waits, and asks the block again, until the team merges the pull
  request.
- The block refuses to replace a file of that name that it did not write.
- A later upgrade puts the block's version back over a change the team made.
- An unsubscribe removes the file through a second pull request. It keeps a
  file the team changed, and says so.

## Build for another provider

Do not use `create_block` here. The kit's example is a complete block that
keeps one Hetzner firewall per subscription.

1. Copy the example from the newest kit release into a new directory, here
   `my-block`, and make it a module of its own:

   ```sh
   tag=$(git ls-remote --tags --refs --sort=-v:refname https://github.com/mitstack-eu/block-kit 'v*' | head -1 | sed 's|.*/||')
   git clone --depth 1 --branch "$tag" https://github.com/mitstack-eu/block-kit kit
   cp -r kit/examples/hetzner-firewall my-block
   cd my-block
   git init
   go mod edit -module example.com/my-block -dropreplace github.com/mitstack-eu/block-kit
   go get "github.com/mitstack-eu/block-kit@$tag"
   curl -fsS https://api.mitstack.dev/v1/resource-types/snapshots/latest -o type-snapshot.json
   ```

   `type-snapshot.json` lists what a block can create, each under mitstack's
   name for it, such as `hetzner.network`. Find the builder's resource in it,
   with the outputs it must return.
2. In `manifest.yaml`, set the name, the description and `resources`. The `id`
   is `"@<org>/<name>"` and the `owner` is `<org>`, the builder's mitstack org.
   For another provider, `verbConnections` names that provider's connection.
3. Swap the firewall for the builder's resource, in this order:

   | File | What changes |
   |---|---|
   | `block_test.go` | The fake provider: its routes, its answers and what it refuses. Keep each test and its name |
   | `hetzner.go` | The calls that create, find by label and delete the resource, from the provider's API reference |
   | `block.go` | The resource's name and the key of its identity, such as `networkId` |
   | `config.go` | The observer, which asks the provider whether the resource exists |

   The kit has a ready observer for most types. Find it, and the identity key
   it reads, with `go doc github.com/mitstack-eu/block-kit/observe`.
   Keep `main.go` as it is.
4. Keep the example's rules in the new code. Look for the subscription's label
   before a create, and set the label on what you create. Count a 404 as
   deleted, and keep the token out of every error.
5. In the `Dockerfile`, add
   `ENV MITSTACK_JWKS_URL=https://api.mitstack.dev/.well-known/jwks.json` to
   the last stage, which tells the operator whose requests to trust.

## Prove the block

1. Run the suite from the block's root, at the kit version its `go.mod`
   requires:

   ```sh
   go mod tidy
   kit=$(go list -m -f '{{.Version}}' github.com/mitstack-eu/block-kit)
   go run "github.com/mitstack-eu/block-kit/verify/blockverify@$kit" --standalone .
   ```

   The first run downloads the kit and the Go toolchain it asks for. The block
   passes when the last line starts with `VERDICT: PASS`.
2. For each line marked `✗`, tell the builder in two sentences what is wrong
   and what to change, from the table under "Reading a failure". Make the
   change, then run the suite again.
3. Once it passes, commit, and push the branch when the block has a repository.
   Publishing comes next: it runs the operator behind HTTPS and gives mitstack
   the manifest as it now stands. The console's guide at
   https://api.mitstack.dev/docs/how-to/author-and-publish-a-block#publish-a-block
   walks the builder through it.

## How to write resources.go

This section is for a block that creates a GitHub repository. Copy
`example-resources.go`, beside this file, over the generated `resources.go`.
It is the finished file for one `github.repository`, and it passes every suite.
`manifest.yaml` lists the block's resources under `spec.resources`, each with
a `name` and a `type`. For each one, `resources.go` holds a Go type with these
three methods, and the `resources` table maps the resource's `name` to a value
of that type:

```go
func (r repository) Ensure(ctx context.Context, gh *ghapi.Client, d contract.Desired) (map[string]string, error)
func (r repository) Observe(ctx context.Context, gh *ghapi.Client, ref contract.ResourceRef) (contract.Observation, error)
func (repository) Delete(ctx context.Context, gh *ghapi.Client, ref contract.ResourceRef) error
```

`d` is the subscribe or upgrade request: `d.SubscriptionID` names the
subscription, and `ghapi.Owner(d)` is the connected GitHub account. Read the
account through that helper and never from the request yourself, since the
place a request carries it can change. It answers `""` when the request
carries no account. The scaffold refuses a request with no GitHub token before
`Ensure` runs, so `Ensure` sees an empty account only when a token arrives
without one. The example's `ghapi.SafeRepo` call then rejects the `owner/name`
it is handed, since it has no owner, so you need no check of your own.
`ref.Identity` is the map `Ensure` returned, which the scaffold hands back to
`Observe` and `Delete`, and `ref.Desired` is the request itself.

| Method | It must |
|---|---|
| `Ensure` | Derive the name from `d.SubscriptionID`, create the resource only when GitHub answers 404, tag it with `tagRepository(ctx, gh, repo, d.SubscriptionID)`, and return its identity, such as `{"repo": "acme/sub-123-docs"}` |
| `Observe` | Ask GitHub at `ref.Identity` every time, and answer `contract.Present` with its outputs, or `contract.Absent` on a 404. When `ref.Identity` is empty, because a create failed before `Ensure` returned, read the name `Ensure` would give from `ref.Desired`, as the example's `named` does |
| `Delete` | Delete the resource at `ref.Identity`, and count a 404 as success |

Send every GitHub call through the scaffold's
`callGitHub(ctx, gh, method, path, body, out)`, which returns the HTTP status.
The example's `suffix` field ends each repository's name, so give two
repositories in one block different suffixes.

`Ensure` must tag what it creates, and the `resources` suite fails a block
that does not. The tag carries the subscription's id, and it is how anything
listing one subscription's resources finds this one.

The builder writes no credential and no generated value. The GitHub token
arrives with each call, and the resource's name comes from the subscription.

## Reading a failure

`blockverify` prints one line per suite: `✓` for a pass, `✗` for a failure
and `○` for a skip, which still counts toward a pass. Match each `✗` line's
text against this table. `callGitHub` and `tagRepository` exist only in a block
that creates a repository. Elsewhere, make the same change in your own calls.

| Suite | The line contains | What is wrong | What to change |
|---|---|---|---|
| `resources` | `and validates for` and `want present` | `Ensure` created nothing, or `Observe` could not find what `Ensure` made | Make `Ensure` create the resource and return its identity, and make `Observe` read the provider at that identity |
| `resources` | `untagged:` | `Ensure` created the resource without tagging it | Make `Ensure` tag it with `tagRepository(ctx, gh, repo, d.SubscriptionID)` after the create |
| `resources` | `still observed present after the provider lost it` | `Observe` reports what `Ensure` did instead of asking the provider | Make `Observe` call the provider each time and answer absent on a 404 |
| `resources` | `after unsubscribe re-sent` | `Delete` returned success but removed nothing | Make `Delete` send the provider's delete call for the identity, and accept 204 or 404 |
| `resources` | `has no entry for it` | The `resources` table lacks a resource the manifest declares | Add the resource's name and its type to the `resources` table |
| `resources` | `with no identity` | `Ensure` returned an empty identity | Return the identity, such as `{"repo": "owner/name"}`, from `Ensure` |
| `resources` | `did not name it in replaces` | An upgrade made a new resource instead of finding the existing one | Make `Ensure` derive the same name on every call and reuse what it finds |
| `resources` | `failed:` | One of the three methods returned an error, quoted after the colon | Fix the call that error names |
| `resources` | `has no TestDeclaredResources test` | The test that drives each resource against the fake provider is missing | Restore it, as in the last row |
| Several at once | `undefined: landing.ReadBack` | The block requires a kit older than the `workflow-file` folder needs | Run `go get github.com/mitstack-eu/block-kit@latest` and `go mod tidy` |
| Several at once | `[build failed]` | The block does not compile | Run `go vet ./...`, fix the first error it names, and run the suite again |
| Several at once | `[setup failed]` | Go cannot resolve a module | Run `go mod tidy`, then run the suite again |
| `trust-plumbing` | `has no go.mod` or `is missing manifest.yaml` | The suite ran outside the block's root | Run it from the clone's root |
| `trust-plumbing` | `redeclares kit-owned symbol` | A function the kit owns is defined again in the block | Delete that function and use the kit's |
| `trust-plumbing` | `ghapi.Base` or `raw apiBase` | Code builds its own GitHub address | Send every GitHub call through `callGitHub` |
| `secret-safety` | `is missing a func TestNoSecretLeak_LogsEndpoint` | The operator serves its logs, and no test proves that they hold no secret | Restore the test, as in the last row |
| `secret-safety` | `TestNoSecretLeak`, and not `is missing` | A secret, such as the GitHub token, reached a response or a log | Keep every value from `d.Secrets` out of errors, outputs and log lines |
| `teardown` | `is missing a func TestUnsubscribeDeletes` | The test that breaks a subscribe halfway and then unsubscribes is missing | Restore it, as in the last row |
| `contract`, `deliverable`, `manifest` or `naming` | Anything | A file this skill leaves alone was changed or deleted | Restore it: in a repository `create_block` made, with `git checkout $(git rev-list --max-parents=0 HEAD) -- <file>`, and otherwise from the folder you copied it from |

When a line matches no row, read the whole line to the builder, say that this
skill does not cover it, and give the suite's name.
