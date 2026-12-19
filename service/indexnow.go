package service

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/web/seo"
)

const indexNowEndpoint = "https://api.indexnow.org/IndexNow"

// StartIndexNowPush notifies IndexNow search engines (Bing, Yandex, ...) of public
// URLs that have not been submitted yet. It runs on the master node only and is
// enabled by setting INDEXNOW_KEY to the key served at /<key>.txt.
func StartIndexNowPush() {
	key := os.Getenv("INDEXNOW_KEY")
	if key == "" || !common.IsMasterNode {
		return
	}
	submitted := map[string]bool{}
	go func() {
		// Let the pricing cache and listeners settle before the first push.
		time.Sleep(2 * time.Minute)
		for {
			pushIndexNow(context.Background(), key, submitted)
			time.Sleep(time.Hour)
		}
	}()
}

func pushIndexNow(ctx context.Context, key string, submitted map[string]bool) {
	for origin, urls := range seo.URLs() {
		var pending []string
		for _, u := range urls {
			if !submitted[u] {
				pending = append(pending, u)
			}
		}
		if len(pending) == 0 {
			continue
		}
		parsed, err := url.Parse(origin)
		if err != nil {
			continue
		}
		body, err := common.Marshal(map[string]any{
			"host":        parsed.Host,
			"key":         key,
			"keyLocation": origin + "/" + key + ".txt",
			"urlList":     pending,
		})
		if err != nil {
			continue
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, indexNowEndpoint, bytes.NewReader(body))
		if err != nil {
			continue
		}
		req.Header.Set("Content-Type", "application/json; charset=utf-8")
		resp, err := GetHttpClient().Do(req)
		if err != nil {
			common.SysError(common.LogText("indexnow push failed: %s", err.Error()))
			continue
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
			common.SysError(common.LogText("indexnow push rejected: %s", fmt.Sprint(resp.StatusCode)))
			continue
		}
		for _, u := range pending {
			submitted[u] = true
		}
	}
}
