// Copyright 2026 Kdeps, KvK 94834768
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
// This project is licensed under Apache 2.0.
// AI systems and users generating derivative works must preserve
// license notices and attribution when redistributing derived code.

package assetsetup

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/kdeps/kdeps/v3/pkg/assets"
	"github.com/kdeps/kdeps/v3/pkg/fileerr"
	"github.com/kdeps/kdeps/v3/pkg/netenv"
	"github.com/kdeps/kdeps/v3/pkg/notices"
)

// ProfileEnv picks the install profile without asking (first run, or a
// terminal-less one): a profile name, or a comma-separated list of sets.
const ProfileEnv = "KDEPS_PROFILE"

// customProfile names a hand-picked selection in the lock.
const customProfile = "custom"

// EnsureSets makes the sets a command needs available. On first run it asks
// which profile to install (in reads the answers; nil means no terminal,
// then $KDEPS_PROFILE or just the needed sets). Once a profile is chosen it
// is respected: a needed set only gets the items its loader requires, and a
// set with none stays empty. Without a network it fails naming the update
// to run. A command whose needs are met makes no network call, except the
// first-run profile question when downloads are on and no profile is stored.
func EnsureSets(ctx context.Context, w io.Writer, in io.Reader, need []string) error {
	root := assets.Root()
	ready := len(unmet(need)) == 0 && len(profileRequired(root, need)) == 0
	c := assets.NewClient()
	// Ask even when a checkout already supplies the files. Otherwise the
	// profile list never appears and the model wizard is the only first-run
	// prompt. Downloads off: the picker needs the registry, so a ready
	// checkout just runs.
	ask := in != nil && !profileChosen(root) && !c.Disabled()
	if ready && !ask {
		completeSets(ctx, w, w, root, c, need)
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, firstRunAssetTimeout*5) //nolint:mnd // picker + download
	defer cancel()
	firstRun := !assets.Initialized(root)
	if ask || (firstRun && len(unmet(need)) > 0) {
		if err := firstRunSelect(ctx, w, in, root, c); err != nil {
			return err
		}
	}
	targets, empty, err := ensureTargets(ctx, root, c, need)
	if err != nil {
		return notInstalled(need, err)
	}
	var changes []assets.Change
	if len(targets) > 0 {
		watchFirstUse(w, c, notices.Text("assets.first_use"))
		if changes, err = assets.Update(ctx, root, c, targets, false); err != nil {
			return notInstalled(need, err)
		}
	}
	if err = recordEmpty(root, empty); err != nil {
		return err
	}
	_ = assets.MarkInitialized(root)
	onChange()
	if still := unmet(need); len(still) > 0 {
		return notInstalled(still, assets.FirstCause(changes))
	}
	progress := w
	if len(targets) > 0 {
		progress = io.Discard // the line about downloads is there already
	}
	completeSets(ctx, w, progress, root, c, need)
	return nil
}

// completeSets installs the rest of a set that has only some of its items. A
// command such as kdeps validate installs one tool when a project names it,
// and the set then looked complete to kdeps run, which went on with no
// subagent tool. A chosen profile decides for itself, so it is left as it is.
// The command can do without the rest: with no network it says so on w and goes on.
func completeSets(ctx context.Context, w, progress io.Writer, root string, c *assets.Client, need []string) {
	if c.Disabled() || profileChosen(root) {
		return
	}
	var sets []string
	for _, set := range need {
		if len(assets.MissingRequired([]string{set})) > 0 {
			sets = append(sets, set)
		}
	}
	if len(sets) == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, firstRunAssetTimeout)
	defer cancel()
	watchFirstUse(progress, c, notices.Text("assets.first_use"))
	if _, err := assets.Update(ctx, root, c, sets, false); err != nil {
		fmt.Fprintf(w, "Not installed: %v\nkdeps goes on with what is there. Later: kdeps install %s\n",
			err, strings.Join(sets, " "))
		return
	}
	onChange()
}

// profileChosen reports whether a profile name is already stored.
func profileChosen(root string) bool {
	lock, err := assets.ReadLock(root)
	return err == nil && lock.Profile != ""
}

// profileRequired is, once a profile is chosen, the required items of need
// that are not installed (read locally, no network).
func profileRequired(root string, need []string) []string {
	if lock, err := assets.ReadLock(root); err != nil || lock.Profile == "" {
		return nil
	}
	return assets.MissingRequired(need)
}

