package may

import (
	"crypto/tls"
	"crypto/x509"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestChungChiDungDuocVaCoGioiHan(t *testing.T) {
	ca, err := TaoCA()
	if err != nil {
		t.Fatal(err)
	}
	ip := net.ParseIP("192.168.1.10")
	leaf, err := ca.CapChungChi([]net.IP{ip, net.ParseIP("127.0.0.1")})
	if err != nil {
		t.Fatal(err)
	}
	goc := x509.NewCertPool()
	goc.AddCert(ca.Cert)
	x, _ := x509.ParseCertificate(leaf.Certificate[0])
	for _, ten := range []string{"192.168.1.10", "127.0.0.1", "localhost"} {
		if _, err := x.Verify(x509.VerifyOptions{Roots: goc, DNSName: ten}); err != nil {
			t.Errorf("%s: %v", ten, err)
		}
	}
	// Khóa CA nằm trên máy trường. Nếu bị lấy trộm cũng không giả được trang web trên Internet.
	for _, x := range [][]net.IP{{net.ParseIP("8.8.8.8")}} {
		l, err := ca.CapChungChi(x)
		if err != nil {
			continue
		}
		c, _ := x509.ParseCertificate(l.Certificate[0])
		if _, err := c.Verify(x509.VerifyOptions{Roots: goc, DNSName: "8.8.8.8"}); err == nil {
			t.Error("CA của trường cấp được chứng chỉ cho địa chỉ Internet")
		}
	}
	giaTen, err := ca.cap([]net.IP{ip}, []string{"google.com"})
	if err != nil {
		t.Fatal(err)
	}
	g, _ := x509.ParseCertificate(giaTen.Certificate[0])
	if _, err := g.Verify(x509.VerifyOptions{Roots: goc, DNSName: "google.com"}); err == nil {
		t.Error("CA của trường giả được google.com")
	}

	s := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	s.TLS = &tls.Config{Certificates: []tls.Certificate{*leaf}}
	s.StartTLS()
	defer s.Close()
	c := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: goc}}}
	if _, err := c.Get(s.URL); err != nil {
		t.Fatal(err)
	}

	lai, err := DocCA(ca.PEM())
	if err != nil || !lai.Cert.Equal(ca.Cert) {
		t.Fatal("đọc lại CA hỏng", err)
	}
}
