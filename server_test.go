package kohaku

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"golang.org/x/net/http2"

	"github.com/stretchr/testify/assert"
)

type CertPair struct {
	CertificateFile string
	KeyFile         string
}

const (
	// millisecond
	waitingTime = 100
)

var (
	url = fmt.Sprintf("https://localhost:%d/.ok", port)

	certPair = &CertPair{
		"cert/client/user.pem",
		"cert/client/user.key",
	}
)

func newTestClient(nextProto string, c *CertPair) (*http.Client, error) {
	var client http.Client

	// H2C クライアント
	if nextProto == "h2c" {
		client.Transport = &http2.Transport{
			AllowHTTP: true,
			DialTLS: func(network, addr string, cfg *tls.Config) (net.Conn, error) {
				return net.Dial(network, addr)
			},
		}
		return &client, nil
	}

	cert, err := tls.LoadX509KeyPair(c.CertificateFile, c.KeyFile)
	if err != nil {
		return nil, err
	}

	var certs []tls.Certificate
	certs = append(certs, cert)
	tlsConfig := &tls.Config{
		MaxVersion:         tls.VersionTLS13,
		Certificates:       certs,
		InsecureSkipVerify: true,
		NextProtos:         []string{nextProto},
	}

	if nextProto == "h2" {
		client.Transport = &http2.Transport{
			TLSClientConfig: tlsConfig,
		}
	} else {
		client.Transport = &http.Transport{
			TLSClientConfig: tlsConfig,
		}
	}

	return &client, nil
}

func TestMutualTLS(t *testing.T) {
	s := newTestServer(config, pgPool)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go (func() {
		s.Start(ctx)
	})()

	time.Sleep(waitingTime * time.Millisecond)

	// Setup
	client, err := newTestClient("http/1.1", certPair)
	if err != nil {
		panic(err)
	}

	reqCtx := context.Background()
	req, _ := http.NewRequestWithContext(reqCtx, "GET", url, strings.NewReader(""))
	resp, err := client.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	assert.Equal(t, "HTTP/1.1", resp.Proto)
	assert.Equal(t, http.StatusNoContent, resp.StatusCode)
}

func TestInvalidClientCertificate(t *testing.T) {
	s := newTestServer(config, pgPool)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go (func() {
		s.Start(ctx)
	})()

	time.Sleep(waitingTime * time.Millisecond)

	// Setup
	invalidCertPair := &CertPair{
		"cert/client/invalid.pem",
		"cert/client/invalid.key",
	}
	client, err := newTestClient("http/1.1", invalidCertPair)
	if err != nil {
		panic(err)
	}

	reqCtx := context.Background()
	req, _ := http.NewRequestWithContext(reqCtx, "GET", url, strings.NewReader(""))
	_, err = client.Do(req)
	assert.NotNil(t, err)
}

func TestHTTP(t *testing.T) {
	httpConfig := &Config{
		HTTPS:      false,
		ListenAddr: "0.0.0.0",
		ListenPort: port + 1,
	}
	s := newTestServer(httpConfig, pgPool)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go (func() {
		s.Start(ctx)
	})()

	time.Sleep(waitingTime * time.Millisecond)

	// Setup
	client := &http.Client{}

	httpURL := fmt.Sprintf("http://localhost:%d/.ok", port+1)
	reqCtx := context.Background()
	req, _ := http.NewRequestWithContext(reqCtx, "GET", httpURL, strings.NewReader(""))
	resp, err := client.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	assert.Equal(t, "HTTP/1.1", resp.Proto)
	assert.Equal(t, http.StatusNoContent, resp.StatusCode)
}

func TestHTTPSWithoutClientCertificate(t *testing.T) {
	httpsConfig := &Config{
		TLSFullchainFile: "cert/server/server.pem",
		TLSPrivkeyFile:   "cert/server/server.key",
		HTTPS:            true,
		ListenAddr:       "0.0.0.0",
		ListenPort:       port + 2,
	}
	s := newTestServer(httpsConfig, pgPool)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go (func() {
		s.Start(ctx)
	})()

	time.Sleep(waitingTime * time.Millisecond)

	// Setup
	tlsConfig := &tls.Config{
		InsecureSkipVerify: true,
	}
	client := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: tlsConfig,
		},
	}

	httpsURL := fmt.Sprintf("https://localhost:%d/.ok", port+2)
	reqCtx := context.Background()
	req, _ := http.NewRequestWithContext(reqCtx, "GET", httpsURL, strings.NewReader(""))
	resp, err := client.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	assert.Equal(t, "HTTP/1.1", resp.Proto)
	assert.Equal(t, http.StatusNoContent, resp.StatusCode)
}

