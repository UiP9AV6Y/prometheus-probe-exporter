package net

import (
	stdnet "net"
	"strconv"
)

type HostAddress struct {
	Port int
	Host string
	Zone string
	Net  string
}

func NewTCPAddr(host, zone string, port int) stdnet.Addr {
	if ip := stdnet.ParseIP(host); ip != nil {
		return &stdnet.TCPAddr{
			IP:   ip,
			Zone: zone,
			Port: port,
		}
	}

	return &HostAddress{
		Net:  "tcp",
		Host: host,
		Zone: zone,
		Port: port,
	}
}

func NewUDPAddr(host, zone string, port int) stdnet.Addr {
	if ip := stdnet.ParseIP(host); ip != nil {
		return &stdnet.UDPAddr{
			IP:   ip,
			Zone: zone,
			Port: port,
		}
	}

	return &HostAddress{
		Net:  "udp",
		Host: host,
		Zone: zone,
		Port: port,
	}
}

// Network implements [net.Addr]
func (a *HostAddress) Network() string {
	return a.Net
}

// String implements [net.Addr]
func (a *HostAddress) String() string {
	if a == nil {
		return "<nil>"
	}

	port := strconv.FormatInt(int64(a.Port), 10)
	host := a.Host
	if a.Zone != "" {
		host = a.Host + "%" + a.Zone
	}

	return stdnet.JoinHostPort(host, port)
}
