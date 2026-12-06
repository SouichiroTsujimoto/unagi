package article

import (
	"strings"
	"testing"
)

func TestRenderMathExpressions(t *testing.T) {
	t.Parallel()

	md := strings.Join([]string{
		`電流$I_d, I_s$と位置$x_1, x_2$を考える。`,
		``,
		`$$`,
		`\begin{pmatrix}`,
		`x \\`,
		`y`,
		`\end{pmatrix}`,
		`$$`,
		``,
		`次の式変形:`,
		`$$`,
		`\begin{aligned}`,
		`a_1 &= b_1 + c_1 \\`,
		`a_2 &= \left. \frac{dy}{dx} \middle/ \frac{dz}{dx} \right.`,
		`\end{aligned}`,
		`$$`,
		``,
		`単一行ブロック:`,
		`$$\begin{pmatrix} x \\ y \end{pmatrix}$$`,
	}, "\n")

	html, err := Render(md)
	if err != nil {
		t.Fatal(err)
	}

	if !HasMath(html) {
		t.Fatalf("expected HasMath to be true: %s", html)
	}
	if strings.Contains(html, "<em>") {
		t.Fatalf("underscores inside math were parsed as emphasis: %s", html)
	}
	if strings.Contains(html, "<br") {
		t.Fatalf("newlines inside math block were converted to <br>: %s", html)
	}

	for _, want := range []string{
		`<span class="article-math article-math-inline" data-math="inline">I_d, I_s</span>`,
		`<span class="article-math article-math-inline" data-math="inline">x_1, x_2</span>`,
		`<div class="article-math article-math-display" data-math="display">\begin{pmatrix}` + "\n" + `x \\` + "\n" + `y` + "\n" + `\end{pmatrix}</div>`,
		`\begin{aligned}`,
		`a_1 &amp;= b_1 + c_1 \\`,
		`\left. \frac{dy}{dx} \middle/ \frac{dz}{dx} \right.`,
		`\end{aligned}`,
		`<div class="article-math article-math-display" data-math="display">\begin{pmatrix} x \\ y \end{pmatrix}</div>`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("missing %q in:\n%s", want, html)
		}
	}
}

func TestRenderMathIgnoresCodeAndCurrency(t *testing.T) {
	t.Parallel()

	md := strings.Join([]string{
		"インラインコード `$I_d, I_s$` と `$$x + y$$` は数式にしない。",
		"",
		"価格は $5 と $10、あるいは $5+$10 や \\$x\\$ のように書く。",
		"",
		"未閉じの $5 の後ろにある `$HOME` も壊さない。",
		"",
		"```bash",
		"echo $HOME",
		"$$",
		`\begin{pmatrix} x \\ y \end{pmatrix}`,
		"$$",
		"```",
	}, "\n")

	html, err := Render(md)
	if err != nil {
		t.Fatal(err)
	}

	if HasMath(html) {
		t.Fatalf("code/currency unexpectedly rendered as math:\n%s", html)
	}
	if strings.Contains(html, "article-math") {
		t.Fatalf("unexpected math class in:\n%s", html)
	}
	for _, want := range []string{
		`<code>$I_d, I_s$</code>`,
		`<code>$$x + y$$</code>`,
		`<code>$HOME</code>`,
		`class="chroma"`,
		`$5`,
		`$10`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("missing %q in:\n%s", want, html)
		}
	}
}

func TestRenderMathEdgeCases(t *testing.T) {
	t.Parallel()

	t.Run("inside zenn blocks", func(t *testing.T) {
		t.Parallel()
		md := strings.Join([]string{
			":::message",
			"補題: $I_d, I_s$ について",
			"",
			"$$",
			`\begin{aligned}`,
			`f_1 &= x_1 \\`,
			`f_2 &= x_2`,
			`\end{aligned}`,
			"$$",
			":::",
			"",
			":::details 導出",
			`$\left. a_1 \middle/ b_2 \right.$`,
			":::",
		}, "\n")
		html, err := Render(md)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(html, "<em>") {
			t.Fatalf("unexpected <em> in zenn block math:\n%s", html)
		}
		for _, want := range []string{
			`<aside class="article-message">`,
			`<span class="article-math article-math-inline" data-math="inline">I_d, I_s</span>`,
			`f_1 &amp;= x_1 \\`,
			`<details class="article-details"><summary>導出</summary>`,
			`\left. a_1 \middle/ b_2 \right.`,
		} {
			if !strings.Contains(html, want) {
				t.Fatalf("missing %q in:\n%s", want, html)
			}
		}
	})

	t.Run("inline display math mid paragraph", func(t *testing.T) {
		t.Parallel()
		html, err := Render(`前文 $$\begin{pmatrix} a \\ b \end{pmatrix}$$ 後文`)
		if err != nil {
			t.Fatal(err)
		}
		want := `<span class="article-math article-math-display" data-math="display">\begin{pmatrix} a \\ b \end{pmatrix}</span>`
		if !strings.Contains(html, want) {
			t.Fatalf("missing %q in:\n%s", want, html)
		}
	})

	t.Run("escaped dollar and trailing double backslash inside inline math", func(t *testing.T) {
		t.Parallel()
		html, err := Render(`金額$\$100$と改行$x \\$`)
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{
			`<span class="article-math article-math-inline" data-math="inline">\$100</span>`,
			`<span class="article-math article-math-inline" data-math="inline">x \\</span>`,
		} {
			if !strings.Contains(html, want) {
				t.Fatalf("missing %q in:\n%s", want, html)
			}
		}
	})

	t.Run("sanitizes html inside math", func(t *testing.T) {
		t.Parallel()
		html, err := Render(`$x < y$ and $a <script>alert(1)</script> b$`)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(html, "<script>") {
			t.Fatalf("script tag was not escaped:\n%s", html)
		}
		if !strings.Contains(html, `x &lt; y`) {
			t.Fatalf("less-than sign was not escaped:\n%s", html)
		}
	})

	t.Run("unclosed double dollar does not swallow document", func(t *testing.T) {
		t.Parallel()
		html, err := Render("$$\n\n通常の段落です。\n")
		if err != nil {
			t.Fatal(err)
		}
		if HasMath(html) {
			t.Fatalf("unclosed $$ should not produce math:\n%s", html)
		}
		if !strings.Contains(html, "通常の段落です。") {
			t.Fatalf("missing paragraph:\n%s", html)
		}
	})
}
