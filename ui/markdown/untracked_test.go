package markdown

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestCodeHooksReadCodeAndOpen checks that a code block hook, which runs
// once as the block shows, may read the block's Code and Open: they are
// one-shot reads there, not signal reads outside any binding.
func TestCodeHooksReadCodeAndOpen(t *testing.T) {
	for _, tc := range []struct {
		name    string
		options func(hook func(*CodeBlockView)) *Options
	}{
		{"CodeBlock", func(hook func(*CodeBlockView)) *Options {
			return &Options{CodeBlock: hook}
		}},
		{"Code", func(hook func(*CodeBlockView)) *Options {
			return &Options{Code: map[string]func(*CodeBlockView){"go": hook}}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, tt := range []struct {
				name string
				src  string
				open bool
			}{
				{"closed", "```go\nx := 1\n```\n", false},
				{"open", "```go\nx := 1\n", true},
			} {
				t.Run(tt.name, func(t *testing.T) {
					var code string
					var open bool
					test := ui.NewTester(func() {
						View(tt.src, tc.options(func(b *CodeBlockView) {
							code, open = b.Code(), b.Open()
							DefaultCodeBlock(b)
						}))
					}, 400, 200)
					test.Frame()
					if u := test.Untracked(); len(u) > 0 {
						t.Errorf("the hook reads signals outside any binding at %v", u)
					}
					if code != "x := 1\n" || open != tt.open {
						t.Errorf("the hook read code %q, open %v, want open %v", code, open, tt.open)
					}
					if !test.HasText("x := 1") {
						t.Errorf("the block shows %q", test.Texts())
					}
				})
			}
		})
	}
}

// TestNoUntrackedReads streams a document with every kind of block: the
// view reads no signal outside a binding.
func TestNoUntrackedReads(t *testing.T) {
	src := ui.NewSignal("")
	tt := ui.NewTester(func() { Stream(src, false, &Options{Reveal: &Reveal{Unit: AtOnce}}) }, 600, 2000)
	full := testdata(t, "extras.md")
	for i := 1; i <= len(full); i += 13 {
		src.Set(full[:i])
		tt.Frame()
	}
	src.Set(full)
	tt.Frame()
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads at %v", u)
	}
}
