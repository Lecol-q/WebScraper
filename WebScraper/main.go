package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sync"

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
		return element, nil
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
	fmt.Println("URL: ", url)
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

// this function will be used to handle concurrent tasks.
// this will mainly be used to do the bfs from now on.
func worker(channel chan string, lock *sync.Mutex, wg *sync.WaitGroup, visited map[string]bool, deadlinks []string, baseURL *url.URL) ([]string, error) {
	defer wg.Done()

	for task := range channel {
		// check url response
		resp, err := urlResponse(task)

		if err != nil {
			fmt.Println("Invalid URL")
			deadlinks = append(deadlinks, task)
			continue
		}

		currentURL, err := url.Parse(task)

		if err != nil {
			fmt.Println("Invalid URL")
			continue
		}

		// parse HTML
		links, err := parseHTMLBody(resp.Body)
		resp.Body.Close()
		if err != nil {
			return deadlinks, err
		}

		for i := 0; i < len(links); i++ {
			resolvedURL, err := currentURL.Parse(links[i])
			if err != nil {
				deadlinks = append(deadlinks, links[i])
				continue
			}

			// check if url has been visited
			lock.Lock()
			if visited[resolvedURL.String()] != true {
				visited[resolvedURL.String()] = true
				lock.Unlock()
			} else {
				lock.Unlock()
				continue
			}

			// determine if url is external
			if resolvedURL.Hostname() == baseURL.Hostname() {
				channel <- resolvedURL.String()
			} else {
				err := checkExternalLink(resolvedURL.String())
				if err != nil {
					lock.Lock()
					deadlinks = append(deadlinks, resolvedURL.String())
					lock.Unlock()
					continue
				}
			}
		}
	}
	return deadlinks, nil
}

// use this function to start and manage workers
func crawl(startURL string) ([]string, error) {
	deadlinks := make([]string, 0) // final collection of deadlinks

	// initialize visited map
	visited := make(map[string]bool)

	// getting baseURL for reference
	baseURL, err := url.Parse(startURL)

	// mutex, waitgroup, & channel
	lock := new(sync.Mutex)
	wg := new(sync.WaitGroup)
	channel := make(chan string)

	// start workers (configure later in arguments)
	go worker(channel, lock, wg, visited, deadlinks, baseURL)
	go worker(channel, lock, wg, visited, deadlinks, baseURL)
	go worker(channel, lock, wg, visited, deadlinks, baseURL)

	// pass urls into channel
	visited[startURL] = true
	channel <- startURL
	// run bfs
	// while, since its easier to understand
	for !queue.isEmpty() {
		currentURL, err := queue.Dequeue()
		if err != nil {
			return deadlinks, err
		}

		resp, err := urlResponse(currentURL)

		if err != nil {
			deadlinks = append(deadlinks, currentURL)
			continue
		}

		// any 400 and 500 responses are invalid
		// build a deadlinks set
		if 400 <= resp.StatusCode {
			deadlinks = append(deadlinks, currentURL)
			fmt.Println("Found a deadlink: ", currentURL)

			resp.Body.Close()
			continue
		}

		links, err := parseHTMLBody(resp.Body)
		resp.Body.Close()
		if err != nil {
			return deadlinks, err
		}

		currentPageURL, err := url.Parse(currentURL) // used to resolve the links on the current page
		if err != nil {
			continue
		}

		for i := 0; i < len(links); i++ {

			resolvedURL, err := currentPageURL.Parse(links[i])
			if err != nil {
				deadlinks = append(deadlinks, links[i])
				continue
			}

			// if the base hostname url is the same for both add it to the queue
			if resolvedURL.Hostname() == start.Hostname() {
				if visited[resolvedURL.String()] != true {
					visited[resolvedURL.String()] = true
					queue.Enqueue(resolvedURL.String())
				}
			} else {
				if visited[resolvedURL.String()] != true {
					visited[resolvedURL.String()] = true
					err := checkExternalLink(resolvedURL.String())

					if err != nil {
						visited[resolvedURL.String()] = true
						deadlinks = append(deadlinks, resolvedURL.String())
						continue
					}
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

	if 400 <= resp.StatusCode {
		defer resp.Body.Close()
		return fmt.Errorf("external link returned status: %s", resp.Status)
	}

	defer resp.Body.Close()
	return nil
}

func main() {
	// webscrape crawl -url https://youtube.com
	// webscrape help
	fmt.Println("Welcome to WebScrape!\n To display commands do './crawler help'\n")

	if len(os.Args) < 2 {
		fmt.Print("usage: crawler command -flag value")
		os.Exit(1)
	}

	programName := os.Args[0]
	fmt.Println(programName)

	switch os.Args[1] {
	case "check":
		urlFlag := flag.NewFlagSet("url", flag.ExitOnError)
		url := urlFlag.String("url", "", "Set a URL to check its response")
		urlFlag.Parse(os.Args[2:])
		urlResponse(*url)

	case "crawl":
		urlFlag := flag.NewFlagSet("url", flag.ExitOnError)
		url := urlFlag.String("url", "", "Set a URL to begin")
		urlFlag.Parse(os.Args[2:])
		crawl(*url)

	case "help":
		fmt.Println("to run a command please follow this format")
		fmt.Println("./crawler command -flag value")
		fmt.Println("Known commands")
		fmt.Println("********************")
		fmt.Println("- check: Use this command to check a URL's response\n ./crawler check -url https://youtube.com\n")
		fmt.Println("- crawl: Use this command to find deadlinks\n./crawler crawl -url https://youtube.com\n")
		fmt.Println("- help: Use this command to find commands and use cases\n./crawler help\n")

	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", os.Args[1])
		os.Exit(1)
	}
}
