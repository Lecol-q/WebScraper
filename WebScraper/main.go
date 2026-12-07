package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"golang.org/x/net/html"
)

// queue data structure
type Queue struct {
	elements []string
}

// queue functionality includes: Enqueue, Dequeue, peek, isEmpty

// methods for Queue
// q is the receiver, Enqueue is the name. Since Enqueue adds elements we don't need to return anything
func (q *Queue) Enqueue(elem string) {
	q.elements = append(q.elements, elem)
}

func (q *Queue) Dequeue() (string, error) {
	if q.isEmpty() {
		return "", errors.New("Queue is empty. nothing to dequeue")
	}
	element := q.elements[0]
	// edge checking
	if q.getLength() == 1 {
		q.elements = nil
		return q.elements[0], nil
	}
	// creates a new slice for everything at 1 and after
	q.elements = q.elements[1:]
	return element, nil
}

func (q *Queue) getLength() int {
	return len(q.elements)
}

func (q *Queue) isEmpty() bool {
	return len(q.elements) == 0
}

func (q *Queue) peek() (string, error) {
	if q.isEmpty() {
		return "", errors.New("Empty Queue")
	}
	return q.elements[0], nil
}

// if the reponse is valid, we can then return and
// pass into a parser
func urlResponse(url string) (*http.Response, error) {
	resp, err := http.Get(url)

	// if http request fails
	if err != nil {
		fmt.Println("Error making request: ", err)
		return nil, err
	}

	fmt.Println("Server Status: ", resp.Status)
	return resp, err
}

func parseHTMLBody(body io.Reader) ([]string, error) {
	var links []string
	doc, err := html.Parse(body)
	if err != nil {
		return nil, err
	}

	// parsing
	for n := range doc.Descendants() {
		if n.Type == html.ElementNode && n.Data == "a" {
			// parse till we find the url (link)
			for _, attr := range n.Attr {
				// check whether this is an href attribute
				if attr.Key == "href" {
					// add it to links
					links = append(links, attr.Val)
				}
			}
		}
	}

	return links, nil
}

// use the other two functions with the web crawler
// idea is to use BFS to traverse the urls. As seen in parseHTMLBody, we created tree nodes
func crawl(startURL string) ([]string, error) {
	deadlinks := []string{}
	start, err := url.Parse(startURL)

	if err != nil {
		return deadlinks, err
	}

	// initialize visited map
	visited := make(map[string]bool)

	// initialize queue
	queue := Queue{}
	queue.Enqueue(startURL)

	visited[startURL] = true
	// run bfs
	// while, since its easier to understand
	for !queue.isEmpty() {
		currentURL, err := queue.Dequeue()
		if err != nil {
			return deadlinks, err
		}

		resp, err := urlResponse(currentURL)

		if err != nil {
			return deadlinks, err
		}

		// any 400 and 500 responses are invalid
		// build a deadlinks set
		if 400 <= resp.StatusCode {
			deadlinks = append(deadlinks, currentURL)
			fmt.Println("Found a deadlink: ", currentURL)
			fmt.Println("Server status: ", resp.Status)
			fmt.Println("Crawling will continue... thank you for your patience")
		}

		links, err := parseHTMLBody(resp.Body)
		resp.Body.Close()
		if err != nil {
			return deadlinks, err
		}

		currentPageURL, err := url.Parse(currentURL) // used to resolve the links on the current page
		if err != nil {
			return deadlinks, err
		}

		for i := 0; i < len(links); i++ {

			resolvedURL, err := currentPageURL.Parse(links[i])
			if err != nil {
				return deadlinks, err
			}

			// if the base hostname url is the same for both add it to the queue
			if resolvedURL.Hostname() == start.Hostname() {
				if visited[resolvedURL.String()] != true {
					visited[resolvedURL.String()] = true
					queue.Enqueue(resolvedURL.String())
				}
			} else {
				err := checkExternalLink(resolvedURL.String())
				if err != nil {
					deadlinks = append(deadlinks, resolvedURL.String())
				}
			}
		}
	}

	return deadlinks, nil
}

func checkExternalLink(link string) error {
	resp, err := urlResponse(link)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	return nil
}

func main() {
	url := "https://www.youtube.com/"

	resp, err := urlResponse(url)
	if err != nil {
		fmt.Println("Response Error: ", err)
		return
	}
	defer resp.Body.Close()

	links, err := parseHTMLBody(resp.Body)
	if err != nil {
		fmt.Println("Parse Error: ", err)
		return
	}

	fmt.Println("Links: ", links)
}
