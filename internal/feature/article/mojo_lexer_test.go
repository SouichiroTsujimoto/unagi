package article

import (
	"strings"
	"testing"
)

func TestRenderMojoSyntaxHighlight(t *testing.T) {
	t.Parallel()

	md := "```mojo\n" + `from memory import UnsafePointer

comptime N: Int = 8
comptime MyVec = SIMD[DType.float32, N]
alias LegacyAlias = Int

trait Printable:
    fn show(self) -> String: ...

@fieldwise_init
struct Point(Copyable, Movable, Printable):
    var x: Float64
    var y: Float64

    fn __init__(out self, x: Float64, y: Float64):
        self.x = x
        self.y = y

    fn __copyinit__(out self, copy: Self):
        self.x = copy.x
        self.y = copy.y

    fn __moveinit__(out self, deinit take: Self):
        self.x = take.x
        self.y = take.y

    fn move(mut self, read dx: Float64, var dy: Float64) raises -> None:
        if dx == 0.0:
            raise Error("zero delta")
        self.x += dx
        self.y += dy

    fn borrow_x(ref self) -> ref [self.x] Float64:
        return self.x

    fn show(self) -> String:
        return f"({self.x}, {self.y})"

fn compute[T: Intable](a: T, owned b: Int, inout c: Int, borrowed d: Int) raises -> Int where True:
    comptime if N > 4:
        var total: Int = Int(a) + b + c + d
        var (p, q) = (1, 2)
        return total + p + q
    else:
        return 0

# comment with var struct comptime fn trait
def main() raises:
    var pt = Point(1.0, 2.0)
    print(pt.show())
` + "```\n"

	html, err := Render(md)
	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(html, `class="err"`) {
		t.Fatalf("unexpected chroma error token in rendered Mojo HTML:\n%s", html)
	}

	wants := []string{
		`class="chroma"`,
		// Imports
		`<span class="kn">from</span>`,
		`<span class="kn">import</span>`,
		// Core Mojo declaration keywords + symbol classes
		`<span class="k">comptime</span> <span class="nv">N</span>`,
		`<span class="k">comptime</span> <span class="nv">MyVec</span>`,
		`<span class="k">alias</span> <span class="nv">LegacyAlias</span>`,
		`<span class="k">trait</span> <span class="nc">Printable</span>`,
		`<span class="k">struct</span> <span class="nc">Point</span>`,
		`<span class="k">fn</span> <span class="nf">show</span>`,
		`<span class="k">fn</span> <span class="nf">move</span>`,
		`<span class="k">fn</span> <span class="nf">compute</span>`,
		`<span class="k">fn</span> <span class="fm">__init__</span>`,
		`<span class="k">fn</span> <span class="fm">__copyinit__</span>`,
		`<span class="k">fn</span> <span class="fm">__moveinit__</span>`,
		`<span class="k">var</span> <span class="nv">x</span>`,
		`<span class="k">var</span> <span class="nv">total</span>`,
		`<span class="k">var</span> <span class="nv">pt</span>`,
		// Compile-time control flow
		`<span class="k">comptime</span> <span class="k">if</span>`,
		// Argument conventions, ownership, and modifiers
		`<span class="k">out</span> <span class="bp">self</span>`,
		`<span class="k">deinit</span>`,
		`<span class="k">mut</span> <span class="bp">self</span>`,
		`<span class="k">read</span> <span class="n">dx</span>`,
		`<span class="k">var</span> <span class="nv">dy</span>`,
		`<span class="k">ref</span> <span class="bp">self</span>`,
		`<span class="k">ref</span> <span class="p">[</span>`,
		`<span class="k">owned</span>`,
		`<span class="k">inout</span>`,
		`<span class="k">borrowed</span>`,
		`<span class="k">raises</span>`,
		`<span class="k">where</span>`,
		// Built-in types, traits, pseudo-names, exceptions, decorators, comments
		`<span class="nb">Int</span>`,
		`<span class="nb">Float64</span>`,
		`<span class="nb">SIMD</span>`,
		`<span class="nb">DType</span>`,
		`<span class="nb">String</span>`,
		`<span class="nb">Copyable</span>`,
		`<span class="nb">Movable</span>`,
		`<span class="nb">UnsafePointer</span>`,
		`<span class="bp">Self</span>`,
		`<span class="ne">Error</span>`,
		`<span class="nd">@fieldwise_init</span>`,
		`<span class="c1"># comment with var struct comptime fn trait</span>`,
	}

	for _, want := range wants {
		if !strings.Contains(html, want) {
			t.Errorf("missing %q in rendered Mojo HTML:\n%s", want, html)
		}
	}
}

func TestRenderMojoAvoidsKeywordFalsePositives(t *testing.T) {
	t.Parallel()

	md := "```mojo\n" + `var var_name = 1
var struct_size = 2
var comptime_val = 3
var fn_ptr = 4
var trait_impl = 5
var out = 0
out = out + 1
var data = file.read()
var picked = where(True, 1, 2)
var attr = obj.var + obj.struct + obj.comptime + obj.fn + obj.trait
` + "```\n"

	html, err := Render(md)
	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(html, `class="err"`) {
		t.Fatalf("unexpected chroma error token:\n%s", html)
	}

	// Ensure identifiers, method names, and function calls were not mistokenized as keywords.
	for _, want := range []string{
		`<span class="nv">var_name</span>`,
		`<span class="nv">struct_size</span>`,
		`<span class="nv">comptime_val</span>`,
		`<span class="nv">fn_ptr</span>`,
		`<span class="nv">trait_impl</span>`,
		`<span class="nv">out</span>`,
		`<span class="n">out</span> <span class="o">=</span> <span class="n">out</span>`,
		`<span class="o">.</span><span class="n">read</span><span class="p">()</span>`,
		`<span class="n">where</span><span class="p">(</span>`,
		`<span class="o">.</span><span class="n">var</span>`,
		`<span class="o">.</span><span class="n">struct</span>`,
		`<span class="o">.</span><span class="n">comptime</span>`,
		`<span class="o">.</span><span class="n">fn</span>`,
		`<span class="o">.</span><span class="n">trait</span>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %q in rendered HTML:\n%s", want, html)
		}
	}

	for _, forbidden := range []string{
		`<span class="k">read</span>`,
		`<span class="k">where</span>`,
		`<span class="k">out</span>`,
	} {
		if strings.Contains(html, forbidden) {
			t.Errorf("unexpected keyword highlight %q in rendered HTML:\n%s", forbidden, html)
		}
	}
}

func TestRenderMojoDoesNotMutatePythonLexer(t *testing.T) {
	t.Parallel()

	md := "```python\n" + `comptime = 1
struct = 2
trait = 3
fn = 4
var = 5
` + "```\n"

	html, err := Render(md)
	if err != nil {
		t.Fatal(err)
	}

	for _, kw := range []string{"comptime", "struct", "trait", "fn", "var"} {
		forbidden := `<span class="k">` + kw + `</span>`
		if strings.Contains(html, forbidden) {
			t.Errorf("python lexer was mutated: found %q in:\n%s", forbidden, html)
		}
	}
}

func TestRenderMojoFlameAlias(t *testing.T) {
	t.Parallel()

	md := "```🔥\ncomptime X = 42\nfn main():\n    var y = X\n```\n"
	html, err := Render(md)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`<span class="k">comptime</span> <span class="nv">X</span>`,
		`<span class="k">fn</span> <span class="nf">main</span>`,
		`<span class="k">var</span> <span class="nv">y</span>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %q in rendered HTML:\n%s", want, html)
		}
	}
}
