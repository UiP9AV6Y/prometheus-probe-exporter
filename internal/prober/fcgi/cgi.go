package fcgi

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/yookoala/gofast"

	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/prober/probe"
)

const (
	CGIParamDocumentRoot   = "DOCUMENT_ROOT"
	CGIParamDocumentUri    = "DOCUMENT_URI"
	CGIParamPathInfo       = "PATH_INFO"
	CGIParamPathTranslated = "PATH_TRANSLATED"
	CGIParamScriptFilename = "SCRIPT_FILENAME"
	CGIParamScriptName     = "SCRIPT_NAME"
)

var (
	DefaultDocRoot    probe.FilePath = probe.FilePath("/var/www/html")
	DefaultScriptName probe.FilePath = probe.FilePath("index.php")

	ReservedParams = map[string]struct{}{
		CGIParamDocumentRoot:   {},
		CGIParamDocumentUri:    {},
		CGIParamPathInfo:       {},
		CGIParamPathTranslated: {},
		CGIParamScriptFilename: {},
		CGIParamScriptName:     {},
		"CONTENT_TYPE":         {},
		"FCGI_DATA_LAST_MOD":   {},
		"FCGI_DATA_LENGTH":     {},
		"GATEWAY_INTERFACE":    {},
		"HTTPS":                {},
		"QUERY_STRING":         {},
		"REDIRECT_STATUS":      {},
		"REMOTE_ADDR":          {},
		"REMOTE_HOST":          {},
		"REMOTE_PORT":          {},
		"REQUEST_METHOD":       {},
		"REQUEST_SCHEME":       {},
		"REQUEST_URI":          {},
		"SERVER_NAME":          {},
		"SERVER_PORT":          {},
		"SERVER_PROTOCOL":      {},
		"SERVER_SOFTWARE":      {},
	}
)

type CGI struct {
	DocRoot    probe.FilePath `yaml:"doc_root,omitempty"`
	ScriptName probe.FilePath `yaml:"script_name,omitempty"`

	Params map[string]string `yaml:"params,omitempty"`
}

func (i *CGI) SetDirectory(d string) {
	if i == nil {
		return
	}

	r := probe.FilePath(d)
	i.DocRoot = r.JoinAbs(i.DocRoot)
}

func (i *CGI) Validate() error {
	for n := range i.Params {
		p := strings.ToUpper(n)
		if _, ok := ReservedParams[p]; ok {
			return fmt.Errorf("setting param %q is not allowed", p)
		}
	}

	return nil
}

func (i *CGI) SessionHandler() gofast.SessionHandler {
	return gofast.Chain(
		gofast.BasicParamsMap,
		gofast.MapHeader,
		i.Middleware(),
	)(gofast.BasicSession)
}

func (i *CGI) Middleware() gofast.Middleware {
	docRoot := i.DocRoot.Or(DefaultDocRoot).String()
	scriptName := probe.FilePath("/").JoinAbs(i.ScriptName.Or(DefaultScriptName)).String()
	fileName := filepath.Join(docRoot, scriptName)

	return func(next gofast.SessionHandler) gofast.SessionHandler {
		return func(client gofast.Client, req *gofast.Request) (*gofast.ResponsePipe, error) {
			r := req.Raw
			pathInfo := r.URL.Path

			req.Params[CGIParamPathInfo] = pathInfo
			req.Params[CGIParamPathTranslated] = filepath.Join(docRoot, pathInfo)
			req.Params[CGIParamScriptName] = scriptName
			req.Params[CGIParamScriptFilename] = fileName
			req.Params[CGIParamDocumentUri] = pathInfo
			req.Params[CGIParamDocumentRoot] = docRoot

			for k, v := range i.Params {
				req.Params[strings.ToUpper(k)] = v
			}

			return next(client, req)
		}
	}
}
