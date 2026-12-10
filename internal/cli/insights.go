package cli

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"net/url"
	"strconv"
	"strings"

	"github.com/Cognivex-Lab/shipfolio-cli/internal/client"
)

// Reports beyond the daily metrics: the weekly digest, why an alert fired,
// opportunities, AI traffic and visibility, index and sitemap state, Core
// Web Vitals, rank tracking and DataForSEO research.

var langs = map[string]bool{"en": true, "es": true, "zh-CN": true}

func langFlag(fs *flag.FlagSet) *string {
	return fs.String("lang", "en", "language: en, es or zh-CN")
}

func checkLang(l string) error {
	if !langs[l] {
		return usagef("--lang must be en, es or zh-CN")
	}
	return nil
}

// shortPeriod checks --period against the ranges a report takes.
func shortPeriod(s string, allowed ...string) (string, error) {
	p, err := periodValue(s)
	if err != nil || p == "" {
		return p, err
	}
	for _, a := range allowed {
		if p == "last_"+a+"_days" {
			return p, nil
		}
	}
	return "", usagef("--period must be one of: %sd", strings.Join(allowed, "d, "))
}

// oneProduct parses a command that takes exactly n arguments, the first a
// product, and resolves it.
func (a *App) oneProduct(ctx context.Context, fs *flag.FlagSet, c *common, args []string, n int, need string) (*client.Client, client.Product, []string, error) {
	pos, err := parse(fs, args)
	if err != nil {
		return nil, client.Product{}, nil, err
	}
	if len(pos) != n {
		return nil, client.Product{}, nil, usagef("%s needs %s", fs.Name(), need)
	}
	cl, err := a.client(c)
	if err != nil {
		return nil, client.Product{}, nil, err
	}
	ps, err := a.resolve(ctx, cl, pos[:1])
	if err != nil {
		return nil, client.Product{}, nil, err
	}
	return cl, ps[0], pos, nil
}

func (a *App) note(s string) {
	if s != "" {
		fmt.Fprintf(a.Stdout, "\n%s\n", s)
	}
}

func day(ts string) string {
	if ts == "" {
		return none
	}
	return strings.SplitN(ts, "T", 2)[0]
}

func fmtInt(v *int) string {
	if v == nil {
		return none
	}
	return fmtCount(float64(*v))
}

func fmtNum(v *float64) string {
	if v == nil {
		return none
	}
	return fmtCount(*v)
}

// fmtRound prints an estimate or a timing without decimals.
func fmtRound(v *float64) string {
	if v == nil {
		return none
	}
	return fmtCount(math.Round(*v))
}

func fmtRate(v *float64) string { return fmtMetric("ctr", v) }
func fmtPos(v *float64) string  { return fmtMetric("avg_position", v) }

func fmtUSD(v float64) string { return "$" + strconv.FormatFloat(v, 'f', 2, 64) }

// cost says what a paid answer took from the month's allowance.
func (a *App) cost(usd float64) {
	if usd > 0 {
		fmt.Fprintf(a.Stdout, "\nThis cost %s of the month's SEO data allowance (see 'shipfolio seo-data').\n", fmtUSD(usd))
	} else {
		fmt.Fprintln(a.Stdout, "\nKept from an earlier search: no cost.")
	}
}

// ---- the weekly digest ----

func (a *App) digest(ctx context.Context, args []string) error {
	fs, c := newFlags("digest", "digest [--lang en|es|zh-CN]", a.Stderr)
	lang := langFlag(fs)
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) > 0 {
		return usagef("digest takes no arguments")
	}
	if err := checkLang(*lang); err != nil {
		return err
	}
	cl, err := a.client(c)
	if err != nil {
		return err
	}
	var resp client.Envelope[client.DigestPreview]
	if printed, err := a.fetch(ctx, cl, c, "GET", "/v1/digest", url.Values{"lang": {*lang}}, nil, &resp); printed || err != nil {
		return err
	}
	d := resp.Data
	if !d.HasData {
		fmt.Fprintln(a.Stdout, "No data yet: connect a source first. No weekly report is sent until there is some.")
		return nil
	}
	fmt.Fprintf(a.Stdout, "%s\n\n%s\n", d.Subject, strings.TrimRight(d.Text, "\n"))
	switch d.AIStatus {
	case "ok":
	case "off":
		fmt.Fprintln(a.Stdout, "\nNo written summary: Claude is not set up on this server.")
	default:
		fmt.Fprintln(a.Stdout, "\nNo written summary this time: Claude did not answer or was asked too often. Try again in a few minutes.")
	}
	return nil
}

// ---- why an alert fired ----

func (a *App) alertExplain(ctx context.Context, args []string) error {
	fs, c := newFlags("alerts explain", "alerts explain ID [--lang en|es|zh-CN]", a.Stderr)
	lang := langFlag(fs)
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 1 {
		return usagef("alerts explain needs one alert id (see 'shipfolio alerts')")
	}
	if err := checkLang(*lang); err != nil {
		return err
	}
	cl, err := a.client(c)
	if err != nil {
		return err
	}
	var resp client.Envelope[client.AlertExplanation]
	if printed, err := a.fetch(ctx, cl, c, "GET", "/v1/alerts/events/"+url.PathEscape(pos[0])+"/explanation", url.Values{"lang": {*lang}}, nil, &resp); printed || err != nil {
		return err
	}
	f := resp.Data.Facts
	if f == nil {
		fmt.Fprintln(a.Stdout, "This alert has no breakdown: only traffic drops are broken down by query, page, country and device. 'shipfolio alerts' has its message.")
		return nil
	}
	fmt.Fprintf(a.Stdout, "%s · %s on %s (%s): %s against the usual %s\n", f.Product, strings.ReplaceAll(f.Metric, "_", " "), f.Date, f.Weekday, fmtCount(f.Value), fmtCount(f.Baseline))
	if t := resp.Data.Text; t != nil && *t != "" {
		fmt.Fprintf(a.Stdout, "\n%s\n", strings.TrimRight(*t, "\n"))
	}
	for _, m := range f.Movers {
		if len(m.Losses) == 0 {
			continue
		}
		fmt.Fprintf(a.Stdout, "\nBiggest losses by %s:\n", m.Dimension)
		tw := newTable(a.Stdout)
		row(tw, "  "+strings.ToUpper(m.Dimension), "THAT DAY", "USUAL", "CHANGE")
		for _, l := range m.Losses {
			row(tw, "  "+l.Value, fmtNum(l.Now), fmtCount(l.Usual), fmtDelta(l.Change))
		}
		if err := tw.Flush(); err != nil {
			return err
		}
	}
	for _, n := range f.Notes {
		a.note(n)
	}
	return nil
}

// ---- opportunities ----

