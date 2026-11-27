package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha1"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

type Target struct {
	Namespace, ConfigMap string
	Keys                 []string
}
type Config struct {
	ConfigService, AppId, Cluster, Namespace, AccessKeyFile string
	Targets                                                 []Target
}
type Notice struct {
	Namespace string `json:"namespaceName"`
	ID        int64  `json:"notificationId"`
}
type Release struct {
	ReleaseKey     string
	Configurations map[string]string
}
type Sync struct {
	c          Config
	a, k       *http.Client
	api, token string
}

func request(client *http.Client, method, u string, headers map[string]string, body any, out any) (int, error) {
	var b bytes.Buffer
	if body != nil {
		if e := json.NewEncoder(&b).Encode(body); e != nil {
			return 0, e
		}
	}
	req, e := http.NewRequest(method, u, &b)
	if e != nil {
		return 0, e
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, e := client.Do(req)
	if e != nil {
		return 0, e
	}
	defer resp.Body.Close()
	if resp.StatusCode == 304 {
		return 304, nil
	}
	if resp.StatusCode/100 != 2 {
		return resp.StatusCode, fmt.Errorf("%s %s: HTTP %d", method, req.URL.Path, resp.StatusCode)
	}
	if out != nil {
		e = json.NewDecoder(io.LimitReader(resp.Body, 16<<20)).Decode(out)
	}
	return resp.StatusCode, e
}
func (s Sync) apollo(path string, out any) (int, error) {
	h := map[string]string{}
	if s.c.AccessKeyFile != "" {
		key, e := os.ReadFile(s.c.AccessKeyFile)
		if e != nil {
			return 0, e
		}
		ts := fmt.Sprint(time.Now().UnixMilli())
		mac := hmac.New(sha1.New, bytes.TrimSpace(key))
		fmt.Fprint(mac, ts+"\n"+path)
		h["Timestamp"] = ts
		h["Authorization"] = "Apollo " + s.c.AppId + ":" + base64.StdEncoding.EncodeToString(mac.Sum(nil))
	}
	return request(s.a, "GET", strings.TrimRight(s.c.ConfigService, "/")+path, h, nil, out)
}
func (s Sync) apply() error {
	var rel Release
	c := s.c
	_, e := s.apollo("/configs/"+url.PathEscape(c.AppId)+"/"+url.PathEscape(c.Cluster)+"/"+url.PathEscape(c.Namespace), &rel)
	if e != nil {
		return e
	}
	if rel.ReleaseKey == "" {
		return fmt.Errorf("missing releaseKey")
	}
	for _, t := range c.Targets {
		for _, key := range t.Keys {
			if _, ok := rel.Configurations[key]; !ok {
				return fmt.Errorf("missing Apollo key %q", key)
			}
		}
	}
	token, e := os.ReadFile(s.token)
	if e != nil {
		return e
	}
	h := map[string]string{"Authorization": "Bearer " + strings.TrimSpace(string(token)), "Content-Type": "application/merge-patch+json"}
	for _, t := range c.Targets {
		u := s.api + "/api/v1/namespaces/" + url.PathEscape(t.Namespace) + "/configmaps/" + url.PathEscape(t.ConfigMap)
		var cm struct {
			Data     map[string]string
			Metadata struct{ ResourceVersion string }
		}
		if _, e = request(s.k, "GET", u, h, nil, &cm); e != nil {
			return e
		}
		delta := map[string]string{}
		for _, key := range t.Keys {
			v, ok := cm.Data[key]
			if !ok || v != rel.Configurations[key] {
				delta[key] = rel.Configurations[key]
			}
		}
		if len(delta) > 0 {
			_, e = request(s.k, "PATCH", u, h, map[string]any{"metadata": map[string]string{"resourceVersion": cm.Metadata.ResourceVersion}, "data": delta}, nil)
			if e != nil {
				return e
			}
			log.Printf("applied %s to %s/%s", rel.ReleaseKey, t.Namespace, t.ConfigMap)
		}
	}
	return nil
}
func main() {
	file := flag.String("config", "/etc/apollo/client.json", "JSON settings")
	timeout := flag.Duration("long-poll-timeout", 90*time.Second, "poll timeout")
	back := flag.Duration("retry-backoff", 5*time.Second, "retry delay")
	interval := flag.Duration("resync-interval", 5*time.Minute, "drift check interval")
	level := flag.String("log-level", "info", "info only")
	flag.Parse()
	var c Config
	b, e := os.ReadFile(*file)
	if e != nil {
		log.Fatal(e)
	}
	if e = json.Unmarshal(b, &c); e != nil {
		log.Fatal(e)
	}
	if c.AppId == "" || c.Cluster == "" || c.Namespace == "" || len(c.Targets) == 0 || *back <= 0 || *timeout <= 0 || *interval <= 0 || *level != "info" {
		log.Fatal("invalid settings")
	}
	const sa = "/var/run/secrets/kubernetes.io/serviceaccount/"
	ca, e := os.ReadFile(sa + "ca.crt")
	if e != nil {
		log.Fatal(e)
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(ca) {
		log.Fatal("invalid cluster CA")
	}
	s := Sync{c, &http.Client{Timeout: *timeout}, &http.Client{Timeout: 15 * time.Second, Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12}}}, "https://kubernetes.default.svc", sa + "token"}
	id := int64(-1)
	var next time.Time
	for {
		if !time.Now().Before(next) {
			if e = s.apply(); e != nil {
				log.Print(e)
				time.Sleep(*back)
				continue
			}
			next = time.Now().Add(*interval)
		}
		n, _ := json.Marshal([]Notice{{c.Namespace, id}})
		q := url.Values{"appId": {c.AppId}, "cluster": {c.Cluster}, "notifications": {string(n)}}
		var changed []Notice
		status, err := s.apollo("/notifications/v2?"+q.Encode(), &changed)
		if err != nil {
			log.Print(err)
			time.Sleep(*back)
			continue
		}
		if status == 304 {
			continue
		}
		for _, v := range changed {
			if v.Namespace == c.Namespace {
				if err = s.apply(); err != nil {
					log.Print(err)
					time.Sleep(*back)
					break
				}
				id = v.ID
				next = time.Now().Add(*interval)
			}
		}
	}
}
