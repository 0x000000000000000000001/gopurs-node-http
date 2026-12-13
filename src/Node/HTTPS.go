package https

// Uses gopurs_runtime for boxed TLS/HTTPS options, headers, and EventEmitter listener dispatch.
import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"gopurs/output/gopurs_runtime"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
)

type EventEmitterListenerHTTPS struct {
	conns     chan net.Conn
	addr      net.Addr
	closeOnce sync.Once
}

func (l *EventEmitterListenerHTTPS) Accept() (net.Conn, error) {
	conn, ok := <-l.conns
	if !ok {
		return nil, io.EOF
	}
	return conn, nil
}

func (l *EventEmitterListenerHTTPS) Close() error {
	l.closeOnce.Do(func() {
		close(l.conns)
	})
	return nil
}

func (l *EventEmitterListenerHTTPS) Addr() net.Addr {
	return l.addr
}

func createSecureServerInternal(serverEmitter *EventEmitter, optsMap map[string]gopurs_runtime.Value) {
	el := &EventEmitterListenerHTTPS{
		conns: make(chan net.Conn, 1024),
	}

	serverEmitter.On("connection", gopurs_runtime.Func(func(sockVal gopurs_runtime.Value) gopurs_runtime.Value {
		socket := gopurs_runtime.Unbox[*EventEmitter](sockVal)
		if conn, ok := socket.Any.(net.Conn); ok {
			el.conns <- conn
			socket.Any = nil // Steal socket
		}
		return gopurs_runtime.Value{}
	}))

	serverEmitter.On("close", gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		_ = el.Close()
		return gopurs_runtime.Value{}
	}))

	httpServer := &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.ToLower(r.Header.Get("Connection")) == "upgrade" {
				hj, ok := w.(http.Hijacker)
				if !ok {
					http.Error(w, "webserver doesn't support hijacking", http.StatusInternalServerError)
					return
				}
				conn, bufrw, err := hj.Hijack()
				if err != nil {
					http.Error(w, err.Error(), http.StatusInternalServerError)
					return
				}

				reqEmitter := Node_EventEmitter_NewImpl(nil).(*EventEmitter)
				reqEmitter.Any = r

				socketEmitter := Node_EventEmitter_NewImpl(nil).(*EventEmitter)
				socketEmitter.Any = conn

				var buf []byte
				if n := bufrw.Reader.Buffered(); n > 0 {
					buf = make([]byte, n)
					_, _ = bufrw.Reader.Read(buf)
				} else {
					buf = make([]byte, 0)
				}

				serverEmitter.Emit("upgrade", gopurs_runtime.Box(reqEmitter), gopurs_runtime.Box(socketEmitter), gopurs_runtime.Box(buf))
				return
			}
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
		}),
	}

	var keyBytes, certBytes []byte

	if keyVal, ok := optsMap["key"]; ok {
		if keyVal.Type == gopurs_runtime.TypeArray {
			arr := gopurs_runtime.ValueSlice(keyVal)
			if len(arr) > 0 {
				keyBytes = arr[0].AnyVal().([]byte)
			}
		} else {
			keyBytes = keyVal.AnyVal().([]byte)
		}
	}
	if certVal, ok := optsMap["cert"]; ok {
		if certVal.Type == gopurs_runtime.TypeArray {
			arr := gopurs_runtime.ValueSlice(certVal)
			if len(arr) > 0 {
				certBytes = arr[0].AnyVal().([]byte)
			}
		} else {
			certBytes = certVal.AnyVal().([]byte)
		}
	}

	if len(keyBytes) > 0 && len(certBytes) > 0 {
		cert, err := tls.X509KeyPair(certBytes, keyBytes)
		if err == nil {
			httpServer.TLSConfig = &tls.Config{
				Certificates: []tls.Certificate{cert},
			}
		} else {
			panic("tls.X509KeyPair failed: " + err.Error())
		}
	}

	if httpServer.TLSConfig == nil {
		httpServer.TLSConfig = &tls.Config{}
	}

	tlsListener := tls.NewListener(el, httpServer.TLSConfig)
	go httpServer.Serve(tlsListener)
}

func CreateSecureServer() any {
	serverEmitter := Node_EventEmitter_NewImpl(nil).(*EventEmitter)
	createSecureServerInternal(serverEmitter, make(map[string]gopurs_runtime.Value))
	return serverEmitter
}

func CreateSecureServerOptsImpl(opts any) any {
	serverEmitter := Node_EventEmitter_NewImpl(nil).(*EventEmitter)
	optsMap := gopurs_runtime.RecordToMap(opts.(gopurs_runtime.Value))
	createSecureServerInternal(serverEmitter, optsMap)
	return serverEmitter
}

type ResponseWrapperHTTPS struct {
	*http.Response
	io.ReadCloser
	emitter *EventEmitter
	mu      sync.Mutex
	ready   bool
	started bool
}

// EventEmitter calls this after releasing its listener lock. Wait until the
// response callback returns as well, so its synchronous listeners are installed
// before a fast (or empty) response body can emit data/end.
func (rw *ResponseWrapperHTTPS) OnListenerAdded(eventName string) {
	if eventName == "data" {
		rw.startReading()
	}
}

func (rw *ResponseWrapperHTTPS) markResponseReady() {
	rw.mu.Lock()
	rw.ready = true
	rw.mu.Unlock()
	rw.startReading()
}