func (a *App) opportunities(ctx context.Context, args []string) error {
	fs, c := newFlags("opportunities", "opportunities PRODUCT [--period 7d|28d|90d] [--type TYPE] [--limit N]", a.Stderr)
	period := fs.String("period", "", "7d, 28d or 90d")
	typ := fs.String("type", "", "striking_distance, low_ctr, decaying or rising")
	limit := fs.Int("limit", 0, "how many to list")
	cl, p, _, err := a.oneProduct(ctx, fs, c, args, 1, "one product")
	if err != nil {
		return err
	}
	q := url.Values{"product_id": {p.ID}}
	pv, err := shortPeriod(*period, "7", "28", "90")
	if err != nil {
		return err
	}
	if pv != "" {
		q.Set("period", pv)
	}
	if *typ != "" {
		q.Set("type", *typ)
	}
	if *limit > 0 {
		q.Set("limit", strconv.Itoa(*limit))
	}
	var resp client.Envelope[client.Opportunities]
	if printed, err := a.fetch(ctx, cl, c, "GET", "/v1/opportunities", q, nil, &resp); printed || err != nil {
		return err
	}
	if len(resp.Data.Opportunities) == 0 {
		fmt.Fprintln(a.Stdout, "No opportunities in this period.")
		return nil
	}
	fmt.Fprintf(a.Stdout, "%s · %s to %s\n\n", p.Domain, resp.Data.Period.Start, resp.Data.Period.End)
	tw := newTable(a.Stdout)
	row(tw, "TYPE", "QUERY OR PAGE", "CLICKS", "IMPRESSIONS", "CTR", "POSITION", "COULD GAIN")
	for _, o := range resp.Data.Opportunities {
		row(tw, strings.ReplaceAll(o.Type, "_", " "), o.Value, fmtNum(o.Clicks), fmtNum(o.Impressions), fmtRate(o.CTR), fmtPos(o.AvgPosition), fmtRound(o.PotentialClicks))
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	return nil
}

// ---- AI traffic and visibility ----

func (a *App) aiTraffic(ctx context.Context, args []string) error {
	fs, c := newFlags("ai-traffic", "ai-traffic [PRODUCT] [--period 7d|28d|90d]", a.Stderr)
	period := fs.String("period", "", "7d, 28d or 90d")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) > 1 {
		return usagef("ai-traffic takes at most one product")
	}
	q := url.Values{}
	pv, err := shortPeriod(*period, "7", "28", "90")
	if err != nil {
		return err
	}
	if pv != "" {
		q.Set("period", pv)
	}
	cl, err := a.client(c)
	if err != nil {
		return err
	}
	if len(pos) == 1 {
		ps, err := a.resolve(ctx, cl, pos)
		if err != nil {
			return err
		}
		q.Set("product_id", ps[0].ID)
	}
	var resp client.Envelope[client.AITraffic]
	if printed, err := a.fetch(ctx, cl, c, "GET", "/v1/ai-traffic", q, nil, &resp); printed || err != nil {
		return err
	}
	d := resp.Data
	fmt.Fprintf(a.Stdout, "Visits from AI assistants · %s to %s, against %s\n\n", d.Period.Start, d.Period.End, againstText(d.Period))
	tw := newTable(a.Stdout)
	if len(pos) == 0 {
		row(tw, "PRODUCT", "AI SESSIONS", "CHANGE", "SHARE OF SESSIONS", "KEY EVENTS")
		for _, p := range d.Products {
			if !p.GA4 {
				row(tw, productLabel(p.Name, p.Domain), none, none, none, none)
				continue
			}
			row(tw, productLabel(p.Name, p.Domain), fmtNum(p.Current.Sessions), fmtChange(p.Change["sessions"]), fmtRate(p.Current.Share), fmtNum(p.Current.KeyEvents))
		}
		if err := tw.Flush(); err != nil {
			return err
		}
		return nil
	}
	row(tw, "ASSISTANT", "SESSIONS", "BEFORE", "KEY EVENTS")
	for _, e := range d.Engines {
		row(tw, e.Label, fmtNum(e.Sessions), fmtNum(e.Previous), fmtNum(e.KeyEvents))
	}
	row(tw, "all", fmtNum(d.Current.Sessions), none, fmtNum(d.Current.KeyEvents))
	if err := tw.Flush(); err != nil {
		return err
	}
	if len(d.LandingPages) > 0 {
		fmt.Fprintln(a.Stdout, "\nWhere they landed:")
		tw = newTable(a.Stdout)
		row(tw, "  PAGE", "ASSISTANT", "SESSIONS")
		for _, l := range d.LandingPages {
			row(tw, "  "+l.Page, l.Label, fmtNum(l.Sessions))
		}
		if err := tw.Flush(); err != nil {
			return err
		}
	}
	return nil
}

func (a *App) visibility(ctx context.Context, args []string) error {
	fs, c := newFlags("visibility", "visibility [PRODUCT] [--period 28d|90d]", a.Stderr)
	period := fs.String("period", "", "28d or 90d")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) > 1 {
		return usagef("visibility takes at most one product")
	}
	q := url.Values{}
	pv, err := shortPeriod(*period, "28", "90")
	if err != nil {
		return err
	}
	if pv != "" {
		q.Set("period", pv)
	}
	cl, err := a.client(c)
	if err != nil {
		return err
	}
	if len(pos) == 1 {
		ps, err := a.resolve(ctx, cl, pos)
		if err != nil {
			return err
		}
		q.Set("product_id", ps[0].ID)
	}
	var resp client.Envelope[client.Visibility]
	if printed, err := a.fetch(ctx, cl, c, "GET", "/v1/visibility", q, nil, &resp); printed || err != nil {
		return err
	}
	d := resp.Data
	fmt.Fprintf(a.Stdout, "Named by AI assistants (%s) · %s to %s\n\n", strings.Join(d.Engines, ", "), d.Period.Start, d.Period.End)
	tw := newTable(a.Stdout)
	if len(pos) == 0 {
		row(tw, "PRODUCT", "PROMPTS", "ANSWERS", "MENTIONED", "CITED", "AVG RANK", "SHARE OF VOICE")
		for _, p := range d.Products {
			s := p.Current
			row(tw, productLabel(p.Name, p.Domain), strconv.Itoa(p.Prompts), strconv.Itoa(s.Answered), fmtRate(s.MentionRate), fmtRate(s.CitationRate), fmtPos(s.AvgRank), fmtRate(s.ShareOfVoice))
		}
	} else {
		row(tw, "", "ANSWERS", "MENTIONED", "CITED", "AVG RANK", "SHARE OF VOICE")
		stat := func(label string, v client.VisibilityStats) {
			row(tw, label, strconv.Itoa(v.Answered), fmtRate(v.MentionRate), fmtRate(v.CitationRate), fmtPos(v.AvgRank), fmtRate(v.ShareOfVoice))
		}
		stat("this period", d.Current)
		if len(d.ByEngine) > 1 {
			for _, e := range d.Engines {
				if es, ok := d.ByEngine[e]; ok {
					stat("  "+e, es)
				}
			}
		}
		stat("the one before", d.Previous)
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	if len(pos) == 0 {
		tracked := 0
		for _, p := range d.Products {
			tracked += p.Prompts
		}
		if tracked == 0 {
			fmt.Fprintln(a.Stdout, "\nNo prompts yet. Add the questions people ask assistants with 'shipfolio prompts add PRODUCT \"…\"'.")
		}
	}
	if len(pos) == 1 {
		if len(d.Prompts) == 0 {
			fmt.Fprintln(a.Stdout, "\nNo prompts yet. Add the questions people ask assistants with 'shipfolio prompts add'.")
		} else {
			fmt.Fprintln(a.Stdout, "\nEach assistant's latest answer to the prompts asked each week:")
			pt := newTable(a.Stdout)
			head := []string{"PROMPT"}
			for _, e := range d.Engines {
				head = append(head, strings.ToUpper(e))
			}
			row(pt, head...)
			for _, p := range d.Prompts {
				cells := []string{p.Text}
				for _, e := range d.Engines {
					cells = append(cells, checkCell(p.Latest, e))
				}
				row(pt, cells...)
			}
			if err := pt.Flush(); err != nil {
				return err
			}
			fmt.Fprintf(a.Stdout, "\nRun 'shipfolio gaps %s' for the prompts that do not name it.\n", pos[0])
		}
	}
	return nil
}

