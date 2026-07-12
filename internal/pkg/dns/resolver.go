package dns

import (
	"context"
	"errors"
	"net"
	"time"

	recordname "github.com/Westar35/dns-check-service/internal/domain/model/record_name"
)

type Resolver struct {
	resolvers []*net.Resolver
	timeout   time.Duration
}

func New(servers []string, timeout time.Duration) *Resolver {
	resolvers := make([]*net.Resolver, 0, len(servers))
	for _, server := range servers {
		resolvers = append(resolvers, &net.Resolver{
			PreferGo: true,
			Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
				d := net.Dialer{}
				return d.DialContext(ctx, network, server)
			},
		})
	}
	return &Resolver{resolvers: resolvers, timeout: timeout}
}

func (r *Resolver) LookupTXT(ctx context.Context, name recordname.RecordName) ([]string, error) {
	var lastErr error
	for _, resolver := range r.resolvers {
		attemptCtx, cancel := context.WithTimeout(ctx, r.timeout)
		txts, err := resolver.LookupTXT(attemptCtx, name.String())
		cancel()

		if err == nil {
			return txts, nil
		}

		var dnsErr *net.DNSError
		if errors.As(err, &dnsErr) && dnsErr.IsNotFound {
			return nil, err
		}

		lastErr = err
	}
	return nil, lastErr
}
