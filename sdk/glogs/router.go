package glogs

import (
	"encoding/json"
	"strconv"
)

func (l Log) QuickContentLength() int {
	contentlength := string(l.QuickCtx.GetHeader("Content-Length"))
	cl, _ := strconv.Atoi(contentlength)
	return cl
}

func (l Log) QuickUserAgent() string {
	agent := string(l.QuickCtx.GetHeader("User-Agent"))
	if len(agent) <= 0 {
		return "no agent"
	}
	return agent
}

func (l Log) QuickIP() string {
	ipReal := string(l.QuickCtx.GetHeader("X-Real-IP"))
	if len(ipReal) <= 0 {
		return "127.0.0.1"
	}
	return ipReal
}

func (l Log) QuickContentType() string {
	contentType := string(l.QuickCtx.GetHeader("Content-Type"))
	if len(contentType) <= 0 {
		return "could not get header Content-Type"
	}
	return contentType
}

func (l Log) QuickReqHeaders() []byte {
	headers := l.QuickCtx.Headers
	newJson, _ := json.Marshal(&headers)
	return []byte(newJson)
}

func (l Log) QuickRespHeaders() []byte {
	headers := l.QuickCtx.Response.Header()
	newJson, _ := json.Marshal(&headers)
	return []byte(newJson)
}
