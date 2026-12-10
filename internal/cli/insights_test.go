package cli

import (
	"strings"
	"testing"
)

func ok(data string) string { return `{"status":"ok","data":` + data + `}` }

const period = `{"start":"2026-11-12","end":"2026-12-09","prev_start":"2026-10-15","prev_end":"2026-11-11","days":28,"compare":"previous"}`

func TestDigestAndAlertExplanation(t *testing.T) {
	api := newFakeAPI(t)
	api.extra = map[string]string{
		"GET /v1/digest": ok(`{"has_data":true,"digest":{},"summary":"Clicks grew.","ai_status":"ok","subject":"Acme: 1 Dec to 7 Dec","text":"Clicks grew.\n\nalpha.com: 120 clicks"}`),
		"GET /v1/alerts/events/alr_1/explanation": ok(`{"alert_id":"alr_1","facts":{"product":"alpha.com","metric":"organic_clicks","date":"2026-12-01","weekday":"Monday","value":120,"baseline":300,
			"movers":[{"dimension":"query","losses":[{"value":"alpha app","now":null,"usual":100,"change":-100}],"gains":[]}],"notes":[]},"text":"The drop is one query.","ai_status":"ok"}`),
		"GET /v1/alerts/events/alr_2/explanation": ok(`{"alert_id":"alr_2","facts":null,"text":null,"ai_status":"none"}`),
	}
	app := keyed(t, api)

	r := app.exec("digest", "--lang", "zh-CN")
	if r.code != 0 || !strings.HasPrefix(r.stdout, "Acme: 1 Dec to 7 Dec\n\nClicks grew.") || strings.Contains(r.stdout, "No written summary") {
		t.Fatalf("digest: %+v", r)
	}
	if got := api.lastCall(); got != "GET /v1/digest?lang=zh-CN" {
		t.Fatalf("call = %q", got)
	}
	if r := app.exec("digest", "--lang", "fr"); r.code != 2 {
		t.Fatalf("digest --lang fr: %+v", r)
	}
	api.set(func(f *fakeAPI) {
		f.extra["GET /v1/digest"] = ok(`{"has_data":true,"digest":{},"summary":null,"ai_status":"off","subject":"S","text":"alpha.com: 120 clicks"}`)
	})
	if r := app.exec("digest"); r.code != 0 || !strings.Contains(r.stdout, "Claude is not set up on this server") {
		t.Fatalf("digest without Claude: %+v", r)
	}
	api.set(func(f *fakeAPI) {
		f.extra["GET /v1/digest"] = ok(`{"has_data":false,"digest":null,"summary":null,"ai_status":"none","subject":"","text":""}`)
	})
	if r := app.exec("digest"); r.code != 0 || !strings.Contains(r.stdout, "No data yet") {
		t.Fatalf("digest without data: %+v", r)
	}

	// A value Google did not report that day stays unknown, never 0.
	r = app.exec("alerts", "explain", "alr_1")
	if r.code != 0 || !strings.Contains(r.stdout, "120 against the usual 300") || !strings.Contains(r.stdout, "The drop is one query.") || !strings.Contains(r.stdout, "alpha app  —") {
		t.Fatalf("alerts explain: %q", r.stdout)
	}
	if r := app.exec("alerts", "explain", "alr_2"); r.code != 0 || !strings.Contains(r.stdout, "no breakdown") {
		t.Fatalf("alerts explain without facts: %+v", r)
	}
	if r := app.exec("alerts", "explain"); r.code != 2 {
		t.Fatalf("alerts explain without an id: %+v", r)
	}
}

