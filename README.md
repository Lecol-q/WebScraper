# WebScraper
This is a learning project for learning the programming language GO. WebScraper will be a Command-Line tool to help determine dead links in html web pages. Dead links are defined as a status code of 4xx-5xx.

This project idea came from @elliottminns with 4 other GO projects for learning here!
https://github.com/dreamsofcode-io/goprojects

## Future implementations
Since WebScraper is only for html web pages, WebScraper can expand to JavaScript pages in the future.

# Imports
- `fmt`
- `io`
- `net/http` (to make requests, in this case GET requests)
- `golang.org/x/net/html` (for parsing the body)



# Functions (so far)
## `func urlResponse(url string) (*http.Response, error)` 
- is used to make a request and returns the `*http.Response` and an `error`

full function

```
func urlResponse(url string) (*http.Response, error) {
	resp, err := http.Get(url)

	// if http request fails
	if err != nil {
		fmt.Println("Error making request: ", err)
		return nil, err
	}

	// any 400 and 500 responses are invalid
	if 400 <= resp.StatusCode {
		fmt.Println("Server status: ", resp.Status)
		return resp, fmt.Errorf("dead link: %s returned %s", url, resp.Status)
	}

	fmt.Println("Server Status: ", resp.Status)
	return resp, err
}
```

**Details for `urlResponse`**

`if err != nil`
if an error is not nil (meaning there is an error) then we stop there and return nil for the reponse and return the error itself. Since there is an error, there is no response

`if 400 <= resp.StatusCode`
Since the project specifies that any status code that is 4xx-5xx is a dead link we can check the range with that condition. In GO, those status code are technically not errors so that is why we return the response and a custom error.

if neither of those are true we will just return the response and the err which in this case is nil

## `func parseHTML(body io.Reader) ([]string, error)`
- will be used to parse the HTML to find the body and href link

```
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
```
**Details for `parseHTMLBody`**
`html.Parse()` reads the HTML content and builds the node tree. So `doc` will be in the structure of tree nodes.

if err from `html.Parse(body)` is not nil, then we have an error, return nil and the error.

Now into the parsing. We will Iterate over every tree node for HTML elements. If at any point the node contains a starting `<a>` element node. then that means the next thing we need to look for is `href` (`<a href="....."`). If the following attributes after `a` is an `href`, then we can append it to our links slice.

Once the loop finishes, we can return every link we have seen and return nil for the error.

## Crawl Function (Currently outdated documentation)

Here is the idea for the algorithm. It uses BFS to traverse

```
while queue is not empty:

    currentURL = dequeue()

    if currentURL was already visited:
        continue

    mark currentURL as visited

    response = fetch(currentURL)

    if response is unsuccessful:
        continue

    links = parse(response body)

    for each link:
        if link belongs to same domain:
            enqueue(link)
        else:
            check external link without crawling it
```

Full crawl function:
```
func crawl(startURL string) error {
	start, err := url.Parse(startURL)

	if err != nil {
		return err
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
			return err
		}

		resp, err := urlResponse(currentURL)
		if err != nil {
			return err
		}

		links, err := parseHTMLBody(resp.Body)
		resp.Body.Close()
		if err != nil {
			return err
		}

		currentPageURL, err := url.Parse(currentURL) // used to resolve the links on the current page
		if err != nil {
			return err
		}

		for i := 0; i < len(links); i++ {

			resolvedURL, err := currentPageURL.Parse(links[i])
			if err != nil {
				return err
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
					return err
				}
			}
		}
	}

	return nil
}
```

As seen from above. The `crawl` function follows the pseudo-code

We begin by parsing our starting url, this is important as you will see later. Parsing helps us break the URL into individual components such as the `u.Scheme` (https), `u.Host` (example.com), `u.Path` (/about), `u.RawQuery` (id=10)

From here we will initialize a `visited` map to mark whether we have been to the URLs or not.

Initialize the `Queue` that was made in the struct. We will add our first url the `startURL`

We will mark a node seen while we enqueue. If you think about it, if we are going to a node, it will be seen, so we just mark it seen as we enqueue.