// prompts manages the questions a product is tracked by in AI answers.
// Each is asked of every engine once a week, so adding one spends.
func (a *App) prompts(ctx context.Context, args []string) error {
	if len(args) > 0 {
		switch args[0] {
		case "add":
			return a.promptsAdd(ctx, args[1:])
		case "rm", "remove", "delete":
			return a.promptsRemove(ctx, args[1:])
		case "check":
			return a.promptsCheck(ctx, args[1:])
		case "suggest":
			return a.promptsSuggest(ctx, args[1:])
		}
	}
	fs, c := newFlags("prompts", "prompts PRODUCT\n       shipfolio prompts add PRODUCT QUESTION... [--check]\n       shipfolio prompts rm PROMPT_ID... [--yes]\n       shipfolio prompts check PRODUCT\n       shipfolio prompts suggest PRODUCT [--lang en|es|zh-CN]", a.Stderr)
	cl, p, pos, err := a.oneProduct(ctx, fs, c, args, 1, "one product")
	if err != nil {
		return err
	}
	var resp client.Envelope[client.Visibility]
	if printed, err := a.fetch(ctx, cl, c, "GET", "/v1/visibility", url.Values{"product_id": {p.ID}}, nil, &resp); printed || err != nil {
		return err
	}
	if len(resp.Data.Prompts) == 0 {
		fmt.Fprintf(a.Stdout, "%s tracks no prompts yet. Add one with 'shipfolio prompts add %s \"a question a customer would ask\"', or see 'shipfolio prompts suggest %s'.\n", p.Domain, pos[0], pos[0])
		return nil
	}
	tw := newTable(a.Stdout)
	row(tw, "ID", "PROMPT")
	for _, pr := range resp.Data.Prompts {
		row(tw, pr.ID, pr.Text)
	}
	return tw.Flush()
}

func (a *App) promptsAdd(ctx context.Context, args []string) error {
	fs, c := newFlags("prompts add", "prompts add PRODUCT QUESTION... [--check]", a.Stderr)
	check := fs.Bool("check", false, "ask the assistants each new prompt now")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) < 2 {
		return usagef("prompts add needs a product and at least one question, each in quotes")
	}
	cl, err := a.client(c)
	if err != nil {
		return err
	}
	ps, err := a.resolve(ctx, cl, pos[:1])
	if err != nil {
		return err
	}
	for _, text := range pos[1:] {
		var resp client.Envelope[client.Prompt]
		printed, err := a.fetch(ctx, cl, c, "POST", "/v1/products/"+url.PathEscape(ps[0].ID)+"/visibility/prompts", nil, map[string]string{"text": text}, &resp)
		if err != nil {
			return err
		}
		id := resp.Data.ID
		if !printed {
			fmt.Fprintf(a.Stdout, "Added %s  %s\n", id, resp.Data.Text)
		}
		if *check && id != "" {
			if err := a.askNow(ctx, cl, id); err != nil {
				return err
			}
		}
	}
	if c.json {
		return nil
	}
	if *check {
		fmt.Fprintf(a.Stdout, "\nThe assistants are being asked now. See 'shipfolio visibility %s' in a minute or two.\n", pos[0])
	} else {
		fmt.Fprintf(a.Stdout, "\nEach is asked once a week. Ask now with 'shipfolio prompts check %s'.\n", pos[0])
	}
	return nil
}

func (a *App) askNow(ctx context.Context, cl *client.Client, id string) error {
	_, err := cl.Do(ctx, "POST", "/v1/visibility/prompts/"+url.PathEscape(id)+"/check", nil, nil)
	return err
}

func (a *App) promptsRemove(ctx context.Context, args []string) error {
	fs, c := newFlags("prompts rm", "prompts rm PROMPT_ID... [--yes]", a.Stderr)
	yes := fs.Bool("yes", false, "remove without asking")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) == 0 {
		return usagef("prompts rm needs a prompt id; 'shipfolio prompts PRODUCT' lists them")
	}
	cl, err := a.client(c)
	if err != nil {
		return err
	}
	if err := a.confirm(*yes, fmt.Sprintf("Stop tracking %d prompt(s) and delete their answers?", len(pos))); err != nil {
		return err
	}
	for _, id := range pos {
		var resp client.Envelope[struct{}]
		printed, err := a.fetch(ctx, cl, c, "DELETE", "/v1/visibility/prompts/"+url.PathEscape(id), nil, nil, &resp)
		if err != nil {
			return err
		}
		if !printed {
			fmt.Fprintf(a.Stdout, "Removed %s.\n", id)
		}
	}
	return nil
}

func (a *App) promptsCheck(ctx context.Context, args []string) error {
	fs, c := newFlags("prompts check", "prompts check PRODUCT", a.Stderr)
	cl, p, pos, err := a.oneProduct(ctx, fs, c, args, 1, "one product")
	if err != nil {
		return err
	}
	var vis client.Envelope[client.Visibility]
	raw, err := cl.Do(ctx, "GET", "/v1/visibility", url.Values{"product_id": {p.ID}}, nil)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, &vis); err != nil {
		return fmt.Errorf("unexpected response from /v1/visibility: %w", err)
	}
	if len(vis.Data.Prompts) == 0 {
		return fmt.Errorf("%s tracks no prompts; add one with 'shipfolio prompts add %s \"…\"'", p.Domain, pos[0])
	}
	for _, pr := range vis.Data.Prompts {
		var resp client.Envelope[client.PromptCheck]
		printed, err := a.fetch(ctx, cl, c, "POST", "/v1/visibility/prompts/"+url.PathEscape(pr.ID)+"/check", nil, nil, &resp)
		if err != nil {
			return err
		}
		if !printed {
			fmt.Fprintf(a.Stdout, "Asking %s  %s\n", strings.Join(resp.Data.Engines, ", "), pr.Text)
		}
	}
	if !c.json {
		fmt.Fprintf(a.Stdout, "\nAn engine answers a prompt at most once a day. See 'shipfolio visibility %s' in a minute or two.\n", pos[0])
	}
	return nil
}