func TestSearchAndIndexReports(t *testing.T) {
	api := newFakeAPI(t)
	api.extra = map[string]string{
		"GET /v1/opportunities": ok(`{"period":` + period + `,"note":"","opportunities":[{"type":"low_ctr","dimension":"query","value":"alpha app","clicks":44,"impressions":3554,"ctr":0.012,"avg_position":8.4,"potential_clicks":44.85},
			{"type":"rising","dimension":"page","value":"https://alpha.com/new","clicks":null,"impressions":90,"ctr":null,"avg_position":null,"potential_clicks":3}]}`),
		"GET /v1/search/brand-split": ok(`{"period":` + period + `,"split":{"terms":["alpha"],"branded":{"clicks":3032,"impressions":76310,"ctr":0.04,"avg_position":6.7,"queries":451,"clicks_change":0.044},
			"non_branded":{"clicks":85,"impressions":3020,"ctr":0.028,"avg_position":8.3,"queries":313,"clicks_change":null},"non_branded_click_share":0.027,"note":""}}`),
		"GET /v1/search/overlap":         ok(`{"note":"","queries":[]}`),
		"GET /v1/search/cannibalization": ok(`{"note":"","queries":[{"query":"alpha app","pages":[{"page":"https://alpha.com/","clicks":14,"impressions":980,"avg_position":9.3,"impression_share":0.267}]}]}`),
		"GET /v1/index-status":           ok(`{"note":"","index":null}`),
		"POST /v1/products/prd_a/index-status": ok(`{"note":"","index":{"checked_at":"2026-12-09T08:00:00Z","indexed":19,"with_problems":1,"pages":[
			{"url":"https://alpha.com/","coverageState":"Submitted and indexed","problem":""},{"url":"https://alpha.com/old","coverageState":"Crawled - currently not indexed","problem":"not_indexed"}]}}`),
		"GET /v1/index-coverage": ok(`{"note":"","coverage":{"checked_at":"2026-12-10T08:00:00Z","sample":"sitemap","limitation":"","sitemap_urls":null,"inspected":25,"indexed":24,"not_indexed":1,"unknown":0,"not_yet_inspected":40,
			"complete":false,"quota_exhausted":true,"by_reason":[{"coverage_state":"Submitted and indexed","count":24}]}}`),
		"GET /v1/sitemaps": ok(`{"site_url":"sc-domain:alpha.com","checked_at":"2026-12-10T08:00:00Z","sitemaps":[{"path":"https://alpha.com/sitemap.xml","last_submitted":"2026-08-25T00:00:00Z","last_downloaded":"","pending":true,"errors":0,"warnings":2,"urls":null}],
			"sitemaps_error":"","can_submit":false,"note":""}`),
		"POST /v1/products/prd_a/sitemaps": ok(`{"submitted":"https://alpha.com/news.xml","sitemaps":{"site_url":"sc-domain:alpha.com","checked_at":null,"sitemaps":[],"sitemaps_error":"","can_submit":true,"note":""}}`),
		"GET /v1/web-vitals": ok(`{"enabled":true,"note":"","vitals":{"checked_at":"2026-12-04T08:00:00Z","origin":"https://alpha.com","has_data":true,
			"vitals":[{"metric":"lcp","unit":"ms","p75":1622,"rating":"good"},{"metric":"inp","unit":"ms","p75":null,"rating":""},{"metric":"cls","unit":"","p75":0.06,"rating":"needs_improvement"}],
			"pages":[],"lab":{"url":"https://alpha.com/","strategy":"mobile","performance_score":96,"lcp":2730.04,"cls":0,"tbt":null}}}`),
	}
	app := keyed(t, api)

	r := app.exec("opportunities", "alpha.com", "--period", "90d", "--type", "low_ctr")
	if r.code != 0 || !strings.Contains(r.stdout, "low ctr  alpha app") || !strings.Contains(r.stdout, "1.2%  8.4       45") {
		t.Fatalf("opportunities: %q", r.stdout)
	}
	if got := api.lastCall(); got != "GET /v1/opportunities?period=last_90_days&product_id=prd_a&type=low_ctr" {
		t.Fatalf("call = %q", got)
	}
	// Clicks Google did not report print as a dash.
	if !strings.Contains(r.stdout, "https://alpha.com/new  —       90           —     —") {
		t.Fatalf("unknown values: %q", r.stdout)
	}
	if r := app.exec("opportunities", "alpha.com", "--period", "365d"); r.code != 2 {
		t.Fatalf("a period the report does not take: %+v", r)
	}

	r = app.exec("search", "brand", "alpha.com")
	if r.code != 0 || !strings.Contains(r.stdout, "with the brand  451      3,032   +4.4%") || !strings.Contains(r.stdout, "without it      313      85      —") || !strings.Contains(r.stdout, "2.7% of clicks") {
		t.Fatalf("search brand: %q", r.stdout)
	}
	if r := app.exec("search", "overlap"); r.code != 0 || !strings.Contains(r.stdout, "No query brings up more than one product") {
		t.Fatalf("search overlap: %+v", r)
	}
	if r := app.exec("search", "cannibalization", "alpha.com"); r.code != 0 || !strings.Contains(r.stdout, "alpha app  https://alpha.com/  14      980          9.3       26.7%") {
		t.Fatalf("search cannibalization: %q", r.stdout)
	}
	if r := app.exec("search"); r.code != 2 {
		t.Fatalf("search alone: %+v", r)
	}

	if r := app.exec("index", "alpha.com"); r.code != 0 || !strings.Contains(r.stdout, "has not been checked yet") {
		t.Fatalf("index before a check: %+v", r)
	}
	r = app.exec("index", "alpha.com", "--run")
	if r.code != 0 || !strings.Contains(r.stdout, "19 of its top pages indexed, 1 with a problem") || !strings.Contains(r.stdout, "https://alpha.com/old") || strings.Contains(r.stdout, "https://alpha.com/ ") {
		t.Fatalf("index --run: %q", r.stdout)
	}
	if got := api.lastCall(); got != "POST /v1/products/prd_a/index-status" {
		t.Fatalf("call = %q", got)
	}
	r = app.exec("coverage", "alpha.com")
	if r.code != 0 || !strings.Contains(r.stdout, "URLs in the sitemap  —") || !strings.Contains(r.stdout, "Not yet inspected    40") || !strings.Contains(r.stdout, "inspections are used up") {
		t.Fatalf("coverage: %q", r.stdout)
	}

	r = app.exec("sitemaps", "alpha.com")
	if r.code != 0 || !strings.Contains(r.stdout, "https://alpha.com/sitemap.xml  —     0       2         2026-08-25  pending") || !strings.Contains(r.stdout, "allow it for the Google account") {
		t.Fatalf("sitemaps: %q", r.stdout)
	}
	r = app.exec("sitemaps", "submit", "alpha.com", "https://alpha.com/news.xml")
	if r.code != 0 || !strings.Contains(r.stdout, "Submitted https://alpha.com/news.xml") {
		t.Fatalf("sitemaps submit: %+v", r)
	}
	if got := api.body("POST /v1/products/prd_a/sitemaps"); got != `{"url":"https://alpha.com/news.xml"}` {
		t.Fatalf("body = %s", got)
	}
	if r := app.exec("sitemaps", "submit", "alpha.com"); r.code != 2 {
		t.Fatalf("sitemaps submit without an address: %+v", r)
	}

	r = app.exec("vitals", "alpha.com")
	if r.code != 0 || !strings.Contains(r.stdout, "whole site  LCP     1,622 ms  good") || !strings.Contains(r.stdout, "whole site  INP     —         —") ||
		!strings.Contains(r.stdout, "CLS     0.06      needs improvement") || !strings.Contains(r.stdout, "performance 96/100, LCP 2,730 ms, CLS 0, TBT — ms") {
		t.Fatalf("vitals: %q", r.stdout)
	}
}

