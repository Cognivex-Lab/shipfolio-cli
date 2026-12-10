package client

import "encoding/json"

// Types for the reports beyond the daily metrics: the weekly digest, AI
// traffic and visibility, index and sitemap state, Core Web Vitals, rank
// tracking and DataForSEO research. A nil number is one the source did not
// report; it must never be printed as 0.

// DigestPreview is this week's report as the weekly digest carries it.
type DigestPreview struct {
	HasData  bool    `json:"has_data"`
	Summary  *string `json:"summary"` // Claude's reading; nil unless AIStatus is ok
	AIStatus string  `json:"ai_status"`
	Subject  string  `json:"subject"`
	Text     string  `json:"text"`
}

// Shift is one value's move on an alert's day against the usual.
type Shift struct {
	Value  string   `json:"value"`
	Now    *float64 `json:"now"`
	Usual  float64  `json:"usual"`
	Change float64  `json:"change"`
}

// AlertExplanation is why an alert fired, with Claude's reading if any.
type AlertExplanation struct {
	AlertID string `json:"alert_id"`
	// Facts is nil for an alert that is not a traffic drop.
	Facts *struct {
		Product  string  `json:"product"`
		Metric   string  `json:"metric"`
		Date     string  `json:"date"`
		Weekday  string  `json:"weekday"`
		Value    float64 `json:"value"`
		Baseline float64 `json:"baseline"`
		Movers   []struct {
			Dimension string  `json:"dimension"`
			Losses    []Shift `json:"losses"`
			Gains     []Shift `json:"gains"`
		} `json:"movers"`
		Notes []string `json:"notes"`
	} `json:"facts"`
	Text     *string `json:"text"`
	AIStatus string  `json:"ai_status"`
}

type Opportunity struct {
	Type            string   `json:"type"`
	Dimension       string   `json:"dimension"`
	Value           string   `json:"value"`
	Clicks          *float64 `json:"clicks"`
	Impressions     *float64 `json:"impressions"`
	CTR             *float64 `json:"ctr"`
	AvgPosition     *float64 `json:"avg_position"`
	PotentialClicks *float64 `json:"potential_clicks"`
}

type Opportunities struct {
	Period        Period        `json:"period"`
	Note          string        `json:"note"`
	Opportunities []Opportunity `json:"opportunities"`
}

// VisibilityStats are how often AI assistants named a product.
type VisibilityStats struct {
	Answered     int      `json:"answered"`
	Failed       int      `json:"failed"`
	MentionRate  *float64 `json:"mention_rate"`
	CitationRate *float64 `json:"citation_rate"`
	AvgRank      *float64 `json:"avg_rank"`
	ShareOfVoice *float64 `json:"share_of_voice"`
}

// VisibilityCheck is one assistant's latest answer to one prompt. Rank is
// the product's place among the brands named, 0 when it is not named.
type VisibilityCheck struct {
	Date      string `json:"date"`
	Mentioned bool   `json:"mentioned"`
	Cited     bool   `json:"cited"`
	Rank      int    `json:"rank"`
	Error     string `json:"error"`
}

// Visibility is the workspace's view (Products) or one product's (Prompts).
type Visibility struct {
	Period    Period                     `json:"period"`
	Engines   []string                   `json:"configured_engines"`
	ProductID string                     `json:"product_id"`
	Current   VisibilityStats            `json:"current"`
	Previous  VisibilityStats            `json:"previous"`
	ByEngine  map[string]VisibilityStats `json:"engines"`
	Prompts   []struct {
		ID     string                     `json:"id"`
		Text   string                     `json:"text"`
		Latest map[string]VisibilityCheck `json:"latest"`
	} `json:"prompts"`
	Products []struct {
		ID      string          `json:"id"`
		Name    string          `json:"name"`
		Domain  string          `json:"domain"`
		Prompts int             `json:"prompts"`
		Current VisibilityStats `json:"current"`
	} `json:"products"`
	Note string `json:"note"`
}

