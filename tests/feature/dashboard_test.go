package feature_test

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"go.laravel.com/view"

	"app/handlers/dashboard"
	"app/tests"
)

// Pageviews sent to /count show up in the paginated page list.
func TestDashboardLoadsMorePages(t *testing.T) {
	client := tests.New(t)
	for i := range 10 {
		// /1 has one visit, /10 has ten.
		for v := range i + 1 {
			count(client, fmt.Sprintf("10.0.%d.%d", i, v), "example.com", fmt.Sprintf("/%d", i+1)).AssertNoContent()
		}
	}

	today := client.Now().UTC().Format("2006-01-02")
	type rows struct {
		HTML string `json:"html"`
		More bool   `json:"more"`
	}
	body := client.Get("/load-widget?widget=pages&offset=5&total=10&period-start=" + today + "&period-end=" + today).
		AssertOK().
		JSON[rows]()

	have := strings.Join(regexp.MustCompile(`data-id="[^"]+"`).FindAllString(body.HTML, -1), " ")
	if want := `data-id="/5" data-id="/4" data-id="/3" data-id="/2" data-id="/1"`; have != want {
		t.Errorf("\nhave: %s\nwant: %s", have, want)
	}
	if body.More {
		t.Error("more pages after the last")
	}
}

// The dashboard renders every widget, with the referrers of the showrefs path,
// and a detail loads with its wrapper.
func TestDashboard(t *testing.T) {
	client := tests.New(t)
	count(client, "10.0.0.1", "example.com", "/a").AssertNoContent()

	page := client.Get("/?showrefs=/a").
		AssertOK().
		AssertSee(`async src="//`).
		AssertHeader("Cache-Control", "no-store,no-cache").
		AssertHeaderContains("Content-Security-Policy", "default-src 'none'").
		Body
	type reload struct {
		Widgets   string `json:"widgets"`
		Timerange string `json:"timerange"`
	}
	widgetsHTML := client.Get("/?reload=t&showrefs=/a").AssertOK().JSON[reload]().Widgets
	for _, html := range []string{page, widgetsHTML} {
		for _, want := range []string{`data-widget="totals"`, `data-widget="browsers"`, `class="rows pages"`, `rlink`,
			`class="hchart detail ml-3 border-l-2 border-slate-200 dark:border-neutral-700 pl-4" data-widget="pages" data-key="/a" data-total="1"`} {
			if !strings.Contains(html, want) {
				t.Errorf("missing %q", want)
			}
		}
	}

	type rows struct {
		HTML string `json:"html"`
	}
	detail := client.Get("/load-widget?widget=pages&key=/a&total=1").AssertOK().JSON[rows]().HTML
	if !strings.HasPrefix(detail, `<div class="hchart detail`) || !strings.Contains(detail, "Direct / none") {
		t.Errorf("detail: %s", detail)
	}

	client.Get("/load-widget?widget=devices&key=Mobile").AssertBadRequest()
	client.Get("/load-widget?widget=unknown").AssertBadRequest()
	client.Get("/?period-start=2026-01-10&period-end=2026-01-01").AssertBadRequest()
}

func TestDashboardSelectsTheSite(t *testing.T) {
	client := tests.New(t, laravelEnv("GOATCOUNTER_SITES", "example.com,second.example.com"))

	client.Get("/").AssertOK().AssertSeeHTML(`<title>example.com – Analytics</title>`)
	client.Get("/?site=second.example.com").AssertOK().AssertSeeHTML(`<title>second.example.com – Analytics</title>`)
	client.Get("/?site=unknown.example").AssertBadRequest()
	client.Get("/missing").AssertNotFound()
}

func TestChartEscapesData(t *testing.T) {
	client := tests.New(t)
	name := `/path/<script>alert("x")</script>`
	data := dashboard.Chart{Pages: true, Rows: []dashboard.ChartRow{{Page: true, Link: true, Key: name, Name: name, Count: 1234, Percentage: "100%"}}}

	b, err := view.Render(client.Context(), "dashboard.chart", data)
	if err != nil {
		t.Fatal(err)
	}
	html := string(b)
	for _, want := range []string{`class="rows pages"`, `data-id="/path/&lt;script&gt;alert(&#34;x&#34;)&lt;/script&gt;"`, `data-detail-total="1234"`, `class="bar absolute`, `style="width: 100%"`, "1 234"} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %q in %s", want, html)
		}
	}
	for _, unwanted := range []string{`<script>`, `ZgotmplZ`} {
		if strings.Contains(html, unwanted) {
			t.Errorf("unsafe or filtered data %q in %s", unwanted, html)
		}
	}
}
