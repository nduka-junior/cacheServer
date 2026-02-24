package cmd

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/spf13/cobra"
)

// Define flags as package-level variables
var (
	port   int
	origin string
)

var cacheCmd = &cobra.Command{
    Use:   "caching-proxy [flags]",
    Short: "Copy file from source to destination",
Run: func(cmd *cobra.Command, args []string) {
		if origin == "" {
			fmt.Fprintln(os.Stderr, "Error: --origin is required")
			cmd.Usage()
			os.Exit(1)
		}

		originURL, err := url.Parse(origin)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Invalid origin URL: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Starting caching proxy...\n")
		fmt.Printf("  Listening on :%d\n", port)
		fmt.Printf("  Origin:       %s\n", origin)

		// Create Gin router
		r := gin.Default()

		// Simple in-memory cache
		cache := NewCache()

	r.Any("/*proxyPath", func(c *gin.Context) {
	// Only cache GET requests
	if c.Request.Method != http.MethodGet {
		forwardRequest(c, originURL)
		return
	}

	cacheKey := c.Request.URL.Path + "?" + c.Request.URL.RawQuery

	// Check cache first
	if cachedResp, found := cache.Get(cacheKey); found {
		fmt.Printf("[CACHE HIT] %s\n", cacheKey)

		// Convert http.Header → map[string]string for Gin
		respHeaders := make(map[string]string)
		for k, vs := range cachedResp.Headers {
			if len(vs) > 0 {
				respHeaders[k] = strings.Join(vs, ", ")
			}
		}

		c.DataFromReader(
			cachedResp.StatusCode,
			int64(len(cachedResp.Body)),
			cachedResp.ContentType,
			strings.NewReader(cachedResp.Body),
			respHeaders,
		)
		return
	}

	// Cache miss – forward and capture
	fmt.Printf("[CACHE MISS] %s\n", cacheKey)

	// Use custom recorder
	rec := newResponseRecorder(c.Writer)
	c.Writer = rec

	// Forward the request
	forwardRequest(c, originURL)

	// Now cache the result if successful
	if rec.Status() >= 200 && rec.Status() < 400 {
		cache.Set(cacheKey, CachedResponse{
			StatusCode:  rec.Status(),
			Body:        rec.Body(),
			ContentType: rec.Header().Get("Content-Type"),
			Headers:     rec.Header().Clone(), // important: clone
			Expires:     time.Now().Add(5 * time.Minute),
		})
	}
})

		// Start server
		if err := r.Run(fmt.Sprintf(":%d", port)); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to start server: %v\n", err)
			os.Exit(1)
		}
	},
}
func init() {
	// All flag definitions MUST go here (or in another init() function)
	cacheCmd.Flags().IntVarP(&port, "port", "p", 8080, "Port for the proxy to listen on")
	cacheCmd.Flags().StringVarP(&origin, "origin", "o", "", "Origin server URL (required)")

	// Make --origin required
	if err := cacheCmd.MarkFlagRequired("origin"); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to mark flag required: %v\n", err)
		os.Exit(1)
	}
}
func Execute() {
	if err := cacheCmd.Execute(); err !=nil {
		fmt.Println(err)
	}
}
// Helper to forward request to origin
func forwardRequest(c *gin.Context, originURL *url.URL) {
	proxy := httputil.NewSingleHostReverseProxy(originURL)

	// Update request host and URL
	c.Request.URL.Scheme = originURL.Scheme
	c.Request.URL.Host = originURL.Host
	c.Request.Host = originURL.Host

	proxy.ServeHTTP(c.Writer, c.Request)
}

type CachedResponse struct {
	StatusCode  int
	Body        string
	ContentType string
	Headers     http.Header
	Expires     time.Time
}
type Cache struct {
	items map[string]CachedResponse
	mu    sync.RWMutex
}

func NewCache() *Cache {
	return &Cache{items: make(map[string]CachedResponse)}
}

func (c *Cache) Get(key string) (CachedResponse, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	item, found := c.items[key]
	if !found {
		return CachedResponse{}, false
	}

	if time.Now().After(item.Expires) {
		c.mu.Lock()
		delete(c.items, key)
		c.mu.Unlock()
		return CachedResponse{}, false
	}

	return item, true
}

func (c *Cache) Set(key string, resp CachedResponse) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items[key] = resp
}
// Custom response recorder to capture status, headers, and body
type responseRecorder struct {
	gin.ResponseWriter
	status int
	body   *bytes.Buffer
}

func newResponseRecorder(w gin.ResponseWriter) *responseRecorder {
	return &responseRecorder{
		ResponseWriter: w,
		status:         http.StatusOK, // default
		body:           &bytes.Buffer{},
	}
}

func (r *responseRecorder) Write(b []byte) (int, error) {
	r.body.Write(b) // capture body
	return r.ResponseWriter.Write(b)
}

func (r *responseRecorder) WriteHeader(statusCode int) {
	r.status = statusCode
	r.ResponseWriter.WriteHeader(statusCode)
}

func (r *responseRecorder) Status() int {
	return r.status
}

func (r *responseRecorder) Body() string {
	return r.body.String()
}