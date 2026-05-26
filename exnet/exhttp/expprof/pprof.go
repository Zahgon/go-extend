// MIT License
// Copyright (c) 2020 Qi Yin <qiyin@thinkeridea.com>

package expprof

import (
	"html/template"
	"net/http"
	"time"
)

var (
	// RoutePrefix 路由前缀，必须与实际路由匹配，否者无法解析
	RoutePrefix = "/pprof/"
)

// ServeHTTP http.HandlerFunc 接口
func ServeHTTP(w http.ResponseWriter, r *http.Request) { _ = "STUB: not implemented"; return }

// cmdline responds with the running program's
// command line, with arguments separated by NUL bytes.
func cmdline(w http.ResponseWriter, r *http.Request) { _ = "STUB: not implemented"; return }

func sleep(w http.ResponseWriter, d time.Duration) { _ = "STUB: not implemented"; return }

func durationExceedsWriteTimeout(r *http.Request, seconds float64) bool {
	_ = "STUB: not implemented"
	return false
}

func serveError(w http.ResponseWriter, status int, txt string) { _ = "STUB: not implemented"; return }

// profile responds with the pprof-formatted cpu profile.
// Profiling lasts for duration specified in seconds GET parameter, or for 30 seconds if not specified.
func profile(w http.ResponseWriter, r *http.Request) { _ = "STUB: not implemented"; return }

// Set Content Type assuming StartCPUProfile will work,
// because if it does it starts writing.

// StartCPUProfile failed, so no writes yet.

// tracer responds with the execution trace in binary form.
// Tracing lasts for duration specified in seconds GET parameter, or for 1 second if not specified.
func tracer(w http.ResponseWriter, r *http.Request) { _ = "STUB: not implemented"; return }

// Set Content Type assuming trace.Start will work,
// because if it does it starts writing.

// trace.Start failed, so no writes yet.

// symbol looks up the program counters listed in the request,
// responding with a table mapping program counters to function names.
func symbol(w http.ResponseWriter, r *http.Request) { _ = "STUB: not implemented"; return }

// We have to read the whole POST body before
// writing any output. Buffer the output here.

// We don't know how many symbols we have, but we
// do have symbol information. Pprof only cares whether
// this number is 0 (no symbols available) or > 0.

// trim +

// Wait until here to check for err; the last
// symbol will have an err because it doesn't end in +.

type handler string

func (name handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = "STUB: not implemented"
	return
}

var profileDescriptions = map[string]string{
	"allocs":       "A sampling of all past memory allocations",
	"block":        "Stack traces that led to blocking on synchronization primitives",
	"cmdline":      "The command line invocation of the current program",
	"goroutine":    "Stack traces of all current goroutines",
	"heap":         "A sampling of memory allocations of live objects. You can specify the gc GET parameter to run GC before taking the heap sample.",
	"mutex":        "Stack traces of holders of contended mutexes",
	"profile":      "CPU profile. You can specify the duration in the seconds GET parameter. After you get the profile file, use the go tool pprof command to investigate the profile.",
	"threadcreate": "Stack traces that led to the creation of new OS threads",
	"trace":        "A trace of execution of the current program. You can specify the duration in the seconds GET parameter. After you get the trace file, use the go tool trace command to investigate the trace.",
}

// index responds with the pprof-formatted profile named by the request.
// For example, "/heap" serves the "heap" profile.
// Index responds to a request for "/" with an HTML page
// listing the available profiles.
func index(w http.ResponseWriter, r *http.Request) { _ = "STUB: not implemented"; return }

// Adding other profiles exposed from within this package

var indexTmpl = template.Must(template.New("index").Parse(`<html>
<head>
<title>{{.Prefix}}</title>
<style>
.profile-name{
	display:inline-block;
	width:6rem;
}
</style>
</head>
<body>
{{.Prefix}}<br>
<br>
Types of profiles available:
<table>
<thead><td>Count</td><td>Profile</td></thead>
{{range .Profiles}}
	<tr>
	<td>{{.Count}}</td><td><a href={{.Href}}>{{.Name}}</a></td>
	</tr>
{{end}}
</table>
<a href="goroutine?debug=2">full goroutine stack dump</a>
<br/>
<p>
Profile Descriptions:
<ul>
{{range .Profiles}}
<li><div class=profile-name>{{.Name}}:</div> {{.Desc}}</li>
{{end}}
</ul>
</p>
</body>
</html>
`))
