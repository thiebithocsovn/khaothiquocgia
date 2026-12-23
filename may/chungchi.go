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
	"slices"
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
func DiaChi() []net.IP {
	var ds []cardMang
	ifs, _ := net.Interfaces()
	for _, i := range ifs {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 {
			continue
		}
		as, _ := i.Addrs()
		for _, a := range as {
			if n, ok := a.(*net.IPNet); ok && laNoiBo(n.IP) {
				ds = append(ds, cardMang{n.IP.To4(), hangMang(i.Name, n.IP)})
			}
		}
	}
	r := xepDiaChi(ds, ipRaMang())
	if ChiDinh != nil {
		r = append([]net.IP{ChiDinh}, slices.DeleteFunc(r, ChiDinh.Equal)...)
	}
	return r
}

type cardMang struct {
	ip   net.IP
	hang int
}

func laNoiBo(ip net.IP) bool {
	return ip.To4() != nil && slices.ContainsFunc(noiBo, func(m *net.IPNet) bool { return m.Contains(ip) })
}

// ipRaMang là địa chỉ máy này dùng khi đi ra ngoài. Nối kiểu UDP chỉ hỏi hệ điều hành đường đi, không gửi gói tin nào.
func ipRaMang() net.IP {
	c, err := net.Dial("udp4", "8.8.8.8:53")
	if err != nil {
		return nil
	}
	defer c.Close()
	if a, ok := c.LocalAddr().(*net.UDPAddr); ok {
		return a.IP.To4()
	}
	return nil
}

// xepDiaChi đưa card đang thật sự nối mạng lên đầu. Máy có cài máy ảo thường có thêm card tên “Ethernet 3” mà không máy
// nào khác vào được, nên không thể chỉ dựa vào tên.
func xepDiaChi(ds []cardMang, raMang net.IP) (r []net.IP) {
	if len(ds) == 0 && laNoiBo(raMang) { // hệ điều hành không cho liệt kê card mạng
		return []net.IP{raMang}
	}
	for i := range ds {
		if ds[i].ip.Equal(raMang) && ds[i].hang < 3 {
			ds[i].hang = -1
		}
	}
	sort.SliceStable(ds, func(i, j int) bool { return ds[i].hang < ds[j].hang })
	for _, x := range ds {
		r = append(r, x.ip)
	}
	return r
}
