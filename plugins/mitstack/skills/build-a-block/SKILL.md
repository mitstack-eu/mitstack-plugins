---
name: build-a-block
description: Building a mitstack block from the builder's description of what it creates, from creating it to a passing blockverify run, with each failure explained in plain words. Use when the builder wants to build, write, test or fix a block, or asks why blockverify fails.
---

# Build a block

A block is a small web service, its operator, plus a manifest that declares
what it creates for each app that subscribes. block-kit, the Go library every
block builds on, does the work that is the same in each block. The builder
writes only the calls to the provider, such as GitHub or Hetzner.
`blockverify`, the check a block must pass before mitstack trusts it, proves
those calls against a fake provider, so nothing real is created.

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

Another `github.` type, such as a webhook, takes the first row too. The fake
GitHub its tests run against, `fakegithub_test.go`, holds only repositories, so
the builder extends that file as well. Tell them so before you write code.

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
   such as these arguments for a repository:

   ```json
   {"name": "Docs Repository",
    "description": "Creates a private GitHub repository for the documentation of each app that subscribes.",
    "resources": ["github.repository"]}
   ```

   A block that works in the app's own repository, such as one that puts a file
   there, also needs `requires`, which asks mitstack for that repository:

   ```json
   {"name": "Greeting",
    "description": "Adds a greeting workflow to the repository of each app that subscribes.",
    "requires": ["github.repository"],
    "resources": ["github.workflow-file"]}
   ```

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

4. Write the code, as "How to write resources.go" or "Put a file in a
   repository" describes. Change only the files that section names, since the
   suites check the rest.

## How to write resources.go

This section is for a block that creates a GitHub repository. For another
`github.` type, use the same three methods with that type's own calls and tag,
and teach `fakegithub_test.go` its routes. Copy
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
account only through that helper, since the place a request carries it can
change. Write no check for a missing token or account: the generated code
refuses a request without a token, and the example's `ghapi.SafeRepo` call
refuses a repository name without an owner. `ref.Identity` is the map `Ensure`
returned, which the generated code hands back to `Observe` and `Delete`, and
`ref.Desired` is the request itself.

| Method | It must |
|---|---|
| `Ensure` | Derive the name from `d.SubscriptionID`, create the resource only when GitHub answers 404, tag it with `tagRepository(ctx, gh, repo, d.SubscriptionID)`, and return its identity, such as `{"repo": "acme/sub-123-docs"}` |
| `Observe` | Ask GitHub at `ref.Identity` every time, and answer `contract.Present` with its outputs, or `contract.Absent` on a 404. When `ref.Identity` is empty, because a create failed before `Ensure` returned, read the name `Ensure` would give from `ref.Desired`, as the example's `named` does |
| `Delete` | Delete the resource at `ref.Identity`, and count a 404 as success |

Send every GitHub call through the generated
`callGitHub(ctx, gh, method, path, body, out)`, which returns the HTTP status.
The example's `suffix` field ends each repository's name, so give two
repositories in one block different suffixes.

`Ensure` must tag what it creates, because the tag carries the subscription's
id and is how that subscription's resources are found. Never ask the builder
for a token: it arrives with each call.

## Put a file in a repository

The block opens a pull request in the app's repository and merges it. The kit's
`landing` package does that work, through `landing.Propose`.

1. Copy both files of the `workflow-file` folder over the generated files of
   the same name.
2. Remove the generated code that creates repositories:
   `git rm resources.go githubconn.go githubbase.go fakegithub_test.go github_wire_test.go`.
3. In `resource.go`, change the constants to the builder's file: `folder`,
   `file`, `title` and `content`. The title names the pull request. Leave the
   methods below them as they are.

`content` is the file itself, between backticks, so it cannot hold a backtick.
In a workflow, a schedule runs in UTC. Name each outside action by its full
commit id, and give the workflow only the permissions it needs. `blockverify`
does not run the workflow, so ask the builder to try it once in a repository of
their own.

Tell the builder how the block then behaves:

- The block merges its pull request itself. It waits only where the main branch
  requires a check or a review, so a team that wants to approve the file first
  must require a review.
- The block refuses to replace a file of that name that it did not write.
- A later upgrade puts the block's version back over a change the team made.
- An unsubscribe removes the file through a second pull request, merged the
  same way. It keeps a file the team changed, and says so.

## Build for another provider

Do not use `create_block` here. The kit's example is a complete block that
keeps one Hetzner firewall per subscription.

1. Copy the example from the newest kit release into a new directory, and make
   it a module of its own. Put the block's name where these lines say
   `my-block`:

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
   name for it. Read the builder's resource in it, here a Hetzner network:

   ```sh
   jq '.types[] | select(.id == "hetzner.network")' type-snapshot.json
   ```

   `outputs` names the values the block must return, and an empty list means
   none. `capability` is the provider's connection.
2. Read what the provider requires for that resource in its API reference, and
   agree each value with the builder, such as a network's address range. Ask
   also for what the resource is of no use without, such as a network's subnet.