// Prompt is a question tracked in AI answers.
type Prompt struct {
	ID        string `json:"id"`
	Text      string `json:"text"`
	ProductID string `json:"product_id"`
}

// PromptIdeas are questions worth tracking; From is "claude" or "queries".
type PromptIdeas struct {
	From  string `json:"from"`
	Ideas []struct {
		Text string `json:"text"`
		Why  string `json:"why"`
	} `json:"ideas"`
}

// PromptCheck is what asking a prompt now started.
type PromptCheck struct {
	Engines []string `json:"configured_engines"`
}

type Count struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// VisibilityGaps are the prompts where assistants did not name the product,
// and Claude's advice on them once asked for.
type VisibilityGaps struct {
	AIEnabled bool   `json:"ai_enabled"`
	Note      string `json:"note"`
	Gaps      struct {
		Covered        int     `json:"covered_prompts"`
		Unanswered     int     `json:"unanswered_prompts"`
		TopCompetitors []Count `json:"top_competitors"`
		TopSources     []Count `json:"top_sources"`
		Prompts        []struct {
			ID      string   `json:"prompt_id"`
			Prompt  string   `json:"prompt"`
			Missing []string `json:"missing_engines"`
		} `json:"prompts"`
	} `json:"gaps"`
	Advice *struct {
		Summary string `json:"summary"`
		Prompts []struct {
			ID      string   `json:"prompt_id"`
			Why     string   `json:"why"`
			Actions []string `json:"actions"`
		} `json:"prompts"`
		Sources []struct {
			Domain string `json:"domain"`
			Action string `json:"action"`
		} `json:"sources"`
	} `json:"advice"`
}

// AIStats are visits that came from AI assistants, as GA4 reports them.
type AIStats struct {
	Sessions  *float64 `json:"sessions"`
	KeyEvents *float64 `json:"key_events"`
	Share     *float64 `json:"share_of_sessions"`
}

// AITraffic is the workspace's view (Products) or one product's (Engines).
type AITraffic struct {
	Note     string              `json:"note"`
	Period   Period              `json:"period"`
	Current  AIStats             `json:"current"`
	Change   map[string]*float64 `json:"change"`
	Products []struct {
		ID      string              `json:"id"`
		Name    string              `json:"name"`
		Domain  string              `json:"domain"`
		GA4     bool                `json:"ga4"`
		Current AIStats             `json:"current"`
		Change  map[string]*float64 `json:"change"`
	} `json:"products"`
	Engines []struct {
		Label     string   `json:"label"`
		Sessions  *float64 `json:"sessions"`
		Previous  *float64 `json:"previous_sessions"`
		KeyEvents *float64 `json:"key_events"`
	} `json:"engines"`
	LandingPages []struct {
		Label    string   `json:"label"`
		Page     string   `json:"page"`
		Sessions *float64 `json:"sessions"`
	} `json:"landing_pages"`
}

// IndexStatus is Google's verdict on a product's top pages; Index is nil
// before the first check.
type IndexStatus struct {
	Note  string `json:"note"`
	Index *struct {
		CheckedAt    string `json:"checked_at"`
		Indexed      int    `json:"indexed"`
		WithProblems int    `json:"with_problems"`
		Pages        []struct {
			URL     string `json:"url"`
			State   string `json:"coverageState"`
			Problem string `json:"problem"`
			Error   string `json:"error"`
		} `json:"pages"`
	} `json:"index"`
}

// IndexCoverage is how much of the sitemap Google has indexed, from URL
// inspections spread over days; Coverage is nil before the first batch.
type IndexCoverage struct {
	Note     string `json:"note"`
	Coverage *struct {
		CheckedAt       string `json:"checked_at"`
		Sample          string `json:"sample"`
		Limitation      string `json:"limitation"`
		SitemapURLs     *int   `json:"sitemap_urls"`
		Inspected       int    `json:"inspected"`
		Indexed         int    `json:"indexed"`
		NotIndexed      int    `json:"not_indexed"`
		Unknown         int    `json:"unknown"`
		NotYetInspected int    `json:"not_yet_inspected"`
		Complete        bool   `json:"complete"`
		QuotaExhausted  bool   `json:"quota_exhausted"`
		ByReason        []struct {
			State string `json:"coverage_state"`
			Count int    `json:"count"`
		} `json:"by_reason"`
	} `json:"coverage"`
}

