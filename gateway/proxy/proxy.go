package proxy

import (
    "log"  // <-- добавить эту строку
    "net/http"
    "net/http/httputil"
    "net/url"
    "strings"
)

// NewReverseProxy создаёт реверс-прокси, который удаляет заданные префиксы из пути.
// prefixToStrip – слайс префиксов, которые будут удалены перед пересылкой.
// Если prefixToStrip пуст, проксирует путь как есть.
func NewReverseProxy(targetURL string, prefixesToStrip ...string) http.Handler {
    remote, err := url.Parse(targetURL)
    if err != nil {
        panic(err)
    }
    proxy := httputil.NewSingleHostReverseProxy(remote)
    originalDirector := proxy.Director
    proxy.Director = func(req *http.Request) {
    originalDirector(req)
    req.Host = remote.Host
    log.Printf("[PROXY] Original path: %s", req.URL.Path)
    path := req.URL.Path
    for _, prefix := range prefixesToStrip {
        if strings.HasPrefix(path, prefix) {
            path = strings.TrimPrefix(path, prefix)
            if path == "" {
                path = "/"
            }
            break
        }
    }
    req.URL.Path = path
    log.Printf("[PROXY] New path: %s, target: %s", req.URL.Path, remote.String())
}
    return proxy
}