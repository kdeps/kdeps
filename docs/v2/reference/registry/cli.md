# Registry commands

Overview: [kdeps registry](/registry/).


Search, install, and publish packages from formula registries. Install, update, and remove kdeps assets (harness prompts, tool definitions, commands, templates, schemas, model registries). An argument that names an asset set (`tools`) or item (`tools/bash_exec`) is an asset. All other arguments are packages.

## Registries

A registry is a GitHub repository of formula files (`formulas/<name>.yaml`). kdeps reads `kdeps/registry` first, then each repository listed under `registries:`. It keeps a copy of each one under `~/.kdeps/registries/<owner>/<repo>`, so search, info and install need no server.

```yaml
# ~/.kdeps/config.yaml
registries:
  - acme/tools   # github.com/acme/tools, read after kdeps/registry
```

```text
search, info, install -> ~/.kdeps/registries/<owner>/<repo>/formulas -> tarball URL -> install
                          (downloaded from GitHub on first use)
```

| Name | Meaning |
|---|---|
| `scraper` | the formula `scraper`, first match in registry order |
| `acme/tools/scraper` | the formula `scraper` in registry `acme/tools` (downloaded on first use) |
| `owner/repo` | a GitHub repository itself, not a formula |

`KDEPS_REGISTRY_ARCHIVE_URL` replaces `https://codeload.github.com` as the source of registry archives, for GitHub Enterprise. For machines without the internet, see [Offline mirror](#offline-mirror).

## Commands

Each is a top-level `kdeps` command.

| Command | Description |
|---|---|
| `kdeps search` | Search the formulas of every registry: `TEXT` matches a name, description or tag without case; `/REGEX/` is a regular expression; without either, it lists the published agents and components; `--type` and `--limit` narrow the list |
| `kdeps info` | Show what a kdeps asset is for and where it runs (`kdeps info tools/read_file`), the names of a set of assets (`kdeps info events`, and `--verbose` for a line for each), a formula and where it comes from, an installed agent or component (its version, source and inputs), or a GitHub repo's README |
| `kdeps install` | Install assets (`set`, `set/name[@version]`, with what they require), or a package from a formula (`name`, `owner/repo/name`; `@version` must be the formula's version), a GitHub repository, an address, or a local archive (`.kdeps` `.kagency` `.komponent`); `--group` installs one group of an asset pack. See [What kdeps installs](#what-kdeps-installs) |
| `kdeps uninstall` | Remove assets, or an installed agent or component. The databases of an agent stay, unless you add `--delete-data` |
| `kdeps run NAME` | Run an installed agent from any folder. `--dev` is as in `kdeps run --dev` |
| `kdeps upgrade --check` | Download every registry again, then list the installed agents, components and assets that have a newer version; installs nothing |
| `kdeps upgrade` | Upgrade assets (no args: the profile and every installed asset), or an installed agent or component to the newest version of its source. See [Upgrading a package](#upgrading-a-package). `--self` upgrades the kdeps program: see [Machine commands](/reference/cli-machine#kdeps-upgrade) |
| `kdeps list` | List installed and local components and agents, each with its version, where it came from, and the tokens that its tool definition adds in an agent loop to the LLM context; `--assets` counts the assets of kdeps on each shelf, with their context tokens; `kdeps list <shelf>` shows the assets of one shelf with version and state, and `--assets --verbose` shows them all |
| `kdeps publish [DIR]` | Publish a project for free from its folder: kdeps does the checks of `kdeps verify`, finds the GitHub repository (`git remote`) and the tag of the version, and prints the formula with a link to send it to `kdeps/registry`. When a step is missing, it prints the commands. |
| `kdeps publish OWNER/REPO@TAG` | The same for a release, from any folder: print a formula for a release on GitHub (or for the archive at a URL): kdeps downloads it, computes sha256 and reads the project file; `--no-fetch` skips the download |
| `kdeps edit NAME...` | Open a formula in the local registry copy to test a change; prints the GitHub link to publish it. The next `kdeps upgrade --check` replaces the copy, and your change with it |
| `kdeps verify [DIR]` | Check a project before you publish it: keys in its files, a `.env` that git would publish, a missing name or version |
| `kdeps mirror DIR` | Copy every registry index, every package archive, every asset version and PyBot into `DIR`, for offline installs; `--skip-assets` copies the registries and packages only. See [Offline mirror](#offline-mirror) |
| `kdeps store buy NAME` | Print the price of a paid package and the address of its page on kdeps.io, where you pay. See [Paid packages](#paid-packages) |
| `kdeps store activate` | Save the license key of your paid packages: kdeps asks for it, or reads it from stdin or from `--key` |
| `kdeps store license` | Show what your license key covers |
| `kdeps store deactivate` | Remove the saved license key |
| `kdeps trust [NAME]` | Let a package that you bought run without questions, after kdeps shows what its files say it can do; `NAME` can be a packed file of a bought package (`FILE.kdeps`); with no `NAME`, list the trusted packages; `--remove` makes a package ask again. See [What a paid package can do](#what-a-paid-package-can-do) |
| `kdeps publish FILE` | Sell a package: upload its archive to kdeps.io with a price (`--monthly` or `--one-time`). kdeps.io puts it on sale, with no pull request. See [Selling a package](#selling-a-package) |
| `kdeps store seller` | Show your paid packages, their sales and your balance; `kdeps store seller login`, `kdeps store seller payouts`, `kdeps store seller trace` and `kdeps store seller logout` |
| `kdeps profile` | Choose what assets kdeps installs: `minimum`, `workflows`, `agent`, `deploy`, `full`, `custom`, or sets and items; no name opens the picker. Items the new profile leaves out are removed |

## Offline mirror

`kdeps mirror DIR` copies everything kdeps installs into one folder: the index of each registry (`kdeps/registry` and your `registries:` list), the package archive each formula names, every version of every kdeps asset, and PyBot, the model of a new project. Run it again to bring the folder up to date; files already there with the right checksum are kept.

```bash
# On a machine with the internet
kdeps mirror /mnt/kdeps-mirror

# On the air-gapped machine: the folder itself, or any web server that serves it
export KDEPS_REGISTRY_MIRROR=/mnt/kdeps-mirror     # or https://mirror.internal/kdeps
kdeps new my-agent && cd my-agent
kdeps run --dev
```

A first copy has about 1400 files. `kdeps mirror` shows how far it is.

The mirror does not hold everything that a computer with no internet needs. Copy these yourself:

- **kdeps**: download the archive or the package for the computer from the [releases page](https://github.com/kdeps/kdeps/releases).
- **Local models**: run the agent once on a computer with the internet, then copy `~/.kdeps/models`.
- **Python**: install `python3` on a computer that has none. PyBot needs it, and the mirror does not hold the Python that kdeps downloads for PyBot.

`kdeps doctor` checks that the mirror answers.

With `KDEPS_REGISTRY_MIRROR` set, kdeps reads registries, packages and assets only from the mirror. If the mirror has no PyBot (it is from an older kdeps), kdeps downloads PyBot from the internet, except when `KDEPS_OFFLINE_MODE` is `true`. Package archives are still checked against the sha256 in their formula; a formula with no sha256 is not copied. `KDEPS_REGISTRY_ARCHIVE_URL` and `KDEPS_ASSETS_URL`, when set, take precedence for their part.

The folder layout:

| Path | Holds |
|---|---|
| `<owner>/<repo>/tar.gz/HEAD` | a registry's formulas, as `codeload.github.com` serves them |
| `packages/<sha256>` | a package archive or PyBot, named by its checksum |
| `assets/index.json`, `assets/<set>/<name>/<version>.yaml` | the kdeps assets, laid out as `KDEPS_ASSETS_URL` expects |

## What kdeps installs

| Argument | Installs |
|---|---|
| `invoice-bot` | The formula with this name, from the first registry that has it |
| `acme/tools/invoice-bot` | The formula in the registry `github.com/acme/tools` |
| `acme/invoice-bot`, `https://github.com/acme/invoice-bot` | The newest code of a public GitHub repository, with no formula |
| `acme/invoice-bot@v1.2.0`, or the address of a tag or release | The code at a tag, branch or commit |
| `acme/bots:invoice` | One folder of a repository that has several packages |
| `https://example.com/invoice-bot-1.2.0.kdeps` | The archive at an address |
| `./invoice-bot-1.2.0.kdeps` | A local archive |

An agent or agency goes to `~/.kdeps/agents/<name>`, and `kdeps run <name>` runs it from any folder. A component goes to `components/` when the current folder is a project, else to `~/.kdeps/components`. After the install, kdeps prints the variables that the agent needs and that are not set, and the command to run it. Put the variables in the `.env` file of the agent. Before the first `kdeps run` on a computer, kdeps does not have the files that it needs to list the variables: `kdeps run` names them.

Write `github:tools/bot` when the owner has the name of an asset set (`tools`). kdeps does not check the code of a repository, an address or a local file against a checksum; it does so for a formula. To change an agent before you run it, use `git clone`.

## Upgrading a package

```text
$ kdeps upgrade --check
Updated registries: kdeps/registry
invoice-bot 1.0.0 -> 1.1.0: kdeps upgrade invoice-bot

$ kdeps upgrade invoice-bot
Downloading invoice-bot@1.1.0 from registry...
✓ Upgraded invoice-bot 1.0.0 -> 1.1.0
  Kept your .env
```

- `kdeps upgrade` with no name updates the assets of kdeps, not your packages. It ends with the list of packages that have a newer version.
- Files that you added (`.env`, data, another resource) stay.
- When you changed a file and the new version has another version of it, kdeps installs the new one and keeps yours as `<file>.bak`.
- When the download, the checksum or the archive is wrong, the installed version stays as it was.
- A package is upgraded from the registry it came from. To move to another one, name it: `kdeps upgrade owner/repo/name`.
- A package from a GitHub repository is upgraded to its newest code. When you installed a tag, name the new one: `kdeps upgrade acme/invoice-bot@v1.2.0`. `kdeps upgrade --check` does not look into repositories.
- A package from a file or an address is upgraded with a file or an address: `kdeps upgrade ./invoice-bot-1.1.0.kdeps`.

kdeps writes the name, version, source and file checksums of a package to `.kdeps-installed.yaml` in its folder.

## Paid packages

A formula with a `pricing:` block is a paid package. `kdeps search` and `kdeps info` show its price. The seller sets a price for each month or a one-time price. You pay on kdeps.io, and kdeps.io sends a license key to your email. You do not need an account. In the examples here, `invoice-agency` stands for the name of the package.

```text
$ kdeps store buy invoice-agency
invoice-agency costs $15 a month.
Open this address to pay:
  https://kdeps.io/packages/invoice-agency

After you pay, kdeps.io sends a license key to your email.
Give the key to kdeps:
  kdeps store activate
Then install the package:
  kdeps install invoice-agency

$ kdeps store activate
Value for your license key:
Saved the license key of j***@example.com. It covers 1 item.

$ kdeps install invoice-agency
```

- You have one license key. Each package that you buy with the same email joins that key. When you run `kdeps store buy` with a saved key, the purchase joins the key with any email.
- `kdeps store activate` writes the key to `~/.kdeps/license.key`. Only you can read that file. In CI, set `KDEPS_KEY` as an alternative. `KDEPS_KEY` has priority over the file.
- kdeps sends the key only to kdeps.io, and only for a paid download, `kdeps store activate`, `kdeps store license` and `kdeps store buy`. A free package, a mirror and a GitHub repository get no key.
- `kdeps store license` lists each package that the key covers, its state, and the date when a subscription renews or ended.
- When a subscription ends, the packages that you installed continue to run. `kdeps install` and `kdeps upgrade` stop for that package until you buy it again.
- An [asset pack](/reference/registry/formula-spec#asset-pack) can have groups: parts that you can buy one at a time. `kdeps info` lists each group with its price and its items. `kdeps install finance-pack --group ledger` installs one group. With no `--group`, kdeps installs the whole pack, or the groups that your key covers.
- `kdeps profile custom` lists the paid asset packs below the asset sets, with their prices. The ones that your key covers are ticked. Type `p1` to tick or untick the first one.
- If you lose the key, get a new one at `https://kdeps.io/license/lost`. The old key continues to work.
- A package that you buy is for you or your own organization. You may not share or resell it: see [Your copy is marked](#your-copy-is-marked).

### Your copy is marked

kdeps.io marks each copy that you download with your email and your order number. The mark is a file, `KDEPS-LICENSE.txt`, in the installed package. It also has the terms in short: you may install, run and change the package for yourself or inside your own organization, and you may not share, publish or resell it. The full terms are at `https://kdeps.io/terms/paid`.

```text
$ kdeps install invoice-agency
...
Licensed to dana@example.com, order KD-7. This copy names them in KDEPS-LICENSE.txt, and it may not be shared or resold.
```

- When a copy is found where it should not be, its seller can ask kdeps.io whose copy it is. kdeps.io then tells the seller the email and the order number of that copy.
- kdeps still checks that the package is the file that the seller uploaded. kdeps.io puts the mark in front of that file and does not change the file. kdeps takes the mark off, accepts it only when it is that one license file, checks the `sha256` of the formula against the rest, and writes the license file into the installed package.
- An asset pack has no folder of its own, so kdeps prints the line and writes no file.
- A kdeps from before the mark cannot install a paid package when kdeps.io takes real payments: kdeps.io asks it to update.

### What a paid package can do

A paid package is code of its seller. Nobody at Kdeps reviews it. kdeps gives you two things to decide with: a list of what the package can do, and a question before each step that can change something.

**The list.** kdeps.io reads the archive that the seller uploads, and kdeps reads the files again when it installs them. The seller does not write the list. The page of the package shows it, and so do `kdeps info`, `kdeps store buy` and `kdeps install`:

```text
$ kdeps store buy invoice-agency
invoice-agency costs $15 a month.

What it can do (kdeps.io read this from the files that the seller uploaded; the seller did not write it):
  - Runs commands or scripts on your computer
  - Sends requests over the internet
  Internet addresses in its files: api.example.com
  Settings and keys it reads: INVOICE_API_KEY
  This is a reading of the files, not a safety check: a package can do things that the list does not show, and kdeps does not isolate the commands that a package runs.
```

The list names the kinds of step and tool in the files, the internet addresses in them, and the settings they read with `env()` or list in `.env.example`. It cannot know what a script does when it runs, and an address that a script builds is not in it.

**The question.** When no `KDEPS_PERMISSION_MODE` is set, a workflow, an agency or a component that you bought runs in ask mode, and in that run a step asks too:

- Each step that can change something asks one time in a run of kdeps: a command, a script, a request, a component that is not read-only. The question shows the step as its file has it. A yes is for that step until kdeps stops.
- Each tool call of a model that can change something asks, as in [ask mode](/reference/agent-loop/tools#permission-modes).
- In a chat, you answer at the prompt. In any other run at a terminal, kdeps asks on the terminal: `y` runs the step, `a` trusts the package, and any other key refuses.
- With no one to answer, as on a server, in a container or in a scheduled run, kdeps refuses the step, and the error names the command below. A model gets only the read-only tools.
- A component that you bought asks in the same way when a project of your own calls it. The rest of your project runs as before.

`kdeps trust NAME` shows the list and asks you one time. After a yes, the package runs as your own projects do. Use `--yes` in a script. The yes is for the installed version: after `kdeps upgrade` the package asks again. `kdeps trust --remove NAME` makes it ask again, and `kdeps trust` lists the trusted packages. kdeps keeps the list in `~/.kdeps/trusted-packages.yaml`.

- A mode that you set counts in place of the questions, for a trusted package too: `KDEPS_PERMISSION_MODE=danger-full-access` runs everything, and `read-only` refuses each step that can change something. See [Safety](/reference/safety).
- A free package, a package from GitHub or a file, and your own projects do not ask: they run in the mode that you set, and with full access when you set none.
- A bought agent in an agency of your own asks when an `agent:` step of another agent calls it, and so do the agents that it calls. As the entry agent of the agency, it makes the whole run ask. `kdeps trust NAME` and a mode that you set count for it as for any bought package. A packed file (`.kdeps`) of a bought package is known by the `KDEPS-LICENSE.txt` in it, and so is a folder that lost the record of its install: both ask, and `kdeps trust FILE.kdeps` ends the questions. A packed agent of your own has no such file and does not ask.
- An asset pack does not ask. Its tools and recipes become assets of kdeps, and the mode of the run that uses them counts.
- The questions let you see and refuse a step. They do not isolate it: a step that you let run has the rights of kdeps on your computer. Trust a package only when you trust its seller, or run it in a container or as a user with limited rights.

## Selling a package

You can sell a workflow, an agency, a component or an [asset pack](/reference/registry/formula-spec#asset-pack) on kdeps.io. You pay nothing to start. kdeps.io keeps 15% of each payment, and you get 85%.

```text
$ kdeps store seller login
GitHub asks you to approve the app Kdeps. Kdeps gets your public profile only: your GitHub name.
Kdeps cannot see your private repositories, and it cannot change anything in your account.

Open this address:
  https://github.com/login/device
Type this code:
  ABCD-1234

kdeps waits until you did...
Signed in as acme

Next steps:

Set up how you get paid:
  kdeps store seller payouts

Put a package up for sale:
  kdeps publish --help

See your sales and your balance:
  kdeps store seller

$ kdeps store seller payouts
Open this address to give Stripe your details:
  https://connect.stripe.com/setup/...

When you are done there, run this again. It says if payouts are ready:
  kdeps store seller payouts

$ kdeps build --to package .
$ kdeps publish invoice-agency-1.2.0.kagency --monthly 15
```

1. **Sign in.** `kdeps store seller login` prints a code. Type it at GitHub. Your GitHub name is your seller name. kdeps.io asks GitHub for no permission: GitHub shows the request as "Access public information (read-only)". Kdeps cannot see your private repositories, and it cannot change anything in your account. Only a seller signs in: a buyer does not, and a person who publishes a free package does not.
2. **Set up payouts.** `kdeps store seller payouts` prints the address of pages at Stripe. Give your identity and bank details there, one time. kdeps.io does not see them. To change your bank account or your details later, run `kdeps store seller payouts` again: it prints the address of your own page at Stripe, which works one time and for a few minutes. This needs a kdeps release after 3.49.0: 3.49.0 only says that payouts are ready.
3. **Publish.** `kdeps publish` uploads the archive, and kdeps.io puts the package on sale. Give `--monthly` for a subscription or `--one-time` for a price that the buyer pays one time. The lowest price is 5 US dollars. The command prints the address of the page of the package.

The package is for sale when the command ends. You open no pull request: kdeps.io writes the formula, and the registry gets its copy some minutes later. From then, `kdeps store buy` and `kdeps install` find the package. To change the price, run the same command with the new price. To publish a new version, build the new archive and publish it the same way.

kdeps.io does not list a package whose name is the name of a free package or of a package of another seller, or whose archive it holds (see below): the command says why.

This needs a kdeps release after 3.49.0. With 3.49.0 or older, `kdeps publish` prints the formula with the price, your seller name and the checksum: add it as `formulas/<name>.yaml` to `kdeps/registry` in a pull request from your own GitHub account, and the package is for sale when the pull request is merged.

kdeps.io pays you one time each month, when your balance out of the 30-day hold is 50 US dollars or more. When a buyer gets a refund after you were paid for that sale, you owe that share back: `kdeps store seller` shows the amount, and the next payouts are smaller by it.

A buyer gets every file of the archive. To leave a file or a folder out, such as your own test data, name it in `.kdepsignore` in the project folder before `kdeps build --to package`.

When Stripe has checked your identity and asks for nothing more, kdeps.io shows a "Verified seller" badge next to your name, and `kdeps info` and `kdeps store buy` name you as a verified seller. `kdeps store seller` says where your badge stands. The badge says who sells. It does not say that a package is safe. While kdeps.io is in test mode, no seller has the badge: Stripe checks no real identity there.

kdeps.io checks each archive when you upload it. It refuses an archive that is not a gzip tar file (the `.kdeps`, `.kagency` and `.komponent` files of `kdeps build --to package` are), that is larger than 50 MB, that has a path out of its folder or a link, or that has a file that can hold your own keys (`.env`, a private key). A `.env.example` is fine. A version does not change after you publish it: give a new archive a new version.

kdeps.io also refuses an archive with a file named `KDEPS-LICENSE.txt` at the top. kdeps.io writes that file itself into the copy of each buyer.

### The page of a paid package {#the-page-of-a-paid-package}

A paid package has no public repository. Its page on kdeps.io shows the `README.md` at the top of the archive that you uploaded. You upload nothing else.

- **Pictures.** Name a picture with a relative path, and put the file in the package: `![The inbox](screenshots/inbox.png)`. The page shows the first picture at its top.
- **A demo video.** Write it as a picture: `![A one minute demo](screenshots/demo.mp4)`. The page shows a player. Keep the video small, because it is part of the archive (50 MB at most) and each buyer downloads it.
- The file types are PNG, JPEG, WebP, GIF, MP4 and WebM, and a README can show 40 files at most.

**The README and the files it shows are public** when the package is for sale. Every other file of the archive is only for buyers: a link in the README to one of them is shown as plain text. A file that your `.kdepsignore` leaves out of the package cannot be shown.

### When a copy is shared {#when-a-copy-is-shared}

A package is a gzip tar file, so a buyer can unpack it and pass it on. kdeps.io does two things about that. Each buyer accepts terms that forbid sharing and reselling (`https://kdeps.io/terms/paid`). And each copy that a buyer downloads has the file `KDEPS-LICENSE.txt`, with the email of the buyer, the order number, and a code on its `Mark` line.

When you find a copy of your package where it should not be, ask kdeps.io whose copy it is. Give the code, the license file, the folder of the copy, or its archive:

```text
$ kdeps store seller trace ./found/invoice-agency.kdeps
This copy of invoice-agency 1.2.0 was sold to dana@example.com
Order:      KD-7 (active)
Downloaded: 3 times, first on 2026-12-31, last on 2027-01-02
```

- The answer is what kdeps.io recorded for the code. A person can edit the email in the file, so trust the answer and not the file. kdeps says so when the two are not the same.
- You get an answer only for your own packages.
- The mark is not copy protection. A person can delete the file before they share a copy, and then kdeps.io cannot tell whose copy it is. The mark finds a copy that was passed on as it is, and the terms let you act on it.
- To end the license of a buyer who shared your package, write to Kdeps with the order number.

For an asset pack, give `--name`, `--version` and `--type asset-group`, because the archive has no project file. To sell a part of the pack on its own, publish the pack first, then upload the archive of that part with `--group` and a price of the same kind: kdeps.io adds the group to the listing.

```bash
kdeps publish finance-pack.tar.gz --name finance-pack --version 1.0.0 --type asset-group --monthly 15
kdeps publish ledger.tar.gz --name finance-pack --version 1.0.0 --group ledger --monthly 5
```

`kdeps store seller` shows your packages, their sales and your balance. Your share of a payment is in a hold for 30 days, because a buyer can get a refund in the first 14 days. After the hold it is available. kdeps.io pays the available balance out each month when it is 50 US dollars or more.

It also shows two states that need you. An upload that the scan of kdeps.io holds is under `Held`, with what the scan found: it is not for sale until a person at Kdeps lets it pass. A package that Kdeps took off kdeps.io is `off the shop`: nobody can buy or install it, buyers who paid too. `kdeps install` then says so. Kdeps can stop the subscriptions of such a package and refund its buyers of the last 14 days, and your balance is smaller by each refund.

`kdeps store seller login` writes a seller token to `~/.kdeps/seller.token`. In CI, set `KDEPS_SELLER_TOKEN` as an alternative.

## LLM context tokens

`kdeps install`, `kdeps upgrade` and `kdeps list` estimate what each item adds to the model's context (about 4 bytes per token). A package installed from the registry is a tool of a chat loop, so its name, description, and input schema count:

```text
$ kdeps install invoice-bot
✓ Installed invoice-bot (workflow) @1.0.0
  Reads the total and the due date from an invoice.
  LLM context: about 96 tokens as a tool of an agent loop (its tool definition)
```

## Examples

```bash
kdeps search invoice
kdeps search '/^invoice-/'
kdeps install invoice-bot
kdeps install acme/tools/invoice-bot
kdeps install https://github.com/acme/invoice-bot
kdeps install ./my-component-1.0.0.komponent
kdeps list
kdeps info invoice-bot
kdeps info tools/read_file           # an asset: its purpose, where kdeps runs it, its state
kdeps uninstall invoice-bot          # stops when the agent has data; --delete-data deletes it too
kdeps upgrade invoice-bot
kdeps publish acme/invoice-bot@v1.2.0
kdeps verify

# kdeps assets
kdeps install tools/bash_exec      # one asset, with what it requires; prints ~tokens it adds to the LLM context
kdeps upgrade --check                       # newest formulas; lists what kdeps upgrade would change
kdeps upgrade                      # every installed asset to its newest version; not the agents and components that you installed
kdeps upgrade invoice-bot          # one installed agent or component
kdeps uninstall presets/frugal
kdeps list --assets                # one line for each shelf: count, ~context tokens
kdeps list rag                     # one shelf: version, state, ~context tokens; the id stays tools/embedding_search
kdeps profile agent                # install the agent profile
```

## Publishing a free package {#publishing-a-package}

A registry is a GitHub repository. Packages live in the author's own GitHub repo; the registry holds one formula file per package. Publish to `kdeps/registry`, or to a registry of your own. A free package needs only `kdeps publish` and a pull request, as below. With a price and a file, `kdeps publish` uploads the package to sell it on kdeps.io (see [Selling a package](#selling-a-package)).

A project that `kdeps new` made can be published as it is. The package has the `name`, `version` and `description` under `metadata:` in `workflow.yaml`, `agency.yaml` or `component.yaml`.

```bash
# 1. Check the project: no keys in it, and it is correct
kdeps verify
kdeps validate

# 2. Tag a release. The tag is v and the version in the project file
git tag v1.2.0
git push origin HEAD v1.2.0

# 3. In the project folder: print the formula (downloads the release and computes its sha256)
kdeps publish

# 4. Open the link that it prints: a page of GitHub with the formula filled in.
#    Propose the file as a pull request to https://github.com/kdeps/registry
```

`kdeps publish` prints the formula on standard output, and the link and the warnings on standard error. Thus `kdeps publish > my-agent.yaml` saves only the formula.

With kdeps 3.48.0 or older, name the release: `kdeps publish <owner>/<repo>@v1.2.0`.

| `kdeps publish` says | What to do |
|---|---|
| `my-agent 1.2.0 is not on GitHub yet` | Run the commands that it prints: they start from the state of your folder |
| `GitHub has no release v1.2.0 in acme/my-agent` | Push the tag, or make the repository public |
| `the files changed after v1.2.0` | The release does not have the changes. Raise `metadata.version`, commit and tag |
| `kdeps/registry already has a package my-agent` | Another person has the name. Change `metadata.name`, and release a new version |
| `my-agent 1.1.0 is in the list of kdeps.io` | This is an update. The link opens the formula to replace |
| `the project is the folder bots/my-agent of its repository` | A package from GitHub is a whole repository. Use a repository for each package, or publish the address of an archive |

`kdeps verify` stops on:

| Finding | What to do |
|---|---|
| A key in a file, for example `sk-...` in a script | Read it with `env('NAME')` or `secret('NAME')` |
| A credential field with a fixed value | Use `env('NAME')`, or leave it empty |
| A `.env` file, or one such as `.env.staging`, that git does not ignore | Add `.env` and `.env.*` to `.gitignore` (`kdeps new` does this) |
| No name or version, or another one in `kdeps.pkg.yaml` | Change `metadata:` in the project file |

It warns about a package with no description, and about a model that every user of the package then needs. It also warns when the only model of the package is `pybot`: PyBot is a rule-based chatbot with fixed answers, so who installs the package gets those answers until they run `kdeps model NAME`. A warning does not stop a publish. If you mean to ship with PyBot, say it in the README.

### Your own registry

Any GitHub repository with a `formulas/` folder is a registry. Commit the printed formula there as `formulas/<name>.yaml`. Then anyone can install the package, with no setup:

```bash
kdeps install <owner>/<repo>/<name>
```

To find its packages with `kdeps search` and by their short name, list the repository under [`registries:`](#registries).

### License and tags: kdeps.pkg.yaml

This file is optional. It adds what the project file has no place for:

```yaml
# kdeps.pkg.yaml, next to workflow.yaml
license: Apache-2.0
tags: [invoice, pdf]
```

### Formula file format

```yaml
# formulas/my-agent.yaml
name: my-agent
version: 1.2.0
type: workflow
github: owner/my-agent-repo
tarball: https://github.com/owner/my-agent-repo/archive/refs/tags/v1.2.0.tar.gz
sha256: <computed by kdeps publish>
description: ...
tags: [llm, chat]
license: Apache-2.0
```

`kdeps install` downloads from the GitHub tarball URL and verifies the SHA256 locally.

### Packages that Kdeps hid

Each package page on kdeps.io has a link to report the package. When a report shows a problem, Kdeps hides the package on kdeps.io while it looks at it. `kdeps install` and `kdeps upgrade` then stop for that package and say why:

```
Kdeps hid bad-bot on kdeps.io while it looks at a problem that was reported with it, so kdeps did not install it.
If you installed it before, do not run that copy until the notice on https://kdeps.io/packages/bad-bot is gone
```

- Before it installs a free package of `kdeps/registry`, kdeps reads the list of hidden packages from kdeps.io. It asks for the full list, not for one name, so kdeps.io does not learn which package you install. kdeps sends no license key with the question.
- If kdeps.io does not answer in 3 seconds, the install continues.
- kdeps does not ask when `KDEPS_REGISTRY_MIRROR` is set, for a package of another registry, or for a package from GitHub, an address or a file.
- For a paid package, the download itself says that Kdeps took it off kdeps.io.

### Signed formulas

A formula can carry an SSH signature, so users can check that a registry entry came from its author and was not changed. Sign with the SSH key you already have; `ssh-keygen` writes `formulas/<name>.yaml.sig` next to the formula, and you add both files to the registry PR:

```bash
ssh-keygen -Y sign -n kdeps-formula -f ~/.ssh/id_ed25519 formulas/my-agent.yaml
```

Users list the keys they trust for each registry in `~/.kdeps/config.yaml`, as `authorized_keys` lines:

```yaml
registry_keys:
  acme/tools:
    - ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAA... alice
require_signed: false   # true: install only formulas with a trusted signature
```

Before `kdeps install` and `kdeps upgrade` download a package, they check its formula:

| Formula | Result |
|---|---|
| Signed by a key listed for its registry | Installs; prints the key's fingerprint |
| Signature does not match the formula | Refused |
| Signed by a key not listed, while the registry has keys or signatures are required | Refused |
| Signed, no keys are listed for the registry, and signatures are not required | Installs; prints the fingerprint to add under `registry_keys` |
| Unsigned, and signatures are required | Refused |
| Unsigned, while the registry has keys | Installs with a warning |
| Unsigned, no keys and no requirement | Installs |

`kdeps info NAME` shows a formula's signature: `none`, `trusted` with the key fingerprint, or why kdeps install would refuse it. `KDEPS_REQUIRE_SIGNED=1` turns on `require_signed` for one command. A [mirror](#offline-mirror) keeps the signature files, so formulas are checked offline as well.

## See also

- [Registry formula specification](/reference/registry/formula-spec) - formula file format and publishing workflow
- [CLI overview](/reference/cli) - global flags, exit codes, env vars
- [Components reference](/reference/agencies/component-reference) - component packaging and publishing
- [Packaging commands](/reference/deploy/cli) - bundle and build