// Sitemaps are the sitemaps Search Console holds for a product's site.
type Sitemaps struct {
	SiteURL   string  `json:"site_url"`
	CheckedAt *string `json:"checked_at"`
	Sitemaps  []struct {
		Path           string `json:"path"`
		LastSubmitted  string `json:"last_submitted"`
		LastDownloaded string `json:"last_downloaded"`
		Pending        bool   `json:"pending"`
		Errors         int    `json:"errors"`
		Warnings       int    `json:"warnings"`
		URLs           *int   `json:"urls"`
	} `json:"sitemaps"`
	Error     string `json:"sitemaps_error"`
	CanSubmit bool   `json:"can_submit"`
	Note      string `json:"note"`
}

type SitemapSubmitted struct {
	Submitted string   `json:"submitted"`
	Sitemaps  Sitemaps `json:"sitemaps"`
}

// Vital is one Core Web Vital at the 75th percentile of real visits.
type Vital struct {
	Metric string   `json:"metric"`
	Unit   string   `json:"unit"`
	P75    *float64 `json:"p75"`
	Rating string   `json:"rating"`
}

// WebVitals are a product's Core Web Vitals; Vitals is nil before the
// first reading.
type WebVitals struct {
	Enabled bool   `json:"enabled"`
	Note    string `json:"note"`
	Vitals  *struct {
		CheckedAt string  `json:"checked_at"`
		Origin    string  `json:"origin"`
		HasData   bool    `json:"has_data"`
		Vitals    []Vital `json:"vitals"`
		Pages     []struct {
			URL        string  `json:"url"`
			FormFactor string  `json:"form_factor"`
			HasData    bool    `json:"has_data"`
			Vitals     []Vital `json:"vitals"`
		} `json:"pages"`
		Lab *struct {
			URL      string   `json:"url"`
			Strategy string   `json:"strategy"`
			Score    *float64 `json:"performance_score"`
			LCP      *float64 `json:"lcp"`
			CLS      *float64 `json:"cls"`
			TBT      *float64 `json:"tbt"`
		} `json:"lab"`
		OriginReason string `json:"origin_reason"`
		LabReason    string `json:"lab_reason"`
	} `json:"vitals"`
}

// Ranks are the keywords a product tracks in Google's results.
type Ranks struct {
	Tracker     json.RawMessage `json:"tracker"` // null when tracking is not set up
	Note        string          `json:"note"`
	LatestCheck string          `json:"latest_check"`
	Keywords    []struct {
		Keyword  string `json:"keyword"`
		Checked  bool   `json:"checked"`
		Ranked   bool   `json:"ranked"`
		Position *int   `json:"position"`
		Previous *int   `json:"previous_position"`
		URL      string `json:"url"`
		Error    string `json:"error"`
	} `json:"keywords"`
}

// Keyword is a search term with DataForSEO's figures for a market.
type Keyword struct {
	Keyword    string   `json:"keyword"`
	Volume     *int     `json:"search_volume"`
	Difficulty *int     `json:"keyword_difficulty"`
	CPC        *float64 `json:"cpc"`
	Intent     string   `json:"intent"`
}

type KeywordIdeas struct {
	Market   string    `json:"market"`
	Keywords []Keyword `json:"keywords"`
	CostUSD  float64   `json:"cost_usd"`
}

// DomainVisibility is a domain's organic footprint in a market.
type DomainVisibility struct {
	Keywords int      `json:"keywords"`
	Traffic  *float64 `json:"estimated_traffic"`
	Top3     int      `json:"top_3"`
	Top10    int      `json:"top_10"`
	Top20    int      `json:"top_20"`
}