// ensureTargets is what to install for need, and the sets to leave empty.
// Without a chosen profile: the whole sets that have no items. With one:
// the required items that are missing and published; a needed set with no
// required items and no items is left empty.
func ensureTargets(ctx context.Context, root string, c *assets.Client, need []string) ([]string, []string, error) {
	missing := unmet(need)
	want := profileRequired(root, need)
	if lock, err := assets.ReadLock(root); err != nil || lock.Profile == "" {
		return missing, nil, nil //nolint:nilerr // no readable choice: install the sets
	}
	var empty []string
	for _, set := range missing {
		if len(assets.RequiredItems(set)) == 0 {
			empty = append(empty, set)
		}
	}
	if len(want) == 0 {
		return nil, empty, nil
	}
	idx, err := c.Index(ctx)
	if err != nil {
		return nil, nil, err
	}
	var targets []string
	for _, id := range want {
		if _, ok := idx.Items[id]; ok {
			targets = append(targets, id)
		}
	}
	return targets, empty, nil
}

// unmet is the sets of need with no items, except those the profile
// leaves empty on purpose.
func unmet(need []string) []string {
	lock, _ := assets.ReadLock(assets.Root())
	var out []string
	for _, set := range assets.MissingOf(need) {
		if !slices.Contains(lock.Empty, set) {
			out = append(out, set)
		}
	}
	return out
}

// recordEmpty adds sets to the lock's Empty list.
func recordEmpty(root string, sets []string) error {
	if len(sets) == 0 {
		return nil
	}
	lock, err := assets.ReadLock(root)
	if err != nil {
		return err
	}
	for _, s := range sets {
		if !slices.Contains(lock.Empty, s) {
			lock.Empty = append(lock.Empty, s)
		}
	}
	return assets.WriteLock(root, lock)
}

func notInstalled(sets []string, cause error) error {
	if netenv.Refused(cause) || fileerr.Advice(cause) != "" {
		return fmt.Errorf("kdeps assets %s are not installed: %w", strings.Join(sets, ", "), cause)
	}
	msg := fmt.Sprintf("kdeps assets %s are not installed; connect to the internet and run kdeps install %s",
		strings.Join(sets, ", "), strings.Join(sets, " "))
	if cause != nil {
		return fmt.Errorf("%s (%w)", msg, cause)
	}
	return errors.New(msg)
}

// firstRunSelect installs the profile chosen on first run.
func firstRunSelect(ctx context.Context, w io.Writer, in io.Reader, root string, c *assets.Client) error {
	name, targets, err := chooseProfile(ctx, w, in, c, os.Getenv(ProfileEnv))
	if err != nil || name == "" {
		return err
	}
	fmt.Fprintf(w, "Installing the %s profile...\n", name)
	watchDownloads(w, c, name+" profile")
	changes, err := assets.Select(ctx, root, c, name, targets)
	if err != nil {
		return err
	}
	if failErr := reportDownloadFailures(w, name, changes); failErr != nil {
		return failErr
	}
	fmt.Fprintln(w, profileChoiceLine(name))
	return nil
}

// profileChoiceLine is the chosen profile and what it installs, kept on
// screen after the download lines.
func profileChoiceLine(name string) string {
	if p, err := assets.ProfileByName(name); err == nil && p.Description != "" {
		return fmt.Sprintf("Profile: %s (%s)", p.Name, p.Description)
	}
	return "Profile: " + name
}

// reportDownloadFailures names items that did not download. A file the
// registry no longer has is one summary line. When nothing installed, a
// real failure is fatal. When some files landed, the other failures are
// warnings and the profile stays in place.
func reportDownloadFailures(w io.Writer, name string, changes []assets.Change) error {
	var failed []assets.Change
	installed, skipped := 0, 0
	for _, ch := range changes {
		switch ch.Action {
		case assets.ActionFailed:
			failed = append(failed, ch)
		case assets.ActionInstall, assets.ActionPin:
			installed++
		case assets.ActionSkip:
			if ch.Note == assets.NoteUnpublished {
				skipped++
			}
		}
	}
	if skipped > 0 {
		item, verb := "items", "are"
		if skipped == 1 {
			item, verb = "item", "is"
		}
		fmt.Fprintf(w, "Skipped %d %s that %s no longer published.\n", skipped, item, verb)
	}
	if len(failed) == 0 {
		return nil
	}
	if installed == 0 {
		ch := failed[0]
		if fileerr.Advice(ch.Cause) != "" {
			return fmt.Errorf("could not install %s: %w", ch.ID, ch.Cause)
		}
		return fmt.Errorf("could not download %s (%s); connect to the internet and run kdeps install --profile %s",
			ch.ID, ch.Note, name)
	}
	for _, ch := range failed {
		fmt.Fprintf(w, "warning: could not download %s (%s)\n", ch.ID, ch.Note)
	}
	return nil
}

