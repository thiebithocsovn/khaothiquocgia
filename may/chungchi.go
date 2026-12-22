// Package may lo những việc gắn với máy tính: chứng chỉ, địa chỉ mạng, trình duyệt.
package may

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"math/big"
	"net"
	"sort"
	"time"
)

// CA là nơi cấp chứng chỉ riêng của trường. Nó bị giới hạn vào mạng nội bộ nên dù khóa
// bị lấy trộm cũng không dùng để giả trang web trên Internet được.
type CA struct {
	Cert *x509.Certificate
	khoa *ecdsa.PrivateKey
}

func soSeri() *big.Int {
	n, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 120))
	if err != nil {
		panic(err)
	}
	return n
}

func mang(ds ...string) (r []*net.IPNet) {
	for _, s := range ds {
		_, n, err := net.ParseCIDR(s)
		if err != nil {
			panic(err)
		}
		r = append(r, n)
	}
	return
}

var noiBo = mang("10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "127.0.0.0/8", "169.254.0.0/16", "100.64.0.0/10")

func TaoCA() (*CA, error) {
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	so := soSeri()
	t := &x509.Certificate{
		SerialNumber: so, Subject: pkix.Name{CommonName: "Khao thi noi bo " + so.Text(16)[:8], Organization: []string{"Khao thi tren may tinh"}},
		NotBefore: time.Now().Add(-48 * time.Hour), NotAfter: time.Now().AddDate(10, 0, 0),
		IsCA: true, BasicConstraintsValid: true, MaxPathLenZero: true, KeyUsage: x509.KeyUsageCertSign,
		ExtKeyUsage:                 []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		PermittedDNSDomainsCritical: true, PermittedDNSDomains: []string{"localhost"}, PermittedIPRanges: noiBo,
	}
	d, err := x509.CreateCertificate(rand.Reader, t, t, &k.PublicKey, k)
	if err != nil {
		return nil, err
	}
	c, err := x509.ParseCertificate(d)
	return &CA{c, k}, err
}

func (c *CA) VanTay() []byte { h := sha256.Sum256(c.Cert.Raw); return h[:] }

func (c *CA) PEM() []byte {
	k, _ := x509.MarshalECPrivateKey(c.khoa)
	return append(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: c.Cert.Raw}), pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: k})...)
}

func DocCA(b []byte) (*CA, error) {
	c := &CA{}
	for {
		var p *pem.Block
		p, b = pem.Decode(b)
		if p == nil {
			break
		}
		var err error
		if p.Type == "CERTIFICATE" {
			c.Cert, err = x509.ParseCertificate(p.Bytes)
		} else {
			c.khoa, err = x509.ParseECPrivateKey(p.Bytes)
		}
		if err != nil {
			return nil, err
		}
	}
	if c.Cert == nil || c.khoa == nil {
		return nil, errors.New("file chứng chỉ hỏng")
	}
	return c, nil
}

func (c *CA) CapChungChi(ip []net.IP) (*tls.Certificate, error) {
	return c.cap(ip, []string{"localhost"})
}

func (c *CA) cap(ip []net.IP, ten []string) (*tls.Certificate, error) {
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	t := &x509.Certificate{
		SerialNumber: soSeri(), Subject: pkix.Name{CommonName: "May chu thi"}, NotBefore: time.Now().Add(-48 * time.Hour), NotAfter: time.Now().AddDate(0, 0, 395),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}, IPAddresses: ip, DNSNames: ten,
	}
	d, err := x509.CreateCertificate(rand.Reader, t, c.Cert, &k.PublicKey, c.khoa)
	if err != nil {
		return nil, err
	}
	return &tls.Certificate{Certificate: [][]byte{d, c.Cert.Raw}, PrivateKey: k}, nil
}

// ChiDinh là địa chỉ do người dùng chỉ định bằng -dia-chi, luôn đứng đầu danh sách.
var ChiDinh net.IP

// DiaChi liệt kê IPv4 nội bộ của máy; địa chỉ mạng dây thật đứng trước mạng ảo.
func DiaChi() (r []net.IP) {
	type d struct {
		ip   net.IP
		hang int
	}
	var ds []d
	ifs, _ := net.Interfaces()
	for _, i := range ifs {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 {
			continue
		}
		as, _ := i.Addrs()
		for _, a := range as {
			n, ok := a.(*net.IPNet)
			if !ok || n.IP.To4() == nil {
				continue
			}
			for _, m := range noiBo {
				if m.Contains(n.IP) {
					ds = append(ds, d{n.IP.To4(), hangMang(i.Name, n.IP)})
					break
				}
			}
		}
	}
	sort.SliceStable(ds, func(i, j int) bool { return ds[i].hang < ds[j].hang })
	if ChiDinh != nil {
		r = append(r, ChiDinh)
	}
	for _, x := range ds {
		if !x.ip.Equal(ChiDinh) {
			r = append(r, x.ip)
		}
	}
	return
}
