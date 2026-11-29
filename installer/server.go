package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"
)

const (
	// Saved filters and the Stremio sign-in belong to this exact address, so it must not change.
	address         = "127.0.0.1:11580"
	baseURL         = "http://" + address + "/"
	streamingServer = "http://127.0.0.1:11470"
	defaultManifest = "https://torrentio.strem.fun/manifest.json"
)

type uiServer struct {
	http *http.Server
	done chan error
}

func startServer(files fs.FS) (*uiServer, error) {
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return nil, fmt.Errorf("cannot use %s (is BetterTorrentio already running?): %w", address, err)
	}
	server := &uiServer{
		http: &http.Server{Handler: uiHandler(files), ReadHeaderTimeout: 10 * time.Second},
		done: make(chan error, 1),
	}
	go func() { server.done <- server.http.Serve(listener) }()
	return server, nil
}

func (server *uiServer) wait() error { return <-server.done }
func (server *uiServer) close()      { _ = server.http.Close() }

func uiHandler(files fs.FS) http.Handler { return newHandler(files, streamingServer) }

func newHandler(files fs.FS, streaming string) http.Handler {
	static := http.FileServer(http.FS(files))
	forward := streamingProxy(streaming)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Reject other host names so a website cannot reach this server through DNS rebinding.
		if r.Host != address {
			http.Error(w, "unknown host", http.StatusForbidden)
			return
		}
		if r.URL.Path == "/service-worker.js" && (r.Method == http.MethodGet || r.Method == http.MethodHead) {
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			_, _ = io.WriteString(w, removeServiceWorker)
			return
		}
		if !isUIFile(files, r) {
			forward.ServeHTTP(w, r)
			return
		}
		// Always use the files in this program, including right after an update.
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		switch {
		case strings.HasSuffix(r.URL.Path, ".wasm"):
			w.Header().Set("Content-Type", "application/wasm")
		case strings.HasSuffix(r.URL.Path, ".js"):
			// Windows can have a wrong type for .js in its registry.
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		}
		static.ServeHTTP(w, r)
	})
}

// removeServiceWorker replaces the service worker of earlier builds, which kept showing an old UI. It deletes only
// saved UI files. The sign-in and filters are in other storage and are kept.
const removeServiceWorker = `self.addEventListener('install', () => self.skipWaiting());
self.addEventListener('activate', (event) => event.waitUntil((async () => {
    for (const key of await caches.keys()) {
        await caches.delete(key);
    }
    const pages = await self.clients.matchAll({ type: 'window', includeUncontrolled: true });
    await self.registration.unregister();
    await Promise.all(pages.map((page) => page.navigate(page.url).catch(() => {})));
})()));
`

// startURL is different for each build, so a page saved by an earlier build's service worker cannot be used.
// The origin stays the same, which keeps the sign-in and filters.
func startURL(files fs.FS, page string) string {
	index, err := fs.ReadFile(files, "index.html")
	if err != nil {
		return baseURL + page
	}
	return fmt.Sprintf("%s?build=%x%s", baseURL, sha256.Sum256(index), page)
}

func isUIFile(files fs.FS, r *http.Request) bool {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return false
	}
	if r.URL.Path == "/" {
		return true
	}
	info, err := fs.Stat(files, strings.TrimPrefix(r.URL.Path, "/"))
	return err == nil && !info.IsDir()
}

// streamingProxy passes requests to Stremio's streaming server, which only lets known UI addresses read its
// responses. Using the UI's own address avoids needing that permission, so websites stay blocked.
func streamingProxy(streaming string) http.Handler {
	target, err := url.Parse(streaming)
	if err != nil {
		panic(err)
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil               // Never send local requests to a system proxy.
	transport.DisableCompression = true // Keep media and byte ranges unchanged.
	proxy := &httputil.ReverseProxy{
		Transport:     transport,
		FlushInterval: -1,
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(target)
			r.Out.Host = address // The server uses this to build links, which must stay on this address.
			for _, name := range []string{"Origin", "Referer", "Cookie"} {
				r.Out.Header.Del(name)
			}
		},
		ModifyResponse: func(response *http.Response) error {
			for name := range response.Header {
				if strings.HasPrefix(name, "Access-Control-") {
					response.Header.Del(name)
				}
			}
			response.Header.Del("Set-Cookie")
			// Torrents can contain web pages. They must not run with access to the UI's saved sign-in.
			response.Header.Set("Content-Security-Policy", "sandbox")
			response.Header.Set("X-Content-Type-Options", "nosniff")
			return nil
		},
		// Request addresses can contain private links, so errors are not logged.
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, _ error) {
			http.Error(w, "Stremio's streaming server is not available", http.StatusBadGateway)
		},
		ErrorLog: log.New(io.Discard, "", 0),
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Media players send neither header. Browsers send at least one for requests from another site.
		origin, site := r.Header.Get("Origin"), r.Header.Get("Sec-Fetch-Site")
		if (origin != "" && origin != strings.TrimSuffix(baseURL, "/")) ||
			(site != "" && site != "same-origin" && site != "none") {
			http.Error(w, "request from another site", http.StatusForbidden)
			return
		}
		proxy.ServeHTTP(w, r)
	})
}

// addonPage returns the route that asks the user to confirm installing the addon.
func addonPage(manifest string) (string, error) {
	if rest, ok := strings.CutPrefix(manifest, "stremio://"); ok {
		manifest = "https://" + rest
	}
	parsed, err := url.Parse(manifest)
	// The link can hold a debrid key, so it must not appear in the error.
	if err != nil || parsed.Scheme != "https" || parsed.Host != "torrentio.strem.fun" ||
		!strings.HasSuffix(parsed.Path, "/manifest.json") {
		return "", fmt.Errorf("-torrentio must be a https://torrentio.strem.fun/.../manifest.json link")
	}
	return "#/addons?addon=" + url.QueryEscape(manifest), nil
}
