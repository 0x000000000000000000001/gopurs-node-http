package http

// Uses gopurs_runtime for boxed HTTP options, headers, and EventEmitter listener dispatch.
import (
	"fmt"
	"gopurs/output/gopurs_runtime"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
)

var MaxHeaderSize int64 = 16384

type EventEmitterListener struct {
	conns     chan net.Conn
	addr      net.Addr
	closeOnce sync.Once
}

func (l *EventEmitterListener) Accept() (net.Conn, error) {
	conn, ok := <-l.conns
	if !ok {
		return nil, io.EOF
	}
	return conn, nil
}

func (l *EventEmitterListener) Close() error {
	l.closeOnce.Do(func() {
		close(l.conns)
	})
	return nil
}

func (l *EventEmitterListener) Addr() net.Addr {
	return l.addr
}

func createServerInternal(serverEmitter *EventEmitter) {
	el := &EventEmitterListener{
		conns: make(chan net.Conn, 1024),
	}

	serverEmitter.On("connection", gopurs_runtime.Func(func(sockVal gopurs_runtime.Value) gopurs_runtime.Value {
		socket := gopurs_runtime.Unbox[*EventEmitter](sockVal)
		if conn, ok := socket.Any.(net.Conn); ok {
			el.conns <- conn
			socket.Any = nil // Steal socket to prevent node-net from reading
		}
		return gopurs_runtime.Value{}
	}))

	serverEmitter.On("close", gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		_ = el.Close()
		return gopurs_runtime.Value{}
	}))

	httpServer := &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			isUpgrade := false
			if strings.ToLower(r.Header.Get("Upgrade")) == "websocket" || strings.ToLower(r.Header.Get("Connection")) == "upgrade" {
				isUpgrade = true
			}

			if isUpgrade {
				hj, ok := w.(http.Hijacker)
				if !ok {
					http.Error(w, "webserver doesn't support hijacking", http.StatusInternalServerError)
					return
				}
				conn, _, err := hj.Hijack()
				if err != nil {
					http.Error(w, err.Error(), http.StatusInternalServerError)
					return
				}
				socketEmitter := Node_EventEmitter_NewImpl(nil).(*EventEmitter)
				socketEmitter.Any = conn

				reqEmitter := Node_EventEmitter_NewImpl(nil).(*EventEmitter)
				reqEmitter.Any = r

				serverEmitter.Emit("upgrade", gopurs_runtime.Box(reqEmitter), gopurs_runtime.Box(socketEmitter), gopurs_runtime.Box[any](nil))
			} else {
				reqEmitter := Node_EventEmitter_NewImpl(nil).(*EventEmitter)
				reqEmitter.Any = r

				resEmitter := Node_EventEmitter_NewImpl(nil).(*EventEmitter)
				resEmitter.Any = w

				done := make(chan bool, 1)
				resEmitter.On("finish", gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					done <- true
					return gopurs_runtime.Value{}
				}))

				serverEmitter.Emit("request", gopurs_runtime.Box(reqEmitter), gopurs_runtime.Box(resEmitter))
				<-done
			}
		}),
	}

	go httpServer.Serve(el)
}

func CreateServer() any {
	serverEmitter := Node_EventEmitter_NewImpl(nil).(*EventEmitter)
	createServerInternal(serverEmitter)
	return serverEmitter
}

func CreateServerOptsImpl(_ any) any {
	return CreateServer()
}

// Wrapper for Response + Reader
type ResponseWrapper struct {
	*http.Response
	io.ReadCloser
}

func (rw *ResponseWrapper) GetResponse() *http.Response {
	return rw.Response
}

func (rw *ResponseWrapper) Read(p []byte) (n int, err error) {
	return rw.Body.Read(p)
}

func (rw *ResponseWrapper) Close() error {
	return rw.Body.Close()
}

func httpParseURLOptions(urlStr string) map[string]gopurs_runtime.Value {
	parsed, _ := url.Parse(urlStr)
	optsMap := make(map[string]gopurs_runtime.Value)
	if parsed != nil {
		if parsed.Scheme != "" {
			optsMap["protocol"] = gopurs_runtime.Box(parsed.Scheme + ":")
		}
		if parsed.Hostname() != "" {
			optsMap["hostname"] = gopurs_runtime.Box(parsed.Hostname())
		}
		if parsed.Port() != "" {
			if p, err := strconv.ParseInt(parsed.Port(), 10, 64); err == nil {
				optsMap["port"] = gopurs_runtime.Box(p)
			}
		}
		optsMap["path"] = gopurs_runtime.Box(parsed.RequestURI())
	}
	optsMap["method"] = gopurs_runtime.Box("GET")
	return optsMap
}

func httpExtractURL(u any) string {
	if s, ok := u.(string); ok {
		return s
	}
	if val, ok := u.(gopurs_runtime.Value); ok {
		return gopurs_runtime.Unbox[string](val)
	}
	return fmt.Sprint(u)
}

