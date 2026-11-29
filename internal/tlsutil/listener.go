package tlsutil

import (
	"bufio"
	"crypto/tls"
	"io"
	"net"
	"net/http"
	"sync"
	"time"
)

// sniffTimeout is how long a new connection has to send its first byte.
const sniffTimeout = 10 * time.Second

// tlsRecordHandshake is the first byte of every TLS connection.
const tlsRecordHandshake = 0x16

// Listener serves TLS, and answers plain HTTP requests on the same port with
// a redirect to https://, so a URL typed without "https" still works.
type Listener struct {
	inner net.Listener
	tls   *tls.Config
	conns chan net.Conn
	errs  chan error
	once  sync.Once
	done  chan struct{}
}

func NewListener(inner net.Listener, cfg *tls.Config) *Listener {
	l := &Listener{
		inner: inner,
		tls:   cfg,
		conns: make(chan net.Conn),
		errs:  make(chan error, 1),
		done:  make(chan struct{}),
	}
	go l.acceptLoop()
	return l
}

func (l *Listener) acceptLoop() {
	for {
		c, err := l.inner.Accept()
		if err != nil {
			select {
			case l.errs <- err:
			case <-l.done:
			}
			return
		}
		go l.sniff(c)
	}
}

// sniff looks at the first byte without consuming it, then hands TLS
// connections to the server and redirects plain HTTP ones.
func (l *Listener) sniff(c net.Conn) {
	c.SetReadDeadline(time.Now().Add(sniffTimeout))
	br := bufio.NewReader(c)
	first, err := br.Peek(1)
	if err != nil {
		c.Close()
		return
	}
	c.SetReadDeadline(time.Time{})
	pc := &peekedConn{Conn: c, r: br}
	if first[0] != tlsRecordHandshake {
		redirectToHTTPS(pc)
		return
	}
	select {
	case l.conns <- tls.Server(pc, l.tls):
	case <-l.done:
		c.Close()
	}
}

func (l *Listener) Accept() (net.Conn, error) {
	select {
	case c := <-l.conns:
		return c, nil
	case err := <-l.errs:
		return nil, err
	case <-l.done:
		return nil, net.ErrClosed
	}
}

func (l *Listener) Close() error {
	l.once.Do(func() { close(l.done) })
	return l.inner.Close()
}

func (l *Listener) Addr() net.Addr { return l.inner.Addr() }

type peekedConn struct {
	net.Conn
	r io.Reader
}

func (c *peekedConn) Read(p []byte) (int, error) { return c.r.Read(p) }

func redirectToHTTPS(c *peekedConn) {
	defer c.Close()
	c.SetDeadline(time.Now().Add(sniffTimeout))
	req, err := http.ReadRequest(bufio.NewReader(c))
	if err != nil || req.Host == "" {
		return
	}
	resp := &http.Response{
		StatusCode: http.StatusPermanentRedirect,
		ProtoMajor: 1,
		ProtoMinor: 1,
		Header: http.Header{
			"Location":   {"https://" + req.Host + req.URL.RequestURI()},
			"Connection": {"close"},
		},
		Close: true,
	}
	resp.Write(c)
}
