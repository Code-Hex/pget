package pget

import (
	"io"
	"net/url"
	"strings"

	"golang.org/x/net/html"
)

// extractLinks parses HTML and returns a list of unique absolute URLs found in href and src attributes.
func extractLinks(r io.Reader, baseURL *url.URL) ([]string, error) {
	links := make(map[string]struct{})
	tokenizer := html.NewTokenizer(r)

	for {
		tokenType := tokenizer.Next()
		if tokenType == html.ErrorToken {
			err := tokenizer.Err()
			if err == io.EOF {
				break
			}
			return nil, err
		}

		token := tokenizer.Token()
		if tokenType == html.StartTagToken || tokenType == html.SelfClosingTagToken {
			for _, attr := range token.Attr {
				if attr.Key == "href" || attr.Key == "src" {
					link := strings.TrimSpace(attr.Val)
					if link == "" || strings.HasPrefix(link, "#") {
						continue
					}

					absURL := resolveURL(baseURL, link)
					if absURL != "" {
						links[absURL] = struct{}{}
					}
				}
			}
		}
	}

	result := make([]string, 0, len(links))
	for link := range links {
		result = append(result, link)
	}
	return result, nil
}

// resolveURL converts a relative URL to an absolute one based on the base URL.
func resolveURL(base *url.URL, relative string) string {
	u, err := url.Parse(relative)
	if err != nil {
		return ""
	}
	return base.ResolveReference(u).String()
}

// shouldCrawl checks if a URL should be crawled based on the initial base URL.
// It ensures we stay on the same domain and under the same path.
func shouldCrawl(baseURL, targetURL *url.URL) bool {
	if baseURL.Host != targetURL.Host {
		return false
	}
	// Ensure target is under the base path
	return strings.HasPrefix(targetURL.Path, baseURL.Path)
}
