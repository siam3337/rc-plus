package webdav

// Put this file next to webdav.go in cmd/serve/webdav/ (package name must match
// the other files there; change "webdav" above if your checkout differs).
//
//   GET /path/ABC.mp4            -> normal file / WebDAV behaviour
//   GET /path/ABC.mp4?stream     -> standalone OPlayer page
//   GET /path/ABC.mp4?=stream    -> same (any query containing "stream")
//
// Call it from (w *WebDAV) ServeHTTP in webdav.go, see the comment there.

import (
	"encoding/json"
	"html"
	"net/http"
	"path"
	"strings"
)

var streamExts = map[string]bool{
	".mp4": true, ".webm": true, ".mkv": true, ".mov": true, ".m4v": true, ".ogv": true,
	".mp3": true, ".m4a": true, ".aac": true, ".flac": true, ".wav": true, ".ogg": true, ".opus": true,
}

var audioExts = map[string]bool{
	".mp3": true, ".m4a": true, ".aac": true, ".flac": true, ".wav": true, ".ogg": true, ".opus": true,
}

const streamPage = `<!DOCTYPE html>
<html>
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>{{TITLE}}</title>
<style>
html, body { margin: 0; height: 100%; background: #000; font-family: system-ui, sans-serif; }
body { display: flex; flex-direction: column; }
.bar { display: flex; gap: 12px; align-items: center; padding: 10px 14px; background: #14151d; color: #f1f2f7; font-size: 14px; }
.bar .t { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-weight: 600; }
.bar a { color: #f1f2f7; background: #262a38; padding: 5px 13px; border-radius: 999px; text-decoration: none; font-size: 13px; }
.bar a:hover { background: #6c5ce7; }
.wrap { flex: 1; min-height: 0; display: flex; align-items: center; justify-content: center; }
#oplayer { width: 100%; height: 100%; background: #000; }
.audio #oplayer { height: 230px; max-width: 900px; background: #14151d; }
</style>
</head>
<body class="{{CLASS}}">
<div class="bar"><span class="t">{{TITLE}}</span><a href="{{SRC}}" download>Download</a></div>
<div class="wrap"><div id="oplayer"></div></div>
<script src="https://cdn.jsdelivr.net/npm/@oplayer/core@latest/dist/index.min.js"></script>
<script src="https://cdn.jsdelivr.net/npm/@oplayer/ui@latest/dist/index.min.js"></script>
<script>
OPlayer.make('#oplayer', {
  source: { title: {{TITLE_JS}}, src: {{SRC_JS}} }
}).use([
  OUI({
    theme: { primaryColor: '#6c5ce7' },
    keyboard: { focused: true, global: true },
    pictureInPicture: true
  })
]).create();
</script>
</body>
</html>`

// serveStreamPage writes the OPlayer page and returns true when the request is
// a GET for a media file whose query contains "stream". Otherwise it writes
// nothing and returns false. baseURL is the --baseurl value ("/" when unset).
func serveStreamPage(rw http.ResponseWriter, r *http.Request, baseURL string) bool {
	if r.Method != http.MethodGet || !strings.Contains(r.URL.RawQuery, "stream") {
		return false
	}
	ext := strings.ToLower(path.Ext(r.URL.Path))
	if !streamExts[ext] {
		return false
	}
	class := "video"
	if audioExts[ext] {
		class = "audio"
	}
	src := strings.TrimRight(baseURL, "/") + r.URL.EscapedPath()
	title := path.Base(r.URL.Path)
	// json.Marshal gives safe JS string literals (it also escapes <, > and &)
	titleJS, _ := json.Marshal(title)
	srcJS, _ := json.Marshal(src)
	page := strings.NewReplacer(
		"{{TITLE_JS}}", string(titleJS),
		"{{SRC_JS}}", string(srcJS),
		"{{TITLE}}", html.EscapeString(title),
		"{{SRC}}", html.EscapeString(src),
		"{{CLASS}}", class,
	).Replace(streamPage)
	rw.Header().Set("Content-Type", "text/html; charset=utf-8")
	rw.Header().Set("Cache-Control", "no-store")
	_, _ = rw.Write([]byte(page))
	return true
}