3. In `manifest.yaml`, set the name, the description and `resources`. The `id`
   is `"@<org>/<name>"`, with the name in lower case and dashes, and the
   `owner` is `<org>`, the builder's mitstack org. Under `verbConnections`, put
   the `capability` you read. Leave `endpoint` as an example address until the
   block is published.
4. Swap the firewall for the builder's resource, in this order:

   | File | What changes |
   |---|---|
   | `block_test.go` | The fake provider: its routes, its answers and what it refuses. Keep each test and its name, and set the block's `id` where a test sends it |
   | `hetzner.go` | The calls that create, find by label and delete the resource, from the provider's API reference |
   | `block.go` | The resource's name and the key of its identity, such as `networkId` |
   | `config.go` | The observer, which asks the provider whether the resource exists |

   The kit has ready observers for some types.
   `go doc github.com/mitstack-eu/block-kit/observe` lists them, and the same
   command with a name added, such as `observe.HetznerNetwork`, shows the
   identity key it reads. When none fits, write one, and name it
   under `Observers` in `config.go`. Its `ObserveResource` method, as
   `go doc github.com/mitstack-eu/block-kit/handler.Observer` shows it, asks the
   provider and answers `contract.Absent` on a 404. Keep `main.go` as it is.
5. Keep the example's rules in the new code. Look for the subscription's label
   before a create, and set the label on what you create. Count a 404 as
   deleted, and keep the token out of every error.
6. In the `Dockerfile`, add
   `ENV MITSTACK_JWKS_URL=https://api.mitstack.dev/.well-known/jwks.json` to
   the last stage, which tells the operator whose requests to trust.

The fake provider accepts what the builder's code sends, so a pass does not
prove that the real provider does. Before publishing, ask the builder to try one
create and one delete in a test project of their own.

## Prove the block

1. Run the suite from the block's root, at the kit version its `go.mod`
   requires:

   ```sh
   gofmt -w .
   go mod tidy
   kit=$(go list -m -f '{{.Version}}' github.com/mitstack-eu/block-kit)
   go run "github.com/mitstack-eu/block-kit/verify/blockverify@$kit" --standalone .
   ```

   The first run downloads the kit and the Go toolchain it asks for. The block
   passes when the last line starts with `VERDICT: PASS`. The kit version in
   that line is the oldest one the suite accepts, not the one you use.
2. For each line marked `✗`, tell the builder in two sentences what is wrong
   and what to change, from the table under "Reading a failure". Make the
   change, then run the suite again.
3. Once it passes, commit. Push the branch when the block has a repository, and
   otherwise ask the builder where to create one. Publishing comes next: it
   runs the operator behind HTTPS and gives mitstack the manifest as it now
   stands. The console's guide at
   https://api.mitstack.dev/docs/how-to/author-and-publish-a-block#publish-a-block
   walks the builder through it.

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
| Several at once | `[build failed]` | The block does not compile | Run `go vet ./...` and fix the first error it names. When it says `undefined` of `gh.ReadFolder` or `landing.ReadBack`, the block requires a kit that is too old: run `go get github.com/mitstack-eu/block-kit@latest` and `go mod tidy`, and name that version in `.github/workflows/ci.yml`, after the `@` of `uses:` and in `kit-ref` |
| Any | Only `FAIL` | A test failed, and the line leaves out the reason | Run `go test ./...`, which prints it, and fix what it names |
| Several at once | `[setup failed]` | Go cannot resolve a module | Run `go mod tidy`, then run the suite again |
| `trust-plumbing` | `has no go.mod` or `is missing manifest.yaml` | The suite ran outside the block's root | Run it from the clone's root |
| `trust-plumbing` | `redeclares kit-owned symbol` | A function the kit owns is defined again in the block | Delete that function and use the kit's |
| `trust-plumbing` | `ghapi.Base` or `raw apiBase` | Code builds its own GitHub address | Send every GitHub call through `callGitHub` |
| `secret-safety` | `is missing a func TestNoSecretLeak_LogsEndpoint` | The operator serves its logs, and no test proves that they hold no secret | Rename a `TestNoSecretLeak` that reads `/logs`, and otherwise restore the test, as in the last row |
| `secret-safety` | `TestNoSecretLeak`, and not `is missing` | A secret, such as the GitHub token, reached a response or a log | Keep every value from `d.Secrets` out of errors, outputs and log lines |
| `teardown` | `is missing a func TestUnsubscribeDeletes` | The test that breaks a subscribe halfway and then unsubscribes is missing | Restore it, as in the last row |
| `contract`, `deliverable` or `manifest` | Anything | A file this skill leaves alone was changed or deleted | Restore it: from the folder you copied it from, such as `workflow-file`, or, for a file `create_block` wrote, with `git checkout $(git rev-list --max-parents=0 HEAD) -- <file>` |

When a line matches no row, read the whole line to the builder, say that this
skill does not cover it, and give the suite's name.
