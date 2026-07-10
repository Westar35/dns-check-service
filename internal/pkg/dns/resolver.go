package dns

import (
	"context"
	"net"
	"time"

	recordname "github.com/Westar35/dns-check-service/internal/domain/model/record_name"
)

type Resolver struct {
	resolver *net.Resolver
	timeout  time.Duration
}

func New(servers []string, timeout time.Duration) *Resolver {
	server := servers[0]

	return &Resolver{
		timeout: timeout,
		resolver: &net.Resolver{
			PreferGo: true,
			Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
				d := net.Dialer{}
				return d.DialContext(ctx, network, server)
			},
		},
	}
}

func (r *Resolver) LookupTXT(ctx context.Context, name recordname.RecordName) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()
	return r.resolver.LookupTXT(ctx, name.String())
}
