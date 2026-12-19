package pluginkit

import (
	"fmt"
	"net"
	"net/url"
	"strings"

	"golang.org/x/net/http/httpguts"
)

// ValidateRequestURL prevents plugins from directing a channel credential to
// hosts other than the configured base URL or an administrator-approved host.
func ValidateRequestURL(requestURL, baseURL string, allowedHosts []string) error {
	request, err := url.Parse(requestURL)
	if err != nil || request.Scheme == "" || request.Host == "" {
		return fmt.Errorf("plugin request URL must be absolute")
	}
	// [LLM Hub BEGIN: 渠道 Base URL 为空时仅按 allowedHosts 白名单校验] -- LLM Hub
	if baseURL != "" {
		base, err := url.Parse(baseURL)
		if err != nil || base.Host == "" {
			return fmt.Errorf("channel base URL is invalid")
		}
		if canonicalHost(request) == canonicalHost(base) {
			return nil
		}
	}
	if hostAllowed(request, allowedHosts) {
		return nil
	}
	if baseURL == "" {
		return fmt.Errorf("channel base URL is invalid")
	}
	// [LLM Hub END: 渠道 Base URL 为空时仅按 allowedHosts 白名单校验] -- LLM Hub
	return fmt.Errorf("plugin request host %q is not allowed", request.Host)
}

// ValidateServiceURL checks a utils.fetch URL of a hook that runs without a
// channel: its host must be one of hosts, each `host` or `host:port`.
func ValidateServiceURL(requestURL string, hosts []string) error {
	request, err := url.Parse(requestURL)
	if err != nil || request.Scheme == "" || request.Host == "" {
		return fmt.Errorf("plugin request URL must be absolute")
	}
	if hostAllowed(request, hosts) {
		return nil
	}
	return fmt.Errorf("plugin request host %q is not allowed", request.Host)
}

func hostAllowed(request *url.URL, allowedHosts []string) bool {
	requestHost := canonicalHost(request)
	for _, allowed := range allowedHosts {
		// [LLM Hub BEGIN: allowedHosts 支持以 *. 或 *- 开头的通配后缀，端口规则与精确条目一致] -- LLM Hub
		trimmedAllowed := strings.TrimSpace(allowed)
		if strings.HasPrefix(trimmedAllowed, "*") {
			pattern, port := trimmedAllowed, ""
			if splitHost, splitPort, splitErr := net.SplitHostPort(trimmedAllowed); splitErr == nil {
				pattern, port = splitHost, splitPort
			}
			requestHostname := request.Hostname()
			if !strings.HasSuffix(strings.ToLower(requestHostname), strings.ToLower(pattern[1:])) {
				continue
			}
			// The port is matched as for a host entry: without one only the
			// default port of the request scheme is approved.
			matched := &url.URL{Scheme: request.Scheme, Host: requestHostname}
			if port != "" {
				matched.Host = net.JoinHostPort(requestHostname, port)
			}
			if canonicalHost(matched) == requestHost {
				return true
			}
			continue
		}
		// [LLM Hub END: allowedHosts 支持以 *. 或 *- 开头的通配后缀，端口规则与精确条目一致] -- LLM Hub
		// Parse with the request scheme so "host:443" matches an https request
		// the same way an explicit default port on the request URL does.
		// 原上游代码: allowedURL, parseErr := url.Parse(request.Scheme + "://" + strings.TrimSpace(allowed)) -- LLM Hub
		allowedURL, parseErr := url.Parse(request.Scheme + "://" + trimmedAllowed) // -- LLM Hub
		if parseErr == nil && requestHost == canonicalHost(allowedURL) {
			return true
		}
	}
	return false
}

// ValidateRequestHeaders rejects plugin-chosen headers that the host
// transport owns or that change how a request is framed or proxied, and
// bounds their number and size.
func ValidateRequestHeaders(headers map[string]string) error {
	if len(headers) > 64 {
		return fmt.Errorf("at most 64 request headers are allowed")
	}
	for name, value := range headers {
		name = strings.TrimSpace(name)
		if !httpguts.ValidHeaderFieldName(name) {
			return fmt.Errorf("request header name %q is invalid", name)
		}
		if !httpguts.ValidHeaderFieldValue(value) || len(value) > 8192 {
			return fmt.Errorf("request header %q has an invalid or oversized value", name)
		}
		switch strings.ToLower(name) {
		case "host", "content-length", "accept-encoding", "connection", "proxy-connection", "keep-alive",
			"proxy-authorization", "te", "trailer", "transfer-encoding", "upgrade":
			return fmt.Errorf("request header %q is not allowed", name)
		}
	}
	return nil
}

func canonicalHost(value *url.URL) string {
	host := strings.ToLower(value.Hostname())
	port := value.Port()
	if port == "" || port == "80" && value.Scheme == "http" || port == "443" && value.Scheme == "https" {
		return host
	}
	return net.JoinHostPort(host, port)
}
