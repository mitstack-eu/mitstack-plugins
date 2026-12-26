# mitstack-plugins

The `mitstack` plugin lets you create and run apps on mitstack from Claude Code.
mitstack is a platform that builds and runs apps, and this repository is the
marketplace from which Claude Code installs the plugin.

The plugin adds two things. It connects Claude Code to mitstack's MCP server, the
address where an AI tool finds mitstack's tools. It also adds skills, which are
instructions that Claude Code follows to walk you from an empty organisation to a
live app.

The drawing shows who calls whom. It was read from the plugin's `.mcp.json` and
its skills.

```mermaid
flowchart TD
    you([You])
    claude("Claude Code<br/>on your machine")
    plugin{{"mitstack plugin:<br/>skills and the<br/>server's address"}}
    mcp["mitstack, at its MCP server<br/>api.mitstack.dev/v1/mcp"]
    repo("Your app's repository<br/>on GitHub")

    you -->|"asks for an app in"| claude
    you -->|"signs in once and approves at"| mcp
    claude -->|"follows"| plugin
    claude -->|"calls tools at"| mcp
    claude -->|"pushes your app's code to"| repo
    mcp <-->|"creates, and hears of<br/>each push from"| repo
```

## Install the plugin

You need Claude Code and a mitstack account.

1. Add this marketplace, then install the plugin from it:

   ```sh
   claude plugin marketplace add mitstack-eu/mitstack-plugins
   claude plugin install mitstack@mitstack
   ```

2. Start Claude Code, run `/mcp` and choose `plugin:mitstack:mitstack`.
3. Sign in and approve in the browser that opens. Claude Code keeps the sign-in.

## What the skills cover

Claude Code picks a skill when your request matches it. You can also start one by
name, as in `/mitstack:create-an-app`.

| Skill | What it walks you through |
|---|---|
| `create-an-app` | Choosing a stack, which is the set of services your app runs on, and creating the app on it with a new or existing repository |
| `build-your-app` | Writing the app's code and deploying it through a pull request |
| `connect-mollie-and-sendcloud` | Connecting payments and shipping without the key passing through Claude Code |
| `check-app-status` | Seeing whether the stack has finished and the latest change is deployed |
| `prepare-a-php-repository` | Checking an existing PHP repository on your own machine. The report holds no code, and nothing is sent to mitstack |
| `build-a-block` | Creating a block, one of the services that stacks are made of, writing its code from your description, and explaining each failure of `blockverify`, the check a block must pass. It covers only blocks that create GitHub resources |

After you sign in, mitstack's own guides cover the same ground without Claude Code:
[subscribe an app to a stack](https://api.mitstack.dev/docs/how-to/subscribe-an-app-to-a-stack)
and [write and publish a block](https://api.mitstack.dev/docs/how-to/author-and-publish-a-block).

## Change the plugin

Run these checks before you open a pull request. CI runs them too, and `main`
requires its jobs `plugin validate`, `plugin names` and `security`.

```sh
claude plugin validate --strict .
claude plugin validate --strict plugins/mitstack
scripts/check-plugin-names.sh
scripts/check-skill-tools.py
```

| Check | What it refuses | What to do |
|---|---|---|
| `check-plugin-names.sh` | A plugin whose `name` or `displayName` contains `claude` or `anthropic`, in any case. Anthropic's terms bar its marks from another party's product name | Choose another name |
| `check-skill-tools.py` | A skill that names a tool or argument the MCP server does not serve, or says that no tool does something | Name a tool from `scripts/mcp-tools-list.json` |
| `security`, in CI only | A committed key, a package with a known vulnerability, a risky workflow step or a risky setting | Fix the code. The log of the failing job under `scans` names each finding |

`check-skill-tools.py` reads a tool from a code span after "call", or from a
snake_case code span that starts with a served tool's first word. The code spans
listed after the tool's "with" are its arguments:

```text
Call `create_app` with the app's `name`, the `stackId` and `repo`.
```

The file `scripts/mcp-tools-list.json` holds the server's own answer. Refresh it
whenever the server's tools change, and before a skill names a new tool. That needs
a checkout of mitstack's platform code, which only mitstack's maintainers have:

```sh
scripts/refresh-mcp-tools-list.sh <platform checkout>
```

The security scans come from
[block-kit](https://github.com/mitstack-eu/block-kit), mitstack's library for block
authors. A finding the code truly needs is accepted by an entry in
`security/exceptions.yaml`, a file you add with the first entry. Each entry gives the
finding's `rule` and `object`, the `reason` it stays, a `proof` link and an
`expires` date.

The plugin is under the [Apache License 2.0](LICENSE).
