package catalog

import (
	"bytes"
	"net/url"
	"regexp"
	"strings"

	"github.com/microcosm-cc/bluemonday"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// HubBaseURL is the public Hugging Face origin used for every outbound link.
const HubBaseURL = "https://huggingface.co"

// maxReadmeBytes bounds the README work done per request.
const maxReadmeBytes = 512 << 10

var (
	frontMatterPattern = regexp.MustCompile(`(?s)\A\x{FEFF}?---[ \t]*\r?\n.*?\r?\n(?:---|\.\.\.)[ \t]*(?:\r?\n|\z)`)
	bibtexEntryPattern = regexp.MustCompile(`(?m)^\s*@[A-Za-z]+\s*\{`)
	schemePattern      = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*:`)
)

// readmePolicy allows user-generated-content HTML (tables, images, links,
// code) and strips scripts, styles, event handlers, iframes, and unsafe URLs.
var readmePolicy = func() *bluemonday.Policy {
	policy := bluemonday.UGCPolicy()
	policy.AllowAttrs("id").Matching(regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)).OnElements("h1", "h2", "h3", "h4", "h5", "h6")
	policy.AllowAttrs("class").Matching(regexp.MustCompile(`^language-[A-Za-z0-9_+-]{1,40}$`)).OnElements("code")
	policy.AllowAttrs("align").Matching(regexp.MustCompile(`^(left|right|center)$`)).OnElements("p", "div", "td", "th", "img")
	policy.RequireNoFollowOnLinks(true)
	policy.RequireNoReferrerOnLinks(true)
	policy.AddTargetBlankToFullyQualifiedLinks(true)
	return policy
}()

// stripFrontMatter removes the YAML metadata block Hugging Face dataset cards
// start with.
func stripFrontMatter(markdown string) string {
	return strings.TrimLeft(frontMatterPattern.ReplaceAllString(markdown, ""), "\r\n")
}

// RenderReadme converts a Hugging Face README to sanitized HTML. Relative
// links and images resolve against the dataset repository on the Hub.
func RenderReadme(markdown, namespace, name string) string {
	body := stripFrontMatter(markdown)
	if len(body) > maxReadmeBytes {
		body = body[:maxReadmeBytes]
	}
	if strings.TrimSpace(body) == "" {
		return ""
	}

	repoBase := HubBaseURL + "/datasets/" + url.PathEscape(namespace) + "/" + url.PathEscape(name)
	md := goldmark.New(
		goldmark.WithExtensions(extension.GFM),
		goldmark.WithParserOptions(
			parser.WithAutoHeadingID(),
			parser.WithASTTransformers(util.Prioritized(relativeURLTransformer{repoBase: repoBase}, 100)),
		),
		// Raw HTML is passed through to the sanitizer below, which removes
		// anything unsafe; dataset cards rely on HTML tables and images.
		goldmark.WithRendererOptions(html.WithUnsafe()),
	)
	var out bytes.Buffer
	if err := md.Convert([]byte(body), &out); err != nil {
		return ""
	}
	return readmePolicy.Sanitize(out.String())
}

// ExtractCitation returns the first fenced code block that contains a BibTeX
// entry, or "" when the README has none.
func ExtractCitation(markdown string) string {
	for _, block := range fencedBlocks(stripFrontMatter(markdown)) {
		block = strings.TrimSpace(block)
		if bibtexEntryPattern.MatchString(block) {
			return block
		}
	}
	return ""
}

// fencedBlocks returns the bodies of ``` and ~~~ fenced code blocks.
func fencedBlocks(markdown string) []string {
	var (
		blocks []string
		fence  string
		body   strings.Builder
	)
	for _, line := range strings.Split(markdown, "\n") {
		trimmed := strings.TrimSpace(line)
		if fence == "" {
			for _, marker := range []string{"```", "~~~"} {
				if strings.HasPrefix(trimmed, marker) {
					fence = marker
					body.Reset()
					break
				}
			}
			continue
		}
		if strings.HasPrefix(trimmed, fence) && strings.Trim(trimmed, fence[:1]) == "" {
			blocks = append(blocks, body.String())
			fence = ""
			continue
		}
		body.WriteString(strings.TrimRight(line, "\r"))
		body.WriteString("\n")
	}
	return blocks
}

type relativeURLTransformer struct {
	repoBase string
}

func (t relativeURLTransformer) Transform(node *ast.Document, _ text.Reader, _ parser.Context) {
	_ = ast.Walk(node, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch v := n.(type) {
		case *ast.Image:
			v.Destination = []byte(resolveRepoURL(t.repoBase, "resolve", string(v.Destination)))
		case *ast.Link:
			v.Destination = []byte(resolveRepoURL(t.repoBase, "blob", string(v.Destination)))
		}
		return ast.WalkContinue, nil
	})
}

// resolveRepoURL rewrites a relative README path to the Hub (blob for pages,
// resolve for raw files). Absolute URLs, protocol-relative URLs, and in-page
// anchors are left alone.
func resolveRepoURL(repoBase, mode, destination string) string {
	trimmed := strings.TrimSpace(destination)
	if trimmed == "" || strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "//") || schemePattern.MatchString(trimmed) {
		return destination
	}
	if strings.HasPrefix(trimmed, "/") {
		return HubBaseURL + trimmed
	}
	trimmed = strings.TrimPrefix(trimmed, "./")
	return repoBase + "/" + mode + "/main/" + trimmed
}