func (a *App) promptsSuggest(ctx context.Context, args []string) error {
	fs, c := newFlags("prompts suggest", "prompts suggest PRODUCT [--lang en|es|zh-CN]", a.Stderr)
	lang := langFlag(fs)
	cl, p, pos, err := a.oneProduct(ctx, fs, c, args, 1, "one product")
	if err != nil {
		return err
	}
	if err := checkLang(*lang); err != nil {
		return err
	}
	if !c.json {
		fmt.Fprintln(a.Stderr, "Looking for questions worth tracking…")
	}
	var resp client.Envelope[client.PromptIdeas]
	if printed, err := a.fetch(ctx, cl, c, "POST", "/v1/products/"+url.PathEscape(p.ID)+"/visibility/ideas", url.Values{"lang": {*lang}}, nil, &resp); printed || err != nil {
		return err
	}
	if len(resp.Data.Ideas) == 0 {
		fmt.Fprintln(a.Stdout, "No suggestions: the product's searches hold no questions that are not tracked already.")
		return nil
	}
	for _, idea := range resp.Data.Ideas {
		fmt.Fprintf(a.Stdout, "%q\n", idea.Text)
		if idea.Why != "" {
			fmt.Fprintln(a.Stdout, indent(idea.Why))
		}
	}
	fmt.Fprintf(a.Stdout, "\nNothing was added. Track one with 'shipfolio prompts add %s \"…\"'.\n", pos[0])
	return nil
}

// checkCell says what one assistant's latest answer did with the product.
// No answer yet is unknown, not "not named".
func checkCell(latest map[string]client.VisibilityCheck, engine string) string {
	c, ok := latest[engine]
	switch {
	case !ok:
		return none
	case c.Error != "":
		return "failed"
	case !c.Mentioned && !c.Cited:
		return "not named"
	}
	out := "named"
	if !c.Mentioned {
		out = "cited only"
	} else {
		if c.Rank > 0 {
			out += " #" + strconv.Itoa(c.Rank)
		}
		if c.Cited {
			out += ", cited"
		}
	}
	return out
}

func (a *App) gaps(ctx context.Context, args []string) error {
	fs, c := newFlags("gaps", "gaps PRODUCT [--advise] [--period 28d|90d] [--lang en|es|zh-CN]", a.Stderr)
	advise := fs.Bool("advise", false, "ask Claude what to do about them now")
	period := fs.String("period", "", "28d or 90d")
	lang := langFlag(fs)
	cl, p, pos, err := a.oneProduct(ctx, fs, c, args, 1, "one product")
	if err != nil {
		return err
	}
	if err := checkLang(*lang); err != nil {
		return err
	}
	pv, err := shortPeriod(*period, "28", "90")
	if err != nil {
		return err
	}
	method, path, q := "GET", "/v1/visibility/gaps", url.Values{"product_id": {p.ID}, "lang": {*lang}}
	if *advise {
		method, path, q = "POST", "/v1/products/"+url.PathEscape(p.ID)+"/visibility/advice", url.Values{"lang": {*lang}}
		if !c.json {
			fmt.Fprintln(a.Stderr, "Asking Claude…")
		}
	} else if pv != "" {
		q.Set("period", pv)
	}
	var resp client.Envelope[client.VisibilityGaps]
	if printed, err := a.fetch(ctx, cl, c, method, path, q, nil, &resp); printed || err != nil {
		return err
	}
	g := resp.Data.Gaps
	fmt.Fprintf(a.Stdout, "%s · every assistant names it in %d prompts, at least one leaves it out of %d\n", p.Domain, g.Covered, len(g.Prompts))
	switch {
	case g.Covered == 0 && len(g.Prompts) == 0 && g.Unanswered == 0:
		fmt.Fprintln(a.Stdout, "\nNo answers to compare yet. Add the questions people ask assistants with 'shipfolio prompts add'; each is asked once a week.")
		return nil
	case g.Unanswered > 0:
		fmt.Fprintf(a.Stdout, "%d prompts have no answer yet.\n", g.Unanswered)
	}
	why := map[string]string{}
	if adv := resp.Data.Advice; adv != nil {
		fmt.Fprintf(a.Stdout, "\n%s\n", adv.Summary)
		for _, ap := range adv.Prompts {
			why[ap.ID] = ap.Why + "\n" + bullets(ap.Actions)
		}
	}
	for _, gp := range g.Prompts {
		fmt.Fprintf(a.Stdout, "\n%q · not named by %s\n", gp.Prompt, strings.Join(gp.Missing, ", "))
		if w := why[gp.ID]; w != "" {
			fmt.Fprintln(a.Stdout, indent(strings.TrimRight(w, "\n")))
		}
	}
	for _, r := range []struct {
		title string
		rows  []client.Count
	}{{"Named instead", g.TopCompetitors}, {"Sources the answers cite", g.TopSources}} {
		if len(r.rows) == 0 {
			continue
		}
		parts := make([]string, len(r.rows))
		for i, x := range r.rows {
			parts[i] = fmt.Sprintf("%s (%d)", x.Name, x.Count)
		}
		fmt.Fprintf(a.Stdout, "\n%s: %s\n", r.title, strings.Join(parts, ", "))
	}
	if adv := resp.Data.Advice; adv != nil && len(adv.Sources) > 0 {
		fmt.Fprintln(a.Stdout, "\nSources to get into:")
		for _, s := range adv.Sources {
			fmt.Fprintf(a.Stdout, "  %s: %s\n", s.Domain, s.Action)
		}
	}
	if resp.Data.Advice == nil && len(g.Prompts) > 0 && resp.Data.AIEnabled {
		fmt.Fprintf(a.Stdout, "\nRun 'shipfolio gaps %s --advise' for what to do about them.\n", pos[0])
	}
	return nil
}

func bullets(items []string) string {
	var b strings.Builder
	for _, s := range items {
		b.WriteString("- " + s + "\n")
	}
	return b.String()
}

// ---- index, coverage and sitemaps ----

