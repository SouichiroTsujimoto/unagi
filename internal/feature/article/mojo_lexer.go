package article

import (
	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
)

// newMojoLexer builds a Mojo lexer based on Chroma's Python lexer.
// Chroma's built-in mojo.xml misses modern Mojo keywords such as comptime,
// raises, mut, read, out, deinit, ref, owned, inout, and emits Error tokens
// on destructuring bindings like `var (a, b) = ...`.
func newMojoLexer() chroma.Lexer {
	py, ok := lexers.Get("python").(*chroma.RegexLexer)
	if !ok {
		panic("chroma python lexer is not a *chroma.RegexLexer")
	}

	return chroma.MustNewLexer(
		&chroma.Config{
			Name:      "Mojo",
			Aliases:   []string{"mojo", "🔥"},
			Filenames: []string{"*.mojo", "*.🔥"},
			MimeTypes: []string{"text/x-mojo", "application/x-mojo"},
		},
		func() chroma.Rules {
			rules := py.MustRules().Clone()

			mojoKeywords := []chroma.Rule{
				// Declarations introducing named functions, types, traits, or bindings.
				{
					Pattern: `(?<!\.)(fn)((?:[ \t]|\\\n)+)`,
					Type:    chroma.ByGroups(chroma.Keyword, chroma.Text),
					Mutator: chroma.Push("funcname"),
				},
				{
					Pattern: `(?<!\.)(struct|trait)((?:[ \t]|\\\n)+)`,
					Type:    chroma.ByGroups(chroma.Keyword, chroma.Text),
					Mutator: chroma.Push("classname"),
				},
				{
					Pattern: `(?<!\.)(var|alias)((?:[ \t]|\\\n)+)`,
					Type:    chroma.ByGroups(chroma.Keyword, chroma.Text),
					Mutator: chroma.Push("varname"),
				},
				{
					Pattern: `(?<!\.)(comptime)((?:[ \t]|\\\n)+)(?!(?:if|for|while|assert|var)\b)`,
					Type:    chroma.ByGroups(chroma.Keyword, chroma.Text),
					Mutator: chroma.Push("varname"),
				},
				// Unambiguous Mojo keywords and modifiers (including comptime if/for and fn types).
				{
					Pattern: chroma.Words(`(?<!\.)`, `\b`,
						"comptime", "var", "struct", "trait", "alias", "fn",
						"raises", "deinit", "owned", "borrowed", "inout",
						"capturing", "escaping", "requires",
					),
					Type: chroma.Keyword,
				},
				// Contextual Mojo keywords guarded against method/call/variable shadowing.
				{
					Pattern: `(?<!\.)(where)\b(?!\s*\()`,
					Type:    chroma.Keyword,
				},
				{
					Pattern: `(?<!\.)(mut|read|out)(?=[ \t]+(?!(?:and|or|in|is|not|if|else|for)\b)[_\p{L}])`,
					Type:    chroma.Keyword,
				},
				{
					Pattern: `(?<!\.)(ref)(?=[ \t]*\[|[ \t]+(?!(?:and|or|in|is|not|if|else|for)\b)[_\p{L}])`,
					Type:    chroma.Keyword,
				},
			}
			rules["keywords"] = append(mojoKeywords, rules["keywords"]...)

			rules["expr-keywords"] = append([]chroma.Rule{
				{
					Pattern: `(?<!\.)(comptime)\b`,
					Type:    chroma.Keyword,
				},
			}, rules["expr-keywords"]...)

			rules["varname"] = []chroma.Rule{
				{
					Pattern: `(self)\b`,
					Type:    chroma.NameBuiltinPseudo,
					Mutator: chroma.Pop(1),
				},
				{
					Pattern: `[_\p{L}][_\p{L}\p{N}]*`,
					Type:    chroma.NameVariable,
					Mutator: chroma.Pop(1),
				},
				chroma.Default(chroma.Pop(1)),
			}

			rules["classname"] = append(rules["classname"], chroma.Default(chroma.Pop(1)))

			mojoBuiltins := []chroma.Rule{
				{
					Pattern: chroma.Words(`(?<!\.)`, `\b`,
						"Bool", "Int", "UInt",
						"Int8", "UInt8", "Int16", "UInt16", "Int32", "UInt32", "Int64", "UInt64", "Int128", "UInt128", "Int256", "UInt256",
						"Float16", "BFloat16", "Float32", "Float64", "Float8_e4m3fn", "Float8_e5m2",
						"Scalar", "SIMD", "DType", "IndexList",
						"IntLiteral", "FloatLiteral", "StringLiteral", "StaticString", "StringSlice", "String", "NoneType",
						"List", "ListLiteral", "Dict", "Set", "Tuple", "Span", "Optional", "Variant", "InlineArray", "Tensor", "Coroutine",
						"Pointer", "UnsafePointer", "OpaquePointer", "ArcPointer", "OwnedPointer",
						"Origin", "ImmutOrigin", "MutOrigin", "MutAnyOrigin", "ImmutAnyOrigin", "StaticConstantOrigin",
						"AnyType", "ImplicitlyDestructible", "Copyable", "ImplicitlyCopyable", "Movable",
						"RegisterPassable", "TrivialRegisterPassable", "CollectionElement", "Value",
						"Writable", "Stringable", "Representable", "Intable", "Boolable", "Hashable",
						"EqualityComparable", "Comparable", "Sized", "Iterable", "Iterator", "Defaultable",
						"rebind", "constrained", "bitcast", "size_of", "align_of", "is_defined", "debug_assert",
					),
					Type: chroma.NameBuiltin,
				},
				{
					Pattern: `(?<!\.)Self\b`,
					Type:    chroma.NameBuiltinPseudo,
				},
				{
					Pattern: `(?<!\.)Error\b`,
					Type:    chroma.NameException,
				},
			}
			rules["builtins"] = append(mojoBuiltins, rules["builtins"]...)

			mojoMagicFuncs := []chroma.Rule{
				{
					Pattern: chroma.Words(``, `\b`,
						"__copyinit__", "__moveinit__", "__refitem__",
						"__is__", "__isnot__", "__ceildiv__", "__rceildiv__", "__iceildiv__",
						"__merge_with__", "__mlir_attr__", "__mlir_op__", "__mlir_type__",
					),
					Type: chroma.NameFunctionMagic,
				},
			}
			rules["magicfuncs"] = append(mojoMagicFuncs, rules["magicfuncs"]...)

			return rules
		},
	)
}