func performClientRequest(optsMap map[string]gopurs_runtime.Value) any {
	protocol := "http:"
	if val, ok := optsMap["protocol"]; ok {
		protocol = gopurs_runtime.Unbox[string](val)
	}

	host := "localhost"
	if val, ok := optsMap["hostname"]; ok {
		host = gopurs_runtime.Unbox[string](val)
	} else if val, ok := optsMap["host"]; ok {
		host = gopurs_runtime.Unbox[string](val)
	}

	port := ""
	if val, ok := optsMap["port"]; ok {
		port = fmt.Sprintf(":%d", gopurs_runtime.Unbox[int64](val))
	}

	path := "/"
	if val, ok := optsMap["path"]; ok {
		path = gopurs_runtime.Unbox[string](val)
	}

	method := "GET"
	if val, ok := optsMap["method"]; ok {
		method = gopurs_runtime.Unbox[string](val)
	}

	urlStr := fmt.Sprintf("%s//%s%s%s", protocol, host, port, path)

	headers := make(map[string]string)
	if val, ok := optsMap["headers"]; ok {
		if val.Type == gopurs_runtime.TypeRecord || val.Type == gopurs_runtime.TypeRecord2Int32 || (val.Type >= gopurs_runtime.TypeRecord0 && val.Type <= gopurs_runtime.TypeRecordData) {
			hm := gopurs_runtime.RecordToMap(val)
			for k, v := range hm {
				headers[k] = gopurs_runtime.Unbox[string](v)
			}
		} else if val.Type == gopurs_runtime.TypeObject || val.Type == gopurs_runtime.TypeObjectTable {
			hm := gopurs_runtime.AsObjectMap(val)
			for k, v := range hm {
				headers[k] = gopurs_runtime.Unbox[string](v)
			}
		}
	}

	reqEmitter := Node_EventEmitter_NewImpl(nil).(*EventEmitter)
	pr, pw := io.Pipe()
	reqEmitter.Any = pw

	go func() {
		req, err := http.NewRequest(method, urlStr, pr)
		if err != nil {
			reqEmitter.Emit("error", gopurs_runtime.Box(err))
			return
		}
		for k, v := range headers {
			req.Header.Set(k, v)
		}

		res, err := http.DefaultClient.Do(req)
		if err != nil {
			reqEmitter.Emit("error", gopurs_runtime.Box(err))
			return
		}

		if res.StatusCode == 101 && res.Header.Get("Upgrade") != "" {
			resEmitter := Node_EventEmitter_NewImpl(nil).(*EventEmitter)
			resEmitter.Any = &ResponseWrapper{Response: res, ReadCloser: res.Body}

			socketEmitter := Node_EventEmitter_NewImpl(nil).(*EventEmitter)
			if rwc, ok := res.Body.(io.ReadWriteCloser); ok {
				socketEmitter.Any = rwc
			}

			buf := make([]byte, 0)
			reqEmitter.Emit("upgrade", gopurs_runtime.Box(resEmitter), gopurs_runtime.Box(socketEmitter), gopurs_runtime.Box(buf))
			return
		}

		resEmitter := Node_EventEmitter_NewImpl(nil).(*EventEmitter)
		resEmitter.Any = &ResponseWrapper{Response: res, ReadCloser: res.Body}

		reqEmitter.Emit("response", gopurs_runtime.Box(resEmitter))
	}()

	return reqEmitter
}

func RequestStrImpl(urlStr string) any {
	return performClientRequest(httpParseURLOptions(urlStr))
}

func RequestStrOptsImpl(urlStr string, opts any) any {
	optsMap := httpParseURLOptions(urlStr)
	for k, v := range gopurs_runtime.RecordToMap(opts.(gopurs_runtime.Value)) {
		optsMap[k] = v
	}
	return performClientRequest(optsMap)
}

func RequestUrlImpl(u any) any {
	return RequestStrImpl(httpExtractURL(u))
}

func RequestUrlOptsImpl(u any, opts any) any {
	return RequestStrOptsImpl(httpExtractURL(u), opts)
}

func RequestOptsImpl(opts any) any {
	return performClientRequest(gopurs_runtime.RecordToMap(opts.(gopurs_runtime.Value)))
}

func GetStrImpl(urlStr string) any {
	reqEmitter := RequestStrImpl(urlStr)
	if pw, ok := reqEmitter.(*EventEmitter).Any.(*io.PipeWriter); ok {
		_ = pw.Close()
	}
	return reqEmitter
}

func GetStrOptsImpl(urlStr string, opts any) any {
	reqEmitter := RequestStrOptsImpl(urlStr, opts)
	if pw, ok := reqEmitter.(*EventEmitter).Any.(*io.PipeWriter); ok {
		_ = pw.Close()
	}
	return reqEmitter
}

func GetUrlImpl(u any) any {
	return GetStrImpl(httpExtractURL(u))
}

func GetUrlOptsImpl(u any, opts any) any {
	return GetStrOptsImpl(httpExtractURL(u), opts)
}

func GetOptsImpl(opts any) any {
	reqEmitter := RequestOptsImpl(opts)
	if pw, ok := reqEmitter.(*EventEmitter).Any.(*io.PipeWriter); ok {
		_ = pw.Close()
	}
	return reqEmitter
}

func SetMaxIdleHttpParsersImpl(_ int64) {}