func (a *App) index(ctx context.Context, args []string) error {
	fs, c := newFlags("index", "index PRODUCT [--run] [--all]", a.Stderr)
	run := fs.Bool("run", false, "ask Google now instead of showing the last check")
	all := fs.Bool("all", false, "list indexed pages too")
	cl, p, pos, err := a.oneProduct(ctx, fs, c, args, 1, "one product")
	if err != nil {
		return err
	}
	method, path, q := "GET", "/v1/index-status", url.Values{"product_id": {p.ID}}
	if *run {
		method, path, q = "POST", "/v1/products/"+url.PathEscape(p.ID)+"/index-status", nil
		if !c.json {
			fmt.Fprintf(a.Stderr, "Asking Google about %s…\n", p.Domain)
		}
	}
	var resp client.Envelope[client.IndexStatus]
	if printed, err := a.fetch(ctx, cl, c, method, path, q, nil, &resp); printed || err != nil {
		return err
	}
	ix := resp.Data.Index
	if ix == nil {
		fmt.Fprintf(a.Stdout, "%s has not been checked yet. Run 'shipfolio index %s --run'.\n", p.Domain, pos[0])
		return nil
	}
	fmt.Fprintf(a.Stdout, "%s · %d of its top pages indexed, %d with a problem · checked %s\n\n", p.Domain, ix.Indexed, ix.WithProblems, day(ix.CheckedAt))
	tw := newTable(a.Stdout)
	row(tw, "PAGE", "GOOGLE SAYS", "PROBLEM")
	shown := 0
	for _, pg := range ix.Pages {
		if pg.Problem == "" && pg.Error == "" && !*all {
			continue
		}
		prob := pg.Problem
		if pg.Error != "" {
			prob = pg.Error
		}
		row(tw, pg.URL, dash(pg.State), dash(strings.ReplaceAll(prob, "_", " ")))
		shown++
	}
	if shown == 0 {
		row(tw, "—", "Nothing to fix", "—")
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	return nil
}

func (a *App) coverage(ctx context.Context, args []string) error {
	fs, c := newFlags("coverage", "coverage PRODUCT [--run]", a.Stderr)
	run := fs.Bool("run", false, "inspect another batch of sitemap URLs now")
	cl, p, pos, err := a.oneProduct(ctx, fs, c, args, 1, "one product")
	if err != nil {
		return err
	}
	method, path, q := "GET", "/v1/index-coverage", url.Values{"product_id": {p.ID}}
	if *run {
		method, path, q = "POST", "/v1/products/"+url.PathEscape(p.ID)+"/index-coverage", nil
		if !c.json {
			fmt.Fprintf(a.Stderr, "Inspecting %s's sitemap URLs…\n", p.Domain)
		}
	}
	var resp client.Envelope[client.IndexCoverage]
	if printed, err := a.fetch(ctx, cl, c, method, path, q, nil, &resp); printed || err != nil {
		return err
	}
	cv := resp.Data.Coverage
	if cv == nil {
		fmt.Fprintf(a.Stdout, "%s's sitemap has not been inspected yet. Run 'shipfolio coverage %s --run'.\n", p.Domain, pos[0])
		return nil
	}
	fmt.Fprintf(a.Stdout, "%s · checked %s\n", p.Domain, day(cv.CheckedAt))
	tw := newTable(a.Stdout)
	row(tw, "URLs in the sitemap", fmtInt(cv.SitemapURLs))
	row(tw, "Inspected", strconv.Itoa(cv.Inspected))
	row(tw, "Indexed", strconv.Itoa(cv.Indexed))
	row(tw, "Not indexed", strconv.Itoa(cv.NotIndexed))
	row(tw, "Unknown to Google", strconv.Itoa(cv.Unknown))
	row(tw, "Not yet inspected", strconv.Itoa(cv.NotYetInspected))
	if err := tw.Flush(); err != nil {
		return err
	}
	if len(cv.ByReason) > 0 {
		fmt.Fprintln(a.Stdout, "\nBy Google's verdict:")
		tw = newTable(a.Stdout)
		for _, r := range cv.ByReason {
			row(tw, "  "+r.State, strconv.Itoa(r.Count))
		}
		if err := tw.Flush(); err != nil {
			return err
		}
	}
	switch {
	case cv.QuotaExhausted:
		fmt.Fprintln(a.Stdout, "\nToday's inspections are used up; the rest follow on later days.")
	case !cv.Complete:
		fmt.Fprintln(a.Stdout, "\nNot every URL has been inspected yet, so the counts cover part of the sitemap.")
	}
	a.note(cv.Limitation)
	return nil
}

func (a *App) sitemaps(ctx context.Context, args []string) error {
	if len(args) > 0 && args[0] == "submit" {
		return a.sitemapSubmit(ctx, args[1:])
	}
	fs, c := newFlags("sitemaps", "sitemaps PRODUCT", a.Stderr)
	cl, p, pos, err := a.oneProduct(ctx, fs, c, args, 1, "one product")
	if err != nil {
		return err
	}
	var resp client.Envelope[client.Sitemaps]
	if printed, err := a.fetch(ctx, cl, c, "GET", "/v1/sitemaps", url.Values{"product_id": {p.ID}}, nil, &resp); printed || err != nil {
		return err
	}
	if err := a.printSitemaps(resp.Data); err != nil {
		return err
	}
	if resp.Data.CanSubmit {
		fmt.Fprintf(a.Stdout, "\nSubmit one with 'shipfolio sitemaps submit %s URL'.\n", pos[0])
	} else if resp.Data.SiteURL != "" {
		fmt.Fprintln(a.Stdout, "\nTo submit sitemaps from here, allow it for the Google account in the dashboard, on the product's SEO page.")
	}
	return nil
}

func (a *App) printSitemaps(d client.Sitemaps) error {
	if d.Error != "" {
		fmt.Fprintf(a.Stdout, "Google did not list the sitemaps: %s\n", d.Error)
	} else if len(d.Sitemaps) == 0 {
		fmt.Fprintln(a.Stdout, "Search Console holds no sitemap for this site.")
	} else {
		tw := newTable(a.Stdout)
		row(tw, "SITEMAP", "URLS", "ERRORS", "WARNINGS", "SUBMITTED", "LAST READ")
		for _, s := range d.Sitemaps {
			read := day(s.LastDownloaded)
			if s.Pending {
				read = "pending"
			}
			row(tw, s.Path, fmtInt(s.URLs), strconv.Itoa(s.Errors), strconv.Itoa(s.Warnings), day(s.LastSubmitted), read)
		}
		if err := tw.Flush(); err != nil {
			return err
		}
	}
	return nil
}

func (a *App) sitemapSubmit(ctx context.Context, args []string) error {
	fs, c := newFlags("sitemaps submit", "sitemaps submit PRODUCT URL", a.Stderr)
	cl, p, pos, err := a.oneProduct(ctx, fs, c, args, 2, "a product and the sitemap's address on its domain")
	if err != nil {
		return err
	}
	var resp client.Envelope[client.SitemapSubmitted]
	if printed, err := a.fetch(ctx, cl, c, "POST", "/v1/products/"+url.PathEscape(p.ID)+"/sitemaps", nil, map[string]string{"url": pos[1]}, &resp); printed || err != nil {
		return err
	}
	fmt.Fprintf(a.Stdout, "Submitted %s to Search Console. Google reads it in its own time.\n\n", resp.Data.Submitted)
	return a.printSitemaps(resp.Data.Sitemaps)
}

// ---- Core Web Vitals ----

func vitalValue(v client.Vital) string {
	if v.P75 == nil {
		return none
	}
	s := strconv.FormatFloat(*v.P75, 'f', -1, 64)
	if v.Unit == "ms" {
		s = fmtCount(math.Round(*v.P75))
	}
	if v.Unit != "" {
		s += " " + v.Unit
	}
	return s
}

func (a *App) vitals(ctx context.Context, args []string) error {
	fs, c := newFlags("vitals", "vitals PRODUCT [--run]", a.Stderr)
	run := fs.Bool("run", false, "read them now instead of showing the last reading")
	cl, p, pos, err := a.oneProduct(ctx, fs, c, args, 1, "one product")
	if err != nil {
		return err
	}
	method, path, q := "GET", "/v1/web-vitals", url.Values{"product_id": {p.ID}}
	if *run {
		method, path, q = "POST", "/v1/products/"+url.PathEscape(p.ID)+"/web-vitals", nil
		if !c.json {
			fmt.Fprintf(a.Stderr, "Reading %s's Core Web Vitals…\n", p.Domain)
		}
	}
	var resp client.Envelope[client.WebVitals]
	if printed, err := a.fetch(ctx, cl, c, method, path, q, nil, &resp); printed || err != nil {
		return err
	}
	v := resp.Data.Vitals
	if v == nil {
		fmt.Fprintf(a.Stdout, "%s has no reading yet. Run 'shipfolio vitals %s --run'.\n", p.Domain, pos[0])
		return nil
	}
	fmt.Fprintf(a.Stdout, "%s · checked %s · real visits at the 75th percentile\n\n", p.Domain, day(v.CheckedAt))
	tw := newTable(a.Stdout)
	row(tw, "WHERE", "METRIC", "P75", "RATING")
	rows := 0
	add := func(where string, vs []client.Vital) {
		for _, x := range vs {
			row(tw, where, strings.ToUpper(x.Metric), vitalValue(x), dash(strings.ReplaceAll(x.Rating, "_", " ")))
			rows++
		}
	}
	add("whole site", v.Vitals)
	for _, pg := range v.Pages {
		if pg.HasData {
			add(pg.URL+" ("+pg.FormFactor+")", pg.Vitals)
		}
	}
	if rows == 0 {
		fmt.Fprintln(a.Stdout, "Chrome has too few real visits to report for this site or its top pages.")
	} else if err := tw.Flush(); err != nil {
		return err
	}
	if l := v.Lab; l != nil {
		fmt.Fprintf(a.Stdout, "\nLab test of %s (%s): performance %s/100, LCP %s ms, CLS %s, TBT %s ms. A lab test is one simulated load, not real visits.\n",
			l.URL, l.Strategy, fmtRound(l.Score), fmtRound(l.LCP), fmtFloat(l.CLS), fmtRound(l.TBT))
	}
	return nil
}

func fmtFloat(v *float64) string {
	if v == nil {
		return none
	}
	return strconv.FormatFloat(*v, 'f', -1, 64)
}

// ---- rank tracking ----

func (a *App) ranks(ctx context.Context, args []string) error {
	fs, c := newFlags("ranks", "ranks PRODUCT [--check]", a.Stderr)
	check := fs.Bool("check", false, "check the rankings now (paid from the SEO data allowance)")
	cl, p, pos, err := a.oneProduct(ctx, fs, c, args, 1, "one product")
	if err != nil {
		return err
	}
	method, path, q := "GET", "/v1/rank-tracking", url.Values{"product_id": {p.ID}}
	if *check {
		method, path, q = "POST", "/v1/products/"+url.PathEscape(p.ID)+"/rank-tracking/check", nil
		if !c.json {
			fmt.Fprintf(a.Stderr, "Checking %s's rankings…\n", p.Domain)
		}
	}
	var resp client.Envelope[client.Ranks]
	if printed, err := a.fetch(ctx, cl, c, method, path, q, nil, &resp); printed || err != nil {
		return err
	}
	d := resp.Data
	if len(d.Keywords) == 0 {
		fmt.Fprintf(a.Stdout, "%s tracks no keywords yet. Choose them in the dashboard, on the product's Keywords page.\n", p.Domain)
		return nil
	}
	fmt.Fprintf(a.Stdout, "%s · checked %s\n\n", p.Domain, dash(d.LatestCheck))
	tw := newTable(a.Stdout)
	row(tw, "KEYWORD", "POSITION", "BEFORE", "PAGE")
	for _, k := range d.Keywords {
		pos := fmtInt(k.Position)
		switch {
		case k.Error != "":
			pos = "failed"
		case !k.Checked:
			pos = "not checked"
		case !k.Ranked:
			pos = "not in the results read"
		}
		row(tw, k.Keyword, pos, fmtInt(k.Previous), dash(k.URL))
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	if !*check {
		fmt.Fprintf(a.Stdout, "\nRun 'shipfolio ranks %s --check' to check now.\n", pos[0])
	}
	return nil
}

// ---- DataForSEO: keywords, research, backlinks ----

func (a *App) seoData(ctx context.Context, args []string) error {
	fs, c := newFlags("seo-data", "seo-data", a.Stderr)
	if _, err := parse(fs, args); err != nil {
		return err
	}
	cl, err := a.client(c)
	if err != nil {
		return err
	}
	var resp client.Envelope[client.SEOData]
	if printed, err := a.fetch(ctx, cl, c, "GET", "/v1/seo-data", nil, nil, &resp); printed || err != nil {
		return err
	}
	d := resp.Data
	if !d.Enabled {
		fmt.Fprintln(a.Stdout, "Paid SEO data (keywords, rankings, research, backlinks) is not set up on this server.")
		return nil
	}
	fmt.Fprintf(a.Stdout, "%s · %s plan · spent %s of %s\n", d.Month, d.Plan, fmtUSD(d.SpentUSD), fmtUSD(d.AllowanceUSD))
	ids := make([]string, len(d.Markets))
	for i, m := range d.Markets {
		ids[i] = m.ID
	}
	if len(ids) > 0 {
		fmt.Fprintf(a.Stdout, "Markets for --market: %s\n", strings.Join(ids, ", "))
	}
	return nil
}

func (a *App) keywordRows(ks []client.Keyword) error {
	tw := newTable(a.Stdout)
	row(tw, "KEYWORD", "VOLUME", "DIFFICULTY", "CPC", "INTENT")
	for _, k := range ks {
		cpc := none
		if k.CPC != nil {
			cpc = fmtUSD(*k.CPC)
		}
		row(tw, k.Keyword, fmtInt(k.Volume), fmtInt(k.Difficulty), cpc, dash(k.Intent))
	}
	return tw.Flush()
}

func (a *App) keywords(ctx context.Context, args []string) error {
	fs, c := newFlags("keywords", "keywords PRODUCT SEED... [--market MARKET] [--limit N]", a.Stderr)
	market := fs.String("market", "", "market, e.g. us (see 'shipfolio seo-data')")
	limit := fs.Int("limit", 0, "how many ideas")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) < 2 || len(pos) > 6 {
		return usagef("keywords needs a product and 1 to 5 seed keywords, e.g. keywords alpha.com \"form builder\"")
	}
	cl, err := a.client(c)
	if err != nil {
		return err
	}
	ps, err := a.resolve(ctx, cl, pos[:1])
	if err != nil {
		return err
	}
	body := map[string]any{"product_id": ps[0].ID, "seeds": pos[1:]}
	if *market != "" {
		body["market"] = *market
	}
	if *limit > 0 {
		body["limit"] = *limit
	}
	var resp client.Envelope[client.KeywordIdeas]
	if printed, err := a.fetch(ctx, cl, c, "POST", "/v1/keywords/ideas", nil, body, &resp); printed || err != nil {
		return err
	}
	if len(resp.Data.Keywords) == 0 {
		fmt.Fprintln(a.Stdout, "No ideas for these seeds in this market.")
	} else if err := a.keywordRows(resp.Data.Keywords); err != nil {
		return err
	}
	a.cost(resp.Data.CostUSD)
	return nil
}

func visRow(v client.DomainVisibility) []string {
	return []string{strconv.Itoa(v.Keywords), fmtNum(v.Traffic), strconv.Itoa(v.Top3), strconv.Itoa(v.Top10), strconv.Itoa(v.Top20)}
}

func (a *App) research(ctx context.Context, args []string) error {
	fs, c := newFlags("research", "research PRODUCT [DOMAIN] [--market MARKET] [--refresh]", a.Stderr)
	market := fs.String("market", "", "market, e.g. us (see 'shipfolio seo-data')")
	refresh := fs.Bool("refresh", false, "search again even if an answer is kept")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) < 1 || len(pos) > 2 {
		return usagef("research needs a product, and the domain to research to run a search")
	}
	cl, err := a.client(c)
	if err != nil {
		return err
	}
	ps, err := a.resolve(ctx, cl, pos[:1])
	if err != nil {
		return err
	}
	if len(pos) == 1 {
		var resp client.Envelope[client.ResearchList]
		if printed, err := a.fetch(ctx, cl, c, "GET", "/v1/domain-research", url.Values{"product_id": {ps[0].ID}}, nil, &resp); printed || err != nil {
			return err
		}
		if len(resp.Data.Research) == 0 {
			fmt.Fprintf(a.Stdout, "No research kept for %s. Run 'shipfolio research %s DOMAIN' (its own domain or a competitor's); it is paid from the SEO data allowance.\n", ps[0].Domain, pos[0])
			return nil
		}
		tw := newTable(a.Stdout)
		row(tw, "DOMAIN", "MARKET", "KEYWORDS", "EST. TRAFFIC", "TOP 3", "TOP 10", "TOP 20", "GAP", "CHECKED")
		for _, r := range resp.Data.Research {
			gap := fmtInt(r.GapKeywords)
			if r.Own {
				gap = none
			}
			row(tw, append(append([]string{r.Target, r.Market}, visRow(r.Visibility)...), gap, day(r.CheckedAt))...)
		}
		return tw.Flush()
	}
	body := map[string]any{"product_id": ps[0].ID, "target": pos[1]}
	if *market != "" {
		body["market"] = *market
	}
	if *refresh {
		body["refresh"] = true
	}
	if !c.json {
		fmt.Fprintf(a.Stderr, "Researching %s…\n", pos[1])
	}
	var resp client.Envelope[client.DomainResearch]
	if printed, err := a.fetch(ctx, cl, c, "POST", "/v1/domain-research", nil, body, &resp); printed || err != nil {
		return err
	}
	d := resp.Data
	v := d.Visibility
	fmt.Fprintf(a.Stdout, "%s in %s · ranks for %d keywords (%d in the top 3, %d in the top 10) · about %s visits a month · checked %s\n",
		d.Target, d.Market, v.Keywords, v.Top3, v.Top10, fmtNum(v.Traffic), day(d.CheckedAt))
	if len(d.History) > 1 {
		fmt.Fprintln(a.Stdout, "\nOver time:")
		tw := newTable(a.Stdout)
		row(tw, "  DATE", "KEYWORDS", "EST. TRAFFIC", "TOP 3", "TOP 10", "TOP 20")
		for _, h := range d.History {
			row(tw, append([]string{"  " + h.Date}, visRow(h.Visibility)...)...)
		}
		if err := tw.Flush(); err != nil {
			return err
		}
	}
	if len(d.Keywords) > 0 {
		fmt.Fprintln(a.Stdout, "\nTop keywords:")
		tw := newTable(a.Stdout)
		row(tw, "  KEYWORD", "POSITION", "VOLUME", "DIFFICULTY", "PAGE")
		for i, k := range d.Keywords {
			if i == 20 {
				break
			}
			row(tw, "  "+k.Keyword.Keyword, strconv.Itoa(k.Position), fmtInt(k.Volume), fmtInt(k.Difficulty), dash(k.URL))
		}
		if err := tw.Flush(); err != nil {
			return err
		}
	}
	if len(d.Gap) > 0 {
		fmt.Fprintf(a.Stdout, "\nKeywords %s ranks for and %s does not, or ranks lower:\n", d.Target, ps[0].Domain)
		tw := newTable(a.Stdout)
		row(tw, "  KEYWORD", "THEIRS", "OURS", "VOLUME", "DIFFICULTY")
		for i, k := range d.Gap {
			if i == 20 {
				break
			}
			row(tw, "  "+k.Keyword.Keyword, strconv.Itoa(k.Their), fmtInt(k.Ours), fmtInt(k.Volume), fmtInt(k.Difficulty))
		}
		if err := tw.Flush(); err != nil {
			return err
		}
	}
	if len(d.Competitors) > 0 {
		fmt.Fprintln(a.Stdout, "\nClosest competitors in search:")
		tw := newTable(a.Stdout)
		row(tw, "  DOMAIN", "SHARED KEYWORDS", "KEYWORDS", "EST. TRAFFIC")
		for _, cp := range d.Competitors {
			row(tw, "  "+cp.Domain, strconv.Itoa(cp.Shared), strconv.Itoa(cp.Visibility.Keywords), fmtNum(cp.Visibility.Traffic))
		}
		if err := tw.Flush(); err != nil {
			return err
		}
	}
	if len(d.Keywords) > 20 || len(d.Gap) > 20 {
		fmt.Fprintln(a.Stdout, "\nThe first 20 of each list are shown; --json has them all.")
	}
	a.cost(d.CostUSD)
	return nil
}

