package pget

import (
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestExtractLinks(t *testing.T) {
	htmlContent := `
		<html>
			<body>
				<a href="/page1">Link 1</a>
				<a href="http://other.com/page2">External Link</a>
				<img src="images/logo.png">
				<script src="/js/app.js"></script>
				<a href="#anchor">Anchor</a>
				<a href="">Empty</a>
			</body>
		</html>
	`
	baseURL, _ := url.Parse("http://example.com/start/")
	links, err := extractLinks(strings.NewReader(htmlContent), baseURL)

	assert.NoError(t, err)
	assert.Contains(t, links, "http://example.com/page1")
	assert.Contains(t, links, "http://other.com/page2")
	assert.Contains(t, links, "http://example.com/start/images/logo.png")
	assert.Contains(t, links, "http://example.com/js/app.js")
	assert.Len(t, links, 4)
}

func TestShouldCrawl(t *testing.T) {
	baseURL, _ := url.Parse("http://example.com/dir/")

	tests := []struct {
		target   string
		expected bool
	}{
		{"http://example.com/dir/file.html", true},
		{"http://example.com/dir/subdir/file.html", true},
		{"http://example.com/otherdir/file.html", false},
		{"http://other.com/dir/file.html", false},
	}

	for _, tc := range tests {
		targetURL, _ := url.Parse(tc.target)
		assert.Equal(t, tc.expected, shouldCrawl(baseURL, targetURL), tc.target)
	}
}