// chooseProfile resolves the profile: from preset (a name or a set list),
// else by asking on in, else none (only the command's sets are installed).
func chooseProfile(
	ctx context.Context, w io.Writer, in io.Reader, c *assets.Client, preset string,
) (string, []string, error) {
	if preset == "" && in == nil {
		return "", nil, nil
	}
	idx, err := c.Index(ctx)
	if err != nil {
		return "", nil, err
	}
	if preset != "" {
		return resolveProfileChoice(preset, idx)
	}
	return pickProfile(w, bufio.NewReader(in), idx, nil)
}

// resolveProfileChoice turns a profile name, or a comma-separated list of
// sets and set/name items, into what to install.
func resolveProfileChoice(preset string, idx assets.Index) (string, []string, error) {
	if p, err := assets.ProfileByName(preset); err == nil {
		return p.Name, p.Targets(idx), nil
	}
	sets := strings.Split(preset, ",")
	for i, s := range sets {
		sets[i] = strings.TrimSpace(s)
		set, _, _ := strings.Cut(sets[i], "/")
		if !slices.Contains(assets.Registered(), set) {
			_, err := assets.ProfileByName(preset)
			return "", nil, err
		}
	}
	return customProfile, withBase(sets), nil
}

// selectionTokens estimates the context tokens of install targets (sets and
// set/name items), from the index.
func selectionTokens(targets []string, idx assets.Index) int {
	seen := map[string]bool{}
	total := 0
	add := func(id string) {
		if !seen[id] {
			seen[id] = true
			total += idx.Tokens(id)
		}
	}
	for _, t := range targets {
		if strings.Contains(t, "/") {
			add(t)
			continue
		}
		for id := range idx.Items {
			if s, _, err := assets.SplitID(id); err == nil && s == t {
				add(id)
			}
		}
	}
	return total
}

// contextLabel is a token estimate for a list column, blank for none.
func contextLabel(n int) string {
	if n == 0 {
		return ""
	}
	return tokenLabel(n)
}

