package incomingmessage

// Uses gopurs_runtime for EventEmitter unboxing and boxed Foreign.Object header/trailer maps.
import (
	"gopurs/output/gopurs_runtime"
	"net/http"
	"strings"
)

type HttpResponseGetter interface {
	GetResponse() *http.Response
}

func incomingMessageGetReqOrRes(msg any) (*http.Request, *http.Response) {
	emitter := gopurs_runtime.Unbox[*EventEmitter](msg)
	if req, ok := emitter.Any.(*http.Request); ok {
		return req, nil
	}
	if res, ok := emitter.Any.(*http.Response); ok {
		return nil, res
	}
	if getter, ok := emitter.Any.(HttpResponseGetter); ok {
		return nil, getter.GetResponse()
	}
	return nil, nil
}

func CompleteImpl(_ any) bool {
	return true
}

func HeadersImpl(msg any) gopurs_runtime.Value {
	req, res := incomingMessageGetReqOrRes(msg)
	var header http.Header
	if req != nil {
		header = req.Header
	} else if res != nil {
		header = res.Header
	}

	headersMap := make(map[string]gopurs_runtime.Value)
	if header != nil {
		for k, v := range header {
			if len(v) > 0 {
				lowerK := strings.ToLower(k)
				if lowerK == "set-cookie" {
					arr := make([]gopurs_runtime.Value, len(v))
					for i, s := range v {
						arr[i] = gopurs_runtime.Box(s)
					}
					headersMap[lowerK] = gopurs_runtime.Box(arr)
				} else {
					headersMap[lowerK] = gopurs_runtime.Box(v[0])
				}
			}
		}
	}
	return gopurs_runtime.Box(headersMap)
}

func HeadersDistinct(msg any) gopurs_runtime.Value {
	return HeadersImpl(msg)
}

func HttpVersion(msg any) string {
	req, res := incomingMessageGetReqOrRes(msg)
	if req != nil {
		return strings.TrimPrefix(req.Proto, "HTTP/")
	}
	if res != nil {
		return strings.TrimPrefix(res.Proto, "HTTP/")
	}
	return "1.1"
}

func Method(msg any) string {
	req, _ := incomingMessageGetReqOrRes(msg)
	if req != nil {
		return req.Method
	}
	return ""
}

func RawHeaders(_ any) []string {
	return []string{}
}

func RawTrailersImpl(_ any) any {
	return nil
}

func SocketImpl(msg any) any {
	return gopurs_runtime.Unbox[*EventEmitter](msg)
}

func StatusCode(msg any) int64 {
	_, res := incomingMessageGetReqOrRes(msg)
	if res != nil {
		return int64(res.StatusCode)
	}
	return 200
}

func StatusMessage(msg any) string {
	_, res := incomingMessageGetReqOrRes(msg)
	if res != nil {
		if _, text, ok := strings.Cut(res.Status, " "); ok {
			return text
		}
		return res.Status
	}
	return "OK"
}

func TrailersImpl(_ any) any {
	return gopurs_runtime.Box(map[string]gopurs_runtime.Value{})
}

func TrailersDistinctImpl(_ any) any {
	return gopurs_runtime.Box(map[string]gopurs_runtime.Value{})
}

func Url(msg any) string {
	req, _ := incomingMessageGetReqOrRes(msg)
	if req != nil {
		if req.RequestURI != "" {
			return req.RequestURI
		}
		return req.URL.String()
	}
	return ""
}
