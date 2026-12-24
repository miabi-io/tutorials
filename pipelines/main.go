package main

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

type buildInfo struct {
	Version, Commit, Run, Tests, Signature string
}

func (b buildInfo) message() string { return b.Version + "|" + b.Commit + "|" + b.Run + "|" + b.Tests }

func signed(b buildInfo, key string) bool {
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte(b.message()))
	want, err := hex.DecodeString(b.Signature)
	return err == nil && key != "" && hmac.Equal(mac.Sum(nil), want)
}

func load(path string) buildInfo {
	var b buildInfo
	if raw, err := os.ReadFile(path); err == nil {
		if err := json.Unmarshal(raw, &b); err != nil {
			log.Printf("build info: %v", err)
		}
	}
	return b
}

var page = template.Must(template.New("page").Parse(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Shipped by a pipeline</title>
<style>
  body { margin: 0; min-height: 100vh; display: grid; place-items: center; background: #0f172a; color: #e2e8f0;
         font: 18px/1.5 system-ui, -apple-system, Segoe UI, sans-serif; }
  main { width: min(560px, 90vw); }
  h1 { font-size: 44px; margin: 0 0 8px; color: #fff; }
  p { margin: 0 0 28px; color: #94a3b8; }
  dl { display: grid; grid-template-columns: max-content 1fr; gap: 10px 24px; margin: 0; padding: 24px 28px;
       background: #1e293b; border-radius: 12px; }
  dt { color: #94a3b8; }
  dd { margin: 0; font-family: ui-monospace, SFMono-Regular, Menlo, monospace; color: #5eead4; }
  dd.bad { color: #fca5a5; }
</style>
</head>
<body>
<main>
  <h1>Shipped by a pipeline</h1>
  <p>Tested, signed, built and scanned before it was deployed.</p>
  <dl>
    <dt>Version</dt><dd>{{or .Build.Version "unknown"}}</dd>
    <dt>Commit</dt><dd>{{printf "%.7s" (or .Build.Commit "unknown")}}</dd>
    <dt>Pipeline run</dt><dd>{{with .Build.Run}}#{{.}}{{else}}none{{end}}</dd>
    <dt>Tests passed</dt><dd>{{or .Build.Tests "unknown"}}</dd>
    <dt>Signature</dt>{{if .Signed}}<dd>Valid</dd>{{else}}<dd class="bad">Not valid</dd>{{end}}
  </dl>
</main>
</body>
</html>
`))

func main() {
	info := load("/build.json")
	ok := signed(info, os.Getenv("SIGNING_KEY"))
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok\n")) })
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		_ = page.Execute(w, struct {
			Build  buildInfo
			Signed bool
		}{info, ok})
	})
	srv := &http.Server{Addr: ":8080", Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	go func() { <-ctx.Done(); _ = srv.Shutdown(context.Background()) }()
	if err := srv.ListenAndServe(); err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
