package console

import (
	"net/http"
	"strings"
)

func pageLayout(title, body string) string {
	var builder strings.Builder
	builder.WriteString("<!doctype html><html lang=\"zh-CN\"><head><meta charset=\"utf-8\">")
	builder.WriteString("<title>")
	builder.WriteString(title)
	builder.WriteString(" - DCIMS</title><style>")
	builder.WriteString("body{font-family:sans-serif;margin:0;background:#f3f6f8;color:#223}nav{background:#123;color:#fff;padding:10px 18px}")
	builder.WriteString("nav a{color:#cfe3ff;margin-right:16px;text-decoration:none}main{padding:18px}table{border-collapse:collapse;width:100%;background:#fff}")
	builder.WriteString("th,td{border:1px solid #ccd6dd;padding:6px 8px;text-align:left}th{background:#e8eef2}code{background:#eef2f5;padding:2px 4px}")
	builder.WriteString("</style></head><body><nav><a href=\"/rooms\">机房</a><a href=\"/power\">供电</a><a href=\"/env\">环境</a><a href=\"/alarms\">告警</a></nav><main>")
	builder.WriteString(body)
	builder.WriteString("</main></body></html>")
	return builder.String()
}

func renderPage(w http.ResponseWriter, title, body string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(pageLayout(title, body)))
}

func pageScript(path string) string {
	return "<script>fetch('" + path + "').then(r=>r.json()).then(d=>{document.getElementById('out').textContent=JSON.stringify(d,null,2)});</script>"
}