func (a *App) backlinks(ctx context.Context, args []string) error {
	fs, c := newFlags("backlinks", "backlinks PRODUCT [DOMAIN] [--refresh]", a.Stderr)
	refresh := fs.Bool("refresh", false, "look again even if an answer is kept")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) < 1 || len(pos) > 2 {
		return usagef("backlinks needs a product, and the domain to look up to run a search")
	}
	cl, err := a.client(c)
	if err != nil {
		return err
	}
	ps, err := a.resolve(ctx, cl, pos[:1])
	if err != nil {
		return err
	}
	var reports []client.BacklinkReport
	paid := len(pos) == 2
	if paid {
		body := map[string]any{"product_id": ps[0].ID, "target": pos[1]}
		if *refresh {
			body["refresh"] = true
		}
		var resp client.Envelope[client.BacklinkReport]
		if printed, err := a.fetch(ctx, cl, c, "POST", "/v1/backlinks", nil, body, &resp); printed || err != nil {
			return err
		}
		reports = []client.BacklinkReport{resp.Data}
	} else {
		var resp client.Envelope[client.BacklinkList]
		if printed, err := a.fetch(ctx, cl, c, "GET", "/v1/backlinks", url.Values{"product_id": {ps[0].ID}}, nil, &resp); printed || err != nil {
			return err
		}
		reports = resp.Data.Backlinks
		if len(reports) == 0 {
			fmt.Fprintf(a.Stdout, "No backlink report kept for %s. Run 'shipfolio backlinks %s DOMAIN'; it is paid from the SEO data allowance.\n", ps[0].Domain, pos[0])
			return nil
		}
	}
	tw := newTable(a.Stdout)
	row(tw, "DOMAIN", "DATE", "BACKLINKS", "REFERRING DOMAINS", "RANK", "BROKEN", "SPAM SCORE")
	line := func(target, date string, s client.BacklinkSummary) {
		row(tw, target, date, fmtCount(float64(s.Backlinks)), fmtCount(float64(s.ReferringDomains)), strconv.Itoa(s.Rank), fmtCount(float64(s.Broken)), fmtInt(s.SpamScore))
	}
	for _, r := range reports {
		if len(r.History) > 1 {
			for _, h := range r.History {
				if h.Summary != nil {
					line(r.Target, h.Date, *h.Summary)
				}
			}
			continue
		}
		line(r.Target, day(r.CheckedAt), r.Summary)
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	if paid {
		a.cost(reports[0].CostUSD)
	}
	return nil
}

