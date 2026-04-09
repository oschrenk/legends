package scraper

import (
	"fmt"
	"net/http"
	"strings"

	"golang.org/x/net/html"
)

const (
	baseURL = "https://www.legendsgt.com"
)

// Product represents a single product listing.
type Product struct {
	Name    string `json:"name"`
	Price   string `json:"price"`
	URL     string `json:"url"`
	InStock bool   `json:"in_stock"`
}

// FetchNewArrivals fetches and parses the new arrivals listing page.
func FetchNewArrivals() ([]Product, error) {
	url := baseURL + "/shop-all?Catalogo=Nuevos%2520Ingresos"
	resp, err := http.Get(url) //nolint:gosec
	if err != nil {
		return nil, fmt.Errorf("fetch: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status: %s", resp.Status)
	}

	doc, err := html.Parse(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("parse html: %w", err)
	}

	return extractProducts(doc), nil
}

// extractProducts walks the HTML tree and collects product data.
func extractProducts(doc *html.Node) []Product {
	var products []Product
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if isElement(n, "li") && attr(n, "data-hook") == "product-list-grid-item" {
			if p, ok := parseProduct(n); ok {
				products = append(products, p)
			}
			return // don't recurse into item, parseProduct handles it
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return products
}

// parseProduct extracts a single product from a product-list-grid-item node.
func parseProduct(item *html.Node) (Product, bool) {
	var p Product
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		hook := attr(n, "data-hook")
		switch hook {
		case "product-item-name":
			p.Name = strings.TrimSpace(textContent(n))
		case "product-item-price-to-pay":
			p.Price = strings.TrimSpace(attr(n, "data-wix-price"))
		case "product-item-container":
			p.URL = baseURL + attr(n, "href")
			if strings.HasPrefix(attr(n, "href"), "http") {
				p.URL = attr(n, "href")
			}
		case "product-item-add-to-cart-button":
			p.InStock = attr(n, "aria-label") == "Agregar al Carrito"
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(item)
	return p, p.Name != ""
}

// isElement returns true if n is an element node with the given tag.
func isElement(n *html.Node, tag string) bool {
	return n.Type == html.ElementNode && n.Data == tag
}

// attr returns the value of the named attribute, or "".
func attr(n *html.Node, name string) string {
	for _, a := range n.Attr {
		if a.Key == name {
			return a.Val
		}
	}
	return ""
}

// textContent returns all text content within a node.
func textContent(n *html.Node) string {
	if n.Type == html.TextNode {
		return n.Data
	}
	var b strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		b.WriteString(textContent(c))
	}
	return b.String()
}