// DomainResearch is what DataForSEO knows about a domain in a market.
type DomainResearch struct {
	Target     string           `json:"target"`
	Market     string           `json:"market"`
	Own        bool             `json:"own"`
	Visibility DomainVisibility `json:"visibility"`
	Keywords   []struct {
		Keyword
		Position int    `json:"position"`
		URL      string `json:"url"`
	} `json:"keywords"`
	Competitors []struct {
		Domain     string           `json:"domain"`
		Shared     int              `json:"shared_keywords"`
		Visibility DomainVisibility `json:"visibility"`
	} `json:"competitors"`
	Gap []struct {
		Keyword
		Their int  `json:"their_position"`
		Ours  *int `json:"our_position"`
	} `json:"gap"`
	CheckedAt string  `json:"checked_at"`
	CostUSD   float64 `json:"cost_usd"`
	History   []struct {
		Date       string           `json:"date"`
		Visibility DomainVisibility `json:"visibility"`
	} `json:"history"`
}

// ResearchList is the research kept for a product, without the keywords.
type ResearchList struct {
	Research []struct {
		Target      string           `json:"target"`
		Market      string           `json:"market"`
		Own         bool             `json:"own"`
		Visibility  DomainVisibility `json:"visibility"`
		GapKeywords *int             `json:"gap_keywords"`
		CheckedAt   string           `json:"checked_at"`
	} `json:"research"`
}

type BacklinkSummary struct {
	Backlinks        int  `json:"backlinks"`
	ReferringDomains int  `json:"referring_domains"`
	Rank             int  `json:"rank"`
	Broken           int  `json:"broken_backlinks"`
	SpamScore        *int `json:"spam_score"`
}

type BacklinkReport struct {
	Target    string          `json:"target"`
	Summary   BacklinkSummary `json:"summary"`
	CheckedAt string          `json:"checked_at"`
	CostUSD   float64         `json:"cost_usd"`
	History   []struct {
		Date    string           `json:"date"`
		Summary *BacklinkSummary `json:"summary"`
	} `json:"history"`
}

type BacklinkList struct {
	Backlinks []BacklinkReport `json:"backlinks"`
}

// BrandSide is one half of the branded/non-branded split of search.
type BrandSide struct {
	Clicks       *float64 `json:"clicks"`
	Impressions  *float64 `json:"impressions"`
	CTR          *float64 `json:"ctr"`
	AvgPosition  *float64 `json:"avg_position"`
	Queries      int      `json:"queries"`
	ClicksChange *float64 `json:"clicks_change"`
}

type BrandSplit struct {
	Period Period `json:"period"`
	Split  struct {
		Terms      []string  `json:"terms"`
		Branded    BrandSide `json:"branded"`
		NonBranded BrandSide `json:"non_branded"`
		Share      *float64  `json:"non_branded_click_share"`
		Note       string    `json:"note"`
	} `json:"split"`
}

// Overlap lists queries more than one product of the workspace shows for.
type Overlap struct {
	Note    string `json:"note"`
	Queries []struct {
		Query    string `json:"query"`
		Products []struct {
			Product     string  `json:"product"`
			Clicks      float64 `json:"clicks"`
			Impressions float64 `json:"impressions"`
			AvgPosition float64 `json:"avg_position"`
		} `json:"products"`
	} `json:"queries"`
}

// Cannibalization lists queries several pages of one site compete for.
type Cannibalization struct {
	Note    string `json:"note"`
	Queries []struct {
		Query string `json:"query"`
		Pages []struct {
			Page        string  `json:"page"`
			Clicks      float64 `json:"clicks"`
			Impressions float64 `json:"impressions"`
			AvgPosition float64 `json:"avg_position"`
			Share       float64 `json:"impression_share"`
		} `json:"pages"`
	} `json:"queries"`
}

// SEOData is the workspace's allowance for paid DataForSEO data.
type SEOData struct {
	Enabled      bool    `json:"enabled"`
	Month        string  `json:"month"`
	Plan         string  `json:"plan"`
	SpentUSD     float64 `json:"spent_usd"`
	AllowanceUSD float64 `json:"allowance_usd"`
	Markets      []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"markets"`
}