func TestAIAndPaidReports(t *testing.T) {
	api := newFakeAPI(t)
	stats := `{"answered":8,"failed":0,"mention_rate":0.5,"citation_rate":null,"avg_rank":2,"share_of_voice":0.25}`
	gaps := `{"ai_enabled":true,"note":"","gaps":{"covered_prompts":3,"unanswered_prompts":0,"top_competitors":[{"name":"Beta","count":4}],"top_sources":[],
		"prompts":[{"prompt_id":"vpr_1","prompt":"best form builder","missing_engines":["chatgpt"]}]},"advice":`
	api.extra = map[string]string{
		"GET /v1/ai-traffic": ok(`{"note":"","period":` + period + `,"products":[{"id":"prd_a","name":"Alpha","domain":"alpha.com","ga4":true,"current":{"sessions":337,"key_events":2,"share_of_sessions":0.024},"change":{"sessions":-0.254}},
			{"id":"prd_b","name":"Beta","domain":"beta.io","ga4":false,"current":{"sessions":0,"key_events":0,"share_of_sessions":0},"change":{}}]}`),
		"GET /v1/visibility": ok(`{"period":` + period + `,"configured_engines":["claude","chatgpt"],"product_id":"prd_a","current":` + stats + `,"previous":` + stats + `,
			"engines":{"claude":` + stats + `,"chatgpt":` + stats + `},
			"prompts":[{"id":"vpr_1","text":"best form builder","latest":{"claude":{"mentioned":true,"cited":true,"rank":2},"chatgpt":{"mentioned":false,"cited":false,"rank":0}}},
				{"id":"vpr_2","text":"survey tools","latest":{"claude":{"mentioned":false,"error":"engine_error"}}}],"note":""}`),
		"GET /v1/visibility/gaps":                   ok(gaps + `null}`),
		"POST /v1/products/prd_a/visibility/advice": ok(gaps + `{"summary":"Publish a comparison.","prompts":[{"prompt_id":"vpr_1","why":"No page answers it.","actions":["Write /vs/beta"]}],"sources":[{"domain":"reddit.com","action":"Answer the thread."}]}}`),
		"GET /v1/seo-data":                          ok(`{"enabled":true,"month":"2026-12","plan":"indie","spent_usd":0.53,"allowance_usd":3,"markets":[{"id":"us-en","name":"United States"}]}`),
		"GET /v1/rank-tracking": ok(`{"tracker":{},"note":"","latest_check":"2026-12-08","keywords":[{"keyword":"form builder","checked":true,"ranked":true,"position":4,"previous_position":null,"url":"https://alpha.com/"},
			{"keyword":"survey tool","checked":true,"ranked":false,"position":null,"previous_position":12,"url":""}]}`),
		"POST /v1/keywords/ideas": ok(`{"market":"us-en","keywords":[{"keyword":"form builder free","search_volume":1900,"keyword_difficulty":null,"cpc":1.5,"intent":"commercial"}],"cost_usd":0.02}`),
		"GET /v1/domain-research": ok(`{"research":[{"target":"beta.io","market":"us-en","own":false,"visibility":{"keywords":900,"estimated_traffic":null,"top_3":5,"top_10":40,"top_20":90},"gap_keywords":12,"checked_at":"2026-12-01T00:00:00Z"}]}`),
		"POST /v1/domain-research": ok(`{"target":"beta.io","market":"us-en","own":false,"visibility":{"keywords":900,"estimated_traffic":1200.5,"top_3":5,"top_10":40,"top_20":90},
			"keywords":[{"keyword":"beta forms","search_volume":500,"keyword_difficulty":20,"position":1,"url":"https://beta.io/"}],"competitors":[{"domain":"gamma.dev","shared_keywords":30,"visibility":{"keywords":100,"estimated_traffic":null}}],
			"gap":[{"keyword":"form builder","search_volume":9000,"keyword_difficulty":60,"their_position":3,"our_position":null}],"checked_at":"2026-12-10T00:00:00Z","cost_usd":0,
			"history":[{"date":"2026-12-01","visibility":{"keywords":880,"estimated_traffic":1100,"top_3":4,"top_10":38,"top_20":88}},{"date":"2026-12-10","visibility":{"keywords":900,"estimated_traffic":1200.5,"top_3":5,"top_10":40,"top_20":90}}]}`),
		"GET /v1/backlinks": ok(`{"backlinks":[{"target":"alpha.com","summary":{"backlinks":1200,"referring_domains":80,"rank":210,"broken_backlinks":3,"spam_score":null},"checked_at":"2026-12-10T00:00:00Z","cost_usd":0,
			"history":[{"date":"2026-12-01","summary":null},{"date":"2026-12-10","summary":{"backlinks":1200,"referring_domains":80,"rank":210,"broken_backlinks":3,"spam_score":null}}]}]}`),
	}
	app := keyed(t, api)

	// A product without GA4 has no AI sessions to report: dashes, not zeros.
	r := app.exec("ai-traffic")
	if r.code != 0 || !strings.Contains(r.stdout, "alpha.com  337          -25.4%  2.4%") || !strings.Contains(r.stdout, "beta.io    —            —       —") {
		t.Fatalf("ai-traffic: %q", r.stdout)
	}
	r = app.exec("visibility", "alpha.com", "--period", "90d")
	if r.code != 0 || !strings.Contains(r.stdout, "this period     8        50.0%      —      2.0       25.0%") || !strings.Contains(r.stdout, "best form builder  named #2, cited  not named") {
		t.Fatalf("visibility: %q", r.stdout)
	}
	// A failed check and an assistant not asked yet are not "not named".
	if !strings.Contains(r.stdout, "survey tools       failed           —") || !strings.Contains(r.stdout, "  chatgpt       8        50.0%") {
		t.Fatalf("visibility by engine: %q", r.stdout)
	}
	if got := api.lastCall(); got != "GET /v1/visibility?period=last_90_days&product_id=prd_a" {
		t.Fatalf("call = %q", got)
	}
	r = app.exec("gaps", "alpha.com")
	if r.code != 0 || !strings.Contains(r.stdout, `"best form builder" · not named by chatgpt`) || !strings.Contains(r.stdout, "Named instead: Beta (4)") || !strings.Contains(r.stdout, "gaps alpha.com --advise") {
		t.Fatalf("gaps: %q", r.stdout)
	}
	// Nothing asked yet is said plainly, with where to add prompts.
	api.extra["GET /v1/visibility/gaps"] = ok(`{"ai_enabled":true,"note":"","gaps":{"covered_prompts":0,"unanswered_prompts":0,"top_competitors":[],"top_sources":[],"prompts":[]},"advice":null}`)
	if r := app.exec("gaps", "alpha.com"); r.code != 0 || !strings.Contains(r.stdout, "No answers to compare yet.") {
		t.Fatalf("empty gaps: %q", r.stdout)
	}
	api.extra["GET /v1/visibility"] = ok(`{"period":` + period + `,"configured_engines":["claude"],"products":[{"id":"prd_a","name":"Alpha","domain":"alpha.com","prompts":0,"current":{"answered":0,"failed":0}}],"note":""}`)
	if r := app.exec("visibility"); r.code != 0 || !strings.Contains(r.stdout, "No prompts yet.") || !strings.Contains(r.stdout, "alpha.com  0        0        —") {
		t.Fatalf("empty visibility: %q", r.stdout)
	}
	// Prompts: list, add (asking at once), check, suggest, and remove only
	// after a yes.
	if r := app.exec("prompts", "alpha.com"); r.code != 0 || !strings.Contains(r.stdout, "prompts add alpha.com") {
		t.Fatalf("no prompts: %+v", r)
	}
	api.extra["POST /v1/products/prd_a/visibility/prompts"] = ok(`{"id":"vpr_9","text":"best form builder","product_id":"prd_a"}`)
	api.extra["POST /v1/visibility/prompts/vpr_9/check"] = ok(`{"configured_engines":["claude","chatgpt"]}`)
	api.extra["DELETE /v1/visibility/prompts/vpr_9"] = ok(`{"deleted":true}`)
	api.extra["POST /v1/products/prd_a/visibility/ideas"] = ok(`{"product_id":"prd_a","from":"claude","ideas":[{"text":"what is the easiest survey tool?","why":"People search for it.","queries":[]}]}`)
	if r := app.exec("prompts", "add", "alpha.com", "best form builder", "--check"); r.code != 0 || !strings.Contains(r.stdout, "Added vpr_9  best form builder") || !strings.Contains(r.stdout, "being asked now") {
		t.Fatalf("prompts add: %+v", r)
	}
	if got := api.Calls(); got[len(got)-2] != "POST /v1/products/prd_a/visibility/prompts" || got[len(got)-1] != "POST /v1/visibility/prompts/vpr_9/check" {
		t.Fatalf("calls = %v", got[len(got)-2:])
	}
	if got := api.body("POST /v1/products/prd_a/visibility/prompts"); got != `{"text":"best form builder"}` {
		t.Fatalf("body = %q", got)
	}
	if r := app.exec("prompts", "add", "alpha.com"); r.code != 2 {
		t.Fatalf("add without a question: %+v", r)
	}
	api.extra["GET /v1/visibility"] = ok(`{"period":` + period + `,"configured_engines":["claude","chatgpt"],"product_id":"prd_a","prompts":[{"id":"vpr_9","text":"best form builder"}],"note":""}`)
	if r := app.exec("prompts", "alpha.com"); r.code != 0 || !strings.Contains(r.stdout, "vpr_9  best form builder") {
		t.Fatalf("prompts: %+v", r)
	}
	if r := app.exec("prompts", "check", "alpha.com"); r.code != 0 || !strings.Contains(r.stdout, "Asking claude, chatgpt  best form builder") || api.lastCall() != "POST /v1/visibility/prompts/vpr_9/check" {
		t.Fatalf("prompts check: %+v", r)
	}
	if r := app.exec("prompts", "suggest", "alpha.com", "--lang", "zh-CN"); r.code != 0 || !strings.Contains(r.stdout, `"what is the easiest survey tool?"`) || !strings.Contains(r.stdout, "Nothing was added") || api.lastCall() != "POST /v1/products/prd_a/visibility/ideas?lang=zh-CN" {
		t.Fatalf("prompts suggest: %+v", r)
	}
	before := len(api.Calls())
	if r := app.exec("prompts", "rm", "vpr_9"); r.code != 2 || len(api.Calls()) != before {
		t.Fatalf("rm without --yes off a terminal must not delete: %+v", r)
	}
	if r := app.exec("prompts", "rm", "vpr_9", "--yes"); r.code != 0 || !strings.Contains(r.stdout, "Removed vpr_9.") || api.lastCall() != "DELETE /v1/visibility/prompts/vpr_9" {
		t.Fatalf("prompts rm: %+v", r)
	}
	r = app.exec("gaps", "alpha.com", "--advise", "--lang", "es")
	if r.code != 0 || !strings.Contains(r.stdout, "Publish a comparison.") || !strings.Contains(r.stdout, "  - Write /vs/beta") || !strings.Contains(r.stdout, "reddit.com: Answer the thread.") {
		t.Fatalf("gaps --advise: %q", r.stdout)
	}
	if got := api.lastCall(); got != "POST /v1/products/prd_a/visibility/advice?lang=es" {
		t.Fatalf("call = %q", got)
	}

	if r := app.exec("seo-data"); r.code != 0 || !strings.Contains(r.stdout, "spent $0.53 of $3.00") || !strings.Contains(r.stdout, "us-en") {
		t.Fatalf("seo-data: %+v", r)
	}
	r = app.exec("ranks", "alpha.com")
	if r.code != 0 || !strings.Contains(r.stdout, "form builder  4                        —") || !strings.Contains(r.stdout, "survey tool   not in the results read  12") {
		t.Fatalf("ranks: %q", r.stdout)
	}
	r = app.exec("keywords", "alpha.com", "form builder", "--market", "us-en")
	if r.code != 0 || !strings.Contains(r.stdout, "form builder free  1,900   —           $1.50  commercial") || !strings.Contains(r.stdout, "This cost $0.02") {
		t.Fatalf("keywords: %q", r.stdout)
	}
	if got := api.body("POST /v1/keywords/ideas"); got != `{"market":"us-en","product_id":"prd_a","seeds":["form builder"]}` {
		t.Fatalf("body = %s", got)
	}
	if r := app.exec("keywords", "alpha.com"); r.code != 2 {
		t.Fatalf("keywords without a seed: %+v", r)
	}

	// Listing kept research is free and sends no search.
	r = app.exec("research", "alpha.com")
	if r.code != 0 || !strings.Contains(r.stdout, "beta.io  us-en   900       —") || api.lastCall() != "GET /v1/domain-research?product_id=prd_a" {
		t.Fatalf("research list: %q (%s)", r.stdout, api.lastCall())
	}
	r = app.exec("research", "alpha.com", "beta.io")
	if r.code != 0 || !strings.Contains(r.stdout, "ranks for 900 keywords") || !strings.Contains(r.stdout, "2026-12-01  880") || !strings.Contains(r.stdout, "form builder  3       —") ||
		!strings.Contains(r.stdout, "gamma.dev") || !strings.Contains(r.stdout, "no cost") {
		t.Fatalf("research: %q", r.stdout)
	}
	if got := api.body("POST /v1/domain-research"); got != `{"product_id":"prd_a","target":"beta.io"}` {
		t.Fatalf("body = %s", got)
	}
	// A day with no backlink reading is left out, not printed as zeros.
	r = app.exec("backlinks", "alpha.com")
	if r.code != 0 || !strings.Contains(r.stdout, "alpha.com  2026-12-10  1,200      80                 210   3       —") || strings.Contains(r.stdout, "2026-12-01") {
		t.Fatalf("backlinks: %q", r.stdout)
	}
}