We begin the "while" loop and will continue for as long as `!queue.isEmpty()`.
We get the `currentURL` by dequeuing the element from the `queue`.

we will pass the `currentURL` into the `urlResponse` function to get our response.

if the response is good, we will pass that into our `parseHTMLBody` function. That function will return us all the links found from that `currentURL`.

Now we can begin a loop for each link that was found from the `currentURL`

Since certain URLs, especially those found in the same HTML project, can be set as `/about` or `/home` and may not contain a hostname, we must resolve each url and we can do that with the `Parse()` function from the `net/url` import. This function will help break the URL into individual components like mentioned at the start, `u.Scheme` (https), `u.Host` (example.com), `u.Path` (/about), `u.RawQuery` (id=10)

once we do that, we can compare if the `resolvedURL.Hostname() == start.Hostname()`

If the two hostnames are the same that means they belong to the same webpage. We can then mark the `resolvedURL` as seen and enqueue it.

If not, then that means it is an external link and we will check that using the `checkExternalLink()` function.


## `func checkExternalLink(link string) error`
- Helper function for when the `crawl` function resolves URLs that are not the same as the starting URL

full function
```
func checkExternalLink(link string) error {
	resp, err := urlResponse(link)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	return nil
}
```

## `func main()`
- used to run the actual program

full function (for now)
```
func main() {
	url := "http://localhost:8080"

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
```

**Details for `main`**


For now, I wrote the code to test the current functions. Here is the current output

```
Server Status:  200 OK
Links:  [/about /nirvana https://youtube.com/@dreamsofcode]
```

# Queue Struct
Since `parseHTMLBody()` is parsing the results into tree nodes, I will use a Queue to perform BFS for the web crawler.

```
type Queue struct {
	elements []string
}
```

**Details for `type Queue struct`(deprecated)**

The Queue takes a slice of strings called elements, which in this case will hold the URLs from parsing.


# Queue Methods
Honestly, I did not know GO had methods but this is very nice because we can use that to easily create our Queue data structure.

The methods include `Enqueue()`, `Dequeue()`, `getLenth()`, `isEmpty()`, and `peek()`

Now I will go into each method briefly

GO lang's syntax for a method is: 
```
func (receiver_name Type) method_name(parameter_list) (return_type) {

}
```

All of the following methods will take in the receiver type `Queue`

## `func (q *Queue) Enqueue(elem string)`

full method

```
func (q *Queue) Enqueue(elem string) {
	q.elements = append(q.elements, elem)
}
```