func (rw *ResponseWrapperHTTPS) startReading() {
	rw.mu.Lock()
	if !rw.ready || rw.started || rw.emitter == nil || rw.emitter.ListenerCount("data") == 0 {
		rw.mu.Unlock()
		return
	}
	rw.started = true
	rw.mu.Unlock()
	go func() {
		defer rw.Body.Close()
		buffer := make([]byte, 32*1024)
		for {
			n, err := rw.Body.Read(buffer)
			if n > 0 {
				// Listeners may retain a chunk after the next read reuses buffer.
				chunk := append([]byte(nil), buffer[:n]...)
				rw.emitter.Emit("data", gopurs_runtime.Box(chunk))
			}
			if err != nil {
				if err == io.EOF {
					rw.emitter.Emit("end")
				} else {
					rw.emitter.Emit("error", gopurs_runtime.Box(err))
				}
				return
			}
		}
	}()
}

func (rw *ResponseWrapperHTTPS) GetResponse() *http.Response {
	return rw.Response
}

func (rw *ResponseWrapperHTTPS) Read(p []byte) (n int, err error) {
	return rw.Body.Read(p)
}

func (rw *ResponseWrapperHTTPS) Close() error {
	return rw.Body.Close()
}

func performClientRequestHTTPS(optsMap map[string]gopurs_runtime.Value) any {
	if _, ok := optsMap["protocol"]; !ok {
		optsMap["protocol"] = gopurs_runtime.Box("https:")
	}

	rejectUnauthorized := true
	if val, ok := optsMap["rejectUnauthorized"]; ok {
		if val.Type == gopurs_runtime.TypeBool && val.IntVal == 0 {
			rejectUnauthorized = false
		}
	}

	tlsCfg := &tls.Config{InsecureSkipVerify: !rejectUnauthorized}
	if caVal, ok := optsMap["ca"]; ok {
		pool := x509.NewCertPool()
		appendCA := func(v gopurs_runtime.Value) {
			if v.Type == gopurs_runtime.TypeString {
				pool.AppendCertsFromPEM([]byte(v.StrVal()))
			} else if b, ok := v.AnyVal().([]byte); ok {
				pool.AppendCertsFromPEM(b)
			}
		}
		if caVal.Type == gopurs_runtime.TypeArray {
			for _, elem := range gopurs_runtime.ValueSlice(caVal) {
				appendCA(elem)
			}
		} else {
			appendCA(caVal)
		}
		tlsCfg.RootCAs = pool
	} else if certFile := os.Getenv("SSL_CERT_FILE"); certFile != "" {
		pool := x509.NewCertPool()
		if pemBytes, err := os.ReadFile(certFile); err == nil {
			pool.AppendCertsFromPEM(pemBytes)
		}
		tlsCfg.RootCAs = pool
	}

	tr := &http.Transport{
		TLSClientConfig: tlsCfg,
	}
	client := &http.Client{Transport: tr}

	protocol := "https:"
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

		res, err := client.Do(req)
		if err != nil {
			reqEmitter.Emit("error", gopurs_runtime.Box(err))
			return
		}

		if res.StatusCode == 101 && res.Header.Get("Upgrade") != "" {
			resEmitter := Node_EventEmitter_NewImpl(nil).(*EventEmitter)
			resEmitter.Any = &ResponseWrapperHTTPS{Response: res, ReadCloser: res.Body}

			socketEmitter := Node_EventEmitter_NewImpl(nil).(*EventEmitter)
			if rwc, ok := res.Body.(io.ReadWriteCloser); ok {
				socketEmitter.Any = rwc
			}

			buf := make([]byte, 0)
			reqEmitter.Emit("upgrade", gopurs_runtime.Box(resEmitter), gopurs_runtime.Box(socketEmitter), gopurs_runtime.Box(buf))
			return
		}

		resEmitter := Node_EventEmitter_NewImpl(nil).(*EventEmitter)
		response := &ResponseWrapperHTTPS{Response: res, ReadCloser: res.Body, emitter: resEmitter}
		resEmitter.Any = response

		reqEmitter.Emit("response", gopurs_runtime.Box(resEmitter))
		response.markResponseReady()
	}()

	return reqEmitter
}

func httpsParseURLOptions(urlStr string) map[string]gopurs_runtime.Value {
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

func httpsExtractURL(u any) string {
	if s, ok := u.(string); ok {
		return s
	}
	if val, ok := u.(gopurs_runtime.Value); ok {
		return gopurs_runtime.Unbox[string](val)
	}
	return fmt.Sprint(u)
}

func RequestOptsImpl(opts any) any {
	return performClientRequestHTTPS(gopurs_runtime.RecordToMap(opts.(gopurs_runtime.Value)))
}

func RequestStrImpl(urlStr string) any {
	return performClientRequestHTTPS(httpsParseURLOptions(urlStr))
}

func RequestStrOptsImpl(urlStr string, opts any) any {
	optsMap := httpsParseURLOptions(urlStr)
	for k, v := range gopurs_runtime.RecordToMap(opts.(gopurs_runtime.Value)) {
		optsMap[k] = v
	}
	return performClientRequestHTTPS(optsMap)
}

func RequestUrlImpl(u any) any {
	return RequestStrImpl(httpsExtractURL(u))
}

func RequestUrlOptsImpl(u any, opts any) any {
	return RequestStrOptsImpl(httpsExtractURL(u), opts)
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
	return GetStrImpl(httpsExtractURL(u))
}

func GetUrlOptsImpl(u any, opts any) any {
	return GetStrOptsImpl(httpsExtractURL(u), opts)
}

func GetOptsImpl(opts any) any {
	reqEmitter := RequestOptsImpl(opts)
	if pw, ok := reqEmitter.(*EventEmitter).Any.(*io.PipeWriter); ok {
		_ = pw.Close()
	}
	return reqEmitter
}