// ---- search: brand split, overlap, cannibalization ----

func (a *App) search(ctx context.Context, args []string) error {
	if len(args) > 0 {
		switch args[0] {
		case "brand":
			return a.searchBrand(ctx, args[1:])
		case "overlap":
			return a.searchOverlap(ctx, args[1:])
		case "cannibalization", "cannibal":
			return a.searchCannibal(ctx, args[1:])
		}
	}
	return usagef("search needs one of: brand PRODUCT, overlap, cannibalization PRODUCT")
}

func (a *App) searchBrand(ctx context.Context, args []string) error {
	fs, c := newFlags("search brand", "search brand PRODUCT [--period 7d|28d|90d]", a.Stderr)
	period := fs.String("period", "", "7d, 28d or 90d")
	cl, p, _, err := a.oneProduct(ctx, fs, c, args, 1, "one product")
	if err != nil {
		return err
	}
	q := url.Values{"product_id": {p.ID}}
	pv, err := shortPeriod(*period, "7", "28", "90")
	if err != nil {
		return err
	}
	if pv != "" {
		q.Set("period", pv)
	}
	var resp client.Envelope[client.BrandSplit]
	if printed, err := a.fetch(ctx, cl, c, "GET", "/v1/search/brand-split", q, nil, &resp); printed || err != nil {
		return err
	}
	s := resp.Data.Split
	fmt.Fprintf(a.Stdout, "%s · %s to %s · brand terms: %s\n\n", p.Domain, resp.Data.Period.Start, resp.Data.Period.End, dash(strings.Join(s.Terms, ", ")))
	tw := newTable(a.Stdout)
	row(tw, "SEARCHES", "QUERIES", "CLICKS", "CHANGE", "IMPRESSIONS", "CTR", "POSITION")
	for _, r := range []struct {
		label string
		b     client.BrandSide
	}{{"with the brand", s.Branded}, {"without it", s.NonBranded}} {
		row(tw, r.label, strconv.Itoa(r.b.Queries), fmtNum(r.b.Clicks), fmtChange(r.b.ClicksChange), fmtNum(r.b.Impressions), fmtRate(r.b.CTR), fmtPos(r.b.AvgPosition))
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	if s.Share != nil {
		fmt.Fprintf(a.Stdout, "\n%s of clicks came from searches without the brand.\n", fmtRate(s.Share))
	}
	a.note(s.Note)
	return nil
}

func (a *App) searchOverlap(ctx context.Context, args []string) error {
	fs, c := newFlags("search overlap", "search overlap [--period 7d|28d|90d] [--limit N]", a.Stderr)
	period := fs.String("period", "", "7d, 28d or 90d")
	limit := fs.Int("limit", 0, "how many queries")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) > 0 {
		return usagef("search overlap takes no arguments: it compares every product")
	}
	q := url.Values{}
	pv, err := shortPeriod(*period, "7", "28", "90")
	if err != nil {
		return err
	}
	if pv != "" {
		q.Set("period", pv)
	}
	if *limit > 0 {
		q.Set("limit", strconv.Itoa(*limit))
	}
	cl, err := a.client(c)
	if err != nil {
		return err
	}
	var resp client.Envelope[client.Overlap]
	if printed, err := a.fetch(ctx, cl, c, "GET", "/v1/search/overlap", q, nil, &resp); printed || err != nil {
		return err
	}
	if len(resp.Data.Queries) == 0 {
		fmt.Fprintln(a.Stdout, "No query brings up more than one product.")
		return nil
	}
	tw := newTable(a.Stdout)
	row(tw, "QUERY", "PRODUCT", "CLICKS", "IMPRESSIONS", "POSITION")
	for _, qr := range resp.Data.Queries {
		for i, p := range qr.Products {
			name := qr.Query
			if i > 0 {
				name = ""
			}
			row(tw, name, p.Product, fmtCount(p.Clicks), fmtCount(p.Impressions), fmtPos(&p.AvgPosition))
		}
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	return nil
}

func (a *App) searchCannibal(ctx context.Context, args []string) error {
	fs, c := newFlags("search cannibalization", "search cannibalization PRODUCT [--period 28d|90d]", a.Stderr)
	period := fs.String("period", "", "28d or 90d")
	cl, p, _, err := a.oneProduct(ctx, fs, c, args, 1, "one product")
	if err != nil {
		return err
	}
	q := url.Values{"product_id": {p.ID}}
	pv, err := shortPeriod(*period, "28", "90")
	if err != nil {
		return err
	}
	if pv != "" {
		q.Set("period", pv)
	}
	var resp client.Envelope[client.Cannibalization]
	if printed, err := a.fetch(ctx, cl, c, "GET", "/v1/search/cannibalization", q, nil, &resp); printed || err != nil {
		return err
	}
	if len(resp.Data.Queries) == 0 {
		fmt.Fprintf(a.Stdout, "No query has several pages of %s competing for it.\n", p.Domain)
		return nil
	}
	tw := newTable(a.Stdout)
	row(tw, "QUERY", "PAGE", "CLICKS", "IMPRESSIONS", "POSITION", "SHARE")
	for _, qr := range resp.Data.Queries {
		for i, pg := range qr.Pages {
			name := qr.Query
			if i > 0 {
				name = ""
			}
			row(tw, name, pg.Page, fmtCount(pg.Clicks), fmtCount(pg.Impressions), fmtPos(&pg.AvgPosition), fmtRate(&pg.Share))
		}
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	return nil
}