**Details for `func (q *Queue) Enqueue(elem string)` (deprecated)**
the method will append the input `elem` into q.elements (Queue's elements slice)

## `func (q *Queue) Dequeue() (string, error)`

full method
```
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
```

**Details for `func (q *Queue) Dequeue() (string, error)`**
The method checks two edge cases. 
- If the q is, empty return
- If the q's length is 1 then, we can set it to nil

Finally, if netiher are true, q.elements become everything from 1th index and so on

## `func (q *Queue) getLength() int`

full function

```
func (q *Queue) getLength() int {
	return len(q.elements)
}
```

**Details for `func (q *Queue) getLength() int`**
The method returns the len of q.elements

## `func (q *Queue) peek() (string, error)`

full function
```
func (q *Queue) peek() (string, error) {
	if q.isEmpty() {
		return "", errors.New("Empty Queue")
	}
	return q.elements[0], nil
}
```

**Details for `func (q *Queue) peek() (string, error)`**
- if the q is empty return
other wise, return the 0th index of q.elements


## Next Steps – Go Web Crawler

### Current Progress
- [] Implement goroutine workers.
	- These workers will handle the BFS
- [] Update crawl
	- This will be used for starting a crawl and coordinate when the jobs are done

```
worker:
    for each URL received from jobs channel:
        check HTTP response

        if invalid:
            record dead link
            continue

        parse HTML

        for each discovered link:
            resolve URL

            if internal link:
                check if visited
                if not visited:
                    mark visited
                    send URL to jobs channel

            if external link:
                check external link
                record dead link if invalid
```

### Old Progress
- [x] Implemented HTTP requests using `net/http`.
- [x] Implemented HTML parsing using `golang.org/x/net/html`.
- [x] Extracted `href` attributes from anchor elements.
- [x] Implemented a struct-based queue.
- [x] Implemented BFS crawling.
- [x] Added a `visited` map to prevent duplicate URLs.
- [x] Implemented relative URL resolution using `net/url`.
- [x] Added same-hostname filtering.
- [x] Add URL validation and HTTP response handling.
- [x] Improve error handling and external link reporting.

### Next Steps

#### 1. URL Validation
Before adding discovered links to the queue:
- Check the URL scheme.
- Only allow `http` and `https`.
- Check that the resolved URL has a valid hostname.
- Skip unsupported schemes such as `mailto:` and `javascript:`.
- Consider handling empty or malformed links.

Relevant Go documentation:
- `net/url` – `url.URL`, `Parse()`, `Hostname()`, `Scheme`.

#### 2. HTTP Response Handling
Improve `urlResponse()` and `crawl()` to handle unsuccessful HTTP responses.

Planned behavior:

| Response | Expected behavior |
|---|---|
| HTTP 200 | Parse the HTML response. |
| HTTP 301/302 | Follow redirects (handled by Go's default HTTP client). |
| HTTP 400/404 | Record the failed URL and continue crawling. |
| HTTP 500 | Record the server error and continue crawling. |
| Request timeout | Record the failure and continue crawling. |
| Invalid response | Skip parsing and record the failure. |

Important considerations:
- Check `resp.StatusCode`.
- Remember that HTTP error status codes do not automatically produce Go errors.
- Only parse successful HTML responses.
- Check the `Content-Type` header to avoid parsing non-HTML content.
- Always close response bodies using `defer` or another reliable cleanup approach.
- Consider adding request timeouts.

#### 3. External Link Checking
Improve `checkExternalLink()`:
- Check whether the external URL is reachable.
- Record unsuccessful requests.
- Avoid terminating the entire crawler when an external link fails.
- Consider maintaining a slice of failed external links.

#### 4. Error Tracking and Reporting
Eventually, maintain separate records for:
- Internal pages that failed.
- External links that failed.
- Invalid or unsupported URLs.
- HTTP status codes associated with failures.

### Suggested Implementation Order

1. Implement URL scheme and hostname validation.
2. Handle HTTP status codes.
3. Handle non-HTML responses.
4. Improve response body cleanup and request timeouts.
5. Add failed-link tracking.
6. Test against websites containing broken links and invalid URLs.
7. Once the sequential crawler is reliable, explore Go concurrency with goroutines and channels.

### Current Learning Focus
- Go structs and receiver methods.
- Pointers and interfaces (`io.Reader`).
- HTTP requests and responses.
- URL parsing and resolution.
- Queues, maps, and BFS.
- Error handling in Go.

**Goal:** Build a reliable sequential web crawler before introducing concurrency or more advanced features.

# Command-Line-Arguments
Comamnds have been implemented

the general structure is as followed:
./crawler command -flag value

Command list
- help
	- Use this command to find commands and use cases (./crawler help)
- check
	- Use this command to check a URL's response (./crawler check -url https://youtube.com)
- crawl
	- Use this command to find deadlinks (./crawler crawl -url https://youtube.com)

# Useful Resources
https://pkg.go.dev/net/http#hdr-Clients_and_Transports

https://pkg.go.dev/golang.org/x/net/html

https://nelson.cloud/validate-http-status-codes-in-go-using-built-in-constants/

https://pkg.go.dev/github.com/paconte/gocrawler/crawler

https://www.geeksforgeeks.org/go-language/queue-in-go-language/

https://www.geeksforgeeks.org/go-language/methods-in-golang/

https://go.dev/pkg/net/url/?m=old#URL.ResolveReference

https://zetcode.com/golang/commandlineargs/

https://victoriametrics.com/blog/go-sync-cond/

https://www.geeksforgeeks.org/go-language/select-statement-in-go-language/



#
This version of WebScraper is being developed by @lecol