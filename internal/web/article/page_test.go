package article

import (
	"bytes"
	"context"
	"strings"
	"testing"

	featurearticle "github.com/SouichiroTsujimoto/unagi/internal/feature/article"
	"github.com/SouichiroTsujimoto/unagi/internal/web/layout"
)

func TestShowPageMathAssets(t *testing.T) {
	t.Parallel()

	t.Run("includes KaTeX assets when AssetArticleMath is set", func(t *testing.T) {
		t.Parallel()
		html, err := featurearticle.Render("inline $I_d, I_s$\n\n$$\n\\begin{pmatrix} x \\\\ y \\end{pmatrix}\n$$\n")
		if err != nil {
			t.Fatal(err)
		}
		meta := layout.PageMeta{
			Title:  "Math",
			Assets: layout.AssetArticleShare | layout.AssetArticleLinkcards | layout.AssetArticleMath | layout.AssetArticleEngagement,
		}
		var buf bytes.Buffer
		if err := ShowPage(meta, featurearticle.Article{Slug: "math", Title: "Math", HTML: html}).Render(context.Background(), &buf); err != nil {
			t.Fatal(err)
		}
		got := buf.String()
		for _, want := range []string{
			`<link rel="stylesheet" href="/static/vendor/katex/katex.min.css">`,
			`<script type="module" src="/static/islands/article-math.js"></script>`,
			`<article-math class="contents"></article-math>`,
			`data-math="inline"`,
			`data-math="display"`,
		} {
			if !strings.Contains(got, want) {
				t.Fatalf("missing %q in rendered page", want)
			}
		}
		katexIdx := strings.Index(got, "/static/vendor/katex/katex.min.css")
		appIdx := strings.Index(got, "/static/app.css")
		if katexIdx < 0 || appIdx < 0 || katexIdx > appIdx {
			t.Fatalf("expected katex.min.css before app.css (katex=%d, app=%d)", katexIdx, appIdx)
		}
	})

	t.Run("omits KaTeX assets when AssetArticleMath is unset", func(t *testing.T) {
		t.Parallel()
		meta := layout.PageMeta{
			Title:  "Plain",
			Assets: layout.AssetArticleShare | layout.AssetArticleLinkcards | layout.AssetArticleEngagement,
		}
		var buf bytes.Buffer
		if err := ShowPage(meta, featurearticle.Article{Slug: "plain", Title: "Plain", HTML: "<p>hello</p>"}).Render(context.Background(), &buf); err != nil {
			t.Fatal(err)
		}
		got := buf.String()
		for _, unwanted := range []string{
			"katex.min.css",
			"article-math.js",
			"<article-math",
		} {
			if strings.Contains(got, unwanted) {
				t.Fatalf("unexpected %q in plain article page", unwanted)
			}
		}
	})
}

func TestShowPageBreadcrumbUsesSlug(t *testing.T) {
	t.Parallel()

	meta := layout.PageMeta{Title: "Mojo/MAXの勉強のためにレイトレーシングを実装してみた"}
	post := featurearticle.Article{
		Slug:  "mojo-max-raytracing",
		Title: "Mojo/MAXの勉強のためにレイトレーシングを実装してみた",
		HTML:  "<p>hello</p>",
	}
	var buf bytes.Buffer
	if err := ShowPage(meta, post).Render(context.Background(), &buf); err != nil {
		t.Fatal(err)
	}
	got := buf.String()
	want := `<a href="/" class="hover:text-base-content hover:underline">articles</a> <span aria-hidden="true">/ </span> <span>mojo-max-raytracing</span>`
	if !strings.Contains(got, want) {
		t.Fatalf("breadcrumb %q not found in rendered HTML", want)
	}
}