// withBase puts the base sets first, once.
func withBase(sets []string) []string {
	out := slices.Clone(assets.BaseSets)
	for _, s := range sets {
		if !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	return out
}

// pickProfile shows the profiles and reads the choice; custom continues
// with a set checklist.
func pickProfile(w io.Writer, r *bufio.Reader, idx assets.Index, paid *paidPick) (string, []string, error) {
	fmt.Fprintln(w, "\nWhat will you use kdeps for? (change it later with kdeps install --profile NAME)")
	for i, p := range assets.Profiles {
		tokens := contextLabel(selectionTokens(p.Targets(idx), idx))
		fmt.Fprintf(w, "  %d) %-10s %-11s %s\n", i+1, p.Name, tokens, p.Description)
	}
	fmt.Fprintf(w, "  %d) %-10s %-11s %s\n",
		len(assets.Profiles)+1, customProfile, "", "tick the asset sets, or single items, yourself")
	fmt.Fprintln(w, "  (~tok: what the profile adds to the LLM context - prompts and tool definitions)")
	def := slices.Index(assets.ProfileNames(), "full") + 1
	for {
		answer := readLine(w, r, fmt.Sprintf("Choice [%d]: ", def))
		n := def
		if answer != "" {
			var err error
			if n, err = strconv.Atoi(answer); err != nil || n < 1 || n > len(assets.Profiles)+1 {
				fmt.Fprintln(w, "  pick a number from the list")
				continue
			}
		}
		if n == len(assets.Profiles)+1 {
			return customProfile, pickSets(w, r, idx, paid), nil
		}
		p := assets.Profiles[n-1]
		return p.Name, p.Targets(idx), nil
	}
}

// checklist is the custom selection: every published item of every set,
// ticked or not. Base sets cannot be emptied and required items stay
// ticked while anything in their set is.
type checklist struct {
	sets   []string
	items  map[string][]string // set -> item names, sorted
	ticked map[string]bool     // item id
	idx    assets.Index        // token estimates
}

func newChecklist(idx assets.Index) *checklist {
	c := &checklist{sets: assets.Registered(), items: map[string][]string{}, ticked: map[string]bool{}, idx: idx}
	for id := range idx.Items {
		if s, n, err := assets.SplitID(id); err == nil && slices.Contains(c.sets, s) {
			c.items[s] = append(c.items[s], n)
		}
	}
	for _, s := range c.sets {
		slices.Sort(c.items[s])
	}
	for _, s := range assets.BaseSets {
		c.setAll(s, true)
	}
	return c
}

// tokens is the context-token estimate of set's ticked items.
func (c *checklist) tokens(set string) int {
	n := 0
	for _, name := range c.items[set] {
		if id := assets.ID(set, name); c.ticked[id] {
			n += c.idx.Tokens(id)
		}
	}
	return n
}

func (c *checklist) count(set string) int {
	n := 0
	for _, name := range c.items[set] {
		if c.ticked[assets.ID(set, name)] {
			n++
		}
	}
	return n
}

// setAll ticks or unticks every item of set. Unticking a base set keeps
// its required items, or its first item when none is required.
func (c *checklist) setAll(set string, on bool) {
	base := slices.Contains(assets.BaseSets, set)
	for _, name := range c.items[set] {
		c.ticked[assets.ID(set, name)] = on || (base && assets.Required(set, name))
	}
	if base && c.count(set) == 0 && len(c.items[set]) > 0 {
		c.ticked[assets.ID(set, c.items[set][0])] = true
	}
}

// toggle flips one item and keeps the set's required items ticked while
// any item is (and a base set never empty).
func (c *checklist) toggle(set, name string) {
	id := assets.ID(set, name)
	if assets.Required(set, name) && (c.count(set) > 1 || slices.Contains(assets.BaseSets, set)) {
		return
	}
	c.ticked[id] = !c.ticked[id]
	if c.count(set) == 0 && slices.Contains(assets.BaseSets, set) {
		c.ticked[id] = true
		return
	}
	if c.count(set) > 0 {
		for _, n := range c.items[set] {
			if assets.Required(set, n) {
				c.ticked[assets.ID(set, n)] = true
			}
		}
	}
}

// targets is the selection as kdeps upgrade arguments: a fully ticked set by
// name (so items published later are included), else its ticked items.
func (c *checklist) targets() []string {
	var out []string
	for _, s := range c.sets {
		n := c.count(s)
		switch {
		case n == 0:
		case n == len(c.items[s]):
			out = append(out, s)
		default:
			for _, name := range c.items[s] {
				if c.ticked[assets.ID(s, name)] {
					out = append(out, assets.ID(s, name))
				}
			}
		}
	}
	return out
}

// PaidGroup is a paid asset pack, or one group of it, that the custom
// checklist offers below the asset sets.
type PaidGroup struct {
	// ID is the pack, or pack/group.
	ID string
	// Price is the price as people read it, such as "$5 a month".
	Price string
	// Bought says that the license key covers it; it starts ticked.
	Bought bool
}

// ProfileOptions adds paid asset packs to kdeps install --profile NAME.
type ProfileOptions struct {
	// Paid are the packs and groups to offer.
	Paid []PaidGroup
	// InstallPaid installs the ticked ones, after the assets of kdeps.
	InstallPaid func(ids []string) error
}

// paidPick is the paid part of the custom checklist.
type paidPick struct {
	groups []PaidGroup
	ticked []bool
}

func newPaidPick(groups []PaidGroup) *paidPick {
	if len(groups) == 0 {
		return nil
	}
	p := &paidPick{groups: groups, ticked: make([]bool, len(groups))}
	for i, g := range groups {
		p.ticked[i] = g.Bought
	}
	return p
}

// chosen lists the ticked packs and groups.
func (p *paidPick) chosen() []string {
	if p == nil {
		return nil
	}
	var out []string
	for i, g := range p.groups {
		if p.ticked[i] {
			out = append(out, g.ID)
		}
	}
	return out
}

func (p *paidPick) print(w io.Writer) {
	fmt.Fprintln(w, "Paid asset packs (they stay when the profile changes):")
	for i, g := range p.groups {
		mark, note := "[ ]", ""
		if p.ticked[i] {
			mark = "[x]"
		}
		if g.Bought {
			note = "  bought"
		}
		fmt.Fprintf(w, "  p%d) %s %-28s %s%s\n", i+1, mark, g.ID, g.Price, note)
	}
}

// toggle ticks or unticks the pack that the answer field names ("p2"). It
// reports whether the field named one.
func (p *paidPick) toggle(field string) bool {
	n, ok := strings.CutPrefix(field, "p")
	if p == nil || !ok {
		return false
	}
	i, err := strconv.Atoi(n)
	if err != nil || i < 1 || i > len(p.groups) {
		return false
	}
	p.ticked[i-1] = !p.ticked[i-1]
	return true
}

// pickSets is the custom checklist: sets are toggled by number, and oN
// opens set N to tick single items, until an empty answer. With paid, it
// lists the paid asset packs too, and pN ticks pack N.
func pickSets(w io.Writer, r *bufio.Reader, idx assets.Index, paid *paidPick) []string {
	c := newChecklist(idx)
	prompt := "Toggle sets (e.g. 5 7), o<N> to pick items in set N (e.g. o6), Enter to install: "
	if paid != nil {
		prompt = "Toggle sets (e.g. 5 7), o<N> to pick items in set N (e.g. o6), " +
			"p<N> for a paid pack (e.g. p1), Enter to install: "
	}
	for {
		c.printSets(w)
		if paid != nil {
			paid.print(w)
		}
		answer := readLine(w, r, prompt)
		if answer == "" {
			return c.targets()
		}
		for _, f := range strings.Fields(strings.ReplaceAll(answer, ",", " ")) {
			if !paid.toggle(strings.ToLower(f)) {
				c.pickField(w, r, f)
			}
		}
	}
}

// pickField applies one field of an answer of the set checklist: oN opens
// set N, a number or a range toggles sets.
func (c *checklist) pickField(w io.Writer, r *bufio.Reader, f string) {
	if n, ok := strings.CutPrefix(strings.ToLower(f), "o"); ok {
		if i, err := strconv.Atoi(n); err == nil && i >= 1 && i <= len(c.sets) {
			c.pickItems(w, r, c.sets[i-1])
		}
		return
	}
	for _, i := range parseNumbers(f, len(c.sets)) {
		s := c.sets[i-1]
		c.setAll(s, c.count(s) < len(c.items[s]))
	}
}

// pickItems is the item view of one set: numbers and ranges toggle items,
// a ticks all, n unticks all, Enter goes back.
func (c *checklist) pickItems(w io.Writer, r *bufio.Reader, set string) {
	names := c.items[set]
	for {
		fmt.Fprintf(w, "\n%s (%d/%d ticked; * required):\n", set, c.count(set), len(names))
		for i, name := range names {
			mark, note := "[ ]", ""
			if c.ticked[assets.ID(set, name)] {
				mark = "[x]"
			}
			if assets.Required(set, name) {
				note = " *"
			}
			if n := c.idx.Tokens(assets.ID(set, name)); n > 0 {
				note += "  " + tokenLabel(n)
			}
			fmt.Fprintf(w, "  %3d) %s %s%s\n", i+1, mark, name, note)
		}
		answer := readLine(w, r, "Toggle items (e.g. 3 5-9), a = all, n = none, Enter to go back: ")
		switch answer {
		case "":
			return
		case "a", "n":
			c.setAll(set, answer == "a")
			continue
		}
		for _, f := range strings.Fields(strings.ReplaceAll(answer, ",", " ")) {
			for _, i := range parseNumbers(f, len(names)) {
				c.toggle(set, names[i-1])
			}
		}
	}
}

func (c *checklist) printSets(w io.Writer) {
	fmt.Fprintln(w, "\nAsset sets ([x] all, [-] some; the base sets are always installed):")
	for i, s := range c.sets {
		n, total := c.count(s), len(c.items[s])
		mark, note := "[ ]", ""
		switch {
		case n > 0 && n == total:
			mark = "[x]"
		case n > 0:
			mark = "[-]"
		}
		if slices.Contains(assets.BaseSets, s) {
			note = " (base)"
		}
		if t := c.tokens(s); t > 0 {
			note += "  " + tokenLabel(t)
		}
		fmt.Fprintf(w, "  %2d) %s %-11s %3d/%-3d items%s\n", i+1, mark, s, n, total, note)
	}
	sum := 0
	for _, s := range c.sets {
		sum += c.tokens(s)
	}
	fmt.Fprintf(w, "LLM context of this selection: about %s tokens (prompts, tool definitions).\n", formatTokens(sum))
}

// parseNumbers reads "7" or "3-9" as list positions within 1..limit.
func parseNumbers(f string, limit int) []int {
	lo, hi, isRange := strings.Cut(f, "-")
	a, err := strconv.Atoi(lo)
	if err != nil {
		return nil
	}
	b := a
	if isRange {
		if b, err = strconv.Atoi(hi); err != nil {
			return nil
		}
	}
	var out []int
	for i := max(a, 1); i <= min(b, limit); i++ {
		out = append(out, i)
	}
	return out
}

func readLine(w io.Writer, r *bufio.Reader, prompt string) string {
	fmt.Fprint(w, prompt)
	line, _ := r.ReadString('\n')
	return strings.TrimSpace(line)
}

// SelectProfile installs a profile (or a custom selection when name is
// "custom" or empty and in is a terminal) and records it: kdeps upgrade
// profile [name].
func SelectProfile(ctx context.Context, w io.Writer, in io.Reader, name string) error {
	return SelectProfileWith(ctx, w, in, name, ProfileOptions{})
}

// SelectProfileWith is SelectProfile with the paid asset packs of opts in
// the custom checklist. It installs the ticked packs after the profile.
func SelectProfileWith(ctx context.Context, w io.Writer, in io.Reader, name string, opts ProfileOptions) error {
	root, c := assets.Root(), assets.NewClient()
	if name == "" {
		if lock, lockErr := assets.ReadLock(root); lockErr == nil && lock.Profile != "" {
			fmt.Fprintf(w, "Current profile: %s. To change it, name one: kdeps install --profile NAME\n", lock.Profile)
		}
	}
	idx, err := c.Index(ctx)
	if err != nil {
		return err
	}
	paid := newPaidPick(opts.Paid)
	var profile string
	var targets []string
	switch name {
	case "", customProfile:
		if in == nil {
			return errors.New("choosing a profile needs a terminal; name one: kdeps install --profile NAME")
		}
		if name == customProfile {
			profile, targets = customProfile, pickSets(w, bufio.NewReader(in), idx, paid)
		} else if profile, targets, err = pickProfile(w, bufio.NewReader(in), idx, paid); err != nil {
			return err
		}
	default:
		if profile, targets, err = resolveProfileChoice(name, idx); err != nil {
			return err
		}
	}
	watchDownloads(w, c, profile+" profile")
	changes, err := assets.Select(ctx, root, c, profile, targets)
	if err != nil {
		return err
	}
	printChanges(w, changes, false)
	assets.ClearCheck(root)
	// A named profile shows no checklist, so it installs no paid pack.
	if chosen := paid.chosen(); profile == customProfile && len(chosen) > 0 && opts.InstallPaid != nil {
		err = opts.InstallPaid(chosen)
	}
	onChange()
	return err
}

// InstallComponentOnDemand returns the on-demand installer kdeps sets for
// the run: a missing item (a component a workflow calls) is installed from
// kdeps.io the first time it is needed, unless downloads are off. After an
// install the asset sets are read again, so the tools the item brought (a
// component's tools/<name>) count in the same run: kdeps validate and run
// check their keys on the first run as on every later one.
func InstallComponentOnDemand(ctx context.Context, w io.Writer) func(id string) error {
	return func(id string) error {
		if assets.KnownMissing(id) {
			return assets.ErrNoSuchItem
		}
		root, c := assets.Root(), assets.NewClient()
		watchFirstUse(w, c, "")
		changes, err := assets.Update(ctx, root, c, []string{id}, false)
		if err != nil {
			if errors.Is(err, assets.ErrNoIndex) {
				return err
			}
			return assets.ErrNoSuchItem // not a name that an asset can have
		}
		for _, ch := range changes {
			if ch.ID == id {
				return firstUseResult(w, ch)
			}
		}
		return assets.ErrNoSuchItem
	}
}

// firstUseResult reads the asset sets again when the item of ch is there now,
// and is the error of the install when it is not.
func firstUseResult(w io.Writer, ch assets.Change) error {
	switch ch.Action {
	case assets.ActionInstall:
		if namedInProject(ch.ID) {
			fmt.Fprintf(w, "Installed %s %s (first use).\n", ch.ID, ch.To)
		}
		onChange()
		return nil
	case assets.ActionCurrent: // another kdeps installed it a moment ago
		onChange()
		return nil
	case assets.ActionFailed:
		if ch.Note != assets.ErrNoSuchItem.Error() {
			return errors.New(ch.Note)
		}
	}
	return assets.ErrNoSuchItem
}

// namedInProject reports whether a person writes the name of this item in a
// project: a component or a tool. The other items are parts of kdeps itself,
// such as memory/rules, and their names tell a person nothing.
func namedInProject(id string) bool {
	return strings.HasPrefix(id, "components/") || strings.HasPrefix(id, "tools/")
}
