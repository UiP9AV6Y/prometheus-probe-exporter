package probe

import (
	"errors"
	stdnet "net"
	"strconv"

	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/net"
)

const (
	DefaultNetworkHost = "127.0.0.1"
	DefaultNetworkPort = 8080
)

var (
	ErrIPV4ZoneNotSupported = errors.New("cannot define network zone when using IPv4")

	DefaultNetworkHostPort = stdnet.JoinHostPort(DefaultNetworkHost, strconv.FormatInt(int64(DefaultNetworkPort), 10))
	DefaultTCPNetworkAddr  = net.NewTCPAddr(DefaultNetworkHost, "", DefaultNetworkPort)
)

type Network struct {
	Host string `yaml:"host,omitempty"`
	Zone string `yaml:"zone,omitempty"`
	Port uint16 `yaml:"port,omitempty"`
	IPv6 *bool  `yaml:"ipv6,omitempty"`
}

func (n *Network) Validate() error {
	if n == nil {
		return nil
	}

	if n.IPv6 != nil && *(n.IPv6) == false && n.Zone != "" {
		return ErrIPV4ZoneNotSupported
	}

	return nil
}

func (n *Network) Network(protocol string) string {
	if n == nil || n.IPv6 == nil {
		return protocol
	} else if *(n.IPv6) == true || n.Zone != "" {
		return protocol + "6"
	}

	return protocol + "4"
}

func (n *Network) Addr(protocol string) (stdnet.Addr, error) {
	var zone string
	host := DefaultNetworkHost
	port := DefaultNetworkPort
	if n != nil {
		zone = n.Zone

		if n.Host != "" {
			host = n.Host
		}

		if n.Port > 0 {
			port = int(n.Port)
		}
	}

	result := &net.HostAddress{
		Port: port,
		Host: host,
		Zone: zone,
		Net:  n.Network(protocol),
	}

	return result, nil
}
